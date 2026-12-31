package export

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/blackdark/spesen/internal/calc"
)

//go:embed templates/claim.typ
var templates embed.FS

//go:embed fonts/*.ttf
var fonts embed.FS

// ExtractFonts writes the bundled fonts to dir for Typst's --font-path.
func ExtractFonts(dir string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	entries, err := fonts.ReadDir("fonts")
	if err != nil {
		return err
	}
	for _, e := range entries {
		b, err := fonts.ReadFile("fonts/" + e.Name())
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, e.Name()), b, 0o640); err != nil {
			return err
		}
	}
	return nil
}

// Artifacts are the generated, verified export files.
type Artifacts struct {
	PDFPath, SummaryPath, ZipPath string
	PDFSHA, SummarySHA, ZipSHA    string
}

// Evidence loads a receipt's original bytes.
type Evidence func(storageKey string) ([]byte, error)

// Build renders the claim PDF (summary plus receipt pages, images without
// metadata), the summary PDF without receipt pages, and the ZIP with both
// PDFs, unchanged originals, snapshot JSON, CSVs and a SHA-256 manifest (P16).
func Build(ctx context.Context, t *Typst, snap *Snapshot, countries map[string]string, evidence Evidence, dir string) (*Artifacts, error) {
	originals, err := loadOriginals(snap.Receipts, evidence)
	if err != nil {
		return nil, err
	}
	if err := writeProject(snap, countries, originals, dir); err != nil {
		return nil, err
	}
	pdfPath, summaryPath := filepath.Join(dir, "claim.pdf"), filepath.Join(dir, "summary.pdf")
	if err := compileClaimPDF(ctx, t, dir, pdfPath); err != nil {
		return nil, err
	}
	if err := t.compile(ctx, dir, "claim.typ", summaryPath, compileOpts{format: "pdf", inputs: []string{"variant=summary"}}); err != nil {
		return nil, err
	}
	pdf, err := os.ReadFile(pdfPath)
	if err != nil {
		return nil, err
	}
	summary, err := os.ReadFile(summaryPath)
	if err != nil {
		return nil, err
	}
	base := fmt.Sprintf("%s-v%d", snap.Claim.Number, snap.Claim.Version)
	archive, err := buildZip(snap, []zipEntry{{base + ".pdf", pdf}, {base + "-summary.pdf", summary}}, originals)
	if err != nil {
		return nil, err
	}
	zipPath := filepath.Join(dir, base+".zip")
	if err := os.WriteFile(zipPath, archive, 0o640); err != nil {
		return nil, err
	}
	return &Artifacts{PDFPath: pdfPath, SummaryPath: summaryPath, ZipPath: zipPath, PDFSHA: hexSum(pdf), SummarySHA: hexSum(summary), ZipSHA: hexSum(archive)}, nil
}

func compileClaimPDF(ctx context.Context, t *Typst, dir, out string) error {
	err := t.compile(ctx, dir, "claim.typ", out, compileOpts{format: "pdf"})
	// Typst defaults to PDF 1.7 and refuses to embed a PDF 2.0 receipt (header or catalog /Version).
	if isPDFVersionTooHigh(err) {
		err = t.compile(ctx, dir, "claim.typ", out, compileOpts{format: "pdf", pdfStandard: "2.0"})
	}
	return err
}

func isPDFVersionTooHigh(err error) bool {
	ce, ok := errors.AsType[*CompileError](err)
	return ok && strings.Contains(ce.Output, "the version of the PDF is too high")
}

type zipEntry struct {
	name string
	data []byte
}

