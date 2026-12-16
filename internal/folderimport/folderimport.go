// Package folderimport polls a WebDAV folder (Nextcloud, ownCloud, a NAS) and
// imports the receipt files placed there. Each file is then moved to a
// subfolder, so it is handled once.
package folderimport

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/blackdark/spesen/internal/app"
)

const (
	processedFolder = "Verarbeitet"
	failedFolder    = "Fehlgeschlagen"

	// settleTime is how old a file must be before it is read, so a file still
	// being uploaded is left for the next run.
	settleTime = time.Minute

	rejectedShownFor = 7 * 24 * time.Hour
)

var receiptExts = []string{".jpg", ".jpeg", ".png", ".pdf"}

// Config names the watched folder and the account that receives its files.
type Config struct {
	URL      string
	Username string
	Password string
	Account  string // username or OIDC subject
	Interval time.Duration
	MaxBytes int64 // upload limit of the app
}

// inbox is the part of the app the importer needs.
type inbox interface {
	ReceiptAccount(ctx context.Context, name string) (*app.User, error)
	ImportReceipt(ctx context.Context, u *app.User, filename string, data []byte) error
	SetWatchedFolder(u *app.User, f app.WatchedFolder)
}

// Watcher imports one folder for one account.
type Watcher struct {
	cfg   Config
	dav   *dav
	inbox inbox
	log   *slog.Logger

	undated map[string]sighting // files without a modification date, by href
	unmoved map[string]leftover // handled files that could not be moved, by href

	rejected []app.RejectedFile
	problem  string // last logged problem, so a lasting one is logged once
}

type sighting struct {
	size int64
	at   time.Time
}

type leftover struct {
	file entry
	dest string
}

// New creates a watcher for the configured folder.
func New(cfg Config, inbox inbox, log *slog.Logger) (*Watcher, error) {
	d, err := newDav(cfg.URL, cfg.Username, cfg.Password)
	if err != nil {
		return nil, fmt.Errorf("folder import: %w", err)
	}
	return &Watcher{cfg: cfg, dav: d, inbox: inbox, log: log, undated: map[string]sighting{}, unmoved: map[string]leftover{}}, nil
}

// Run polls the folder until ctx ends.
func (w *Watcher) Run(ctx context.Context) {
	ticker := time.NewTicker(w.cfg.Interval)
	defer ticker.Stop()
	for {
		err := w.poll(ctx, time.Now())
		if ctx.Err() != nil {
			return
		}
		w.logProblem(err)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Check reports whether the account exists and the folder can be listed. It
// reads and moves no file.
func (w *Watcher) Check(ctx context.Context) error {
	if _, err := w.account(ctx); err != nil {
		return err
	}
	_, err := w.dav.list(ctx)
	return err
}

func (w *Watcher) account(ctx context.Context) (*app.User, error) {
	u, err := w.inbox.ReceiptAccount(ctx, w.cfg.Account)
	if err != nil {
		return nil, fmt.Errorf("account %q: %w", w.cfg.Account, err)
	}
	return u, nil
}

func (w *Watcher) logProblem(err error) {
	problem := ""
	if err != nil {
		problem = err.Error()
	}
	if problem != "" && problem != w.problem {
		w.log.Warn("folder import", "err", err)
	}
	w.problem = problem
}

// poll imports the folder once and tells the account's user the result.
func (w *Watcher) poll(ctx context.Context, now time.Time) error {
	u, err := w.account(ctx)
	if err != nil {
		return err
	}
	err = w.importFolder(ctx, u, now)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	w.rejected = slices.DeleteFunc(w.rejected, func(r app.RejectedFile) bool {
		at, _ := time.Parse(time.RFC3339, r.At)
		return now.Sub(at) > rejectedShownFor
	})
	status := app.WatchedFolder{Name: path.Base(w.dav.base.Path), LastRun: now.UTC().Format(time.RFC3339), Rejected: w.rejected}
	if err != nil {
		status.Error = err.Error()
	}
	w.inbox.SetWatchedFolder(u, status)
	return err
}

// importFolder handles every settled receipt file. A problem with one file
// does not hold up the others.
func (w *Watcher) importFolder(ctx context.Context, u *app.User, now time.Time) error {
	entries, err := w.dav.list(ctx)
	if err != nil {
		return fmt.Errorf("list folder: %w", err)
	}
	var errs []error
	for _, f := range entries {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !isReceiptFile(f) || !w.settled(f, now) {
			continue
		}
		if err := w.handle(ctx, u, f, now); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", f.name, err))
		}
	}
	return errors.Join(errs...)
}

func isReceiptFile(f entry) bool {
	return !f.isDir && slices.Contains(receiptExts, strings.ToLower(path.Ext(f.name)))
}

// settled reports whether the file is no longer being written. Without a
// modification date that takes a second, unchanged sighting.
func (w *Watcher) settled(f entry, now time.Time) bool {
	if !f.modTime.IsZero() {
		return now.Sub(f.modTime) >= settleTime
	}
	s, ok := w.undated[f.href]
	if !ok || s.size != f.size {
		w.undated[f.href] = sighting{size: f.size, at: now}
		return false
	}
	return now.Sub(s.at) >= settleTime
}

// handle imports a file and moves it out of the folder. If only the move
// failed last time, only the move is repeated.
func (w *Watcher) handle(ctx context.Context, u *app.User, f entry, now time.Time) error {
	left, ok := w.unmoved[f.href]
	if !ok || left.file != f {
		folder := processedFolder
		err := w.importFile(ctx, u, f)
		var invalid *app.Error
		if errors.As(err, &invalid) && invalid.Status == http.StatusUnprocessableEntity {
			folder = failedFolder
			w.log.Info("folder import: file rejected", "reason", invalid.Code)
			w.rejected = slices.Insert(w.rejected, 0, app.RejectedFile{Filename: f.name, At: now.UTC().Format(time.RFC3339), Reason: invalid})
		} else if err != nil {
			return err
		}
		left = leftover{file: f, dest: path.Join(folder, now.Format("20060102-150405")+"-"+f.name)}
		w.unmoved[f.href] = left
	}
	if err := w.dav.mkdir(ctx, path.Dir(left.dest)); err != nil {
		return err
	}
	if err := w.dav.move(ctx, f.href, left.dest); err != nil {
		return err
	}
	delete(w.unmoved, f.href)
	delete(w.undated, f.href)
	return nil
}

func (w *Watcher) importFile(ctx context.Context, u *app.User, f entry) error {
	r, err := w.dav.open(ctx, f.href)
	if err != nil {
		return err
	}
	defer r.Close()
	// One byte too many is enough for the app to reject the file as too large.
	data, err := io.ReadAll(io.LimitReader(r, w.cfg.MaxBytes+1))
	if err != nil {
		return err
	}
	return w.inbox.ImportReceipt(ctx, u, f.name, data)
}
