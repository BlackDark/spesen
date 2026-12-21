package app

import (
	"context"
	"testing"

	"github.com/blackdark/spesen/internal/storage/storagetest"
)

// TestA22SubmissionInS3 submits a claim with its evidence in a bucket. A
// second installation with an empty database must leave those exports alone.
func TestA22SubmissionInS3(t *testing.T) {
	store := storagetest.S3(t)
	a := openTestApp(t, t.TempDir(), store)
	ctx := context.Background()
	u := newUser(t, a)
	must(a.CreateExpense(ctx, u, ExpenseInput{Date: "2026-05-04", CostType: "tools_equipment", Payer: "user", Supplier: "Werkzeug", Currency: "EUR", GrossMinor: 1999, VATUnknown: true, ReceiptIDs: []int64{receipt(t, a, u, "tools.png", 1)}}))
	claim, _ := submit(t, a, u, must(a.CreateClaim(ctx, u, ClaimInput{PeriodStart: "2026-05-01", PeriodEnd: "2026-05-31"})).ID)
	zip, _ := must2(a.VersionFile(ctx, u, claim.ID, 1, "zip"))
	checkZip(t, zip, 1)
	for _, area := range []string{"files", "exports", "staging"} {
		if f := storedFiles(t, a, area); len(f) != 0 {
			t.Errorf("local %s: %v", area, f)
		}
	}

	openTestApp(t, t.TempDir(), store)
	if rep := must(a.Verify(ctx)); len(rep.Problems) != 0 || rep.Receipts != 1 || rep.Exports != 3 { // full PDF, summary PDF and ZIP
		t.Errorf("verify: %+v", rep)
	}
}
