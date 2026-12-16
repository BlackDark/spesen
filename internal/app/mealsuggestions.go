package app

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"github.com/blackdark/spesen/internal/calc"
)

// suggestedMeal is a meal that an expense shows to be provided.
type suggestedMeal struct {
	Date string    `json:"date"`
	Meal calc.Meal `json:"meal"`
}

// suggestedMeals lists the meals provided through an expense: breakfast after
// each hotel night whose invoice includes it (C13) and the user's own meal at
// business hospitality (C20).
func suggestedMeals(in *ExpenseInput) []suggestedMeal {
	var out []suggestedMeal
	switch {
	case in == nil || in.TripID == nil:
	case in.CostType == calc.CostLodging && in.IncludesBreakfast:
		for _, n := range in.Nights {
			out = append(out, suggestedMeal{calc.MustDate(n).AddDays(1).String(), calc.MealBreakfast})
		}
	case in.Hospitality != nil && in.Hospitality.OwnMeal.Provided():
		out = append(out, suggestedMeal{in.Date, in.Hospitality.OwnMeal})
	}
	return out
}

// suggestMeals marks the meals an expense newly shows to be provided and
// withdraws those it no longer shows; before is nil for a new expense, after
// for a deleted one (P08). Only differences count, so a suggestion the user
// corrected does not return when the expense is edited again.
func (a *App) suggestMeals(ctx context.Context, tx *sql.Tx, userID, expenseID int64, before, after *ExpenseInput) error {
	old, current := suggestedMeals(before), suggestedMeals(after)
	if len(old)+len(current) == 0 {
		return nil
	}
	in := after
	if in == nil {
		in = before
	}
	tripID := *in.TripID
	var withdrawn, suggested []suggestedMeal
	for _, s := range old {
		if slices.Contains(current, s) {
			continue
		}
		changed, err := execChanged(ctx, tx, fmt.Sprintf(`UPDATE trip_days SET %[1]s = 0, %[1]s_origin = '' WHERE trip_id = ? AND date = ? AND %[1]s_origin IN (?, ?)`, s.Meal),
			tripID, s.Date, mealOrigin(calc.CostLodging, expenseID), mealOrigin(calc.CostHospitality, expenseID))
		if err != nil {
			return err
		}
		if changed {
			withdrawn = append(withdrawn, s)
		}
	}
	first, last, err := tripDates(ctx, tx, tripID)
	if err != nil {
		return err
	}
	for _, s := range current {
		if slices.Contains(old, s) || s.Date < first || s.Date > last {
			continue
		}
		changed, err := execChanged(ctx, tx, fmt.Sprintf(`INSERT INTO trip_days(trip_id, date, %[1]s, %[1]s_origin) VALUES (?, ?, 1, ?)
			ON CONFLICT(trip_id, date) DO UPDATE SET %[1]s = 1, %[1]s_origin = excluded.%[1]s_origin WHERE trip_days.%[1]s = 0`, s.Meal),
			tripID, s.Date, mealOrigin(in.CostType, expenseID))
		if err != nil {
			return err
		}
		if changed {
			suggested = append(suggested, s)
		}
	}
	if len(withdrawn)+len(suggested) == 0 {
		return nil
	}
	return a.audit(ctx, tx, userID, userID, "trip", tripID, "suggest_meals", "", map[string]any{"expense": expenseID, "suggested": nonNil(suggested), "withdrawn": nonNil(withdrawn)})
}

// mealOrigin names the expense a suggested meal comes from.
func mealOrigin(t calc.CostType, expenseID int64) string {
	if t == calc.CostLodging {
		return fmt.Sprintf("hotel:%d", expenseID)
	}
	return fmt.Sprintf("hospitality:%d", expenseID)
}

func tripDates(ctx context.Context, tx *sql.Tx, tripID int64) (first, last string, err error) {
	var startAt, startTZ, endAt, endTZ string
	err = tx.QueryRowContext(ctx, `SELECT start_at, start_tz, end_at, end_tz FROM trips WHERE id = ?`, tripID).Scan(&startAt, &startTZ, &endAt, &endTZ)
	_, first = localString(startAt, startTZ)
	_, last = localString(endAt, endTZ)
	return first, last, err
}

func execChanged(ctx context.Context, tx *sql.Tx, query string, args ...any) (bool, error) {
	res, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