// loadOriginals reads and verifies the uploaded files, ordered by name.
func loadOriginals(receipts []Receipt, evidence Evidence) ([]zipEntry, error) {
	var out []zipEntry
	for _, r := range receipts {
		if r.Kind != "file" {
			continue
		}
		b, err := evidence(r.StorageKey)
		if err != nil {
			return nil, fmt.Errorf("receipt %s: %w", r.Number, err)
		}
		if hexSum(b) != r.SHA256 {
			return nil, fmt.Errorf("receipt %s: checksum mismatch", r.Number)
		}
		out = append(out, zipEntry{r.ZipPath, b})
	}
	slices.SortFunc(out, func(a, b zipEntry) int { return strings.Compare(a.name, b.name) })
	return out, nil
}

// writeProject writes the Typst project into dir: the receipt files, the
// data and the claim template.
func writeProject(snap *Snapshot, countries map[string]string, originals []zipEntry, dir string) error {
	for _, o := range originals {
		p := filepath.Join(dir, filepath.FromSlash(o.name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			return err
		}
		if err := os.WriteFile(p, StripMetadata(o.data), 0o640); err != nil {
			return err
		}
	}
	used := map[string]string{}
	for iso := range usedCountries(snap) {
		if n, ok := countries[iso]; ok {
			used[iso] = n
		}
	}
	labels := Labels(snap.Locale)
	data, err := json.Marshal(map[string]any{
		"snapshot":    snap,
		"locale":      snap.Locale,
		"labels":      labels,
		"countries":   used,
		"sources":     sources(snap, labels["rulesLine"].(string)),
		"generatedAt": formatStamp(snap.GeneratedAt, snap.Locale),
	})
	if err != nil {
		return err
	}
	tpl, err := templates.ReadFile("templates/claim.typ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "data.json"), data, 0o640); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "claim.typ"), tpl, 0o640)
}

func buildZip(snap *Snapshot, pdfs []zipEntry, originals []zipEntry) ([]byte, error) {
	snapJSON, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return nil, err
	}
	entries := slices.Concat(pdfs, []zipEntry{
		{"snapshot-v1.json", snapJSON},
		{"expenses-v1.csv", expensesCSV(snap)},
		{"travel-days-v1.csv", daysCSV(snap)},
		{"mileage-v1.csv", mileageCSV(snap)},
		{"README.txt", []byte(readme)},
	}, originals)
	var manifest strings.Builder
	for _, e := range entries {
		fmt.Fprintf(&manifest, "%s  %s\n", hexSum(e.data), e.name)
	}
	entries = append(entries, zipEntry{"manifest-sha256.txt", []byte(manifest.String())})
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		w, err := zw.Create(e.name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(e.data); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

const readme = `Contents
- <number>-v<version>.pdf: claim summary with calculation details and all receipt pages
- <number>-v<version>-summary.pdf: the same without receipt pages, for document-reading tools
- snapshot-v1.json: frozen inputs, rates, results and evidence references (schema version 1)
- expenses-v1.csv, travel-days-v1.csv, mileage-v1.csv: tabular extracts
- evidence/: unchanged original receipt files
- manifest-sha256.txt: SHA-256 of every other file

CSV dialect: RFC 4180, comma separator, UTF-8 without BOM, header row,
ISO 8601 dates, decimal point, amounts in EUR unless a currency column says otherwise.
`

func hexSum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func usedCountries(s *Snapshot) map[string]bool {
	set := map[string]bool{}
	for _, t := range s.Trips {
		for _, d := range t.Result.Days {
			set[d.Location.Country] = true
		}
		for _, n := range t.Result.Nights {
			set[n.Location.Country] = true
		}
		for _, st := range t.Stops {
			set[st.Location.Country] = true
		}
	}
	return set
}

func sources(s *Snapshot, rulesLine string) []string {
	set := map[string]bool{}
	for _, r := range s.Rates {
		set[fmt.Sprintf("%s – %d, Rev. %d", r.Source, r.Year, r.Revision)] = true
	}
	return append(slices.Sorted(maps.Keys(set)), rulesLine)
}

func formatStamp(rfc string, locale string) string {
	if len(rfc) < 16 {
		return rfc
	}
	if locale == "de" {
		return rfc[8:10] + "." + rfc[5:7] + "." + rfc[0:4] + " " + rfc[11:16] + " UTC"
	}
	return rfc[0:10] + " " + rfc[11:16] + " UTC"
}

func minorString(v int64, exp int) string {
	if exp == 0 {
		return fmt.Sprint(v)
	}
	sign := ""
	if v < 0 {
		sign, v = "-", -v
	}
	p := int64(1)
	for range exp {
		p *= 10
	}
	return fmt.Sprintf("%s%d.%0*d", sign, v/p, exp, v%p)
}

func writeCSV(rows [][]string) []byte {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.WriteAll(rows)
	return buf.Bytes()
}

func expensesCSV(s *Snapshot) []byte {
	rows := [][]string{{"claim_number", "claim_version", "expense_id", "trip_id", "standalone", "date", "cost_type", "payer", "supplier", "description", "currency", "gross_original", "fx_rate", "eur_debit", "gross_eur", "reimbursable_eur", "zero_reason", "vat_eur", "receipts", "invoice_recipient"}}
	add := func(e Expense, standalone bool) {
		var vat calc.Cents
		for _, v := range e.Result.VAT {
			vat += v.VAT
		}
		trip, debit := "", ""
		if e.TripID != 0 {
			trip = fmt.Sprint(e.TripID)
		}
		if e.EURDebit != nil {
			debit = calc.Cents(*e.EURDebit).String()
		}
		rows = append(rows, []string{s.Claim.Number, fmt.Sprint(s.Claim.Version), fmt.Sprint(e.ID), trip, fmt.Sprint(standalone), e.Date, string(e.CostType), string(e.Payer), e.Supplier, e.Description,
			e.Currency, minorString(e.GrossMinor, e.Exponent), e.FXRate, debit, e.Result.GrossEUR.String(), e.Result.Reimbursable.String(), e.Result.Reason, vat.String(), strings.Join(e.Receipts, ";"), string(e.Recipient)})
	}
	for _, t := range s.Trips {
		for _, e := range t.Expenses {
			add(e, false)
		}
	}
	for _, e := range s.Outlays {
		add(e, true)
	}
	return writeCSV(rows)
}

func daysCSV(s *Snapshot) []byte {
	rows := [][]string{{"claim_number", "claim_version", "trip_id", "date", "day_type", "country", "city", "absence_minutes", "allowance_eur", "deductions_eur", "after_deductions_eur", "payable_eur", "rate_source", "rate_revision", "rule_ids"}}
	for _, t := range s.Trips {
		for _, d := range t.Result.Days {
			var ded calc.Cents
			for _, x := range d.Deductions {
				ded += x.Amount
			}
			src, rev := "", ""
			if d.Rate != nil {
				src, rev = d.Rate.Source, fmt.Sprint(d.Rate.Revision)
			}
			rows = append(rows, []string{s.Claim.Number, fmt.Sprint(s.Claim.Version), fmt.Sprint(t.ID), d.Date.String(), string(d.Type), d.Location.Country, d.Location.City, fmt.Sprint(d.AbsenceMinutes),
				d.Base.String(), ded.String(), d.AfterDeduction.String(), d.Payable.String(), src, rev, strings.Join(d.RuleIDs, ";")})
		}
	}
	return writeCSV(rows)
}

func mileageCSV(s *Snapshot) []byte {
	rows := [][]string{{"claim_number", "claim_version", "trip_id", "journey_id", "date", "vehicle", "distance_km", "cents_per_km", "amount_eur"}}
	for _, t := range s.Trips {
		for _, j := range t.Result.Journeys {
			rows = append(rows, []string{s.Claim.Number, fmt.Sprint(s.Claim.Version), fmt.Sprint(t.ID), fmt.Sprint(j.JourneyID), j.Date.String(), string(j.Vehicle), minorString(j.DistanceMeters, 3), fmt.Sprint(j.CentsPerKm), j.Amount.String()})
		}
	}
	return writeCSV(rows)
}
