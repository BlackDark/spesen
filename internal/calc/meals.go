package calc

import (
	"maps"
	"slices"
	"sort"
	"strconv"
	"time"
)

// candidate is one trip's claim to a date's meal allowance.
type candidate struct {
	trip    *Trip
	typ     DayType
	loc     Location
	absence time.Duration // one-day absences only
}

// tripDays describes the dates a trip touches and its candidates.
type tripDays struct {
	dates      []Date
	candidates map[Date]candidate
	locations  map[Date]Location
	absence    map[Date]time.Duration
	notes      map[Date][]string
}

// meals derives every trip's meal-allowance days.
func (c *computer) meals() {
	days := make(map[*Trip]*tripDays)
	byDate := make(map[Date][]candidate)
	touching := make(map[Date][]*Trip)
	for i := range c.in.Trips {
		t := &c.in.Trips[i]
		td := c.deriveDays(t)
		if td == nil {
			continue
		}
		days[t] = td
		for _, d := range td.dates {
			touching[d] = append(touching[d], t)
		}
		for d, cand := range td.candidates {
			byDate[d] = append(byDate[d], cand)
		}
	}

	entitlements := make(map[Date]*dateEntitlement)
	for _, d := range slices.SortedFunc(maps.Keys(touching), Date.Compare) {
		entitlements[d] = c.entitle(d, byDate[d], touching[d])
	}

	for i := range c.in.Trips {
		t := &c.in.Trips[i]
		td := days[t]
		if td == nil {
			continue
		}
		res := c.trip(t.ID)
		for _, d := range td.dates {
			res.Days = append(res.Days, c.dayResult(t, td, d, entitlements[d]))
		}
	}
}

// dates lists the local calendar dates of a trip. It is empty when the trip
// does not end after it starts, also when only the local dates run backwards,
// as on a one-way trip east across the date line.
func (t *Trip) dates() []Date {
	if !t.End.After(t.Start) {
		return nil
	}
	return datesBetween(DateOf(t.Start), DateOf(t.End))
}

// deriveDays computes dates, day types and locations for one trip.
func (c *computer) deriveDays(t *Trip) *tripDays {
	dates := t.dates()
	if dates == nil {
		c.issue(Issue{Severity: Blocker, RuleID: RuleChronology, Code: "trip.end_before_start", TripID: t.ID})
		return nil
	}
	td := &tripDays{
		dates:      dates,
		candidates: make(map[Date]candidate),
		locations:  make(map[Date]Location),
		absence:    make(map[Date]time.Duration),
		notes:      make(map[Date][]string),
	}
	for i, d := range td.dates {
		td.locations[d] = c.location(t, d, i == len(td.dates)-1)
	}

	if overnight(t, td.dates) {
		for i, d := range td.dates {
			typ := DayFull
			if i == 0 || i == len(td.dates)-1 {
				typ = DayPartial
			}
			td.candidates[d] = candidate{trip: t, typ: typ, loc: td.locations[d]}
		}
		c.applySchedule(t, td)
		return td
	}

	// Absence without an overnight stay (C05): one partial allowance at most,
	// assigned to the date with the greater absence; ties go to the later date.
	zone := t.Start.Location()
	var best Date
	var bestDur time.Duration
	for _, d := range td.dates {
		from := maxTime(t.Start, d.Midnight(zone))
		to := minTime(t.End, d.AddDays(1).Midnight(zone))
		dur := to.Sub(from)
		td.absence[d] = dur
		if dur >= bestDur {
			best, bestDur = d, dur
		}
	}
	total := t.End.Sub(t.Start)
	td.candidates[best] = candidate{trip: t, typ: DayOneDay, loc: td.locations[best], absence: total}
	for _, d := range td.dates {
		if d != best {
			td.notes[d] = append(td.notes[d], "midnight_assigned_to:"+best.String())
		}
	}
	c.applySchedule(t, td)
	return td
}

// overnight reports whether the trip includes an overnight stay. Unset nights
// count as overnight; the lodging check reports them as blockers.
func overnight(t *Trip, dates []Date) bool {
	if len(dates) < 2 {
		return false
	}
	if len(dates) > 2 {
		return true
	}
	return t.Nights[dates[0]] != NightNone
}

