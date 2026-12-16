package rates

import (
	"cmp"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/blackdark/spesen/data"
	"github.com/blackdark/spesen/internal/calc"
)

// defaultStandIn is the country whose rate applies to a country the annual
// table does not list (C08).
const defaultStandIn = "LU"

// Unlisted is a country or territory without a row in any bundled rate table.
type Unlisted struct {
	Name    string
	Country string // ISO code
	StandIn string // ISO code of the country whose rate applies
}

// ParseUnlisted reads unlisted-countries.csv (land,land_iso,satz_wie_iso).
// Codes must not appear in listed, and a stand-in must be a listed country.
func ParseUnlisted(r io.Reader, listed map[string]string) ([]Unlisted, error) {
	recs, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(recs) == 0 || strings.Join(recs[0], ",") != "land,land_iso,satz_wie_iso" {
		return nil, errors.New("unlisted countries: unexpected header")
	}
	known := map[string]bool{}
	for _, iso := range listed {
		known[iso] = true
	}
	seen := map[string]bool{}
	out := make([]Unlisted, 0, len(recs)-1)
	for i, rec := range recs[1:] {
		u := Unlisted{Name: rec[0], Country: rec[1], StandIn: rec[2]}
		if u.Name == "" || len(u.Country) != 2 || known[u.Country] || seen[u.Country] {
			return nil, fmt.Errorf("unlisted countries row %d: invalid or duplicate %q", i+2, rec[1])
		}
		if !known[u.StandIn] {
			return nil, fmt.Errorf("unlisted countries row %d: unknown stand-in %q", i+2, rec[2])
		}
		seen[u.Country] = true
		out = append(out, u)
	}
	return out, nil
}

func readUnlisted(listed map[string]string) ([]Unlisted, error) {
	f, err := data.Files.Open("unlisted-countries.csv")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseUnlisted(f, listed)
}

// standInRate returns the rate of the country that stands in for an unlisted
// one. It fails for unknown countries and for years without foreign rates.
func (t *Table) standInRate(year int, country string) (calc.MealRate, bool) {
	name, known := t.names[country]
	if !known || country == calc.Domestic.Country {
		return calc.MealRate{}, false
	}
	for _, standIn := range []string{cmp.Or(t.standIns[country], defaultStandIn), defaultStandIn} {
		if m, ok := t.meal[key(year, calc.Location{Country: standIn})]; ok {
			m.Ref.Source += fmt.Sprintf("; Satz für %s, da %s nicht aufgeführt", t.names[standIn], name)
			return m, true
		}
	}
	return calc.MealRate{}, false
}

// LocationOption is a selectable rate location.
type LocationOption struct {
	Country string `json:"country"`
	City    string `json:"city"`
	Label   string `json:"label"`
}

// Locations lists the rate locations of a year by country name: the rows of
// the table and the countries covered by a stand-in rate.
func (t *Table) Locations(year int) []LocationOption {
	out := []LocationOption{}
	listed := map[string]bool{}
	for _, m := range t.meal {
		if m.Ref.Year == year {
			loc := m.Ref.Location
			listed[loc.Country] = true
			out = append(out, LocationOption{loc.Country, loc.City, t.names[loc.Country]})
		}
	}
	for iso, name := range t.names {
		if listed[iso] {
			continue
		}
		if _, ok := t.standInRate(year, iso); ok {
			out = append(out, LocationOption{Country: iso, Label: name})
		}
	}
	slices.SortFunc(out, func(a, b LocationOption) int {
		return cmp.Or(cmp.Compare(a.Label, b.Label), cmp.Compare(a.City, b.City))
	})
	return out
}
