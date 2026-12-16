package rates

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/blackdark/spesen/internal/calc"
	"github.com/blackdark/spesen/internal/db"
	"github.com/blackdark/spesen/internal/money"
)

func seededTable(t *testing.T) *Table {
	t.Helper()
	ctx := context.Background()
	conn, err := db.Open(ctx, filepath.Join(t.TempDir(), "spesen.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := Seed(ctx, conn); err != nil {
		t.Fatal(err)
	}
	table, err := Load(ctx, conn)
	if err != nil {
		t.Fatal(err)
	}
	return table
}

func TestA35StandInRates(t *testing.T) {
	table := seededTable(t)
	for name, want := range map[string]struct {
		year        int
		country     string
		rateCountry string
		full        money.Cents
		lodging     money.Cents
	}{
		"listed country keeps its rate":        {2025, "LY", "LY", 6300, 13500},
		"country dropped from the table":       {2026, "SD", "LU", 6300, 13900},
		"country never listed":                 {2026, "IQ", "LU", 6300, 13900},
		"country not yet listed":               {2024, "BT", "LU", 6300, 13900},
		"overseas territory":                   {2026, "GL", "DK", 7500, 18300},
		"country sharing the Philippines rate": {2026, "FM", "PH", 4100, 14000},
		"country sharing the Trinidad rate":    {2026, "SR", "TT", 6600, 20300},
	} {
		got, err := table.Meal(want.year, calc.Location{Country: want.country})
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if got.Ref.Location.Country != want.rateCountry || got.Full != want.full || got.Lodging != want.lodging {
			t.Errorf("%s: got %+v", name, got)
		}
	}

	sudan, _ := table.Meal(2026, calc.Location{Country: "SD"})
	if want := "Ausland: BMF-Schreiben Reisekosten 2026; Satz für Luxemburg, da Sudan nicht aufgeführt"; sudan.Ref.Source != want {
		t.Errorf("source %q, want %q", sudan.Ref.Source, want)
	}
	for _, missing := range []struct {
		year    int
		country string
	}{{2027, "IQ"}, {2023, "DE"}, {2026, "ZZ"}} {
		if _, err := table.Meal(missing.year, calc.Location{Country: missing.country}); err == nil {
			t.Errorf("%s %d: must stay missing", missing.country, missing.year)
		}
	}
}

func TestA35LocationsOfferUnlistedCountries(t *testing.T) {
	table := seededTable(t)
	got := table.Locations(2026)
	for _, want := range []LocationOption{{"LY", "", "Libyen"}, {"GL", "", "Grönland"}, {"CH", "Genf", "Schweiz"}} {
		if !slices.Contains(got, want) {
			t.Errorf("2026 lacks %+v", want)
		}
	}
	if got := table.Locations(2027); len(got) != 1 || got[0].Country != "DE" {
		t.Errorf("2027 without foreign rates offers %v", got)
	}
}

func TestParseUnlistedRejectsMalformed(t *testing.T) {
	c := countries(t)
	head := "land,land_iso,satz_wie_iso\n"
	for name, in := range map[string]string{
		"header":           "land,iso\n",
		"listed country":   head + "Schweiz,CH,LU\n",
		"duplicate":        head + "Irak,IQ,LU\nIrak,IQ,LU\n",
		"unknown stand-in": head + "Irak,IQ,ZZ\n",
	} {
		if _, err := ParseUnlisted(strings.NewReader(in), c); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
