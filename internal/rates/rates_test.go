package rates

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blackdark/spesen/internal/calc"
	"github.com/blackdark/spesen/internal/db"
	"github.com/blackdark/spesen/internal/money"
)

func countries(t *testing.T) map[string]string {
	t.Helper()
	c, err := readCountries()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestBundledDatasetsValidate(t *testing.T) {
	c := countries(t)
	want := map[int]int{2024: 223, 2025: 224, 2026: 214, 2027: 209}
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
	}{{2027, "DE", 2800}, {2026, "DE", 2800}, {2026, "FR", 9900}, {2027, "FR", 6600}} {
		got, err := table.Meal(want.year, calc.Location{Country: want.country})
		if err != nil {
			t.Fatal(err)
		}
		if got.Full != want.full {
			t.Errorf("%s %d: full day %d, want %d", want.country, want.year, got.Full, want.full)
		}
	}
}

func TestA36ProvisionalRates(t *testing.T) {
	ctx := context.Background()
	conn, err := db.Open(ctx, filepath.Join(t.TempDir(), "spesen.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := Seed(ctx, conn); err != nil {
		t.Fatal(err)
	}
	provisional := func(year int, country string) bool {
		t.Helper()
		table, err := Load(ctx, conn)
		if err != nil {
			t.Fatal(err)
		}
		m, err := table.Meal(year, calc.Location{Country: country})
		if err != nil {
			t.Fatal(err)
		}
		return m.Ref.Provisional
	}
	for _, c := range []struct {
		year    int
		country string
		want    bool
	}{{2027, "FR", true}, {2027, "IQ", true}, {2027, "DE", false}, {2026, "FR", false}} {
		if got := provisional(c.year, c.country); got != c.want {
			t.Errorf("%s %d: provisional %v, want %v", c.country, c.year, got, c.want)
		}
	}

	official := strings.Join(foreignHeader, ",") + "\n2027,Frankreich,,66,44,214\n"
	if _, err := Import(ctx, conn, 2027, strings.NewReader(official), "BMF-Schreiben Reisekosten 2027"); err != nil {
		t.Fatal(err)
	}
	if provisional(2027, "FR") {
		t.Error("imported official rates must not stay provisional")
	}
}
