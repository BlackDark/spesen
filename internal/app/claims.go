package app

import (
	"context"
	"database/sql"
	"strings"
)

// ClaimInput creates a claim for an inclusive period.
type ClaimInput struct {
	Title       string `json:"title,omitempty" maxLength:"200"`
	PeriodStart string `json:"periodStart" format:"date"`
	PeriodEnd   string `json:"periodEnd" format:"date"`
}

func (in ClaimInput) validate() error {
	if err := validDate(in.PeriodStart); err != nil {
		return err
	}
	if err := validDate(in.PeriodEnd); err != nil {
		return err
	}
	if in.PeriodEnd < in.PeriodStart {
		return Invalid("claim.period_invalid", "period end is before start")
	}
	return nil
}

// ClaimVersion is a submitted, immutable version.
type ClaimVersion struct {
	Version       int    `json:"version"`
	SubmittedAt   string `json:"submittedAt"`
	Payout        int64  `json:"payout"`
	PDFSHA256     string `json:"pdfSha256"`
	SummarySHA256 string `json:"summarySha256,omitempty" doc:"empty for versions submitted before the summary PDF existed"`
	ZipSHA256     string `json:"zipSha256"`
	SupersededAt  string `json:"supersededAt,omitempty"`
	UnlockReason  string `json:"unlockReason,omitempty"`
}

// Claim is an Abrechnung.
type Claim struct {
	ID             int64          `json:"id"`
	EmployerID     int64          `json:"employerId"`
	Title          string         `json:"title"`
	PeriodStart    string         `json:"periodStart"`
	PeriodEnd      string         `json:"periodEnd"`
	Status         string         `json:"status" enum:"draft,submitted,paid"`
	Number         string         `json:"number"`
	CurrentVersion int            `json:"currentVersion"`
	PaidAt         string         `json:"paidAt,omitempty"`
	PaidNote       string         `json:"paidNote,omitempty"`
	Version        int            `json:"version"`
	TripIDs        []int64        `json:"tripIds"`
	OutlayIDs      []int64        `json:"outlayIds"`
	AdvanceIDs     []int64        `json:"advanceIds"`
	Versions       []ClaimVersion `json:"versions"`
	Payout         int64          `json:"payout" doc:"payout of the current submitted version, or 0 for drafts"`
}

