package main

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestAcquireLockContextCancel(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "job.lock")
	first, err := acquireLock(context.Background(), path, 0)
	if err != nil {
		t.Fatalf("first acquireLock returned error: %v", err)
	}
	defer first.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	_, err = acquireLock(ctx, path, time.Second)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("acquireLock error = %v, want context deadline exceeded", err)
	}
}
