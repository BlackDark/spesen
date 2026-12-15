// Package storagetest connects tests to the S3 server named by the
// environment. Tests skip without it; CI always provides one.
package storagetest

import (
	"net/url"
	"os"
	"testing"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/blackdark/spesen/internal/storage"
)

// S3Config returns the test server's configuration with an existing bucket.
func S3Config(t *testing.T) storage.S3Config {
	t.Helper()
	endpoint := os.Getenv("SPESEN_TEST_S3_ENDPOINT")
	if endpoint == "" {
		t.Skip("needs an S3 server; run `mise run test:s3`")
	}
	cfg := storage.S3Config{
		Endpoint: endpoint, Region: "us-east-1", Bucket: "spesen-test",
		AccessKey: os.Getenv("SPESEN_TEST_S3_ACCESS_KEY"), SecretKey: os.Getenv("SPESEN_TEST_S3_SECRET_KEY"),
	}
	u, err := url.Parse(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	client, err := minio.New(u.Host, &minio.Options{Creds: credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""), Secure: u.Scheme == "https"})
	if err != nil {
		t.Fatal(err)
	}
	exists, err := client.BucketExists(t.Context(), cfg.Bucket)
	if err != nil {
		t.Fatal(err)
	}
	if exists {
		return cfg
	}
	err = client.MakeBucket(t.Context(), cfg.Bucket, minio.MakeBucketOptions{Region: cfg.Region})
	// Another test package may have created it in the meantime.
	if code := minio.ToErrorResponse(err).Code; err != nil && code != "BucketAlreadyOwnedByYou" && code != "BucketAlreadyExists" {
		t.Fatal(err)
	}
	return cfg
}

// S3 opens the test bucket.
func S3(t *testing.T) storage.Store {
	t.Helper()
	s, err := storage.NewS3(t.Context(), S3Config(t))
	if err != nil {
		t.Fatal(err)
	}
	return s
}
