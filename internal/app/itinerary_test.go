package app

import (
	"context"
	"errors"
	"testing"

	"github.com/blackdark/spesen/internal/calc"
)

func TestA16ScheduleUnblocksSubmission(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	u := newUser(t, a)
	in := TripInput{
		Purpose: "Langstrecke", Start: "2026-04-13T08:00", StartTZ: "Europe/Berlin", End: "2026-04-16T18:00", EndTZ: "Europe/Berlin",
		Nights: []NightDTO{{Date: "2026-04-13", Kind: calc.NightInTransit}, {Date: "2026-04-14", Kind: calc.NightInTransit}, {Date: "2026-04-15", Kind: calc.NightEmployer}},
	}
	trip := must(a.CreateTrip(ctx, u, in))
	claim := must(a.CreateClaim(ctx, u, ClaimInput{Title: "Q2", PeriodStart: "2026-04-01", PeriodEnd: "2026-06-30"}))
	p := must(a.PreviewClaim(ctx, u, claim.ID))
	if len(p.Blockers) != 1 || p.Blockers[0].Code != "itinerary.unresolved" {
		t.Fatalf("blockers = %+v, want the unresolved day", p.Blockers)
	}

	in.Days = []DayDTO{{Date: "2026-04-14", DayType: calc.DayFull}}
	var invalid *Error
	if _, err := a.UpdateTrip(ctx, u, trip.ID, in); !errors.As(err, &invalid) {
		t.Fatalf("day type without location: err = %v", err)
	}

	in.Days[0].OverrideCountry, in.Days[0].OverrideReason = "FR", "Flugtag"
	trip = must(a.UpdateTrip(ctx, u, trip.ID, in))
	if got := trip.Days[0]; got.DayType != calc.DayFull || got.OverrideReason != "Flugtag" {
		t.Fatalf("stored day = %+v", got)
	}
	if p = must(a.PreviewClaim(ctx, u, claim.ID)); len(p.Blockers) != 0 {
		t.Fatalf("blockers after confirmation: %+v", p.Blockers)
	}
}
