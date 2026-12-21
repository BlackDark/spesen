package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/blackdark/spesen/internal/export"
)

// SubmitInput confirms the reviewed revision and acknowledges warnings.
type SubmitInput struct {
	Revision            string `json:"revision"`
	AcknowledgeWarnings bool   `json:"acknowledgeWarnings" required:"false"`
}

// SubmitClaim freezes a version and publishes its PDF and ZIP (P14–P16).
//
// The whole submission runs in one write transaction: the daily-allocation
// check, number allocation, artifact publication and status change commit
// together or not at all. Files are staged, verified and moved into storage
// before the commit; on failure they are removed, so no partial export is
// ever published and the claim stays an editable draft (A23).
func (a *App) SubmitClaim(ctx context.Context, u *User, id int64, in SubmitInput) (*Claim, error) {
	var stored []string
	err := a.tx(ctx, func(tx *sql.Tx) error {
		p, err := a.preview(ctx, tx, u.ID, id)
		if err != nil {
			return err
		}
		if err := in.check(p); err != nil {
			return err
		}
		snap, err := a.freeze(ctx, tx, u.ID, p, in.AcknowledgeWarnings)
		if err != nil {
			return err
		}
		files, err := a.publishExport(ctx, tx, snap)
		stored = files.keys()
		if err != nil {
			return err
		}
		if err := a.storeVersion(ctx, tx, p, snap, files); err != nil {
			return err
		}
		if err := freezeDays(ctx, tx, id, p.Trips); err != nil {
			return err
		}
		return a.audit(ctx, tx, u.ID, u.ID, "claim", id, "submit", "", map[string]any{"number": snap.Claim.Number, "version": snap.Claim.Version, "payout": p.Totals.Payout, "pdfSha256": files.pdfSHA, "summarySha256": files.summarySHA, "zipSha256": files.zipSHA, "warningsAcknowledged": len(p.Warnings)})
	})
	if err != nil {
		for _, k := range stored {
			a.Files.Remove(ctx, k)
		}
		return nil, err
	}
	return a.GetClaim(ctx, u, id)
}

// check compares the confirmation with the current state of the claim.
func (in SubmitInput) check(p *Preview) error {
	switch {
	case p.Claim.Status != "draft":
		return &Error{Status: 409, Code: "claim.not_draft", Message: "the claim is already submitted"}
	case in.Revision != p.Revision:
		return &Error{Status: 409, Code: "claim.revision_changed", Message: "the claim changed since the preview; review it again"}
	case len(p.Blockers) > 0:
		return &Error{Status: 422, Code: "claim.blocked", Message: "resolve the blockers before submitting"}
	case len(p.Warnings) > 0 && !in.AcknowledgeWarnings:
		return &Error{Status: 422, Code: "claim.warnings_unacknowledged", Message: "acknowledge the warnings before submitting"}
	}
	return nil
}

// freeze numbers the claim and builds the snapshot of its next version.
func (a *App) freeze(ctx context.Context, tx *sql.Tx, userID int64, p *Preview, ack bool) (*export.Snapshot, error) {
	c := p.Claim
	user, err := scanUser(tx.QueryRowContext(ctx, `SELECT `+userCols+` FROM users u WHERE u.id = ?`, userID))
	if err != nil {
		return nil, err
	}
	var emp export.Party
	if err := tx.QueryRowContext(ctx, `SELECT name, address FROM employers WHERE id = ?`, c.EmployerID).Scan(&emp.Name, &emp.Address); err != nil {
		return nil, err
	}
	number, err := a.claimNumber(ctx, tx, userID, c)
	if err != nil {
		return nil, err
	}
	info := export.ClaimInfo{ID: c.ID, Number: number, Version: c.CurrentVersion + 1, Title: c.Title, PeriodStart: c.PeriodStart, PeriodEnd: c.PeriodEnd, SubmittedAt: a.stamp()}
	if len(c.Versions) > 0 {
		info.Previous = c.Versions[0].UnlockReason
	}
	return buildSnapshot(ctx, tx, p, info, user, emp, ack)
}

// claimNumber returns the claim's number and assigns the next one of the year
// on the first submission.
func (a *App) claimNumber(ctx context.Context, tx *sql.Tx, userID int64, c *Claim) (string, error) {
	if c.Number != "" {
		return c.Number, nil
	}
	year := a.now().Year()
	var seq int
	if err := tx.QueryRowContext(ctx, `SELECT coalesce(max(number_seq), 0) + 1 FROM claims WHERE user_id = ? AND employer_id = ? AND number_year = ?`, userID, c.EmployerID, year).Scan(&seq); err != nil {
		return "", err
	}
	number := fmt.Sprintf("A-%d-%03d", year, seq)
	_, err := tx.ExecContext(ctx, `UPDATE claims SET number = ?, number_year = ?, number_seq = ? WHERE id = ?`, number, year, seq, c.ID)
	return number, err
}

// storedExport is an export whose files are in storage.
type storedExport struct {
	pdfKey, summaryKey, zipKey string
	pdfSHA, summarySHA, zipSHA string
}

// keys lists the files that reached storage, also after a partial failure.
func (e storedExport) keys() []string {
	return slices.DeleteFunc([]string{e.pdfKey, e.summaryKey, e.zipKey}, func(k string) bool { return k == "" })
}

