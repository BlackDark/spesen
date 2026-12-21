package app

import (
	"context"
	"database/sql"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestA27UpgradePreservesRecords migrates a database written by v0.3.0: the
// F01 claim submitted twice, plus a draft claim and an unclaimed trip to Geneva.
func TestA27UpgradePreservesRecords(t *testing.T) {
	dir := t.TempDir()
	before := loadDump(t, filepath.Join(dir, "test.db"), "testdata/v0.3.0.sql")
	a := openTestApp(t, dir, nil)
	ctx := context.Background()

	for table, old := range before {
		after := readRows(t, a.DB, table, old.columns)
		for _, row := range old.rows {
			if !slices.Contains(after.rows, row) {
				t.Errorf("%s: row changed or lost: %s", table, row)
			}
		}
	}
	var violations int
	if err := a.DB.QueryRow(`SELECT count(*) FROM pragma_foreign_key_check`).Scan(&violations); err != nil || violations != 0 {
		t.Errorf("foreign key violations: %d, %v", violations, err)
	}

	u := &User{ID: 1, Locale: "de"}
	claim := must(a.GetClaim(ctx, u, 1))
	if claim.Status != "submitted" || len(claim.Versions) != 2 || claim.Versions[0].Payout != 19280 || claim.Versions[1].Payout != 18280 {
		t.Errorf("submitted claim: %+v", claim)
	}
	// Versions from before the summary PDF have none to offer or download.
	if v := claim.Versions[0]; v.SummarySHA256 != "" {
		t.Errorf("old version claims a summary: %+v", v)
	}
	if _, _, err := a.VersionFile(ctx, u, 1, 1, "summary"); err != ErrNotFound {
		t.Errorf("old summary download: %v, want not found", err)
	}
	if trip := must(a.TripDetail(ctx, u, 2)); trip.Result.Totals.Total != 4700+4200+4700+19700 {
		t.Errorf("draft trip total = %v, want 333.00", trip.Result.Totals.Total)
	}

	// The unlocked claim recalculates to the same payout under the new schema.
	must(a.UnlockClaim(ctx, u, 1, "Prüfung nach Update"))
	if p := must(a.PreviewClaim(ctx, u, 1)); len(p.Blockers) > 0 || p.Totals.Payout != 19280 {
		t.Errorf("recalculated payout = %v, blockers %+v", p.Totals.Payout, p.Blockers)
	}
}

type tableRows struct {
	columns []string
	rows    []string
}

// loadDump creates the database at path from an SQL dump and returns its rows per table.
func loadDump(t *testing.T, path, dump string) map[string]tableRows {
	t.Helper()
	script, err := os.ReadFile(dump)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.Exec(string(script)); err != nil {
		t.Fatal(err)
	}
	columns := map[string][]string{}
	rows, err := conn.Query(`SELECT m.name, c.name FROM sqlite_schema m, pragma_table_info(m.name) c WHERE m.type = 'table' AND m.name NOT LIKE 'sqlite_%'`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var table, column string
		if err := rows.Scan(&table, &column); err != nil {
			t.Fatal(err)
		}
		columns[table] = append(columns[table], column)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	tables := map[string]tableRows{}
	for _, table := range slices.Sorted(maps.Keys(columns)) {
		tables[table] = readRows(t, conn, table, columns[table])
	}
	if len(tables["claim_versions"].rows) != 2 {
		t.Fatalf("fixture is incomplete: %v", tables)
	}
	return tables
}

func readRows(t *testing.T, conn *sql.DB, table string, columns []string) tableRows {
	t.Helper()
	rows, err := conn.Query(fmt.Sprintf(`SELECT %s FROM %s`, strings.Join(columns, ", "), table))
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := tableRows{columns: columns}
	for rows.Next() {
		values := make([]any, len(columns))
		targets := make([]any, len(columns))
		for i := range values {
			targets[i] = &values[i]
		}
		if err := rows.Scan(targets...); err != nil {
			t.Fatal(err)
		}
		out.rows = append(out.rows, fmt.Sprintf("%#v", values))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}
