package calc

// needsSchedule reports whether the ordinary location rules cannot decide d
// (C09): it lies between two nights in transit, as on a long flight or a sea
// voyage, or the trip crosses the international date line.
func (t *Trip) needsSchedule(d Date) bool {
	return t.CrossesDateLine ||
		t.Nights[d.AddDays(-1)] == NightInTransit && t.Nights[d] == NightInTransit
}

func (in DayInput) hasSchedule() bool {
	return in.LocationOverride != nil && in.DayType != "" && in.OverrideReason != ""
}

// applySchedule replaces the derived day type and location of special days
// with the schedule the user confirmed. An unresolved day is a blocker.
func (c *computer) applySchedule(t *Trip, td *tripDays) {
	for _, d := range td.dates {
		in := t.Days[d]
		switch {
		case !t.needsSchedule(d):
			if in.DayType != "" && !t.Locked {
				c.issue(Issue{Severity: Warning, RuleID: RuleOverride, Code: "itinerary.day_type_ignored", TripID: t.ID, Date: d.String()})
			}
		case !in.hasSchedule():
			if !t.Locked {
				c.issue(Issue{Severity: Blocker, RuleID: RuleOverride, Code: "itinerary.unresolved", TripID: t.ID, Date: d.String()})
			}
		case in.DayType == DayNone:
			delete(td.candidates, d)
			delete(td.notes, d)
		default:
			td.candidates[d] = candidate{trip: t, typ: in.DayType, loc: *in.LocationOverride}
			delete(td.notes, d)
		}
	}
}
