package app

import (
	"context"
	"database/sql"
	"strings"
	"time"
)

// tripLocked reports whether a trip belongs to a submitted or paid claim.
func tripLocked(ctx context.Context, q querier, tripID int64) (bool, error) {
	var status sql.NullString
	err := q.QueryRowContext(ctx, `SELECT c.status FROM trips t LEFT JOIN claims c ON c.id = t.claim_id WHERE t.id = ?`, tripID).Scan(&status)
	if err != nil {
		return false, notFound(err)
	}
	return status.Valid && status.String != "draft", nil
}

// CreateTrip records a new trip for the user's employer.
func (a *App) CreateTrip(ctx context.Context, u *User, in TripInput) (*Trip, error) {
	start, end, err := in.normalize()
	if err != nil {
		return nil, err
	}
	emp, err := requireEmployer(ctx, a.DB, u.ID)
	if err != nil {
		return nil, err
	}
	var id int64
	err = a.tx(ctx, func(tx *sql.Tx) error {
		if err := checkOverlap(ctx, tx, u.ID, 0, start, end); err != nil {
			return err
		}
		now := a.stamp()
		res, err := tx.ExecContext(ctx, `INSERT INTO trips(user_id, employer_id, purpose, destination, start_at, start_tz, end_at, end_tz, project, notes, crosses_date_line, work_location, three_month_assessment, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			u.ID, emp.ID, in.Purpose, in.Destination, start.UTC().Format(time.RFC3339), in.StartTZ, end.UTC().Format(time.RFC3339), in.EndTZ, in.Project, in.Notes, boolInt(in.CrossesDateLine), in.WorkLocation, in.ThreeMonthAssessment, now, now)
		if err != nil {
			return err
		}
		id, _ = res.LastInsertId()
		if err := writeTripChildren(ctx, tx, id, in); err != nil {
			return err
		}
		return a.audit(ctx, tx, u.ID, u.ID, "trip", id, "create", "", in)
	})
	if err != nil {
		return nil, err
	}
	return a.GetTrip(ctx, u, id)
}

// UpdateTrip replaces a trip's data; locked trips cannot change (P15).
func (a *App) UpdateTrip(ctx context.Context, u *User, id int64, in TripInput) (*Trip, error) {
	start, end, err := in.normalize()
	if err != nil {
		return nil, err
	}
	err = a.tx(ctx, func(tx *sql.Tx) error {
		if err := a.editableTrip(ctx, tx, u.ID, id, in.Version); err != nil {
			return err
		}
		if err := checkOverlap(ctx, tx, u.ID, id, start, end); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE trips SET purpose = ?, destination = ?, start_at = ?, start_tz = ?, end_at = ?, end_tz = ?, project = ?, notes = ?, crosses_date_line = ?, work_location = ?, three_month_assessment = ?, version = version + 1, updated_at = ? WHERE id = ?`,
			in.Purpose, in.Destination, start.UTC().Format(time.RFC3339), in.StartTZ, end.UTC().Format(time.RFC3339), in.EndTZ, in.Project, in.Notes, boolInt(in.CrossesDateLine), in.WorkLocation, in.ThreeMonthAssessment, a.stamp(), id); err != nil {
			return err
		}
		for _, t := range []string{"trip_stops", "trip_days", "trip_nights", "journeys"} {
			if _, err := tx.ExecContext(ctx, `DELETE FROM `+t+` WHERE trip_id = ?`, id); err != nil {
				return err
			}
		}
		if err := writeTripChildren(ctx, tx, id, in); err != nil {
			return err
		}
		return a.audit(ctx, tx, u.ID, u.ID, "trip", id, "update", "", in)
	})
	if err != nil {
		return nil, err
	}
	return a.GetTrip(ctx, u, id)
}

