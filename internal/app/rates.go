package app

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/blackdark/spesen/internal/rates"
)

// RateTable is a year's active rates for administrators.
type RateTable struct {
	Years []int              `json:"years" doc:"years with rates, newest first"`
	Rates []rates.ActiveRate `json:"rates"`
}

// RateOverride replaces the amounts of one rate in draft calculations.
type RateOverride struct {
	rates.Amounts
	Reason string `json:"reason" minLength:"1" maxLength:"500"`
}

// ListRates lists a year's active rates (P17).
func (a *App) ListRates(ctx context.Context, actor *User, year int) (*RateTable, error) {
	if !actor.Admin {
		return nil, ErrForbidden
	}
	years, err := rates.Years(ctx, a.DB)
	if err != nil {
		return nil, err
	}
	list, err := rates.ListActive(ctx, a.DB, year)
	if err != nil {
		return nil, err
	}
	return &RateTable{Years: years, Rates: list}, nil
}

// OverrideRate stores a new revision of a rate with a reason. Drafts use it
// at once; submitted claims keep the values in their snapshot (C04).
func (a *App) OverrideRate(ctx context.Context, actor *User, id int64, in RateOverride) error {
	if !actor.Admin {
		return ErrForbidden
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		return Invalid("rate.reason_required", "a reason is required")
	}
	if in.Partial > in.Full {
		return Invalid("rate.partial_above_full", "the partial-day rate cannot exceed the full-day rate")
	}
	err := a.tx(ctx, func(tx *sql.Tx) error {
		next, err := rates.Override(ctx, tx, id, in.Amounts, reason, a.stamp())
		if err != nil {
			return err
		}
		return a.audit(ctx, tx, actor.ID, actor.ID, "meal_rates", next, "override", reason, map[string]any{"replaces": id, "amounts": in.Amounts})
	})
	if errors.Is(err, rates.ErrStale) {
		return ErrConflict
	}
	if err != nil {
		return err
	}
	return a.ReloadRates(ctx)
}
