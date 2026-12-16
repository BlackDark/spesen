package app

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/blackdark/spesen/internal/calc"
)

// providedMeals lists a trip's provided meals as "date meal source".
func providedMeals(t *testing.T, a *App, u *User, tripID int64) string {
	t.Helper()
	var out []string
	for _, d := range must(a.GetTrip(context.Background(), u, tripID)).Days {
		for _, m := range []struct {
			name, origin string
			provided     bool
		}{{"breakfast", d.BreakfastOrigin, d.Breakfast}, {"lunch", d.LunchOrigin, d.Lunch}, {"dinner", d.DinnerOrigin, d.Dinner}} {
			source, _, _ := strings.Cut(m.origin, ":")
			if m.provided {
				out = append(out, fmt.Sprintf("%s %s %s", d.Date, m.name, source))
			} else if m.origin != "" {
				t.Errorf("%s: origin %q without a meal", d.Date, m.origin)
			}
		}
	}
	return strings.Join(out, "; ")
}

func TestA34MealSuggestions(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	u := must(a.Setup(ctx, "tok", "tok", "user-a", "User A", "correct horse battery"))
	must(a.SaveEmployer(ctx, u, EmployerInput{Name: "Example Company"}))
	trip := must(a.CreateTrip(ctx, u, TripInput{
		Purpose: "Kundentermin", Start: "2026-04-13T08:00", StartTZ: "Europe/Berlin", End: "2026-04-15T18:00", EndTZ: "Europe/Berlin",
		Nights: []NightDTO{{Date: "2026-04-13", Kind: "private_actual"}, {Date: "2026-04-14", Kind: "private_actual"}},
	}))
	expect := func(step, want string) {
		t.Helper()
		if got := providedMeals(t, a, u, trip.ID); got != want {
			t.Errorf("%s: meals = %q, want %q", step, got, want)
		}
	}
	uncheck := func() {
		t.Helper()
		in := must(a.GetTrip(ctx, u, trip.ID)).TripInput
		in.Days = nil
		must(a.UpdateTrip(ctx, u, trip.ID, in))
	}
	update := func(e *Expense, change func(*ExpenseInput)) {
		t.Helper()
		in := must(a.GetExpense(ctx, u, e.ID)).ExpenseInput
		change(&in)
		must(a.UpdateExpense(ctx, u, e.ID, in))
	}
	ownMeal := func(m calc.Meal) func(*ExpenseInput) {
		return func(in *ExpenseInput) { in.Hospitality.OwnMeal = m }
	}

	dinner := must(a.CreateExpense(ctx, u, ExpenseInput{TripID: &trip.ID, Date: "2026-04-14", CostType: "hospitality", Payer: "user", Currency: "EUR", GrossMinor: 12000, VATUnknown: true,
		Hospitality: &calc.Hospitality{Occasion: "Projekt", Place: "Restaurant", Participants: []string{"A", "B"}, ExternalCount: 1, Confirmed: true, OwnMeal: calc.MealDinner}}))
	expect("created", "2026-04-14 dinner hospitality")
	if day := must(a.TripDetail(ctx, u, trip.ID)).Result.Days[1]; day.Payable != 2800-1120 {
		t.Errorf("allowance = %v, want 16.80", day.Payable)
	}
	update(dinner, ownMeal(calc.MealLunch))
	expect("changed to lunch", "2026-04-14 lunch hospitality")
	update(dinner, func(in *ExpenseInput) { in.Date = "2026-04-15" })
	expect("moved to another day", "2026-04-15 lunch hospitality")
	update(dinner, func(in *ExpenseInput) { in.Date = "2026-04-20" })
	expect("outside the trip", "")
	update(dinner, func(in *ExpenseInput) { in.Date = "2026-04-14" })
	uncheck()
	update(dinner, func(in *ExpenseInput) { in.Description = "Mit Kunde" })
	expect("unchecked by the user", "")
	update(dinner, ownMeal(calc.MealNone))
	update(dinner, ownMeal(calc.MealDinner))
	if err := a.DeleteExpense(ctx, u, dinner.ID); err != nil {
		t.Fatal(err)
	}
	expect("deleted", "")

	hotel := must(a.CreateExpense(ctx, u, ExpenseInput{TripID: &trip.ID, Date: "2026-04-15", CostType: "lodging", Payer: "user", Currency: "EUR", GrossMinor: 17800, VATUnknown: true,
		Nights: []string{"2026-04-13", "2026-04-14"}, IncludesBreakfast: true}))
	expect("hotel", "2026-04-14 breakfast hotel; 2026-04-15 breakfast hotel")
	update(hotel, func(in *ExpenseInput) { in.Nights = []string{"2026-04-14"} })
	expect("one night less", "2026-04-15 breakfast hotel")
	uncheck()
	update(hotel, func(in *ExpenseInput) { in.Supplier = "Hotel Hafen" })
	expect("hotel breakfast unchecked by the user", "")
}

func TestDeletedExpenseKeepsMealsTheUserEntered(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	u := must(a.Setup(ctx, "tok", "tok", "user-a", "User A", "correct horse battery"))
	must(a.SaveEmployer(ctx, u, EmployerInput{Name: "Example Company"}))
	trip := must(a.CreateTrip(ctx, u, TripInput{Purpose: "Messe", Start: "2026-04-13T08:00", StartTZ: "Europe/Berlin", End: "2026-04-13T20:00", EndTZ: "Europe/Berlin",
		Days: []DayDTO{{Date: "2026-04-13", Lunch: true}}}))
	e := must(a.CreateExpense(ctx, u, ExpenseInput{TripID: &trip.ID, Date: "2026-04-13", CostType: "hospitality", Payer: "employer", Currency: "EUR", GrossMinor: 5000, VATUnknown: true,
		Hospitality: &calc.Hospitality{OwnMeal: calc.MealLunch}}))
	if err := a.DeleteExpense(ctx, u, e.ID); err != nil {
		t.Fatal(err)
	}
	if got := providedMeals(t, a, u, trip.ID); got != "2026-04-13 lunch " {
		t.Errorf("meals = %q", got)
	}
}