// publishExport renders the snapshot in staging and moves its files into storage.
func (a *App) publishExport(ctx context.Context, tx *sql.Tx, snap *export.Snapshot) (stored storedExport, err error) {
	staging := fmt.Sprintf("claim-%d-v%d", snap.Claim.ID, snap.Claim.Version)
	dir, err := a.Files.Staging(staging)
	if err != nil {
		return stored, err
	}
	defer a.Files.ClearStaging(staging)
	countries, err := countryNames(ctx, tx)
	if err != nil {
		return stored, err
	}
	art, err := export.Build(ctx, a.Typst, snap, countries, func(key string) ([]byte, error) { return a.Files.Read(ctx, key) }, dir)
	if err != nil {
		a.Log.Error("export failed", "claim", snap.Claim.ID, "err", err)
		return stored, &Error{Status: 500, Code: "export.failed", Message: "the export could not be generated; the claim is still a draft"}
	}
	stored.pdfSHA, stored.summarySHA, stored.zipSHA = art.PDFSHA, art.SummarySHA, art.ZipSHA
	if stored.pdfKey, err = a.Files.PutFile(ctx, "exports", ".pdf", art.PDFPath, art.PDFSHA); err != nil {
		return stored, err
	}
	if stored.summaryKey, err = a.Files.PutFile(ctx, "exports", ".pdf", art.SummaryPath, art.SummarySHA); err != nil {
		return stored, err
	}
	stored.zipKey, err = a.Files.PutFile(ctx, "exports", ".zip", art.ZipPath, art.ZipSHA)
	return stored, err
}

// storeVersion records the submitted version and locks the claim.
func (a *App) storeVersion(ctx context.Context, tx *sql.Tx, p *Preview, snap *export.Snapshot, files storedExport) error {
	snapJSON, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	id, version, now := p.Claim.ID, snap.Claim.Version, a.stamp()
	if _, err := tx.ExecContext(ctx, `UPDATE claim_versions SET superseded_at = ? WHERE claim_id = ? AND superseded_at IS NULL`, now, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO claim_versions(claim_id, version, snapshot_json, payout, pdf_key, pdf_sha256, summary_key, summary_sha256, zip_key, zip_sha256, submitted_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, version, string(snapJSON), p.Totals.Payout, files.pdfKey, files.pdfSHA, files.summaryKey, files.summarySHA, files.zipKey, files.zipSHA, now); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE claims SET status = 'submitted', current_version = ?, version = version + 1, updated_at = ? WHERE id = ? AND status = 'draft' AND current_version = ?`, version, now, id, p.Claim.CurrentVersion)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return ErrConflict
	}
	return nil
}

// freezeDays keeps the paid meal allowances so later trips cannot claim the
// same day again (C07).
func freezeDays(ctx context.Context, tx *sql.Tx, claimID int64, trips []PreviewTrip) error {
	for _, t := range trips {
		if _, err := tx.ExecContext(ctx, `DELETE FROM frozen_days WHERE trip_id = ?`, t.Trip.ID); err != nil {
			return err
		}
		for _, d := range t.Result.Days {
			if _, err := tx.ExecContext(ctx, `INSERT INTO frozen_days(trip_id, date, claim_id, cents) VALUES (?, ?, ?, ?)`, t.Trip.ID, d.Date.String(), claimID, d.Payable); err != nil {
				return err
			}
		}
	}
	return nil
}

// VersionFile returns the stored bytes of a submitted version's full PDF
// ("pdf"), summary PDF without receipt pages ("summary") or ZIP ("zip").
func (a *App) VersionFile(ctx context.Context, u *User, id int64, version int, kind string) ([]byte, string, error) {
	var pdfKey, summaryKey, zipKey, number string
	err := a.DB.QueryRowContext(ctx, `SELECT v.pdf_key, v.summary_key, v.zip_key, coalesce(c.number, '') FROM claim_versions v JOIN claims c ON c.id = v.claim_id WHERE c.id = ? AND c.user_id = ? AND v.version = ?`, id, u.ID, version).Scan(&pdfKey, &summaryKey, &zipKey, &number)
	if err != nil {
		return nil, "", notFound(err)
	}
	base := fmt.Sprintf("%s-v%d", number, version)
	key, name := pdfKey, base+".pdf"
	switch kind {
	case "summary":
		key, name = summaryKey, base+"-summary.pdf"
	case "zip":
		key, name = zipKey, base+".zip"
	}
	if key == "" {
		return nil, "", ErrNotFound
	}
	b, err := a.Files.Read(ctx, key)
	return b, name, err
}

// recoverSubmissions clears staging left by an interrupted submission and
// removes export files that no committed version references (A23).
func (a *App) recoverSubmissions(ctx context.Context) error {
	if err := a.Files.ClearStaging(""); err != nil {
		return err
	}
	if _, err := a.Files.Staging(""); err != nil {
		return err
	}
	keys, err := queryAll(ctx, a.DB, func(rows *sql.Rows) (keys [3]string, err error) {
		err = rows.Scan(&keys[0], &keys[1], &keys[2])
		return keys, err
	}, `SELECT pdf_key, summary_key, zip_key FROM claim_versions`)
	if err != nil {
		return err
	}
	referenced := map[string]bool{}
	for _, k := range keys {
		for _, key := range k {
			referenced[key] = key != ""
		}
	}
	return a.Files.Sweep("exports", referenced, a.Log)
}
