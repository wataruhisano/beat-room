package main

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/google/uuid"
)

// testStore は本物の倉庫（localとCIではSeaweedFS）のtest用bucketへつなぐ。
// TEST_S3_ENDPOINTがなければ、そのtestはskipする（TEST_DATABASE_URLと同じ考え方）
func testStore(t *testing.T) *s3Store {
	t.Helper()
	if os.Getenv("TEST_S3_ENDPOINT") == "" {
		t.Skip("TEST_S3_ENDPOINT is not set; skipping storage test")
	}
	cfg, err := s3ConfigFromEnv("TEST_S3_")
	if err != nil {
		t.Fatal(err)
	}
	store := newS3Store(cfg)
	if err := store.ensureBucket(context.Background()); err != nil {
		t.Fatal(err)
	}
	return store
}

func TestS3StorePutGetDelete(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	key := "test/" + uuid.NewString() + ".mp3"
	data := []byte("not really an mp3")

	if err := store.put(ctx, key, data, "audio/mpeg"); err != nil {
		t.Fatal(err)
	}

	got, err := store.get(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(data) {
		t.Errorf("get = %q, want %q", got, data)
	}

	if err := store.delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if _, err := store.get(ctx, key); !errors.Is(err, errNotFound) {
		t.Errorf("get after delete: err = %v, want errNotFound", err)
	}
}

func TestS3ConfigFromEnv(t *testing.T) {
	t.Setenv("X_ENDPOINT", "http://127.0.0.1:8333")
	t.Setenv("X_BUCKET", "beatroom")
	t.Setenv("X_ACCESS_KEY_ID", "id")
	t.Setenv("X_SECRET_ACCESS_KEY", "secret")
	t.Setenv("X_USE_PATH_STYLE", "true")

	cfg, err := s3ConfigFromEnv("X_")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Region != "auto" || !cfg.UsePathStyle || cfg.Bucket != "beatroom" {
		t.Errorf("cfg = %+v", cfg)
	}

	t.Setenv("X_BUCKET", "")
	if _, err := s3ConfigFromEnv("X_"); err == nil {
		t.Error("missing bucket: want error")
	}
}
