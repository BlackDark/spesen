package app

import "context"

// File is the content of a stored or rendered file.
type File struct {
	Data []byte
	Mime string
	Name string
}

// ReceiptFile returns an owned receipt's original bytes.
func (a *App) ReceiptFile(ctx context.Context, u *User, id int64) (*File, error) {
	var key string
	f := &File{}
	err := a.DB.QueryRowContext(ctx, `SELECT storage_key, mime, filename FROM receipts WHERE id = ? AND user_id = ? AND kind = 'file'`, id, u.ID).Scan(&key, &f.Mime, &f.Name)
	if err != nil {
		return nil, notFound(err)
	}
	f.Data, err = a.Files.Read(ctx, key)
	return f, err
}

// ReceiptPreview returns a page of an owned receipt as PNG. The first page is
// stored at upload; further PDF pages are rendered on request.
func (a *App) ReceiptPreview(ctx context.Context, u *User, id int64, page int) (*File, error) {
	var key, previewKey, mime string
	var pages int
	f := &File{Mime: "image/png"}
	err := a.DB.QueryRowContext(ctx, `SELECT storage_key, preview_key, mime, filename, pages FROM receipts WHERE id = ? AND user_id = ? AND kind = 'file'`, id, u.ID).Scan(&key, &previewKey, &mime, &f.Name, &pages)
	if err != nil {
		return nil, notFound(err)
	}
	if previewKey == "" || page < 1 || page > pages {
		return nil, ErrNotFound
	}
	if page == 1 {
		f.Data, err = a.Files.Read(ctx, previewKey)
		return f, err
	}
	original, err := a.Files.Read(ctx, key)
	if err != nil {
		return nil, err
	}
	select {
	case a.previewSlots <- struct{}{}:
		defer func() { <-a.previewSlots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	f.Data, err = a.Typst.Preview(ctx, original, extensionOf(mime), page, previewWidth)
	return f, err
}
