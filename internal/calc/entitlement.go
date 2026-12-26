package calc

import (
	"maps"
	"slices"
	"sort"
	"time"

	"github.com/blackdark/spesen/internal/money"
)

const oneDayThreshold = 8 * time.Hour

// dateEntitlement is the per-user result for one calendar date (C06).
type dateEntitlement struct {
	typ        DayType
	loc        Location
	rate       *MealRate
	base       Cents
	deductions []Deduction
	after      Cents
	excluded   bool
	frozen     Cents
	target     *Trip
	remainder  Cents
	rules      []string
}

// entitle computes the single meal allowance for a date across all trips.
func (c *computer) entitle(d Date, cands []candidate, touching []*Trip) *dateEntitlement {
	e := &dateEntitlement{typ: DayNone, rules: []string{RuleMealBase}}
	// An excluded trip neither earns an allowance nor adds absence (C11). When
	// every trip is excluded, the day keeps its calculation and pays nothing.
	if active := notExcluded(cands, d); len(active) > 0 {
		cands = active
	} else {
		e.excluded = len(cands) > 0
	}

	// Aggregate one-day absences (C06).
	var oneDay time.Duration
	var oneDayCands []candidate
	for _, cd := range cands {
		if cd.typ == DayOneDay {
			oneDay += cd.absence
			oneDayCands = append(oneDayCands, cd)
		}
	}

	type option struct {
		typ    DayType
		loc    Location
		rate   MealRate
		amount Cents
		end    time.Time
	}
	var best *option
	consider := func(o option) {
		if best == nil || o.amount > best.amount || (o.amount == best.amount && o.end.After(best.end)) {
			best = &o
		}
	}
	for _, cd := range cands {
		if cd.typ == DayOneDay {
			continue
		}
		rate, ok := c.mealRate(d, cd.loc, cd.trip.ID)
		if !ok {
			continue
		}
		amount := rate.Full
		if cd.typ == DayPartial {
			amount = rate.Partial
		}
		consider(option{cd.typ, cd.loc, rate, amount, cd.trip.End})
	}
	if oneDay > oneDayThreshold {
		for _, cd := range oneDayCands {
			rate, ok := c.mealRate(d, cd.loc, cd.trip.ID)
			if !ok {
				continue
			}
			consider(option{DayOneDay, cd.loc, rate, rate.Partial, cd.trip.End})
		}
	} else if len(oneDayCands) > 0 && best == nil {
		// Below the threshold: keep the location for display.
		e.loc = oneDayCands[0].loc
	}
	if len(cands) > 1 {
		e.rules = append(e.rules, RuleDailyCap)
	}

	if best != nil {
		rate := best.rate
		e.typ, e.loc, e.rate, e.base = best.typ, best.loc, &rate, best.amount
	}

	c.deductMeals(e, d, touching)
	if e.excluded {
		e.after = 0
		e.rules = append(e.rules, RuleExclusion)
	}
	c.allocate(e, d, cands, touching)
	return e
}

// deductMeals reduces the allowance for provided meals (C10). Provided flags
// combine once per meal; each contribution counts once.
func (c *computer) deductMeals(e *dateEntitlement, d Date, touching []*Trip) {
	var provided Meals
	var contrib Contributions
	for _, t := range touching {
		in, ok := t.Days[d]
		if !ok {
			continue
		}
		provided.Breakfast = provided.Breakfast || in.Provided.Breakfast
		provided.Lunch = provided.Lunch || in.Provided.Lunch
		provided.Dinner = provided.Dinner || in.Provided.Dinner
		contrib.Breakfast = max(contrib.Breakfast, in.Contributions.Breakfast)
		contrib.Lunch = max(contrib.Lunch, in.Contributions.Lunch)
		contrib.Dinner = max(contrib.Dinner, in.Contributions.Dinner)
	}
	e.after = e.base
	if e.rate != nil && e.base > 0 {
		add := func(meal string, on bool, pct int, paid Cents) {
			if !on {
				return
			}
			gross := money.Percent(e.rate.Full, int64(pct)*100)
			amount := max(gross-paid, 0)
			e.deductions = append(e.deductions, Deduction{Meal: meal, Percent: pct, Gross: gross, Contribution: paid, Amount: amount})
			e.after -= amount
		}
		add("breakfast", provided.Breakfast, 20, contrib.Breakfast)
		add("lunch", provided.Lunch, 40, contrib.Lunch)
		add("dinner", provided.Dinner, 40, contrib.Dinner)
		e.after = max(e.after, 0)
		if len(e.deductions) > 0 {
			e.rules = append(e.rules, RuleMealDeduction)
		}
	} else if provided.Breakfast || provided.Lunch || provided.Dinner {
		c.issue(Issue{Severity: Notice, RuleID: RuleMealDeduction, Code: "meal.provided_without_allowance", TripID: touching[0].ID, Date: d.String()})
	}
}

// allocate subtracts the amounts frozen by submitted claims (C07) and gives
// the remainder to one editable trip (C06).
func (c *computer) allocate(e *dateEntitlement, d Date, cands []candidate, touching []*Trip) {
	var editable []*Trip
	for _, cd := range cands {
		if cd.trip.Locked {
			continue
		}
		editable = append(editable, cd.trip)
	}
	frozenClaims := map[string]bool{}
	for _, t := range touching {
		if t.Locked {
			e.frozen += t.FrozenMeals[d]
			if t.FrozenMeals[d] > 0 {
				frozenClaims[t.FrozenClaim] = true
			}
		}
	}
	e.remainder = e.after - e.frozen
	if e.frozen > 0 {
		e.rules = append(e.rules, RuleFrozen)
	}
	if e.remainder < 0 {
		for _, claim := range slices.Sorted(maps.Keys(frozenClaims)) {
			for _, t := range editable {
				c.issue(Issue{Severity: Blocker, RuleID: RuleFrozen, Code: "meal.overallocated", TripID: t.ID, Date: d.String(), Params: map[string]string{"claim": claim, "frozen": e.frozen.String(), "entitlement": e.after.String()}})
			}
		}
		e.remainder = 0
	}
	// Attribute the remainder to the editable trip ending latest (C06).
	sort.SliceStable(editable, func(i, j int) bool {
		if !editable[i].End.Equal(editable[j].End) {
			return editable[i].End.After(editable[j].End)
		}
		return editable[i].ID > editable[j].ID
	})
	if len(editable) > 0 {
		e.target = editable[0]
	}
}

func notExcluded(cands []candidate, d Date) []candidate {
	var out []candidate
	for _, cd := range cands {
		if !cd.trip.Days[d].Excluded {
			out = append(out, cd)
		}
	}
	return out
}
