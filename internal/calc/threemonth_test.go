package calc

import "testing"

func atLocation(id int64, day, location string) Trip {
	t := trip(id, day+" 08:00", day+" 18:00")
	t.WorkLocation = location
	return t
}

func issuesFor(r *Result, code string) []int64 {
	var out []int64
	for _, i := range r.Issues {
		if i.Code == code {
			out = append(out, i.TripID)
		}
	}
	return out
}

func TestA15ThreeMonthScreening(t *testing.T) {
	// Attendance every three weeks, so no interruption reaches four weeks.
	steady := []string{"2026-01-12", "2026-02-02", "2026-02-23", "2026-03-16"}
	for _, tc := range []struct {
		name string
		last string
		gap  bool
		want int
	}{
		{"last day of the third month", "2026-04-11", false, 0},
		{"first day after three months", "2026-04-12", false, 1},
		{"27 free days do not interrupt", "2026-04-13", false, 1},
		{"28 free days interrupt", "2026-04-14", false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var in Input
			for i, d := range append(append([]string{}, steady...), tc.last) {
				in.Trips = append(in.Trips, atLocation(int64(i+1), d, "Werk Hamburg"))
			}
			got := issuesFor(run(t, in), "meal.three_month_limit")
			eq(t, "warnings", len(got), tc.want)
			if tc.want == 1 {
				eq(t, "trip", got[0], int64(5))
			}
		})
	}
}

func TestA15OnlySameLocationCounts(t *testing.T) {
	in := Input{Trips: []Trip{
		atLocation(1, "2026-01-12", "Werk Hamburg"), atLocation(2, "2026-02-09", "werk hamburg "), atLocation(3, "2026-03-09", "Werk Hamburg"),
		atLocation(4, "2026-04-06", "Werk Hamburg"), atLocation(5, "2026-04-20", "Werk Bremen"), atLocation(6, "2026-04-21", ""),
	}}
	eq(t, "other places", len(issuesFor(run(t, in), "meal.three_month_limit")), 0)
	in.Trips[4].WorkLocation = " WERK HAMBURG"
	eq(t, "same name in other spelling", len(issuesFor(run(t, in), "meal.three_month_limit")), 1)
}

func TestA15ExclusionOrAssessmentAnswersTheWarning(t *testing.T) {
	long := trip(1, "2026-01-12 08:00", "2026-04-13 18:00")
	long.WorkLocation = "Werk Hamburg"
	for _, d := range long.dates() {
		long.Nights[d] = NightEmployer
	}
	r := run(t, Input{Trips: []Trip{long}})
	eq(t, "warned once per trip", len(issuesFor(r, "meal.three_month_limit")), 1)

	assessed := long
	assessed.ThreeMonthAssessment = "Nur zwei Tage pro Woche vor Ort"
	r = run(t, Input{Trips: []Trip{assessed}})
	eq(t, "no warning", len(issuesFor(r, "meal.three_month_limit")), 0)
	eq(t, "assessment recorded", len(issuesFor(r, "meal.three_month_assessed")), 1)

	for _, d := range []string{"2026-04-12", "2026-04-13"} {
		long.Days[MustDate(d)] = DayInput{Excluded: true, ExcludeReason: "Dreimonatsfrist"}
	}
	r = run(t, Input{Trips: []Trip{long}})
	eq(t, "no warning after exclusion", len(issuesFor(r, "meal.three_month_limit")), 0)
	days := r.Trips[1].Days
	eq(t, "last eligible day", days[len(days)-3].Payable, 2800)
	eq(t, "excluded day", days[len(days)-2].Payable, 0)
	eq(t, "excluded departure day", days[len(days)-1].Payable, 0)
}

func TestThreeMonthsAfterMonthEnd(t *testing.T) {
	for start, want := range map[string]string{
		"2026-01-12": "2026-04-12", "2025-11-30": "2026-03-01", "2025-12-01": "2026-03-01", "2026-01-31": "2026-05-01", "2023-11-29": "2024-02-29",
	} {
		eq(t, start, threeMonthsAfter(MustDate(start)).String(), want)
	}
}
