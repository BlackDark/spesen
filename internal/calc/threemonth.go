package calc

import (
	"slices"
	"strings"
	"time"
)

// interruptionDays is the break at a work location that restarts the
// three-month period (C11).
const interruptionDays = 28

// threeMonthLimit screens each work location for attendance beyond three
// months (C11). It only warns: whether the limit applies is the user's call.
func (c *computer) threeMonthLimit() {
	byLocation := map[string][]*Trip{}
	for i := range c.in.Trips {
		t := &c.in.Trips[i]
		if key := t.workLocationKey(); key != "" {
			byLocation[key] = append(byLocation[key], t)
		}
	}
	starts := map[string]map[Date]Date{}
	for key, trips := range byLocation {
		starts[key] = periodStarts(trips)
	}
	for i := range c.in.Trips {
		t := &c.in.Trips[i]
		if key := t.workLocationKey(); key != "" {
			c.screenTrip(t, starts[key])
		}
	}
}

func (t *Trip) workLocationKey() string {
	return strings.ToLower(strings.TrimSpace(t.WorkLocation))
}

func (c *computer) screenTrip(t *Trip, starts map[Date]Date) {
	if t.Locked {
		return
	}
	for _, d := range t.dates() {
		start := starts[d]
		if t.Days[d].Excluded || d.Before(threeMonthsAfter(start)) {
			continue
		}
		is := Issue{Severity: Warning, RuleID: RuleExclusion, Code: "meal.three_month_limit", TripID: t.ID, Date: d.String(),
			Params: map[string]string{"location": t.WorkLocation, "start": start.String()}}
		if t.ThreeMonthAssessment != "" {
			is.Severity, is.Code = Notice, "meal.three_month_assessed"
			is.Params["assessment"] = t.ThreeMonthAssessment
		}
		c.issue(is)
		return
	}
}

// periodStarts maps every attendance date at one location to the first date
// of its period, which a long enough interruption restarts.
func periodStarts(trips []*Trip) map[Date]Date {
	var dates []Date
	for _, t := range trips {
		dates = append(dates, t.dates()...)
	}
	slices.SortFunc(dates, Date.Compare)
	starts := make(map[Date]Date, len(dates))
	var start, previous Date
	for i, d := range dates {
		if i == 0 || previous.AddDays(interruptionDays).Before(d) {
			start = d
		}
		starts[d], previous = start, d
	}
	return starts
}

// threeMonthsAfter returns the first date after a three-month period that
// begins on d. A missing day, such as 30 February, moves to the next month.
func threeMonthsAfter(d Date) Date {
	after := DateOf(time.Date(d.Y, d.M+3, d.D, 12, 0, 0, 0, time.UTC))
	if after.D != d.D {
		after.D = 1
	}
	return after
}
