package pathaudit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuditPathEmpty(t *testing.T) {
	res := AuditPath("   ", "linux", []string{"git"})
	if res.Healthy {
		t.Fatalf("expected empty PATH to be unhealthy")
	}
	if res.TotalEntries != 0 {
		t.Fatalf("expected 0 entries, got %d", res.TotalEntries)
	}
}

func TestAuditPathDetectsMissingDuplicateRelativeAndShadow(t *testing.T) {
	tmp := t.TempDir()
	dirA := filepath.Join(tmp, "binA")
	dirB := filepath.Join(tmp, "binB")
	missing := filepath.Join(tmp, "missing-dir")
	linkA := filepath.Join(tmp, "binA-link")

	if err := os.MkdirAll(dirA, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dirB, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dirA, linkA); err != nil {
		t.Fatal(err)
	}

	// Create duplicate executable `mytool` in both dirA and dirB
	toolA := filepath.Join(dirA, "mytool")
	toolB := filepath.Join(dirB, "mytool")
	if err := os.WriteFile(toolA, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(toolB, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	pathEnv := strings.Join([]string{dirA, linkA, missing, "./rel", dirB}, ":")
	res := AuditPath(pathEnv, "linux", []string{"mytool"})

	if res.Healthy {
		t.Fatalf("expected unhealthy result, got %+v", res)
	}
	if res.UniqueDirs != 2 {
		t.Fatalf("expected 2 unique dirs, got %d", res.UniqueDirs)
	}
	if len(res.MissingDirs) != 1 || res.MissingDirs[0] != missing {
		t.Fatalf("unexpected missing dirs: %+v", res.MissingDirs)
	}
	if len(res.DuplicateDirs) != 1 {
		t.Fatalf("expected 1 duplicate symlink dir, got %+v", res.DuplicateDirs)
	}
	if len(res.RelativeEntries) != 1 || res.RelativeEntries[0] != "./rel" {
		t.Fatalf("unexpected relative entries: %+v", res.RelativeEntries)
	}
	if len(res.Conflicts) != 1 || res.Conflicts[0].Tool != "mytool" {
		t.Fatalf("expected 1 shadow conflict for mytool, got %+v", res.Conflicts)
	}
	if res.Conflicts[0].ActivePath != toolA {
		t.Fatalf("expected active path %s, got %s", toolA, res.Conflicts[0].ActivePath)
	}
}
