package app

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
)

// VerifyReport summarizes an integrity check of stored evidence and exports.
type VerifyReport struct {
	Receipts int      `json:"receipts"`
	Exports  int      `json:"exports"`
	Problems []string `json:"problems"`
}

// Verify recomputes the SHA-256 of every stored receipt original and every
// published export and compares it with the database (backup/restore check).
func (a *App) Verify(ctx context.Context) (*VerifyReport, error) {
	r := &VerifyReport{Problems: []string{}}
	type item struct{ label, key, sum string }
	items, err := queryAll(ctx, a.DB, func(rows *sql.Rows) (it item, err error) {
		err = rows.Scan(&it.label, &it.key, &it.sum)
		return it, err
	}, `SELECT coalesce(number, 'upload #' || id), storage_key, sha256 FROM receipts WHERE kind = 'file'`)
	if err != nil {
		return nil, err
	}
	r.Receipts = len(items)
	versions, err := queryAll(ctx, a.DB, func(rows *sql.Rows) ([]item, error) {
		var number string
		var version int
		var pdf, summary, zip item
		err := rows.Scan(&number, &version, &pdf.key, &pdf.sum, &summary.key, &summary.sum, &zip.key, &zip.sum)
		pdf.label, zip.label = fmt.Sprintf("%s v%d PDF", number, version), fmt.Sprintf("%s v%d ZIP", number, version)
		summary.label = fmt.Sprintf("%s v%d summary PDF", number, version)
		if summary.key == "" {
			return []item{pdf, zip}, err
		}
		return []item{pdf, summary, zip}, err
	}, `SELECT coalesce(c.number, ''), v.version, v.pdf_key, v.pdf_sha256, v.summary_key, v.summary_sha256, v.zip_key, v.zip_sha256 FROM claim_versions v JOIN claims c ON c.id = v.claim_id`)
	if err != nil {
		return nil, err
	}
	exports := slices.Concat(versions...)
	r.Exports = len(exports)
	items = append(items, exports...)
	for _, it := range items {
		sum, err := a.Files.SHA256(ctx, it.key)
		switch {
		case err != nil:
			r.Problems = append(r.Problems, fmt.Sprintf("%s: %v", it.label, err))
		case sum != it.sum:
			r.Problems = append(r.Problems, fmt.Sprintf("%s: checksum mismatch", it.label))
		}
	}
	return r, nil
}
