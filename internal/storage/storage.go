// Package storage keeps immutable objects under generated keys, either in a
// local directory or in an S3-compatible bucket.
package storage

import (
	"context"
	"errors"
	"io"
	"os"
)

// ErrExists reports that Create found an object under the key.
var ErrExists = errors.New("object already exists")

// Store holds immutable objects. A missing object is reported as fs.ErrNotExist.
type Store interface {
	// Create stores the whole file src, or nothing. It never replaces an object.
	Create(ctx context.Context, key string, src *os.File) error
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	// Remove deletes an object; removing a missing one is not an error.
	Remove(ctx context.Context, key string) error
}
