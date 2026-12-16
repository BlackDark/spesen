package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/blackdark/spesen/internal/calc"
	"github.com/blackdark/spesen/internal/export"
	"github.com/blackdark/spesen/internal/money"
)

// buildSnapshot freezes the previewed claim as the input of its export.
func buildSnapshot(ctx context.Context, q querier, p *Preview, claim export.ClaimInfo, u *User, emp export.Party, ack bool) (*export.Snapshot, error) {
	s := &export.Snapshot{
		SchemaVersion: export.SchemaVersion, App: "spesen", Locale: u.Locale,
		Claim:    claim,
		User:     export.Person{Name: u.Name, Email: u.Email, EmployeeNumber: u.EmployeeNumber, Address: u.Address, IBAN: u.IBAN},
		Employer: emp, Totals: p.Totals, Acknowledged: ack, GeneratedAt: claim.SubmittedAt,
		Trips: []export.Trip{}, Outlays: []export.Expense{}, Advances: []export.Advance{}, Receipts: []export.Receipt{},
		Issues: nonNil(slices.Concat(p.Warnings, p.Notices)), Rates: usedRates(p.Trips),
	}
	for _, pt := range p.Trips {
		t, err := exportTrip(pt)
		if err != nil {
			return nil, err
		}
		s.Trips = append(s.Trips, t)
	}
	for _, po := range p.Outlays {
		s.Outlays = append(s.Outlays, exportExpense(po.Expense, po.Result))
	}
	for _, v := range p.Advances {
		s.Advances = append(s.Advances, export.Advance{ID: v.ID, Date: v.Date, Amount: calc.Cents(v.Amount), Note: v.Note})
	}
	for _, id := range linkedReceiptIDs(p) {
		r, err := exportReceipt(ctx, q, id)
		if err != nil {
			return nil, err
		}
		s.Receipts = append(s.Receipts, r)
	}
	return s, nil
}

func exportTrip(pt PreviewTrip) (export.Trip, error) {
	t := pt.Trip
	et := export.Trip{ID: t.ID, Purpose: t.Purpose, Destination: t.Destination, Start: t.Start, StartTZ: t.StartTZ, End: t.End, EndTZ: t.EndTZ, Project: t.Project, Notes: t.Notes, CrossesDateLine: t.CrossesDateLine,
		WorkLocation: t.WorkLocation, ThreeMonthAssessment: t.ThreeMonthAssessment,
		Stops: []export.Stop{}, Days: []export.DayInput{}, Expenses: []export.Expense{}, Result: *pt.Result}
	for _, st := range t.Stops {
		et.Stops = append(et.Stops, export.Stop{Arrival: st.Arrival, TZ: st.TZ, Location: calc.Location{Country: st.Country, City: st.City}, Business: st.Business})
	}
	ct, err := toCalcTrip(t)
	if err != nil {
		return et, err
	}
	for _, d := range t.Days {
		et.Days = append(et.Days, export.DayInput{Date: d.Date, Input: ct.Days[calc.MustDate(d.Date)], BreakfastOrigin: d.BreakfastOrigin, LunchOrigin: d.LunchOrigin, DinnerOrigin: d.DinnerOrigin})
	}
	results := map[int64]calc.ExpenseResult{}
	for _, r := range pt.Result.Expenses {
		results[r.ExpenseID] = r
	}
	for _, e := range pt.Expenses {
		et.Expenses = append(et.Expenses, exportExpense(e, results[e.ID]))
	}
	return et, nil
}

func exportExpense(e *Expense, r calc.ExpenseResult) export.Expense {
	exp, _ := money.Exponent(e.Currency)
	x := export.Expense{ID: e.ID, Date: e.Date, CostType: e.CostType, Payer: e.Payer, Supplier: e.Supplier, Description: e.Description, Currency: e.Currency,
		GrossMinor: e.GrossMinor, Exponent: exp, FXRate: e.FXRate, FXDate: e.FXDate, EURDebit: e.EURDebit, VATUnknown: e.VATUnknown, VAT: nonNil(e.VAT),
		Nights: nonNil(e.Nights), Hospitality: e.Hospitality, Recipient: e.Recipient, Receipts: []string{}, Result: r}
	if e.TripID != nil {
		x.TripID = *e.TripID
	}
	for _, rc := range e.Receipts {
		x.Receipts = append(x.Receipts, rc.Number)
	}
	return x
}

// usedRates lists every rate revision the trips were calculated with once.
func usedRates(trips []PreviewTrip) []calc.RateRef {
	var refs []*calc.RateRef
	for _, t := range trips {
		for _, d := range t.Result.Days {
			refs = append(refs, d.Rate)
		}
		for _, n := range t.Result.Nights {
			refs = append(refs, n.Rate)
		}
		for _, j := range t.Result.Journeys {
			refs = append(refs, j.Rate)
		}
	}
	var out []calc.RateRef
	seen := map[string]bool{}
	for _, r := range refs {
		if r == nil {
			continue
		}
		key := fmt.Sprintf("%s/%d/%s/%s/%d", r.Table, r.Year, r.Location.Country, r.Location.City, r.Revision)
		if !seen[key] {
			seen[key] = true
			out = append(out, *r)
		}
	}
	slices.SortStableFunc(out, func(x, y calc.RateRef) int {
		return strings.Compare(x.Source+x.Location.Country, y.Source+y.Location.Country)
	})
	return out
}

func linkedReceiptIDs(p *Preview) []int64 {
	var ids []int64
	for _, t := range p.Trips {
		for _, e := range t.Expenses {
			ids = append(ids, e.ReceiptIDs...)
		}
	}
	for _, o := range p.Outlays {
		ids = append(ids, o.Expense.ReceiptIDs...)
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

func exportReceipt(ctx context.Context, q querier, id int64) (export.Receipt, error) {
	var r export.Receipt
	var self sql.NullString
	if err := q.QueryRowContext(ctx, `SELECT id, coalesce(number, ''), kind, filename, mime, pages, sha256, storage_key, self_json FROM receipts WHERE id = ?`, id).
		Scan(&r.ID, &r.Number, &r.Kind, &r.Filename, &r.Mime, &r.Pages, &r.SHA256, &r.StorageKey, &self); err != nil {
		return r, err
	}
	if self.Valid {
		var si SelfIssued
		_ = json.Unmarshal([]byte(self.String), &si)
		r.SelfIssued = si
	}
	if r.Kind == "file" {
		r.ZipPath = "evidence/" + r.Number + extensionOf(r.Mime)
	}
	return r, nil
}

func countryNames(ctx context.Context, q querier) (map[string]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT iso, bmf_name FROM countries`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var iso, name string
		if err := rows.Scan(&iso, &name); err != nil {
			return nil, err
		}
		out[iso] = name
	}
	return out, rows.Err()
}
