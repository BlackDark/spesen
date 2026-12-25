package app

import (
	"context"
	"errors"
	"testing"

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