// location selects the rate location for a date (C08, C09).
func (c *computer) location(t *Trip, d Date, last bool) Location {
	if in, ok := t.Days[d]; ok && in.LocationOverride != nil {
		return *in.LocationOverride
	}
	stops := sortedStops(t.Stops)
	zone := t.Start.Location()
	for _, s := range stops {
		if s.Arrival.Before(d.Midnight(zone)) {
			zone = s.Arrival.Location()
		}
	}
	instant := minTime(t.End, d.AddDays(1).Midnight(zone))
	loc := t.Origin
	if loc.Country == "" {
		loc = Domestic
	}
	origin := loc
	for _, s := range stops {
		if !s.Arrival.After(instant) {
			loc = s.Location
		}
	}
	if last && loc.Country == origin.Country {
		// Returning home from abroad: the last foreign business location applies.
		for _, s := range slices.Backward(stops) {
			if !s.Arrival.After(t.End) && s.Business && s.Location.Country != origin.Country {
				return s.Location
			}
		}
	}
	return loc
}

func (c *computer) mealRate(d Date, loc Location, tripID int64) (MealRate, bool) {
	rate, err := c.rates.Meal(d.Y, loc)
	if err != nil {
		c.issue(Issue{Severity: Blocker, RuleID: RuleRates, Code: "rate.missing", TripID: tripID, Date: d.String(), Params: map[string]string{"country": loc.Country, "city": loc.City, "year": strconv.Itoa(d.Y)}})
		return MealRate{}, false
	}
	if rate.Ref.Location.Country != loc.Country {
		c.issueOncePerTrip(Issue{Severity: Notice, RuleID: RuleLocation, Code: "rate.stand_in", TripID: tripID, Date: d.String(), Params: map[string]string{"country": loc.Country, "rateCountry": rate.Ref.Location.Country, "year": strconv.Itoa(d.Y)}})
	}
	if rate.Ref.Provisional {
		c.issueOncePerTrip(Issue{Severity: Warning, RuleID: RuleRates, Code: "rate.provisional", TripID: tripID, Date: d.String(), Params: map[string]string{"year": strconv.Itoa(d.Y)}})
	}
	return rate, true
}

// issueOncePerTrip reports an issue that would repeat for every day of a trip
// on the first day only.
func (c *computer) issueOncePerTrip(is Issue) {
	if !slices.ContainsFunc(c.res.Issues, func(x Issue) bool {
		return x.Code == is.Code && x.TripID == is.TripID && maps.Equal(x.Params, is.Params)
	}) {
		c.issue(is)
	}
}

// dayResult renders one trip's view of a date.
func (c *computer) dayResult(t *Trip, td *tripDays, d Date, e *dateEntitlement) Day {
	day := Day{Date: d, Type: DayNone, Location: td.locations[d], AbsenceMinutes: int64(td.absence[d] / time.Minute), Notes: td.notes[d], RuleIDs: []string{RuleMealBase}, Deductions: []Deduction{}}
	overridden := t.Days[d].LocationOverride != nil
	if overridden {
		day.OverrideReason = t.Days[d].OverrideReason
		day.RuleIDs = append(day.RuleIDs, RuleOverride)
	}
	cand, has := td.candidates[d]
	if !has || e == nil {
		if len(td.notes[d]) > 0 {
			day.RuleIDs = append(day.RuleIDs, RuleMidnight)
		}
		if t.Locked {
			day.Payable = t.FrozenMeals[d]
		}
		return day
	}
	if cand.typ == DayOneDay {
		day.AbsenceMinutes = int64(cand.absence / time.Minute)
	}
	if t.Days[d].Excluded && !e.excluded {
		day.Excluded = true
		day.RuleIDs = append(day.RuleIDs, RuleExclusion)
		if t.Locked {
			day.Payable = t.FrozenMeals[d]
		}
		return day
	}
	day.RuleIDs = append([]string(nil), e.rules...)
	if overridden {
		day.RuleIDs = append(day.RuleIDs, RuleOverride)
	}
	day.Location = e.loc
	if e.rate != nil {
		ref := e.rate.Ref
		day.Rate = &ref
		day.FullRate = e.rate.Full
	}
	day.Type = e.typ
	day.Base = e.base
	day.Deductions = append(day.Deductions, e.deductions...)
	day.AfterDeduction = e.after
	day.Excluded = e.excluded
	if e.typ == DayNone {
		day.Base, day.AfterDeduction = 0, 0
	}
	if t.Locked {
		day.Payable = t.FrozenMeals[d]
		return day
	}
	day.FrozenElsewhere = e.frozen
	if e.target == t {
		day.Payable = e.remainder
	} else if e.target != nil && e.after > 0 {
		day.AllocatedTo = e.target.ID
		day.Type = DayAssigned
	}
	return day
}

func sortedStops(stops []Stop) []Stop {
	out := append([]Stop(nil), stops...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Arrival.Before(out[j].Arrival) })
	return out
}

func maxTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
