package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/blackdark/spesen/internal/calc"
)

func TestCreateExpenseRejectsVATPortionsTheCalculationCannotUse(t *testing.T) {
	ctx := context.Background()
	stated := int64(0)
	portions := map[string]calc.VATPortion{
		"stated VAT without an amount": {GrossMinor: 0, RateBP: 1900, StatedVAT: &stated},
		"negative rate":                {GrossMinor: 0, RateBP: -10000},
	}
	for name, p := range portions {
		t.Run(name, func(t *testing.T) {
			a := newTestApp(t)
			u := newUser(t, a)
			_, err := a.CreateExpense(ctx, u, ExpenseInput{Date: "2026-06-10", CostType: "tools_equipment", Payer: "user", Supplier: "Werkzeug", Currency: "EUR", GrossMinor: 1000,
				VAT: []calc.VATPortion{{GrossMinor: 1000, RateBP: 1900}, p}})
			var invalid *Error
			if !errors.As(err, &invalid) || invalid.Code != "expense.vat_invalid" {
				t.Errorf("error %v", err)
			}
			if _, err := a.Dashboard(ctx, u); err != nil {
				t.Errorf("dashboard: %v", err)
			}
		})
	}
}

func TestDeleteExpenseNeverTakesAnOutlayOutOfAClaim(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	u := newUser(t, a)
	claim := must(a.CreateClaim(ctx, u, ClaimInput{PeriodStart: "2026-05-01", PeriodEnd: "2026-05-31"}))
	// The pool has one connection and serves its waiters in random order, so repeat
	// until both orders have certainly happened.
	for range 20 {
		e := must(a.CreateExpense(ctx, u, ExpenseInput{Date: "2026-05-04", CostType: "tools_equipment", Payer: "user", Currency: "EUR", GrossMinor: 1999, VATUnknown: true}))
		conn := must(a.DB.Conn(ctx))
		waiting := a.DB.Stats().WaitCount
		deleted, added := make(chan error, 1), make(chan error, 1)
		go func() { deleted <- a.DeleteExpense(ctx, u, e.ID) }()
		go func() {
			_, err := a.SetClaimItem(ctx, u, claim.ID, ClaimItem{Kind: "outlay", ID: e.ID}, true)
			added <- err
		}()
		for a.DB.Stats().WaitCount < waiting+2 {
			time.Sleep(time.Millisecond)
		}
		if err := conn.Close(); err != nil {
			t.Fatal(err)
		}
		if delErr, addErr := <-deleted, <-added; (delErr == nil) == (addErr == nil) {
			t.Fatalf("delete: %v, add to the claim: %v; exactly one must succeed", delErr, addErr)
		}
	}
}
