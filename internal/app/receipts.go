package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// Receipt is evidence: an uploaded file or a self-issued receipt.
type Receipt struct {
	ID          int64        `json:"id"`
	Kind        string       `json:"kind" enum:"file,self_issued"`
	Status      string       `json:"status" enum:"inbox,confirmed,void"`
	Number      string       `json:"number"`
	Filename    string       `json:"filename"`
	Mime        string       `json:"mime"`
	Size        int64        `json:"size"`
	Pages       int          `json:"pages"`
	SHA256      string       `json:"sha256"`
	Duplicate   bool         `json:"duplicate" doc:"another receipt of this user has the same SHA-256"`
	HasPreview  bool         `json:"hasPreview"`
	SelfIssued  *SelfIssued  `json:"selfIssued,omitempty"`
	Note        string       `json:"note"`
	VoidReason  string       `json:"voidReason,omitempty"`
	CreatedAt   string       `json:"createdAt"`
	ConfirmedAt string       `json:"confirmedAt,omitempty"`
	Expenses    []ExpenseRef `json:"expenses"`
	Reading     string       `json:"reading,omitempty" enum:"pending,done,failed" doc:"state of the automatic reading; absent when the receipt was not read"`
	Suggestion  *Suggestion  `json:"suggestion,omitempty"`
}

// ExpenseRef is an expense a receipt supports.
type ExpenseRef struct {
	ID          int64  `json:"id"`
	TripID      *int64 `json:"tripId"`
	Date        string `json:"date"`
	Supplier    string `json:"supplier"`
	Description string `json:"description"`
	Locked      bool   `json:"locked"`
}

// SelfIssued is an Eigenbeleg for missing third-party evidence (P11).
type SelfIssued struct {
	Date        string `json:"date" format:"date"`
	AmountMinor int64  `json:"amountMinor" minimum:"1"`
	Currency    string `json:"currency" minLength:"3" maxLength:"3"`
	Payee       string `json:"payee" minLength:"1"`
	Purpose     string `json:"purpose" minLength:"1"`
	Issuer      string `json:"issuer" minLength:"1"`
	Reason      string `json:"reason" minLength:"1" doc:"why no third-party receipt exists"`
}

// allocateReceiptNumber assigns the next number for the user and year.
// It runs inside the confirming transaction, so failures consume nothing.
func (a *App) allocateReceiptNumber(ctx context.Context, tx *sql.Tx, userID int64) (string, int, int, error) {
	year := a.now().Year()
	var seq int
	if err := tx.QueryRowContext(ctx, `SELECT coalesce(max(number_seq), 0) + 1 FROM receipts WHERE user_id = ? AND number_year = ?`, userID, year).Scan(&seq); err != nil {
		return "", 0, 0, err
	}
	return fmt.Sprintf("B-%d-%04d", year, seq), year, seq, nil
}