// CreateClaim creates a draft and selects the suggested items.
func (a *App) CreateClaim(ctx context.Context, u *User, in ClaimInput) (*Claim, error) {
	if err := in.validate(); err != nil {
		return nil, err
	}
	emp, err := requireEmployer(ctx, a.DB, u.ID)
	if err != nil {
		return nil, err
	}
	var id int64
	err = a.tx(ctx, func(tx *sql.Tx) error {
		now := a.stamp()
		res, err := tx.ExecContext(ctx, `INSERT INTO claims(user_id, employer_id, title, period_start, period_end, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			u.ID, emp.ID, strings.TrimSpace(in.Title), in.PeriodStart, in.PeriodEnd, now, now)
		if err != nil {
			return err
		}
		id, _ = res.LastInsertId()
		sug, err := a.suggestions(ctx, tx, u.ID, emp.ID, in.PeriodStart, in.PeriodEnd)
		if err != nil {
			return err
		}
		for _, t := range sug.Trips {
			if _, err := tx.ExecContext(ctx, `UPDATE trips SET claim_id = ? WHERE id = ? AND claim_id IS NULL`, id, t.ID); err != nil {
				return err
			}
		}
		for _, e := range sug.Outlays {
			if _, err := tx.ExecContext(ctx, `UPDATE expenses SET claim_id = ? WHERE id = ? AND claim_id IS NULL AND trip_id IS NULL`, id, e.ID); err != nil {
				return err
			}
		}
		for _, v := range sug.Advances {
			if _, err := tx.ExecContext(ctx, `UPDATE advances SET claim_id = ? WHERE id = ? AND claim_id IS NULL`, id, v.ID); err != nil {
				return err
			}
		}
		return a.audit(ctx, tx, u.ID, u.ID, "claim", id, "create", "", in)
	})
	if err != nil {
		return nil, err
	}
	return a.GetClaim(ctx, u, id)
}

// ListClaims lists the user's claims.
func (a *App) ListClaims(ctx context.Context, u *User) ([]*Claim, error) {
	return a.loadClaims(ctx, a.DB, u.ID, "1 = 1")
}

// GetClaim loads one owned claim.
func (a *App) GetClaim(ctx context.Context, u *User, id int64) (*Claim, error) {
	return first(a.loadClaims(ctx, a.DB, u.ID, "id = ?", id))
}

func (a *App) loadClaims(ctx context.Context, q querier, userID int64, where string, args ...any) ([]*Claim, error) {
	out, err := queryAll(ctx, q, func(rows *sql.Rows) (*Claim, error) {
		c := &Claim{}
		err := rows.Scan(&c.ID, &c.EmployerID, &c.Title, &c.PeriodStart, &c.PeriodEnd, &c.Status, &c.Number, &c.CurrentVersion, &c.PaidAt, &c.PaidNote, &c.Version)
		return c, err
	}, `SELECT id, employer_id, title, period_start, period_end, status, coalesce(number, ''), current_version, coalesce(paid_at, ''), paid_note, version FROM claims WHERE user_id = ? AND `+where+` ORDER BY period_end DESC, id DESC`, append([]any{userID}, args...)...)
	if err != nil {
		return nil, err
	}
	for _, c := range out {
		if c.TripIDs, err = queryIDs(ctx, q, `SELECT id FROM trips WHERE claim_id = ? ORDER BY start_at`, c.ID); err != nil {
			return nil, err
		}
		if c.OutlayIDs, err = queryIDs(ctx, q, `SELECT id FROM expenses WHERE claim_id = ? ORDER BY date`, c.ID); err != nil {
			return nil, err
		}
		if c.AdvanceIDs, err = queryIDs(ctx, q, `SELECT id FROM advances WHERE claim_id = ? ORDER BY date`, c.ID); err != nil {
			return nil, err
		}
		if c.Versions, err = queryAll(ctx, q, func(rows *sql.Rows) (v ClaimVersion, err error) {
			err = rows.Scan(&v.Version, &v.SubmittedAt, &v.Payout, &v.PDFSHA256, &v.SummarySHA256, &v.ZipSHA256, &v.SupersededAt, &v.UnlockReason)
			return v, err
		}, `SELECT version, submitted_at, payout, pdf_sha256, summary_sha256, zip_sha256, coalesce(superseded_at, ''), unlock_reason FROM claim_versions WHERE claim_id = ? ORDER BY version DESC`, c.ID); err != nil {
			return nil, err
		}
		if c.Status != "draft" && len(c.Versions) > 0 {
			c.Payout = c.Versions[0].Payout
		}
	}
	return out, nil
}

// draftClaim loads a claim and requires it to be an editable draft.
func (a *App) draftClaim(ctx context.Context, q querier, userID, id int64) (*Claim, error) {
	c, err := first(a.loadClaims(ctx, q, userID, "id = ?", id))
	if err != nil {
		return nil, err
	}
	if c.Status != "draft" {
		return nil, ErrLocked
	}
	return c, nil
}

// ClaimItem identifies an item to add to or remove from a draft.
type ClaimItem struct {
	Kind string `json:"kind" enum:"trip,outlay,advance"`
	ID   int64  `json:"id"`
}

// SetClaimItem adds (include=true) or removes an item. Items belong to at
// most one claim; ownership and employer are verified (P13, integrity).
func (a *App) SetClaimItem(ctx context.Context, u *User, claimID int64, item ClaimItem, include bool) (*Claim, error) {
	err := a.tx(ctx, func(tx *sql.Tx) error {
		c, err := a.draftClaim(ctx, tx, u.ID, claimID)
		if err != nil {
			return err
		}
		var table, extra string
		switch item.Kind {
		case "trip":
			table = "trips"
		case "outlay":
			table, extra = "expenses", " AND trip_id IS NULL"
		case "advance":
			table = "advances"
			var date string
			if err := tx.QueryRowContext(ctx, `SELECT date FROM advances WHERE id = ? AND user_id = ?`, item.ID, u.ID).Scan(&date); err == nil && include && date > c.PeriodEnd {
				return Invalid("advance.after_period", "the advance is dated after the claim period")
			}
		default:
			return Invalid("claim.item_kind", "unknown item kind")
		}
		var owner, employer int64
		var current sql.NullInt64
		if err := tx.QueryRowContext(ctx, `SELECT user_id, employer_id, claim_id FROM `+table+` WHERE id = ?`+extra, item.ID).Scan(&owner, &employer, &current); err != nil || owner != u.ID {
			return ErrNotFound
		}
		if employer != c.EmployerID {
			return Invalid("claim.employer_mismatch", "the item belongs to another employer")
		}
		if include {
			if current.Valid && current.Int64 != claimID {
				return Invalid("claim.item_taken", "the item already belongs to another claim")
			}
			_, err = tx.ExecContext(ctx, `UPDATE `+table+` SET claim_id = ? WHERE id = ?`, claimID, item.ID)
		} else {
			if !current.Valid || current.Int64 != claimID {
				return ErrNotFound
			}
			_, err = tx.ExecContext(ctx, `UPDATE `+table+` SET claim_id = NULL WHERE id = ?`, item.ID)
		}
		if err != nil {
			return err
		}
		action := "remove_item"
		if include {
			action = "add_item"
		}
		_, err = tx.ExecContext(ctx, `UPDATE claims SET version = version + 1, updated_at = ? WHERE id = ?`, a.stamp(), claimID)
		if err != nil {
			return err
		}
		return a.audit(ctx, tx, u.ID, u.ID, "claim", claimID, action, "", item)
	})
	if err != nil {
		return nil, err
	}
	return a.GetClaim(ctx, u, claimID)
}

// UpdateClaim changes a draft's title or period.
func (a *App) UpdateClaim(ctx context.Context, u *User, id int64, in ClaimInput) (*Claim, error) {
	if err := in.validate(); err != nil {
		return nil, err
	}
	err := a.tx(ctx, func(tx *sql.Tx) error {
		if _, err := a.draftClaim(ctx, tx, u.ID, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE claims SET title = ?, period_start = ?, period_end = ?, version = version + 1, updated_at = ? WHERE id = ?`, strings.TrimSpace(in.Title), in.PeriodStart, in.PeriodEnd, a.stamp(), id); err != nil {
			return err
		}
		return a.audit(ctx, tx, u.ID, u.ID, "claim", id, "update", "", in)
	})
	if err != nil {
		return nil, err
	}
	return a.GetClaim(ctx, u, id)
}

// DeleteClaim deletes a draft that was never submitted.
func (a *App) DeleteClaim(ctx context.Context, u *User, id int64) error {
	return a.tx(ctx, func(tx *sql.Tx) error {
		c, err := a.draftClaim(ctx, tx, u.ID, id)
		if err != nil {
			return err
		}
		if c.CurrentVersion > 0 {
			return Invalid("claim.submitted_once", "a claim that was submitted cannot be deleted")
		}
		for _, t := range []string{"trips", "expenses", "advances"} {
			if _, err := tx.ExecContext(ctx, `UPDATE `+t+` SET claim_id = NULL WHERE claim_id = ?`, id); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM claims WHERE id = ?`, id); err != nil {
			return err
		}
		return a.audit(ctx, tx, u.ID, u.ID, "claim", id, "delete", "", nil)
	})
}
