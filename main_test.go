package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseArgs(t *testing.T) {
	opt, err := parseArgs([]string{"--timeout", "2s", "/tmp/job.lock", "--", "./job.sh", "one"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if opt.lockPath != "/tmp/job.lock" {
		t.Fatalf("lockPath = %q, want /tmp/job.lock", opt.lockPath)
	}
	if opt.timeout != 2*time.Second {
		t.Fatalf("timeout = %v, want 2s", opt.timeout)
	}
	if len(opt.command) != 2 || opt.command[0] != "./job.sh" || opt.command[1] != "one" {
		t.Fatalf("command = %#v, want ./job.sh one", opt.command)
	}
}

func TestParseArgsNeedsSeparator(t *testing.T) {
	_, err := parseArgs([]string{"/tmp/job.lock", "./job.sh"})
	if err == nil {
		t.Fatal("expected error when separator is missing")
	}
}

func TestAcquireLockCreatesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "job.lock")
	lock, err := acquireLock(context.Background(), path, 0)
	if err != nil {
		t.Fatalf("acquireLock returned error: %v", err)
	}
	if err := lock.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("lock file was not created: %v", err)
	}
}

func TestAcquireLockTimeout(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "job.lock")
	first, err := acquireLock(context.Background(), path, 0)
	if err != nil {
		t.Fatalf("first acquireLock returned error: %v", err)
	}
	defer first.Close()

	start := time.Now()
	_, err = acquireLock(context.Background(), path, 60*time.Millisecond)
	if !errors.Is(err, errLockTimeout) {
		t.Fatalf("second acquireLock error = %v, want %v", err, errLockTimeout)
	}
	if time.Since(start) < 50*time.Millisecond {
		t.Fatalf("second acquireLock returned too early")
	}
}

func TestAcquireLockAfterRelease(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "job.lock")
	first, err := acquireLock(context.Background(), path, 0)
	if err != nil {
		t.Fatalf("first acquireLock returned error: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("first Close returned error: %v", err)
	}
	second, err := acquireLock(context.Background(), path, 50*time.Millisecond)
	if err != nil {
		t.Fatalf("second acquireLock returned error: %v", err)
	}
	if err := second.Close(); err != nil {
		t.Fatalf("second Close returned error: %v", err)
	}
}