// ConfirmReceipt records the user's visual confirmation and assigns a
// permanent receipt number. Confirmed bytes are immutable.
func (a *App) ConfirmReceipt(ctx context.Context, u *User, id int64) (*Receipt, error) {
	err := a.tx(ctx, func(tx *sql.Tx) error {
		var status string
		if err := tx.QueryRowContext(ctx, `SELECT status FROM receipts WHERE id = ? AND user_id = ?`, id, u.ID).Scan(&status); err != nil {
			return notFound(err)
		}
		if status != "inbox" {
			return Invalid("receipt.not_in_inbox", "only inbox receipts can be confirmed")
		}
		number, year, seq, err := a.allocateReceiptNumber(ctx, tx, u.ID)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE receipts SET status = 'confirmed', number = ?, number_year = ?, number_seq = ?, confirmed_at = ? WHERE id = ?`, number, year, seq, a.stamp(), id); err != nil {
			return err
		}
		return a.audit(ctx, tx, u.ID, u.ID, "receipt", id, "confirm", "", map[string]any{"number": number})
	})
	if err != nil {
		return nil, err
	}
	return a.GetReceipt(ctx, u, id)
}

// CreateSelfIssued records an Eigenbeleg; it is confirmed on creation.
func (a *App) CreateSelfIssued(ctx context.Context, u *User, in SelfIssued) (*Receipt, error) {
	if err := validDate(in.Date); err != nil {
		return nil, err
	}
	for _, f := range []string{in.Payee, in.Purpose, in.Issuer, in.Reason} {
		if strings.TrimSpace(f) == "" {
			return nil, Invalid("self_issued.incomplete", "all fields are required")
		}
	}
	b, _ := json.Marshal(in)
	var id int64
	err := a.tx(ctx, func(tx *sql.Tx) error {
		number, year, seq, err := a.allocateReceiptNumber(ctx, tx, u.ID)
		if err != nil {
			return err
		}
		now := a.stamp()
		res, err := tx.ExecContext(ctx, `INSERT INTO receipts(user_id, kind, status, self_json, filename, number, number_year, number_seq, confirmed_at, created_at) VALUES (?, 'self_issued', 'confirmed', ?, ?, ?, ?, ?, ?, ?)`,
			u.ID, string(b), "Eigenbeleg "+number, number, year, seq, now, now)
		if err != nil {
			return err
		}
		id, _ = res.LastInsertId()
		return a.audit(ctx, tx, u.ID, u.ID, "receipt", id, "self_issued", in.Reason, in)
	})
	if err != nil {
		return nil, err
	}
	return a.GetReceipt(ctx, u, id)
}

// VoidReceipt retires evidence that no locked trip/outlay uses. The record
// and its number are retained.
func (a *App) VoidReceipt(ctx context.Context, u *User, id int64, reason string) (*Receipt, error) {
	if strings.TrimSpace(reason) == "" {
		return nil, Invalid("receipt.void_reason", "a reason is required")
	}
	err := a.tx(ctx, func(tx *sql.Tx) error {
		var status string
		if err := tx.QueryRowContext(ctx, `SELECT status FROM receipts WHERE id = ? AND user_id = ?`, id, u.ID).Scan(&status); err != nil {
			return notFound(err)
		}
		if status == "void" {
			return nil
		}
		exps, err := queryIDs(ctx, tx, `SELECT expense_id FROM receipt_links WHERE receipt_id = ?`, id)
		if err != nil {
			return err
		}
		for _, e := range exps {
			if err := requireUnlocked(ctx, tx, e); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM receipt_links WHERE receipt_id = ?`, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE receipts SET status = 'void', void_reason = ? WHERE id = ?`, reason, id); err != nil {
			return err
		}
		return a.audit(ctx, tx, u.ID, u.ID, "receipt", id, "void", reason, map[string]any{"unlinked": exps})
	})
	if err != nil {
		return nil, err
	}
	return a.GetReceipt(ctx, u, id)
}

// DeleteInboxReceipt removes an unconfirmed upload that is not linked.
func (a *App) DeleteInboxReceipt(ctx context.Context, u *User, id int64) error {
	var key, preview string
	err := a.tx(ctx, func(tx *sql.Tx) error {
		var status string
		if err := tx.QueryRowContext(ctx, `SELECT status, storage_key, preview_key FROM receipts WHERE id = ? AND user_id = ?`, id, u.ID).Scan(&status, &key, &preview); err != nil {
			return notFound(err)
		}
		if status != "inbox" {
			return Invalid("receipt.confirmed_immutable", "confirmed receipts can only be voided")
		}
		var links int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM receipt_links WHERE receipt_id = ?`, id).Scan(&links); err != nil {
			return err
		}
		if links > 0 {
			return Invalid("receipt.linked", "unlink the receipt first")
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM receipts WHERE id = ?`, id); err != nil {
			return err
		}
		return a.audit(ctx, tx, u.ID, u.ID, "receipt", id, "delete_unconfirmed", "", nil)
	})
	if err == nil {
		a.Files.Remove(ctx, key)
		a.Files.Remove(ctx, preview)
	}
	return err
}

// GetReceipt loads one owned receipt.
func (a *App) GetReceipt(ctx context.Context, u *User, id int64) (*Receipt, error) {
	return first(a.loadReceipts(ctx, u.ID, "r.id = ?", id))
}

// ListReceipts lists receipts by status ("" for all).
func (a *App) ListReceipts(ctx context.Context, u *User, status string) ([]*Receipt, error) {
	if status == "" {
		return a.loadReceipts(ctx, u.ID, "1 = 1")
	}
	return a.loadReceipts(ctx, u.ID, "r.status = ?", status)
}

func (a *App) loadReceipts(ctx context.Context, userID int64, where string, args ...any) ([]*Receipt, error) {
	out, err := queryAll(ctx, a.DB, scanReceipt, `SELECT r.id, r.kind, r.status, coalesce(r.number, ''), r.filename, r.mime, r.size, r.pages, r.sha256, r.preview_key <> '', r.self_json, r.note, r.void_reason, r.created_at, coalesce(r.confirmed_at, ''), r.reading_state, r.suggestion_json,
		(SELECT count(*) FROM receipts d WHERE d.user_id = r.user_id AND d.sha256 = r.sha256 AND d.sha256 <> '' AND d.id <> r.id AND d.status <> 'void') > 0
		FROM receipts r WHERE r.user_id = ? AND `+where+` ORDER BY r.id DESC`, append([]any{userID}, args...)...)
	if err != nil {
		return nil, err
	}
	for _, r := range out {
		if r.Reading == "pending" && a.Cfg.Reader == nil {
			r.Reading = ""
		}
		if r.Expenses, err = a.receiptExpenses(ctx, r.ID); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func scanReceipt(rows *sql.Rows) (*Receipt, error) {
	r := &Receipt{}
	var self, suggestion sql.NullString
	if err := rows.Scan(&r.ID, &r.Kind, &r.Status, &r.Number, &r.Filename, &r.Mime, &r.Size, &r.Pages, &r.SHA256, &r.HasPreview, &self, &r.Note, &r.VoidReason, &r.CreatedAt, &r.ConfirmedAt, &r.Reading, &suggestion, &r.Duplicate); err != nil {
		return nil, err
	}
	if self.Valid {
		r.SelfIssued = &SelfIssued{}
		_ = json.Unmarshal([]byte(self.String), r.SelfIssued)
	}
	if suggestion.Valid {
		r.Suggestion = &Suggestion{}
		_ = json.Unmarshal([]byte(suggestion.String), r.Suggestion)
	}
	return r, nil
}

func (a *App) receiptExpenses(ctx context.Context, receiptID int64) ([]ExpenseRef, error) {
	return queryAll(ctx, a.DB, func(rows *sql.Rows) (e ExpenseRef, err error) {
		var status string
		err = rows.Scan(&e.ID, &e.TripID, &e.Date, &e.Supplier, &e.Description, &status)
		e.Locked = status == "submitted" || status == "paid"
		return e, err
	}, `SELECT e.id, e.trip_id, e.date, e.supplier, e.description, coalesce(ct.status, cs.status, '')
		FROM receipt_links l JOIN expenses e ON e.id = l.expense_id
		LEFT JOIN trips t ON t.id = e.trip_id LEFT JOIN claims ct ON ct.id = t.claim_id LEFT JOIN claims cs ON cs.id = e.claim_id
		WHERE l.receipt_id = ? ORDER BY e.date`, receiptID)
}
