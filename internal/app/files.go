package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"

	"github.com/blackdark/spesen/internal/storage"
)

// Files stores originals and exports under generated keys. Keys never come
// from user input, so paths cannot escape the store. Staging is always local.
type Files struct {
	staging string
	store   storage.Store
}

var keyPattern = regexp.MustCompile(`^(files|exports)/[0-9a-f]{2}/[0-9a-f]{32}(\.[a-z]{2,4})?$`)

// NewFiles prepares the directories in dataDir. Objects go to store, or to
// dataDir when it is nil.
func NewFiles(dataDir string, store storage.Store) (*Files, error) {
	areas := []string{"staging"}
	if store == nil {
		store = storage.Local{Root: dataDir}
		areas = append(areas, "files", "exports")
	}
	for _, d := range areas {
		if err := os.MkdirAll(filepath.Join(dataDir, d), 0o750); err != nil {
			return nil, err
		}
	}
	return &Files{staging: filepath.Join(dataDir, "staging"), store: store}, nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// newKey generates a storage key in area ("files" or "exports").
func newKey(area, ext string) string {
	id := randomHex(16)
	return fmt.Sprintf("%s/%s/%s%s", area, id[:2], id, ext)
}

func checkKey(key string) error {
	if !keyPattern.MatchString(key) {
		return errors.New("invalid storage key")
	}
	return nil
}

// Staging returns a fresh staging directory for one submission attempt.
func (f *Files) Staging(name string) (string, error) {
	dir := filepath.Join(f.staging, name)
	if err := os.RemoveAll(dir); err != nil {
		return "", err
	}
	return dir, os.MkdirAll(dir, 0o750)
}

// ClearStaging removes a staging directory.
func (f *Files) ClearStaging(name string) error {
	return os.RemoveAll(filepath.Join(f.staging, name))
}

// Put stores r under a new key; it returns the key, SHA-256 and size.
// It fails when more than limit bytes are supplied.
func (f *Files) Put(ctx context.Context, area, ext string, r io.Reader, limit int64) (key, sum string, size int64, err error) {
	tmp, err := os.CreateTemp(f.staging, "upload-*")
	if err != nil {
		return "", "", 0, err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(r, limit+1))
	if err != nil {
		return "", "", 0, err
	}
	if n > limit {
		return "", "", 0, Invalid("upload.too_large", "file exceeds the size limit")
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return "", "", 0, err
	}
	key = newKey(area, ext)
	if err := checkKey(key); err != nil {
		return "", "", 0, err
	}
	if err := f.store.Create(ctx, key, tmp); err != nil {
		return "", "", 0, err
	}
	return key, hex.EncodeToString(h.Sum(nil)), n, nil
}

// PutFile copies a finished staging file into storage and verifies its checksum.
func (f *Files) PutFile(ctx context.Context, area, ext, src, wantSHA string) (string, error) {
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	key, sum, _, err := f.Put(ctx, area, ext, in, 1<<40)
	if err != nil {
		return "", err
	}
	if wantSHA != "" && sum != wantSHA {
		f.Remove(ctx, key)
		return "", fmt.Errorf("checksum mismatch for %s", src)
	}
	return key, nil
}

// Open opens a stored file.
func (f *Files) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if err := checkKey(key); err != nil {
		return nil, err
	}
	return f.store.Open(ctx, key)
}

// Read returns a stored file's bytes.
func (f *Files) Read(ctx context.Context, key string) ([]byte, error) {
	r, err := f.Open(ctx, key)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

// Remove deletes a stored file (only used for unpublished artifacts). It runs
// even when the request was canceled.
func (f *Files) Remove(ctx context.Context, key string) {
	if checkKey(key) == nil {
		_ = f.store.Remove(context.WithoutCancel(ctx), key)
	}
}

// SHA256 computes a stored file's checksum.
func (f *Files) SHA256(ctx context.Context, key string) (string, error) {
	r, err := f.Open(ctx, key)
	if err != nil {
		return "", err
	}
	defer r.Close()
	h := sha256.New()
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Sweep deletes files in area that are not referenced (unpublished exports
// from an interrupted submission), where the store allows it.
func (f *Files) Sweep(area string, referenced map[string]bool, log interface{ Info(string, ...any) }) error {
	local, ok := f.store.(storage.Local)
	if !ok {
		return nil
	}
	removed, err := local.Sweep(area, referenced)
	for _, key := range removed {
		log.Info("removed unpublished export", "key", key)
	}
	return err
}
