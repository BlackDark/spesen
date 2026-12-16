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
