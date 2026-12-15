package rates

import (
	"context"
	"database/sql"
	"errors"

	"github.com/blackdark/spesen/internal/money"
)

// ErrStale reports that the active revision is not the expected one.
var ErrStale = errors.New("rate revision changed")

// ActiveRate is the active revision of one annual meal/lodging rate. Reason
// is set when an administrator overrode the imported values.
type ActiveRate struct {
	ID       int64       `json:"id"`
	Year     int         `json:"year"`
	Country  string      `json:"country"`
	City     string      `json:"city"`
	Label    string      `json:"label"`
	Full     money.Cents `json:"full"`
	Partial  money.Cents `json:"partial"`
	Lodging  money.Cents `json:"lodging"`
	Source   string      `json:"source"`
	Revision int         `json:"revision"`
	Reason   string      `json:"reason,omitempty"`
}

// Amounts are the overridable values of a rate.
type Amounts struct {
	Full    money.Cents `json:"full" minimum:"0" maximum:"100000"`
	Partial money.Cents `json:"partial" minimum:"0" maximum:"100000"`
	Lodging money.Cents `json:"lodging" minimum:"0" maximum:"1000000"`
}

// Years lists the years with active rates, newest first.
func Years(ctx context.Context, db *sql.DB) ([]int, error) {
	rows, err := db.QueryContext(ctx, `SELECT DISTINCT year FROM meal_rates WHERE active = 1 ORDER BY year DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []int{}
	for rows.Next() {
		var y int
		if err := rows.Scan(&y); err != nil {
			return nil, err
		}
		out = append(out, y)
	}
	return out, rows.Err()
}

// ListActive lists a year's active rates by country and city.
func ListActive(ctx context.Context, db *sql.DB, year int) ([]ActiveRate, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, year, country, city, label, full_day, partial, lodging, source, revision, reason FROM meal_rates WHERE year = ? AND active = 1 ORDER BY label, city`, year)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ActiveRate{}
	for rows.Next() {
		var r ActiveRate
		if err := rows.Scan(&r.ID, &r.Year, &r.Country, &r.City, &r.Label, &r.Full, &r.Partial, &r.Lodging, &r.Source, &r.Revision, &r.Reason); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Override replaces the active rate with the given id by a new revision. The
// id identifies the revision the administrator saw; ErrStale means it is no
// longer active.
func Override(ctx context.Context, tx *sql.Tx, id int64, v Amounts, reason, now string) (int64, error) {
	res, err := tx.ExecContext(ctx, `UPDATE meal_rates SET active = 0 WHERE id = ? AND active = 1`, id)
	if err != nil {
		return 0, err
	}
	if n, err := res.RowsAffected(); err != nil {
		return 0, err
	} else if n == 0 {
		return 0, ErrStale
	}
	res, err = tx.ExecContext(ctx, `INSERT INTO meal_rates(year, country, city, label, full_day, partial, lodging, source, revision, reason, created_at)
		SELECT o.year, o.country, o.city, o.label, ?, ?, ?, o.source,
			(SELECT max(r.revision) + 1 FROM meal_rates r WHERE r.year = o.year AND r.country = o.country AND r.city = o.city), ?, ?
		FROM meal_rates o WHERE o.id = ?`, v.Full, v.Partial, v.Lodging, reason, now, id)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}
