package app

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"image"
	_ "image/jpeg" // decode configs for pixel limits
	_ "image/png"
	"path/filepath"
	"strings"
)

const previewWidth = 600

// detect returns the MIME type of a supported file by its content, or "".
func detect(b []byte) string {
	switch {
	case bytes.HasPrefix(b, []byte{0xFF, 0xD8, 0xFF}):
		return "image/jpeg"
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case bytes.HasPrefix(b, []byte("%PDF-")):
		return "application/pdf"
	}
	return ""
}

// extensionOf returns the file extension of a supported MIME type.
func extensionOf(mime string) string {
	switch mime {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "application/pdf":
		return ".pdf"
	}
	return ""
}

// Upload stores an original receipt file in the user's inbox (P10).
func (a *App) Upload(ctx context.Context, u *User, filename string, data []byte, note string) (*Receipt, error) {
	return a.addReceipt(ctx, u, "upload", filename, data, note)
}

func (a *App) addReceipt(ctx context.Context, u *User, source, filename string, data []byte, note string) (*Receipt, error) {
	r, err := a.storeReceipt(ctx, u, source, filename, data, note)
	if err != nil {
		a.logRejection(ctx, u, source, filename, err)
	}
	return r, err
}

func (a *App) storeReceipt(ctx context.Context, u *User, source, filename string, data []byte, note string) (*Receipt, error) {
	if int64(len(data)) > a.Cfg.MaxUploadBytes {
		return nil, Invalid("upload.too_large", "file exceeds the size limit", "limitMb", fmt.Sprint(a.Cfg.MaxUploadBytes>>20))
	}
	mime := detect(data)
	if mime == "" {
		return nil, Invalid("upload.unsupported", "only JPEG, PNG and PDF files are supported")
	}
	ext := extensionOf(mime)
	pages := 1
	if mime == "application/pdf" {
		if bytes.Contains(data, []byte("/Encrypt")) {
			return nil, Invalid("upload.pdf_encrypted", "encrypted PDFs are not supported; please upload an unprotected copy")
		}
		n, err := a.Typst.PDFInfo(ctx, data)
		if err != nil {
			return nil, Invalid("upload.pdf_invalid", "the PDF could not be read")
		}
		if n > a.Cfg.MaxPDFPages {
			return nil, Invalid("upload.too_many_pages", "the PDF has too many pages", "limit", fmt.Sprint(a.Cfg.MaxPDFPages))
		}
		pages = n
	} else {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return nil, Invalid("upload.image_invalid", "the image could not be read")
		}
		if int64(cfg.Width)*int64(cfg.Height) > a.Cfg.MaxPixels {
			return nil, Invalid("upload.too_many_pixels", "the image resolution is too large")
		}
	}
	key, sum, size, err := a.Files.Put(ctx, "files", ext, bytes.NewReader(data), a.Cfg.MaxUploadBytes)
	if err != nil {
		return nil, err
	}
	// Rendering the preview also validates the whole file: Typst decodes it
	// exactly as the claim PDF will.
	png, err := a.Typst.Preview(ctx, data, ext, 1, previewWidth)
	if err != nil {
		a.Files.Remove(ctx, key)
		a.Log.Info("receipt rejected", "reason", "preview failed")
		return nil, Invalid("upload.unreadable", "the file could not be read; please upload a valid JPEG, PNG or PDF")
	}
	previewKey, _, _, err := a.Files.Put(ctx, "files", ".png", bytes.NewReader(png), 1<<26)
	if err != nil {
		a.Files.Remove(ctx, key)
		return nil, err
	}
	name := sanitizeName(filename, ext)
	reading := ""
	if a.Cfg.Reader != nil {
		reading = "pending"
	}
	var id int64
	err = a.tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO receipts(user_id, kind, status, sha256, filename, mime, size, pages, storage_key, preview_key, note, created_at, reading_state) VALUES (?, 'file', 'inbox', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			u.ID, sum, name, mime, size, pages, key, previewKey, note, a.stamp(), reading)
		if err != nil {
			return err
		}
		id, _ = res.LastInsertId()
		a.logImport(ctx, tx, u.ID, ImportLogEntry{Source: source, Outcome: "imported", Filename: name, ReceiptID: id})
		return a.audit(ctx, tx, u.ID, u.ID, "receipt", id, "upload", "", map[string]any{"sha256": sum, "size": size, "filename": name, "source": source})
	})
	if err != nil {
		a.Files.Remove(ctx, key)
		a.Files.Remove(ctx, previewKey)
		return nil, err
	}
	a.wakeReading()
	return a.GetReceipt(ctx, u, id)
}

const maxNameBytes = 120

func sanitizeName(name, ext string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`/\:*?"<>|`, r) {
			return '_'
		}
		return r
	}, name)
	if name == "" || name == "." {
		name = "beleg" + ext
	}
	if len(name) > maxNameBytes {
		end := filepath.Ext(name)
		if len(end) > 10 {
			end = ""
		}
		name = strings.ToValidUTF8(name[:maxNameBytes-len(end)], "") + end
	}
	return name
}
