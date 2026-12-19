package app

import (
	"context"
	"testing"
)

func TestTripListNamesIssues(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	u := newUser(t, a)
	trip := must(a.CreateTrip(ctx, u, TripInput{Purpose: "Messe", Start: "2026-05-04T08:00", StartTZ: "Europe/Berlin", End: "2026-05-04T18:00", EndTZ: "Europe/Berlin"}))
	if got := must(a.TripList(ctx, u))[0].Issues; got == nil || len(got) != 0 {
		t.Fatalf("issues of a clean trip = %#v, want an empty list", got)
	}
	expense := must(a.CreateExpense(ctx, u, ExpenseInput{TripID: &trip.ID, Date: "2026-05-04", CostType: "transport", Payer: "user", Supplier: "Taxi", Currency: "EUR", GrossMinor: 2500, VATUnknown: true}))
	got := must(a.TripList(ctx, u))[0].Issues
	if len(got) != 1 || got[0].Code != "receipt.missing" || got[0].ExpenseID != expense.ID {
		t.Fatalf("issues = %+v, want the missing receipt of expense %d", got, expense.ID)
	}
}

func TestListClaimStatusLifecycle(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	u := newUser(t, a)
	trip := must(a.CreateTrip(ctx, u, TripInput{Purpose: "Kunde", Start: "2026-05-04T08:00", StartTZ: "Europe/Berlin", End: "2026-05-04T18:00", EndTZ: "Europe/Berlin"}))
	outlay := must(a.CreateExpense(ctx, u, ExpenseInput{Date: "2026-05-05", CostType: "software_services", Payer: "user", Supplier: "Tool", Currency: "EUR", GrossMinor: 1000, VATUnknown: true}))
	adv := must(a.CreateAdvance(ctx, u, AdvanceInput{Date: "2026-05-01", Amount: 500}))

	assertStatus := func(wantStatus, wantLabel string) {
		t.Helper()
		trips := must(a.TripList(ctx, u))
		if trips[0].ClaimStatus != wantStatus {
			t.Fatalf("trip ClaimStatus = %q, want %q", trips[0].ClaimStatus, wantStatus)
		}
		outlays := must(a.OutlayList(ctx, u))
		if outlays[0].ClaimStatus != wantStatus || outlays[0].ClaimLabel != wantLabel {
			t.Fatalf("outlay ClaimStatus=%q ClaimLabel=%q, want %q / %q", outlays[0].ClaimStatus, outlays[0].ClaimLabel, wantStatus, wantLabel)
		}
		advs := must(a.ListAdvances(ctx, u))
		if advs[0].ClaimStatus != wantStatus {
			t.Fatalf("advance ClaimStatus = %q, want %q", advs[0].ClaimStatus, wantStatus)
		}
	}

	assertStatus("", "")

	claim := must(a.CreateClaim(ctx, u, ClaimInput{Title: "Mai 2026", PeriodStart: "2026-05-01", PeriodEnd: "2026-05-31"}))
	must(a.SetClaimItem(ctx, u, claim.ID, ClaimItem{Kind: "trip", ID: trip.ID}, true))
	must(a.SetClaimItem(ctx, u, claim.ID, ClaimItem{Kind: "outlay", ID: outlay.ID}, true))
	must(a.SetClaimItem(ctx, u, claim.ID, ClaimItem{Kind: "advance", ID: adv.ID}, true))
	assertStatus("draft", "Mai 2026")

	pv := must(a.PreviewClaim(ctx, u, claim.ID))
	sub := must(a.SubmitClaim(ctx, u, claim.ID, SubmitInput{Revision: pv.Revision, AcknowledgeWarnings: true}))
	assertStatus("submitted", sub.Number)

	must(a.MarkPaid(ctx, u, claim.ID, PaymentInput{Date: "2026-06-01"}))
	assertStatus("paid", sub.Number)
}
