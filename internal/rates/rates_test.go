package rates

import (
	"context"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blackdark/spesen/data"
	"github.com/blackdark/spesen/internal/calc"
	"github.com/blackdark/spesen/internal/db"
	"github.com/blackdark/spesen/internal/money"
)

func countries(t *testing.T) map[string]string {
	t.Helper()
	b, err := fs.ReadFile(data.Files, "country-codes.csv")
	if err != nil {
		t.Fatal(err)
	}
	c, err := ParseCountries(strings.NewReader(string(b)))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestInheritedDatasetsValidate(t *testing.T) {
	c := countries(t)
	want := map[int]int{2024: 223, 2025: 224, 2026: 214}
	for year, n := range want {
		rows, err := readForeign(year, c)
		if err != nil {
			t.Fatalf("%d: %v", year, err)
		}
		if len(rows) != n {
			t.Errorf("%d: %d rows, want %d", year, len(rows), n)
		}
	}
}

func TestImportRejectsMalformed(t *testing.T) {
	c := countries(t)
	head := "jahr,land,ort,vma_24h_eur,vma_an_abreise_8h_eur,uebernachtung_ag_pauschal_eur\n"
	cases := map[string]string{
		"wrong year": head + "2027,Albanien,,33,22,116\n",
		"unknown":    head + "2026,Atlantis,,33,22,116\n",
		"duplicate":  head + "2026,Albanien,,33,22,116\n2026,Albanien,,33,22,116\n",
		"negative":   head + "2026,Albanien,,-3,22,116\n",
		"decimal":    head + "2026,Albanien,,3.5,22,116\n",
		"header":     "year,country\n",
	}
	for name, in := range cases {
		if _, err := ParseForeign(strings.NewReader(in), 2026, c); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestA28SeedAddsMissingYearsAndKeepsImports(t *testing.T) {
	ctx := context.Background()
	conn, err := db.Open(ctx, filepath.Join(t.TempDir(), "spesen.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := Seed(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, `DELETE FROM meal_rates WHERE year = 2027`); err != nil {
		t.Fatal(err)
	}
	imported := strings.Join(foreignHeader, ",") + "\n2026,Frankreich,,99,66,111\n"
	if _, err := Import(ctx, conn, 2026, strings.NewReader(imported), "correction"); err != nil {
		t.Fatal(err)
	}

	if err := Seed(ctx, conn); err != nil {
		t.Fatal(err)
	}

	table, err := Load(ctx, conn)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []struct {
		year    int
		country string
		full    money.Cents
	}{{2027, "DE", 2800}, {2026, "DE", 2800}, {2026, "FR", 9900}} {
		got, err := table.Meal(want.year, calc.Location{Country: want.country})
		if err != nil {
			t.Fatal(err)
		}
		if got.Full != want.full {
			t.Errorf("%s %d: full day %d, want %d", want.country, want.year, got.Full, want.full)
		}
	}
	if _, err := table.Meal(2027, calc.Location{Country: "FR"}); err == nil {
		t.Error("FR 2027: foreign rates without an official letter must stay missing")
	}
}