// DeleteTrip removes an unclaimed trip and its expenses.
func (a *App) DeleteTrip(ctx context.Context, u *User, id int64) error {
	return a.tx(ctx, func(tx *sql.Tx) error {
		if err := a.editableTrip(ctx, tx, u.ID, id, 0); err != nil {
			return err
		}
		var claim sql.NullInt64
		if err := tx.QueryRowContext(ctx, `SELECT claim_id FROM trips WHERE id = ?`, id).Scan(&claim); err != nil {
			return err
		}
		if claim.Valid {
			return Invalid("trip.in_claim", "remove the trip from its claim first")
		}
		var frozen int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM frozen_days WHERE trip_id = ?`, id).Scan(&frozen); err != nil {
			return err
		}
		if frozen > 0 {
			return ErrLocked
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM receipt_links WHERE expense_id IN (SELECT id FROM expenses WHERE trip_id = ?)`, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM expenses WHERE trip_id = ?`, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM trips WHERE id = ?`, id); err != nil {
			return err
		}
		return a.audit(ctx, tx, u.ID, u.ID, "trip", id, "delete", "", nil)
	})
}

// editableTrip checks ownership, lock state and optionally the version.
func (a *App) editableTrip(ctx context.Context, q querier, userID, id int64, version int) error {
	var owner int64
	var current int
	if err := q.QueryRowContext(ctx, `SELECT user_id, version FROM trips WHERE id = ?`, id).Scan(&owner, &current); err != nil || owner != userID {
		return ErrNotFound
	}
	locked, err := tripLocked(ctx, q, id)
	if err != nil {
		return err
	}
	if locked {
		return ErrLocked
	}
	if version != 0 && version != current {
		return ErrConflict
	}
	return nil
}

// checkOverlap rejects overlapping trips; touching intervals are allowed (C02).
func checkOverlap(ctx context.Context, tx *sql.Tx, userID, self int64, start, end time.Time) error {
	var other int64
	var purpose string
	err := tx.QueryRowContext(ctx, `SELECT id, purpose FROM trips WHERE user_id = ? AND id <> ? AND start_at < ? AND end_at > ? LIMIT 1`,
		userID, self, end.UTC().Format(time.RFC3339), start.UTC().Format(time.RFC3339)).Scan(&other, &purpose)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	return Invalid("trip.overlap", "the trip overlaps another trip", "trip", purpose)
}

func writeTripChildren(ctx context.Context, tx *sql.Tx, id int64, in TripInput) error {
	for _, s := range in.Stops {
		at, _ := parseLocal(s.Arrival, s.TZ)
		if _, err := tx.ExecContext(ctx, `INSERT INTO trip_stops(trip_id, arrival_at, tz, country, city, business) VALUES (?, ?, ?, ?, ?, ?)`,
			id, at.UTC().Format(time.RFC3339), s.TZ, strings.ToUpper(s.Country), s.City, boolInt(s.Business)); err != nil {
			return err
		}
	}
	for _, d := range in.Days {
		var oc, ocity any
		if d.OverrideCountry != "" {
			oc, ocity = strings.ToUpper(d.OverrideCountry), d.OverrideCity
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO trip_days(trip_id, date, breakfast, lunch, dinner, contrib_breakfast, contrib_lunch, contrib_dinner, breakfast_origin, lunch_origin, dinner_origin, override_country, override_city, override_reason, day_type, excluded, exclude_reason) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			id, d.Date, boolInt(d.Breakfast), boolInt(d.Lunch), boolInt(d.Dinner), d.ContribBreakfast, d.ContribLunch, d.ContribDinner, d.BreakfastOrigin, d.LunchOrigin, d.DinnerOrigin, oc, ocity, d.OverrideReason, d.DayType, boolInt(d.Excluded), d.ExcludeReason); err != nil {
			return err
		}
	}
	for _, n := range in.Nights {
		if _, err := tx.ExecContext(ctx, `INSERT INTO trip_nights(trip_id, date, kind) VALUES (?, ?, ?)`, id, n.Date, n.Kind); err != nil {
			return err
		}
	}
	for _, j := range in.Journeys {
		if _, err := tx.ExecContext(ctx, `INSERT INTO journeys(trip_id, date, vehicle, distance_m, description) VALUES (?, ?, ?, ?, ?)`, id, j.Date, j.Vehicle, j.DistanceMeters, j.Description); err != nil {
			return err
		}
	}
	return nil
}

// GetTrip loads one owned trip.
func (a *App) GetTrip(ctx context.Context, u *User, id int64) (*Trip, error) {
	return first(a.loadTrips(ctx, a.DB, u.ID, "t.id = ?", id))
}

