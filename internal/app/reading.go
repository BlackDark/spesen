package app

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"image/jpeg"
	"image/png"
	"time"

	"github.com/blackdark/spesen/internal/calc"
)

const (
	readingTimeout    = 3 * time.Minute
	readingRetryDelay = time.Minute

	readingWidthPt   = 1200
	readingMaxPixels = 7000 // providers reject images with an edge above 8000 pixels
)

// ReceiptReader suggests expense fields from a receipt file.
type ReceiptReader interface {
	// Label names the provider and model for users and logs.
	Label() string
	Read(ctx context.Context, mime string, data []byte) (*Suggestion, error)
	// Ping checks that the model answers, without sending a receipt.
	Ping(ctx context.Context) error
}

// Suggestion holds the values a reader found on a receipt. Empty fields were
// not found. It never changes an expense; the user saves the values.
type Suggestion struct {
	Date       string            `json:"date,omitempty"`
	Supplier   string            `json:"supplier,omitempty"`
	Currency   string            `json:"currency,omitempty"`
	GrossMinor int64             `json:"grossMinor,omitempty" doc:"gross amount in minor units of the currency"`
	CostType   calc.CostType     `json:"costType,omitempty" enum:"transport,meals,lodging,incidental,hospitality,tools_equipment,software_services,other_outlay"`
	VAT        []calc.VATPortion `json:"vat,omitempty"`
	Recipient  string            `json:"recipient,omitempty" doc:"whom the invoice is addressed to"`
	Uncertain  []string          `json:"uncertain,omitempty" enum:"date,supplier,amount,costType,vat,recipient" doc:"fields the reader had to guess"`
}

type readingJob struct {
	id, userID          int64
	key, mime, filename string
}

func (a *App) wakeReading() {
	select {
	case a.readingWake <- struct{}{}:
	default:
	}
}

// RunReading reads queued receipts one at a time until ctx ends. The database
// is the queue, so a receipt interrupted by a restart is read again.
func (a *App) RunReading(ctx context.Context) {
	if a.Cfg.Reader == nil {
		return
	}
	for ctx.Err() == nil {
		found, err := a.readNext(ctx)
		if found && err == nil {
			continue
		}
		var retry <-chan time.Time
		if err != nil && ctx.Err() == nil {
			a.Log.Error("receipt reading", "err", err)
			retry = time.After(readingRetryDelay)
		}
		select {
		case <-ctx.Done():
		case <-a.readingWake:
		case <-retry:
		}
	}
}

// readNext reads the oldest queued receipt; it reports false when none waits.
func (a *App) readNext(ctx context.Context) (bool, error) {
	var job readingJob
	err := a.DB.QueryRowContext(ctx, `SELECT id, user_id, storage_key, mime, filename FROM receipts WHERE reading_state = 'pending' AND status <> 'void' ORDER BY id LIMIT 1`).Scan(&job.id, &job.userID, &job.key, &job.mime, &job.filename)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	start := time.Now()
	suggestion, readErr := a.readReceipt(ctx, job)
	if ctx.Err() != nil {
		return true, ctx.Err()
	}
	took := time.Since(start).Round(time.Millisecond)
	log := a.Log.With("receipt", job.id, "reader", a.Cfg.Reader.Label(), "took", took.String())
	entry := ImportLogEntry{Source: "reader", Outcome: "read", Filename: job.filename, ReceiptID: job.id, Reader: a.Cfg.Reader.Label(), DurationMS: took.Milliseconds()}
	if readErr != nil {
		log.Warn("receipt reading failed", "err", readErr)
		entry.Outcome = "read_failed"
		entry.Reason = readingFailure(readErr)
	} else {
		log.Info("receipt read")
	}
	return true, a.saveReading(ctx, job, suggestion, entry)
}

// readingFailure is the reason shown to the user. Other errors than the
// reader's can name storage paths.
func readingFailure(err error) *Error {
	if reason, ok := errors.AsType[*Error](err); ok {
		return reason
	}
	return Invalid("reading.file", "the receipt file could not be prepared for reading")
}

func (a *App) readReceipt(ctx context.Context, job readingJob) (*Suggestion, error) {
	ctx, cancel := context.WithTimeout(ctx, readingTimeout)
	defer cancel()
	data, err := a.Files.Read(ctx, job.key)
	if err != nil {
		return nil, err
	}
	mime := job.mime
	if mime != "application/pdf" {
		if data, err = a.readingImage(ctx, mime, data); err != nil {
			return nil, err
		}
		mime = "image/jpeg"
	}
	s, err := a.Cfg.Reader.Read(ctx, mime, data)
	if err != nil {
		detail := serviceError(err)
		return nil, Invalid("reading.provider", detail, "detail", detail)
	}
	return s, nil
}

// readingImage renders a photo upright, without metadata such as GPS and
// within the providers' size limits.
func (a *App) readingImage(ctx context.Context, mime string, data []byte) ([]byte, error) {
	ext := extensionOf(mime)
	rendered, err := a.Typst.Preview(ctx, data, ext, 1, readingWidthPt)
	if err != nil {
		return nil, err
	}
	img, err := png.Decode(bytes.NewReader(rendered))
	if err != nil {
		return nil, err
	}
	if height := img.Bounds().Dy(); height > readingMaxPixels {
		if rendered, err = a.Typst.Preview(ctx, data, ext, 1, max(1, readingWidthPt*readingMaxPixels/height)); err != nil {
			return nil, err
		}
		if img, err = png.Decode(bytes.NewReader(rendered)); err != nil {
			return nil, err
		}
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// saveReading stores the result together with its log entry; a nil suggestion
// marks the reading failed.
func (a *App) saveReading(ctx context.Context, job readingJob, s *Suggestion, entry ImportLogEntry) error {
	state, encoded := "failed", sql.NullString{}
	if s != nil {
		b, err := json.Marshal(s)
		if err != nil {
			return err
		}
		state, encoded = "done", sql.NullString{String: string(b), Valid: true}
	}
	return a.tx(ctx, func(tx *sql.Tx) error {
		// SQLite reuses the id of a deleted receipt; the storage key is unique.
		res, err := tx.ExecContext(ctx, `UPDATE receipts SET reading_state = ?, suggestion_json = ? WHERE id = ? AND storage_key = ? AND reading_state = 'pending'`, state, encoded, job.id, job.key)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return err
		}
		a.logImport(ctx, tx, job.userID, entry)
		return nil
	})
}

// ReadReceipt queues a receipt that was not read yet or whose reading failed.
// Repeating the request while it waits changes nothing.
func (a *App) ReadReceipt(ctx context.Context, u *User, id int64) (*Receipt, error) {
	if a.Cfg.Reader == nil {
		return nil, Invalid("reading.off", "receipt reading is not configured")
	}
	r, err := a.GetReceipt(ctx, u, id)
	if err != nil {
		return nil, err
	}
	if r.Kind != "file" || r.Status == "void" || r.Reading == "done" {
		return nil, Invalid("reading.not_possible", "this receipt cannot be read again")
	}
	if _, err := a.DB.ExecContext(ctx, `UPDATE receipts SET reading_state = 'pending' WHERE id = ? AND user_id = ? AND reading_state IN ('', 'failed')`, id, u.ID); err != nil {
		return nil, err
	}
	a.wakeReading()
	return a.GetReceipt(ctx, u, id)
}
