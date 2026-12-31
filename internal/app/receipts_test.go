package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// typstPDF compiles a document with the given number of pages.
func typstPDF(t *testing.T, pages int, extraArgs ...string) []byte {
	t.Helper()
	dir := t.TempDir()
	src := fmt.Sprintf("#for i in range(%d) { [Beleg Seite #(i + 1)]; if i < %d { pagebreak() } }", pages, pages-1)
	if err := os.WriteFile(filepath.Join(dir, "doc.typ"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "doc.pdf")
	args := append([]string{"compile", "--root", dir}, extraArgs...)
	args = append(args, filepath.Join(dir, "doc.typ"), out)
	if b, err := exec.Command(typstBin(t), args...).CombinedOutput(); err != nil {
		t.Fatalf("typst: %v\n%s", err, b)
	}
	return must(os.ReadFile(out))
}

func code(err error) string {
	if e, ok := errors.AsType[*Error](err); ok {
		return e.Code
	}
	return ""
}

// TestA21UploadLimits covers multipage PDFs and the rejections a user can
// hit: size, pages, pixels, encryption and unreadable content.
func TestA21UploadLimits(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	u := newUser(t, a)

	r := must(a.Upload(ctx, u, "rechnung.pdf", typstPDF(t, 3), ""))
	if r.Pages != 3 {
		t.Fatalf("pages = %d, want 3", r.Pages)
	}

	png := syntheticReceipt(9)
	for _, c := range []struct {
		name  string
		data  []byte
		limit func(*Config)
		want  string
	}{
		{"too large", png, func(c *Config) { c.MaxUploadBytes = int64(len(png) - 1) }, "upload.too_large"},
		{"too many pages", typstPDF(t, 3), func(c *Config) { c.MaxPDFPages = 2 }, "upload.too_many_pages"},
		{"too many pixels", png, func(c *Config) { c.MaxPixels = 420*640 - 1 }, "upload.too_many_pixels"},
		{"encrypted", []byte("%PDF-1.7\n1 0 obj << /Encrypt 2 0 R >> endobj\n%%EOF\n"), nil, "upload.pdf_encrypted"},
		{"broken PDF", []byte("%PDF-1.7\nnot really a pdf\n%%EOF\n"), nil, "upload.pdf_invalid"},
		{"truncated PNG", png[:len(png)/2], nil, "upload.unreadable"},
		{"unsupported", []byte("GIF89a......"), nil, "upload.unsupported"},
	} {
		t.Run(c.name, func(t *testing.T) {
			saved := a.Cfg
			defer func() { a.Cfg = saved }()
			if c.limit != nil {
				c.limit(&a.Cfg)
			}
			_, err := a.Upload(ctx, u, "x", c.data, "")
			if got := code(err); got != c.want {
				t.Fatalf("error %v, want %s", err, c.want)
			}
		})
	}

	// A rejected upload leaves no file behind: only the accepted PDF and its
	// preview are stored.
	if n := len(storedFiles(t, a, "files")); n != 2 {
		t.Fatalf("stored files = %d, want 2 (one PDF, one preview)", n)
	}
}

func TestA21PreviewOfEveryPage(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	u := newUser(t, a)
	r := must(a.Upload(ctx, u, "rechnung.pdf", typstPDF(t, 3), ""))
	seen := map[string]bool{}
	for page := 1; page <= 3; page++ {
		f := must(a.ReceiptPreview(ctx, u, r.ID, page))
		if f.Mime != "image/png" || !bytes.HasPrefix(f.Data, []byte("\x89PNG")) {
			t.Fatalf("page %d is not a PNG", page)
		}
		seen[string(f.Data)] = true
	}
	if len(seen) != 3 {
		t.Errorf("%d different previews, want 3", len(seen))
	}
	for _, page := range []int{0, 4} {
		if _, err := a.ReceiptPreview(ctx, u, r.ID, page); !errors.Is(err, ErrNotFound) {
			t.Errorf("page %d: %v, want not found", page, err)
		}
	}
}

// TestA22PDFImagesCarryNoMetadata checks that a photo's EXIF data stays in
// the evidence ZIP and does not reach the claim PDF.
func TestA22PDFImagesCarryNoMetadata(t *testing.T) {
	a := newTestApp(t)
	ctx := context.Background()
	u := newUser(t, a)
	const camera = "SECRET-CAMERA-GPS"
	img := must(png.Decode(bytes.NewReader(syntheticReceipt(5))))
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	comment := append([]byte{0xFF, 0xFE, 0, byte(len(camera) + 2)}, camera...)
	original := bytes.Join([][]byte{buf.Bytes()[:2], comment, buf.Bytes()[2:]}, nil)
	r := must(a.Upload(ctx, u, "foto.jpg", original, ""))
	r = must(a.ConfirmReceipt(ctx, u, r.ID))
	must(a.CreateExpense(ctx, u, ExpenseInput{Date: "2026-06-10", CostType: "tools_equipment", Payer: "user", Supplier: "Werkzeug", Currency: "EUR", GrossMinor: 2390, VATUnknown: true, ReceiptIDs: []int64{r.ID}}))
	c := must(a.CreateClaim(ctx, u, ClaimInput{PeriodStart: "2026-06-01", PeriodEnd: "2026-06-30"}))
	claim, _ := submit(t, a, u, c.ID)

	pdf, _ := must2(a.VersionFile(ctx, u, claim.ID, 1, "pdf"))
	if bytes.Contains(pdf, []byte(camera)) {
		t.Error("the claim PDF contains the photo's metadata")
	}
	archive, _ := must2(a.VersionFile(ctx, u, claim.ID, 1, "zip"))
	if !bytes.Equal(unzip(t, archive)["evidence/"+r.Number+".jpg"], original) {
		t.Error("the ZIP must hold the unchanged original")
	}
}

func minimalPDF(headerVersion, catalogVersion string) []byte {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "%%PDF-%s\n", headerVersion)
	var offsets []int
	writeObj := func(id int, body string) {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", id, body)
	}
	ver := ""
	if catalogVersion != "" {
		ver = " /Version /" + catalogVersion
	}
	writeObj(1, fmt.Sprintf("<< /Type /Catalog%s /Pages 2 0 R >>", ver))
	writeObj(2, "<< /Type /Pages /Kids [3 0 R] /Count 1 >>")
	writeObj(3, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Resources << >> >>")
	xref := buf.Len()
	buf.WriteString("xref\n0 4\n0000000000 65535 f \n")
	for _, off := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size 4 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", xref)
	return buf.Bytes()
}

func TestSubmitClaimWithPDFVersions(t *testing.T) {
	type pdfInput struct {
		data  []byte
		pages int
	}
	cases := []struct {
		name           string
		pdfs           func(*testing.T) []pdfInput
		wantFullHeader string
	}{
		{"pdf 1.7 stays 1.7", func(t *testing.T) []pdfInput {
			return []pdfInput{{typstPDF(t, 2), 2}}
		}, "%PDF-1.7"},
		{"pdf 2.0 header", func(t *testing.T) []pdfInput {
			return []pdfInput{{typstPDF(t, 2, "--pdf-standard", "2.0"), 2}}
		}, "%PDF-2.0"},
		{"pdf 1.7 header with 2.0 catalog", func(*testing.T) []pdfInput {
			return []pdfInput{{minimalPDF("1.7", "2.0"), 1}}
		}, "%PDF-2.0"},
		{"mixed 1.7 and 2.0", func(t *testing.T) []pdfInput {
			return []pdfInput{{typstPDF(t, 1), 1}, {typstPDF(t, 2, "--pdf-standard", "2.0"), 2}}
		}, "%PDF-2.0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := newTestApp(t)
			ctx := context.Background()
			u := newUser(t, a)
			inputs := tc.pdfs(t)
			var receiptIDs []int64
			originals := map[string][]byte{}
			wantPages := 0
			for i, in := range inputs {
				r := must(a.Upload(ctx, u, fmt.Sprintf("rechnung-%d.pdf", i+1), in.data, ""))
				if r.Pages != in.pages {
					t.Fatalf("receipt %d pages = %d, want %d", i+1, r.Pages, in.pages)
				}
				r = must(a.ConfirmReceipt(ctx, u, r.ID))
				receiptIDs = append(receiptIDs, r.ID)
				originals[r.Number] = in.data
				wantPages += in.pages
			}
			must(a.CreateExpense(ctx, u, ExpenseInput{Date: "2026-06-10", CostType: "tools_equipment", Payer: "user", Supplier: "Werkzeug", Currency: "EUR", GrossMinor: 2390, VATUnknown: true, ReceiptIDs: receiptIDs}))
			c := must(a.CreateClaim(ctx, u, ClaimInput{PeriodStart: "2026-06-01", PeriodEnd: "2026-06-30"}))
			claim, _ := submit(t, a, u, c.ID)

			full, _ := must2(a.VersionFile(ctx, u, claim.ID, 1, "pdf"))
			summary, _ := must2(a.VersionFile(ctx, u, claim.ID, 1, "summary"))
			if !bytes.HasPrefix(full, []byte(tc.wantFullHeader)) {
				t.Errorf("full PDF header = %q, want prefix %q", full[:min(8, len(full))], tc.wantFullHeader)
			}
			if !bytes.HasPrefix(summary, []byte("%PDF-1.7")) {
				t.Errorf("summary PDF header = %q, want %%PDF-1.7", summary[:min(8, len(summary))])
			}
			fullPages := must(a.Typst.PDFInfo(ctx, full))
			summaryPages := must(a.Typst.PDFInfo(ctx, summary))
			if fullPages != summaryPages+wantPages {
				t.Errorf("pages: full %d, summary %d, receipts %d", fullPages, summaryPages, wantPages)
			}
			archive, _ := must2(a.VersionFile(ctx, u, claim.ID, 1, "zip"))
			files := unzip(t, archive)
			for num, orig := range originals {
				if !bytes.Equal(files["evidence/"+num+".pdf"], orig) {
					t.Errorf("ZIP entry evidence/%s.pdf differs from original", num)
				}
			}
		})
	}
}
