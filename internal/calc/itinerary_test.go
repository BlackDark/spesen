package calc

import (
	"fmt"
	"testing"
	"time"
)

func countIssues(r *Result, code string) int {
	n := 0
	for _, i := range r.Issues {
		if i.Code == code {
			n++
		}
	}
	return n
}

func schedule(t *Trip, date string, typ DayType, country string) {
	in := t.Days[MustDate(date)]
	in.DayType, in.LocationOverride, in.OverrideReason = typ, &Location{Country: country}, "confirmed"
	t.Days[MustDate(date)] = in
}

func TestA16DayBetweenNightsInTransitNeedsSchedule(t *testing.T) {
	longFlight := func() Trip {
		tr := trip(1, "2026-03-02 08:00", "2026-03-05 18:00")
		tr.Nights[MustDate("2026-03-02")] = NightInTransit
		tr.Nights[MustDate("2026-03-03")] = NightInTransit
		tr.Nights[MustDate("2026-03-04")] = NightEmployer
		return tr
	}

	r := run(t, Input{Trips: []Trip{longFlight()}})
	eq(t, "one unresolved day", countIssues(r, "itinerary.unresolved"), 1)
	for _, i := range r.Issues {
		if i.Code == "itinerary.unresolved" {
			eq(t, "severity", i.Severity, Blocker)
			eq(t, "date", i.Date, "2026-03-03")
		}
	}

	for _, tc := range []struct {
		typ  DayType
		want Cents
	}{{DayFull, 7000}, {DayPartial, 4700}, {DayNone, 0}} {
		tr := longFlight()
		schedule(&tr, "2026-03-03", tc.typ, "XF")
		r := run(t, Input{Trips: []Trip{tr}})
		eq(t, "no blockers", len(blockers(r)), 0)
		eqSlice(t, string(tc.typ), meals(r, 1), []Cents{1400, tc.want, 2800, 1400})
		eq(t, "reason", r.Trips[1].Days[1].OverrideReason, "confirmed")
	}
}

func TestA16IncompleteScheduleBlocks(t *testing.T) {
	tr := trip(1, "2026-03-02 08:00", "2026-03-04 18:00")
	tr.Nights[MustDate("2026-03-02")] = NightInTransit
	tr.Nights[MustDate("2026-03-03")] = NightInTransit
	tr.Days[MustDate("2026-03-03")] = DayInput{LocationOverride: &Location{Country: "XF"}, OverrideReason: "flight"}
	eq(t, "missing day type blocks", hasIssue(run(t, Input{Trips: []Trip{tr}}), "itinerary.unresolved"), true)
}

func TestA16SingleNightFlightIsOrdinary(t *testing.T) {
	tr := trip(1, "2026-03-02 20:00", "2026-03-04 18:00")
	tr.Nights[MustDate("2026-03-02")] = NightInTransit
	tr.Nights[MustDate("2026-03-03")] = NightEmployer
	r := run(t, Input{Trips: []Trip{tr}})
	eq(t, "no blockers", len(blockers(r)), 0)
	eqSlice(t, "ordinary days", meals(r, 1), []Cents{1400, 2800, 1400})
}

func TestA16DateLineNeedsEveryDay(t *testing.T) {
	tr := trip(1, "2026-03-02 08:00", "2026-03-04 18:00")
	tr.CrossesDateLine = true
	tr.Nights[MustDate("2026-03-02")] = NightEmployer
	tr.Nights[MustDate("2026-03-03")] = NightEmployer
	eq(t, "every day unresolved", countIssues(run(t, Input{Trips: []Trip{tr}}), "itinerary.unresolved"), 3)

	schedule(&tr, "2026-03-02", DayPartial, "DE")
	schedule(&tr, "2026-03-03", DayNone, "XF")
	schedule(&tr, "2026-03-04", DayPartial, "XF")
	r := run(t, Input{Trips: []Trip{tr}})
	eq(t, "no blockers", len(blockers(r)), 0)
	eqSlice(t, "confirmed schedule", meals(r, 1), []Cents{1400, 0, 4700})
}

func TestDayTypeOnOrdinaryDayIsNotApplied(t *testing.T) {
	tr := trip(1, "2026-03-02 08:00", "2026-03-02 18:00")
	schedule(&tr, "2026-03-02", DayFull, "DE")
	r := run(t, Input{Trips: []Trip{tr}})
	eqSlice(t, "derived type applies", meals(r, 1), []Cents{1400})
	eq(t, "warning", hasIssue(r, "itinerary.day_type_ignored"), true)
}