// ListTrips lists the user's trips, newest first.
func (a *App) ListTrips(ctx context.Context, u *User) ([]*Trip, error) {
	return a.loadTrips(ctx, a.DB, u.ID, "1 = 1")
}

func (a *App) loadTrips(ctx context.Context, q querier, userID int64, where string, args ...any) ([]*Trip, error) {
	out, err := queryAll(ctx, q, scanTrip, `SELECT t.id, t.employer_id, t.claim_id, coalesce(c.number, c.title, ''), coalesce(c.status, ''), t.purpose, t.destination, t.start_at, t.start_tz, t.end_at, t.end_tz, t.project, t.notes, t.crosses_date_line, t.work_location, t.three_month_assessment, t.version
		FROM trips t LEFT JOIN claims c ON c.id = t.claim_id WHERE t.user_id = ? AND `+where+` ORDER BY t.start_at DESC`, append([]any{userID}, args...)...)
	if err != nil {
		return nil, err
	}
	for _, t := range out {
		if err := loadTripChildren(ctx, q, t); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func scanTrip(rows *sql.Rows) (*Trip, error) {
	t := &Trip{}
	var startAt, endAt, status string
	if err := rows.Scan(&t.ID, &t.EmployerID, &t.ClaimID, &t.ClaimLabel, &status, &t.Purpose, &t.Destination, &startAt, &t.StartTZ, &endAt, &t.EndTZ, &t.Project, &t.Notes, &t.CrossesDateLine, &t.WorkLocation, &t.ThreeMonthAssessment, &t.Version); err != nil {
		return nil, err
	}
	t.ClaimStatus = status
	t.Locked = status == "submitted" || status == "paid"
	t.Start, t.StartDate = localString(startAt, t.StartTZ)
	t.End, t.EndDate = localString(endAt, t.EndTZ)
	return t, nil
}

func localString(utc, tz string) (string, string) {
	t, _ := time.Parse(time.RFC3339, utc)
	loc, err := time.LoadLocation(tz)
	if err == nil {
		t = t.In(loc)
	}
	return t.Format(LocalTime), t.Format(time.DateOnly)
}

func loadTripChildren(ctx context.Context, q querier, t *Trip) (err error) {
	if t.Stops, err = queryAll(ctx, q, func(rows *sql.Rows) (s StopDTO, err error) {
		var at string
		err = rows.Scan(&at, &s.TZ, &s.Country, &s.City, &s.Business)
		s.Arrival, _ = localString(at, s.TZ)
		return s, err
	}, `SELECT arrival_at, tz, country, city, business FROM trip_stops WHERE trip_id = ? ORDER BY arrival_at`, t.ID); err != nil {
		return err
	}
	if t.Days, err = queryAll(ctx, q, func(rows *sql.Rows) (d DayDTO, err error) {
		err = rows.Scan(&d.Date, &d.Breakfast, &d.Lunch, &d.Dinner, &d.ContribBreakfast, &d.ContribLunch, &d.ContribDinner, &d.BreakfastOrigin, &d.LunchOrigin, &d.DinnerOrigin, &d.OverrideCountry, &d.OverrideCity, &d.OverrideReason, &d.DayType, &d.Excluded, &d.ExcludeReason)
		return d, err
	}, `SELECT date, breakfast, lunch, dinner, contrib_breakfast, contrib_lunch, contrib_dinner, breakfast_origin, lunch_origin, dinner_origin, coalesce(override_country, ''), coalesce(override_city, ''), override_reason, day_type, excluded, exclude_reason FROM trip_days WHERE trip_id = ? ORDER BY date`, t.ID); err != nil {
		return err
	}
	if t.Nights, err = queryAll(ctx, q, func(rows *sql.Rows) (n NightDTO, err error) {
		err = rows.Scan(&n.Date, &n.Kind)
		return n, err
	}, `SELECT date, kind FROM trip_nights WHERE trip_id = ? ORDER BY date`, t.ID); err != nil {
		return err
	}
	t.Journeys, err = queryAll(ctx, q, func(rows *sql.Rows) (j JourneyDTO, err error) {
		err = rows.Scan(&j.Date, &j.Vehicle, &j.DistanceMeters, &j.Description)
		return j, err
	}, `SELECT date, vehicle, distance_m, description FROM journeys WHERE trip_id = ? ORDER BY date, id`, t.ID)
	return err
}
