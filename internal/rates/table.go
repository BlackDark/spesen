package rates

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/blackdark/spesen/internal/calc"
)

// Table is an in-memory view of the active rates; it implements calc.Rates.
type Table struct {
	meal     map[string]calc.MealRate
	mileage  map[calc.Vehicle][]mileageRow
	names    map[string]string // by ISO code
	standIns map[string]string // ISO code of an unlisted country to that of its stand-in
}

type mileageRow struct {
	from calc.Date
	rate calc.MileageRate
}

// Load reads the active rate revisions.
func Load(ctx context.Context, db *sql.DB) (*Table, error) {
	t := &Table{meal: map[string]calc.MealRate{}, mileage: map[calc.Vehicle][]mileageRow{}, names: map[string]string{}, standIns: map[string]string{}}
	if err := t.loadCountries(ctx, db); err != nil {
		return nil, err
	}
	if err := t.loadMealRates(ctx, db); err != nil {
		return nil, err
	}
	if err := t.loadMileageRates(ctx, db); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *Table) loadMealRates(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, `SELECT year, country, city, full_day, partial, lodging, source, revision, reason FROM meal_rates WHERE active = 1`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var m calc.MealRate
		var loc calc.Location
		var reason string
		if err := rows.Scan(&m.Ref.Year, &loc.Country, &loc.City, &m.Full, &m.Partial, &m.Lodging, &m.Ref.Source, &m.Ref.Revision, &reason); err != nil {
			return err
		}
		m.Ref.Provisional = reason == "" && m.Ref.Source == provisionalSource(m.Ref.Year)
		if reason != "" {
			m.Ref.Source += "; angepasst: " + reason
		}
		m.Ref.Location, m.Ref.Table = loc, "meal_rates"
		t.meal[key(m.Ref.Year, loc)] = m
	}
	return rows.Err()
}

func (t *Table) loadMileageRates(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, `SELECT vehicle, valid_from, cents_per_km, source, revision FROM mileage_rates WHERE active = 1 ORDER BY valid_from`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var v calc.Vehicle
		var from string
		var m calc.MileageRate
		if err := rows.Scan(&v, &from, &m.CentsPerKm, &m.Ref.Source, &m.Ref.Revision); err != nil {
			return err
		}
		d, err := calc.ParseDate(from)
		if err != nil {
			return err
		}
		m.Ref.Table = "mileage_rates"
		t.mileage[v] = append(t.mileage[v], mileageRow{d, m})
	}
	return rows.Err()
}

func (t *Table) loadCountries(ctx context.Context, db *sql.DB) error {
	countries, err := readCountries()
	if err != nil {
		return err
	}
	unlisted, err := readUnlisted(countries)
	if err != nil {
		return err
	}
	for _, u := range unlisted {
		t.standIns[u.Country] = u.StandIn
	}
	rows, err := db.QueryContext(ctx, `SELECT iso, bmf_name FROM countries`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var iso, name string
		if err := rows.Scan(&iso, &name); err != nil {
			return err
		}
		t.names[iso] = name
	}
	return rows.Err()
}

func key(year int, loc calc.Location) string {
	return fmt.Sprintf("%d/%s/%s", year, loc.Country, loc.City)
}

// Meal returns the city rate, falling back to the country's general entry and
// then to the rate that stands in for an unlisted country.
func (t *Table) Meal(year int, loc calc.Location) (calc.MealRate, error) {
	if m, ok := t.meal[key(year, loc)]; ok {
		return m, nil
	}
	if m, ok := t.meal[key(year, calc.Location{Country: loc.Country})]; ok {
		return m, nil
	}
	if m, ok := t.standInRate(year, loc.Country); ok {
		return m, nil
	}
	return calc.MealRate{}, fmt.Errorf("no meal rate for %s %s in %d", loc.Country, loc.City, year)
}

// Mileage returns the rate valid on d.
func (t *Table) Mileage(d calc.Date, v calc.Vehicle) (calc.MileageRate, error) {
	var found *calc.MileageRate
	for _, r := range t.mileage[v] {
		if !d.Before(r.from) {
			rate := r.rate
			rate.Ref.Year = d.Y
			found = &rate
		}
	}
	if found == nil {
		return calc.MileageRate{}, fmt.Errorf("no mileage rate for %s on %s", v, d)
	}
	return *found, nil
}
