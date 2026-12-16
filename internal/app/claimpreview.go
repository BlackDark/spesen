package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"

	"github.com/blackdark/spesen/internal/calc"
)

// PreviewTrip is a trip in a claim preview.
type PreviewTrip struct {
	Trip     *Trip            `json:"trip"`
	Result   *calc.TripResult `json:"result"`
	Expenses []*Expense       `json:"expenses"`
}

// PreviewOutlay is an outlay in a claim preview.
type PreviewOutlay struct {
	Expense *Expense           `json:"expense"`
	Result  calc.ExpenseResult `json:"result"`
}

// Suggestions are unassigned items that fit the claim period (P13).
type Suggestions struct {
	Trips    []*Trip    `json:"trips"`
	Outlays  []*Expense `json:"outlays"`
	Advances []*Advance `json:"advances"`
}

// Preview shows blockers, warnings, totals and the draft content (P14).
type Preview struct {
	Claim       *Claim           `json:"claim"`
	Trips       []PreviewTrip    `json:"trips"`
	Outlays     []PreviewOutlay  `json:"outlays"`
	Advances    []*Advance       `json:"advances"`
	Totals      calc.ClaimTotals `json:"totals"`
	Blockers    []calc.Issue     `json:"blockers"`
	Warnings    []calc.Issue     `json:"warnings"`
	Notices     []calc.Issue     `json:"notices"`
	Revision    string           `json:"revision" doc:"identifies the current inputs; submit must name it"`
	Suggestions Suggestions      `json:"suggestions"`
}

// PreviewClaim computes the claim with all of the user's trips so the daily
// cap and frozen amounts apply (C07).
func (a *App) PreviewClaim(ctx context.Context, u *User, id int64) (*Preview, error) {
	return a.preview(ctx, a.DB, u.ID, id)
}

func (a *App) preview(ctx context.Context, q querier, userID, id int64) (*Preview, error) {
	c, err := first(a.loadClaims(ctx, q, userID, "id = ?", id))
	if err != nil {
		return nil, err
	}
	ud, err := a.loadUserData(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	res := calc.Compute(ud.input, a.Rates())
	p := &Preview{Claim: c, Trips: []PreviewTrip{}, Outlays: []PreviewOutlay{}, Blockers: []calc.Issue{}, Warnings: []calc.Issue{}, Notices: []calc.Issue{},
		Suggestions: Suggestions{Trips: []*Trip{}, Outlays: []*Expense{}, Advances: []*Advance{}}}
	tripSet, expSet := map[int64]bool{}, map[int64]bool{}
	for _, t := range ud.trips {
		if slices.Contains(c.TripIDs, t.ID) {
			tripSet[t.ID] = true
			p.Trips = append(p.Trips, PreviewTrip{Trip: t, Result: res.Trips[t.ID], Expenses: nonNil(ud.expenses[t.ID])})
		}
	}
	outlayResults := map[int64]calc.ExpenseResult{}
	for _, r := range res.Outlays {
		outlayResults[r.ExpenseID] = r
	}
	for _, e := range ud.outlays {
		if slices.Contains(c.OutlayIDs, e.ID) {
			expSet[e.ID] = true
			p.Outlays = append(p.Outlays, PreviewOutlay{Expense: e, Result: outlayResults[e.ID]})
		}
	}
	if p.Advances, err = a.loadAdvances(ctx, q, userID, "a.claim_id = ?", id); err != nil {
		return nil, err
	}
	var adv []calc.Cents
	for _, v := range p.Advances {
		adv = append(adv, calc.Cents(v.Amount))
	}
	p.Totals = res.Totals(c.TripIDs, c.OutlayIDs, adv)
	issues := res.IssuesFor(tripSet, expSet)
	if len(c.TripIDs) == 0 && len(c.OutlayIDs) == 0 {
		issues = append(issues, calc.Issue{Severity: calc.Warning, RuleID: calc.RuleTotals, Code: "claim.empty"})
	}
	p.addIssues(issues)
	if c.Status == "draft" {
		if p.Suggestions, err = a.suggestions(ctx, q, userID, c.EmployerID, c.PeriodStart, c.PeriodEnd); err != nil {
			return nil, err
		}
	}
	p.Revision, err = p.revision()
	return p, err
}

func (p *Preview) addIssues(issues []calc.Issue) {
	for _, is := range issues {
		switch is.Severity {
		case calc.Blocker:
			p.Blockers = append(p.Blockers, is)
		case calc.Warning:
			p.Warnings = append(p.Warnings, is)
		default:
			p.Notices = append(p.Notices, is)
		}
	}
}

// revision identifies the content the user reviews; suggestions do not count.
func (p *Preview) revision() (string, error) {
	rev, err := json.Marshal(struct {
		C       *Claim
		T       []PreviewTrip
		O       []PreviewOutlay
		A       []*Advance
		Tot     calc.ClaimTotals
		B, W, N []calc.Issue
	}{p.Claim, p.Trips, p.Outlays, p.Advances, p.Totals, p.Blockers, p.Warnings, p.Notices})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(rev)
	return hex.EncodeToString(sum[:12]), nil
}

// suggestions lists unclaimed trips by local end date, unclaimed outlays by
// expense date and advances dated no later than the period end.
func (a *App) suggestions(ctx context.Context, q querier, userID, employerID int64, start, end string) (Suggestions, error) {
	s := Suggestions{Trips: []*Trip{}, Outlays: []*Expense{}, Advances: []*Advance{}}
	trips, err := a.loadTrips(ctx, q, userID, "t.claim_id IS NULL AND t.employer_id = ?", employerID)
	if err != nil {
		return s, err
	}
	for _, t := range trips {
		if t.EndDate >= start && t.EndDate <= end {
			s.Trips = append(s.Trips, t)
		}
	}
	if s.Outlays, err = a.loadExpenses(ctx, q, userID, "e.trip_id IS NULL AND e.claim_id IS NULL AND e.employer_id = ? AND e.date BETWEEN ? AND ?", employerID, start, end); err != nil {
		return s, err
	}
	if s.Advances, err = a.loadAdvances(ctx, q, userID, "a.claim_id IS NULL AND a.employer_id = ? AND a.date <= ?", employerID, end); err != nil {
		return s, err
	}
	return s, nil
}
