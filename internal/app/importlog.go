package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

const importLogRetention = 90 * 24 * time.Hour

// ImportLogEntry says what happened to an incoming file or a receipt reading.
type ImportLogEntry struct {
	ID         int64  `json:"id"`
	At         string `json:"at" format:"date-time"`
	Source     string `json:"source" enum:"upload,folder,reader"`
	Outcome    string `json:"outcome" enum:"imported,duplicate,rejected,read,read_failed"`
	Filename   string `json:"filename"`
	ReceiptID  int64  `json:"receiptId,omitempty" doc:"absent when no receipt was created or it was deleted"`
	Reason     *Error `json:"reason,omitempty" doc:"why a file was rejected or a reading failed"`
	Reader     string `json:"reader,omitempty" doc:"provider and model of a reading"`
	DurationMS int64  `json:"durationMs,omitempty" doc:"how long a reading took"`
}

// ImportLog lists the user's entries, newest first.
func (a *App) ImportLog(ctx context.Context, u *User, limit int) ([]ImportLogEntry, error) {
	return queryAll(ctx, a.DB, func(rows *sql.Rows) (e ImportLogEntry, err error) {
		var reason sql.NullString
		if err := rows.Scan(&e.ID, &e.At, &e.Source, &e.Outcome, &e.Filename, &e.ReceiptID, &reason, &e.Reader, &e.DurationMS); err != nil {
			return e, err
		}
		if reason.Valid {
			err = json.Unmarshal([]byte(reason.String), &e.Reason)
		}
		return e, err
	}, `SELECT id, at, source, outcome, filename, coalesce(receipt_id, 0), reason_json, reader, duration_ms FROM import_log WHERE user_id = ? AND at >= ? ORDER BY id DESC LIMIT ?`, u.ID, a.importLogCutoff(), limit)
}

func (a *App) importLogCutoff() string {
	return a.now().Add(-importLogRetention).UTC().Format(time.RFC3339)
}

// logImport adds an entry. The log only informs, so
// a problem with it never fails the upload, import or reading it describes.
func (a *App) logImport(ctx context.Context, q querier, userID int64, e ImportLogEntry) {
	var reason sql.NullString
	if e.Reason != nil {
		b, err := json.Marshal(e.Reason)
		if err != nil {
			a.Log.Error("import log", "err", err)
		}
		reason = sql.NullString{String: string(b), Valid: err == nil}
	}
	if _, err := q.ExecContext(ctx, `INSERT INTO import_log(user_id, at, source, outcome, filename, receipt_id, reason_json, reader, duration_ms) VALUES (?, ?, ?, ?, ?, nullif(?, 0), ?, ?, ?)`,
		userID, a.stamp(), e.Source, e.Outcome, e.Filename, e.ReceiptID, reason, e.Reader, e.DurationMS); err != nil {
		a.Log.Error("import log", "err", err)
	}
}

// RunImportLogExpiry removes expired entries at once and then daily until ctx
// ends, so they also disappear from a server nobody uploads to.
func (a *App) RunImportLogExpiry(ctx context.Context) {
	for ctx.Err() == nil {
		a.expireImportLog(ctx)
		select {
		case <-ctx.Done():
		case <-time.After(24 * time.Hour):
		}
	}
}

func (a *App) expireImportLog(ctx context.Context) {
	if _, err := a.DB.ExecContext(ctx, `DELETE FROM import_log WHERE at < ?`, a.importLogCutoff()); err != nil {
		a.Log.Error("expire import log", "err", err)
	}
}

// logRejection records a file that is no valid receipt.
func (a *App) logRejection(ctx context.Context, u *User, source, filename string, err error) {
	if reason, ok := errors.AsType[*Error](err); ok {
		a.logImport(ctx, a.DB, u.ID, ImportLogEntry{Source: source, Outcome: "rejected", Filename: sanitizeName(filename, ""), Reason: reason})
	}
}