func TestSubmittedTripGetsNoScheduleBlocker(t *testing.T) {
	tr := trip(1, "2026-03-02 08:00", "2026-03-04 18:00")
	tr.CrossesDateLine, tr.Locked = true, true
	eq(t, "unresolved", hasIssue(run(t, Input{Trips: []Trip{tr}}), "itinerary.unresolved"), false)
}

func TestLocalDatesRunningBackwardsBlock(t *testing.T) {
	zone := func(name string) *time.Location {
		loc, err := time.LoadLocation(name)
		if err != nil {
			t.Fatal(err)
		}
		return loc
	}
	tr := trip(1, "2026-03-10 08:00", "2026-03-10 18:00")
	tr.Start = time.Date(2026, 3, 10, 1, 0, 0, 0, zone("Pacific/Auckland"))
	tr.End = time.Date(2026, 3, 9, 8, 0, 0, 0, zone("America/Los_Angeles"))
	if !tr.End.After(tr.Start) {
		t.Fatal("the trip must last a positive time")
	}
	eq(t, "blocked", hasIssue(run(t, Input{Trips: []Trip{tr}}), "trip.end_before_start"), true)
}

func TestProvidedMealWithoutAllowanceIsReported(t *testing.T) {
	tr := trip(1, "2026-03-02 08:00", "2026-03-04 18:00")
	tr.Nights[MustDate("2026-03-02")] = NightInTransit
	tr.Nights[MustDate("2026-03-03")] = NightInTransit
	withMeal(&tr, "2026-03-03", Meals{Lunch: true})
	schedule(&tr, "2026-03-03", DayNone, "XF")
	eq(t, "notice", hasIssue(run(t, Input{Trips: []Trip{tr}}), "meal.provided_without_allowance"), true)
}

// The claim revision covers the issue order, so it must not vary between runs.
func TestIssueOrderIsStable(t *testing.T) {
	var in Input
	for i, d := range []string{"2026-03-02", "2026-03-03", "2026-03-04", "2026-03-05", "2026-03-06"} {
		tr := trip(int64(i+1), d+" 08:00", d+" 10:00")
		withMeal(&tr, d, Meals{Lunch: true})
		in.Trips = append(in.Trips, tr)
	}
	want := fmt.Sprint(run(t, in).Issues)
	for range 50 {
		eq(t, "issues", fmt.Sprint(run(t, in).Issues), want)
	}
}

// standInRates answers every unknown country with the rate of XF.
type standInRates struct{ *fixtureRates }

func (r standInRates) Meal(year int, loc Location) (MealRate, error) {
	if m, err := r.fixtureRates.Meal(year, loc); err == nil {
		return m, nil
	}
	return r.fixtureRates.Meal(year, Location{Country: "XF"})
}

func TestA35StandInRateIsReportedOncePerTrip(t *testing.T) {
	tr := trip(1, "2026-05-04 08:00", "2026-05-06 18:00")
	tr.Stops = []Stop{{Arrival: at("2026-05-04 12:00"), Location: Location{Country: "XU"}, Business: true}}
	tr.Nights[MustDate("2026-05-04")] = NightPrivateAllowance
	tr.Nights[MustDate("2026-05-05")] = NightPrivateAllowance
	r := Compute(Input{Trips: []Trip{tr}}, standInRates{newFixtureRates(2026)})
	eqSlice(t, "days", meals(r, 1), []Cents{4700, 7000, 4700})
	var notices []Issue
	for _, is := range r.Issues {
		if is.Code == "rate.stand_in" {
			notices = append(notices, is)
		}
	}
	eq(t, "one notice", len(notices), 1)
	eq(t, "severity", notices[0].Severity, Notice)
	eq(t, "rate country", notices[0].Params["rateCountry"], "XF")
	eq(t, "country kept", r.Trips[1].Days[1].Location.Country, "XU")
}

func TestA36ProvisionalRateWarnsOncePerTrip(t *testing.T) {
	rates := newFixtureRates(2026)
	provisional := rates.meal["2026/XF/"]
	provisional.Ref.Provisional = true
	rates.meal["2026/XF/"] = provisional
	tr := trip(1, "2026-05-04 08:00", "2026-05-06 18:00")
	tr.Stops = []Stop{{Arrival: at("2026-05-04 12:00"), Location: Location{Country: "XF"}, Business: true}}
	tr.Nights[MustDate("2026-05-04")] = NightEmployer
	tr.Nights[MustDate("2026-05-05")] = NightEmployer
	var warnings []Issue
	for _, is := range Compute(Input{Trips: []Trip{tr}}, rates).Issues {
		if is.Code == "rate.provisional" {
			warnings = append(warnings, is)
		}
	}
	eq(t, "one warning", len(warnings), 1)
	eq(t, "severity", warnings[0].Severity, Warning)
}
