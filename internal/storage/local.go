package storage

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// Local stores objects as files below Root.
type Local struct {
	Root string
}

func (l Local) path(key string) string {
	return filepath.Join(l.Root, filepath.FromSlash(key))
}

// Create implements Store.
func (l Local) Create(_ context.Context, key string, src *os.File) error {
	p := l.path(key)
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return err
	}
	// Reserving the name first keeps the rename below from replacing an object.
	reserved, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if errors.Is(err, fs.ErrExist) {
		return ErrExists
	}
	if err != nil {
		return err
	}
	if err := errors.Join(reserved.Close(), writeAtomic(p, src)); err != nil {
		return errors.Join(err, os.Remove(p))
	}
	return nil
}

func writeAtomic(p string, src io.Reader) error {
	tmp, err := os.CreateTemp(filepath.Dir(p), ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = io.Copy(tmp, src)
	if err == nil {
		err = tmp.Sync()
	}
	if err := errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p)
}

// Open implements Store.
func (l Local) Open(_ context.Context, key string) (io.ReadCloser, error) {
	return os.Open(l.path(key))
}

// Remove implements Store.
func (l Local) Remove(_ context.Context, key string) error {
	if err := os.Remove(l.path(key)); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// Sweep deletes the objects in area that are not referenced and returns their
// keys. Only the local store offers it: its files share the volume with the
// database, whereas a bucket may be paired with a new or restored database
// that does not know the evidence in it.
func (l Local) Sweep(area string, referenced map[string]bool) (removed []string, err error) {
	err = filepath.WalkDir(filepath.Join(l.Root, area), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(l.Root, p)
		if err != nil {
			return err
		}
		key := filepath.ToSlash(rel)
		if referenced[key] {
			return nil
		}
		removed = append(removed, key)
		return os.Remove(p)
	})
	return removed, err
}
