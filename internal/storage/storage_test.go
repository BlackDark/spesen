package storage_test

import (
	"bytes"
	"crypto/rand"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/blackdark/spesen/internal/storage"
	"github.com/blackdark/spesen/internal/storage/storagetest"
)

func tempFile(t *testing.T, content []byte) *os.File {
	t.Helper()
	p := filepath.Join(t.TempDir(), "src")
	if err := os.WriteFile(p, content, 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

func read(t *testing.T, s storage.Store, key string) []byte {
	t.Helper()
	r, err := s.Open(t.Context(), key)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestStoreContract runs the same expectations against every store.
func TestStoreContract(t *testing.T) {
	for name, open := range map[string]func(*testing.T) storage.Store{
		"local": func(t *testing.T) storage.Store { return storage.Local{Root: t.TempDir()} },
		"s3":    storagetest.S3,
	} {
		t.Run(name, func(t *testing.T) {
			s := open(t)
			newKey := func() string { return "files/ab/" + rand.Text() + ".png" }

			t.Run("keeps bytes", func(t *testing.T) {
				large := make([]byte, 20<<20) // above the 16 MiB part size of multipart uploads
				_, _ = rand.Read(large)
				for _, content := range [][]byte{{}, []byte("receipt"), large} {
					key := newKey()
					if err := s.Create(t.Context(), key, tempFile(t, content)); err != nil {
						t.Fatal(err)
					}
					if !bytes.Equal(read(t, s, key), content) {
						t.Errorf("content of %d bytes changed", len(content))
					}
				}
			})
			t.Run("never replaces", func(t *testing.T) {
				key := newKey()
				if err := s.Create(t.Context(), key, tempFile(t, []byte("first"))); err != nil {
					t.Fatal(err)
				}
				if err := s.Create(t.Context(), key, tempFile(t, []byte("second"))); !errors.Is(err, storage.ErrExists) {
					t.Errorf("second create: %v", err)
				}
				if got := read(t, s, key); string(got) != "first" {
					t.Errorf("content = %q", got)
				}
			})
			t.Run("concurrent creates have one winner", func(t *testing.T) {
				key := newKey()
				errs := make([]error, 4)
				files := make([]*os.File, len(errs))
				for i := range files {
					files[i] = tempFile(t, []byte{byte('a' + i)})
				}
				var wg sync.WaitGroup
				for i := range errs {
					wg.Go(func() { errs[i] = s.Create(t.Context(), key, files[i]) })
				}
				wg.Wait()
				winner := -1
				for i, err := range errs {
					switch {
					case err == nil && winner < 0:
						winner = i
					case err == nil:
						t.Errorf("creates %d and %d both succeeded", winner, i)
					}
				}
				if winner < 0 {
					t.Fatalf("no create succeeded: %v", errs)
				}
				if got := read(t, s, key); string(got) != string(rune('a'+winner)) {
					t.Errorf("content = %q, winner %d", got, winner)
				}
			})
			t.Run("missing objects", func(t *testing.T) {
				key := newKey()
				if _, err := s.Open(t.Context(), key); !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("open: %v", err)
				}
				if err := s.Remove(t.Context(), key); err != nil {
					t.Errorf("remove: %v", err)
				}
			})
			t.Run("remove", func(t *testing.T) {
				key := newKey()
				if err := s.Create(t.Context(), key, tempFile(t, []byte("x"))); err != nil {
					t.Fatal(err)
				}
				if err := s.Remove(t.Context(), key); err != nil {
					t.Fatal(err)
				}
				if _, err := s.Open(t.Context(), key); !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("open after remove: %v", err)
				}
			})
		})
	}
}

func TestS3StartupFailsWithoutBucket(t *testing.T) {
	cfg := storagetest.S3Config(t)
	cfg.Bucket = "spesen-missing"
	if _, err := storage.NewS3(t.Context(), cfg); err == nil {
		t.Error("missing bucket accepted")
	}
	cfg = storagetest.S3Config(t)
	cfg.SecretKey = "wrong-secret"
	if _, err := storage.NewS3(t.Context(), cfg); err == nil {
		t.Error("wrong credentials accepted")
	}
}
