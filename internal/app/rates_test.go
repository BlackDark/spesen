package app

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/blackdark/spesen/internal/calc"
	"github.com/blackdark/spesen/internal/rates"
)

func domesticRate(t *testing.T, a *App, u *User, year int) rates.ActiveRate {
	t.Helper()
	for _, r := range must(a.ListRates(context.Background(), u, year)).Rates {
		if r.Country == "DE" {
			return r
		}
	}
	t.Fatalf("no domestic rate for %d", year)
	return rates.ActiveRate{}
}

func TestA28OverrideAffectsDraftsOnly(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	u := newUser(t, a)
	day := func(date string) int64 {
		return must(a.CreateTrip(ctx, u, TripInput{Purpose: "Termin", Start: date + "T07:00", StartTZ: "Europe/Berlin", End: date + "T18:00", EndTZ: "Europe/Berlin"})).ID
	}
	first, second := day("2026-05-04"), day("2026-05-05")
	submitted, _ := submit(t, a, u, claimFor(t, a, u, "2026-05-04", first).ID)

	old := domesticRate(t, a, u, 2026)
	change := RateOverride{Amounts: rates.Amounts{Full: 3000, Partial: 1500, Lodging: 2000}, Reason: "Gesetzesänderung"}
	if err := a.OverrideRate(ctx, u, old.ID, change); err != nil {
		t.Fatal(err)
	}

	draft := must(a.TripDetail(ctx, u, second)).Result.Days[0]
	if draft.Payable != 1500 || draft.Rate.Revision != old.Revision+1 || !strings.Contains(draft.Rate.Source, "Gesetzesänderung") {
		t.Errorf("draft day = %v with rate %+v, want 15.00 from the override", draft.Payable, draft.Rate)
	}
	if got := must(a.TripDetail(ctx, u, first)).Result.Totals.Meals; got != 1400 {
		t.Errorf("submitted trip = %v, want the frozen 14.00", got)
	}
	file, _ := must2(a.VersionFile(ctx, u, submitted.ID, 1, "zip"))
	var snap struct {
		Totals calc.ClaimTotals `json:"totals"`
	}
	if err := json.Unmarshal(unzip(t, file)["snapshot-v1.json"], &snap); err != nil {
		t.Fatal(err)
	}
	if snap.Totals.Payout != 1400 {
		t.Errorf("snapshot payout = %v, want 14.00", snap.Totals.Payout)
	}

	if err := a.OverrideRate(ctx, u, old.ID, change); !errors.Is(err, ErrConflict) {
		t.Errorf("override of a replaced revision: %v, want a conflict", err)
	}
	if err := a.OverrideRate(ctx, &User{ID: u.ID}, domesticRate(t, a, u, 2026).ID, change); !errors.Is(err, ErrForbidden) {
		t.Errorf("override by a non-admin: %v, want forbidden", err)
	}
}

func TestA28ImportReplacesOverrides(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	u := newUser(t, a)
	change := RateOverride{Amounts: rates.Amounts{Full: 3000, Partial: 1500, Lodging: 2000}, Reason: "Vorläufig"}
	if err := a.OverrideRate(ctx, u, domesticRate(t, a, u, 2026).ID, change); err != nil {
		t.Fatal(err)
	}
	csv := "jahr,land,ort,vma_24h_eur,vma_an_abreise_8h_eur,uebernachtung_ag_pauschal_eur\n2026,Deutschland,,32,16,20\n"
	must(rates.Import(ctx, a.DB, 2026, strings.NewReader(csv), "Korrektur"))
	if got := domesticRate(t, a, u, 2026); got.Full != 3200 || got.Reason != "" {
		t.Errorf("rate after import = %+v, want the imported 32.00 without reason", got)
	}
}
