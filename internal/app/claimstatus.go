package app

import (
	"context"
	"database/sql"
	"strings"
)

// locksItems reports whether a claim with this status locks its trips, outlays
// and advances. An item without a claim has an empty status.
func locksItems(status string) bool {
	return status != "" && status != "draft"
}

// UnlockClaim returns a submitted claim to draft for correction (P15). The
// submitted versions and their exports stay unchanged.
func (a *App) UnlockClaim(ctx context.Context, u *User, id int64, reason string) (*Claim, error) {
	if strings.TrimSpace(reason) == "" {
		return nil, Invalid("claim.reason_required", "a reason is required")
	}
	err := a.tx(ctx, func(tx *sql.Tx) error {
		var status string
		var current int
		if err := tx.QueryRowContext(ctx, `SELECT status, current_version FROM claims WHERE id = ? AND user_id = ?`, id, u.ID).Scan(&status, &current); err != nil {
			return notFound(err)
		}
		if status == "paid" {
			return Invalid("claim.paid", "undo the payment before unlocking")
		}
		if status != "submitted" {
			return Invalid("claim.not_submitted", "only submitted claims can be unlocked")
		}
		if _, err := tx.ExecContext(ctx, `UPDATE claims SET status = 'draft', version = version + 1, updated_at = ? WHERE id = ?`, a.stamp(), id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE claim_versions SET unlock_reason = ? WHERE claim_id = ? AND version = ?`, reason, id, current); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM frozen_days WHERE claim_id = ?`, id); err != nil {
			return err
		}
		return a.audit(ctx, tx, u.ID, u.ID, "claim", id, "unlock", reason, map[string]any{"version": current})
	})
	if err != nil {
		return nil, err
	}
	return a.GetClaim(ctx, u, id)
}

// PaymentInput records a payout made outside the app.
type PaymentInput struct {
	Date string `json:"date" format:"date"`
	Note string `json:"note,omitempty" maxLength:"500"`
}

// MarkPaid records payment metadata; existing exports are not rewritten.
func (a *App) MarkPaid(ctx context.Context, u *User, id int64, in PaymentInput) (*Claim, error) {
	if err := validDate(in.Date); err != nil {
		return nil, err
	}
	err := a.tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE claims SET status = 'paid', paid_at = ?, paid_note = ?, version = version + 1, updated_at = ? WHERE id = ? AND user_id = ? AND status = 'submitted'`, in.Date, in.Note, a.stamp(), id, u.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return Invalid("claim.not_submitted", "only submitted claims can be marked as paid")
		}
		return a.audit(ctx, tx, u.ID, u.ID, "claim", id, "paid", in.Note, in)
	})
	if err != nil {
		return nil, err
	}
	return a.GetClaim(ctx, u, id)
}

// UndoPaid reverts Paid to Submitted with a reason.
func (a *App) UndoPaid(ctx context.Context, u *User, id int64, reason string) (*Claim, error) {
	if strings.TrimSpace(reason) == "" {
		return nil, Invalid("claim.reason_required", "a reason is required")
	}
	err := a.tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE claims SET status = 'submitted', paid_at = NULL, paid_note = '', version = version + 1, updated_at = ? WHERE id = ? AND user_id = ? AND status = 'paid'`, a.stamp(), id, u.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return Invalid("claim.not_paid", "the claim is not marked as paid")
		}
		return a.audit(ctx, tx, u.ID, u.ID, "claim", id, "unpaid", reason, nil)
	})
	if err != nil {
		return nil, err
	}
	return a.GetClaim(ctx, u, id)
}
