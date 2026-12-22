package doctor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultToolSpecsCount(t *testing.T) {
	specs := DefaultToolSpecs()
	if len(specs) != 15 {
		t.Fatalf("got %d tool specs, want 15", len(specs))
	}
}

func TestClassifyToolSource(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"", "missing"},
		{"/home/user/.local/share/mise/shims/node", "mise"},
		{"/home/user/.local/share/mise/installs/go/1.27.5/bin/go", "mise"},
		{"/home/user/.cargo/bin/rustc", "cargo"},
		{"/home/user/.local/bin/uv", "local"},
		{"/usr/bin/git", "system"},
	}
	for _, tc := range tests {
		if got := ClassifyToolSource(tc.path); got != tc.want {
			t.Errorf("ClassifyToolSource(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestExtractVersion(t *testing.T) {
	tests := []struct {
		raw  string
		want string
	}{
		{"git version 2.47.1", "2.47.1"},
		{"go version go1.27.5 linux/amd64", "1.27.5"},
		{"v22.14.0", "22.14.0"},
		{"rustc 1.85.0 (4d91de4e4 2025-02-17)", "1.85.0"},
		{"Python 3.15.3", "3.15.3"},
		{"NVIM v0.10.4\nBuild type: Release", "0.10.4"},
		{"tmux 3.5a", "3.5a"},
		{"", ""},
	}
	for _, tc := range tests {
		if got := ExtractVersion(tc.raw); got != tc.want {
			t.Errorf("ExtractVersion(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestFindExecutablePathsAndSymlinkDedup(t *testing.T) {
	tmp := t.TempDir()
	dir1 := filepath.Join(tmp, "bin1")
	dir2 := filepath.Join(tmp, "bin2")
	dir1Link := filepath.Join(tmp, "bin1-link")
	if err := os.MkdirAll(dir1, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir2, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dir1, dir1Link); err != nil {
		t.Fatal(err)
	}

	tool1 := filepath.Join(dir1, "mytool")
	tool2 := filepath.Join(dir2, "mytool")
	if err := os.WriteFile(tool1, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tool2, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	pathEnv := strings.Join([]string{dir1, dir1Link, dir2}, string(filepath.ListSeparator))
	found := FindExecutablePaths("mytool", pathEnv)
	if len(found) != 2 {
		t.Fatalf("expected 2 unique paths (symlinked dir deduplicated), got %v", found)
	}
	if found[0] != tool1 || found[1] != tool2 {
		t.Fatalf("unexpected order: %v", found)
	}
}

func TestRedactText(t *testing.T) {
	in := "found at /home/alice/.ssh/id_ed25519 for alice <alice@example.com>"
	got := RedactText(in, "alice", "alice@example.com")
	if strings.Contains(got, "alice") || strings.Contains(got, "example.com") {
		t.Fatalf("redaction leaked sensitive value: %q", got)
	}
	if !strings.Contains(got, "/home/user/.ssh/id_ed25519") || !strings.Contains(got, "[redacted]") {
		t.Fatalf("unexpected redacted output: %q", got)
	}
}

func TestComputeSummary(t *testing.T) {
	tools := []ToolInfo{
		{Name: "git", Installed: true},
		{Name: "node", Installed: true, Shadowed: true},
		{Name: "podman", Installed: false},
	}
	checks := []DoctorCheck{
		{ID: "a", Status: "pass"},
		{ID: "b", Status: "warn"},
		{ID: "c", Status: "fail"},
	}
	sum := ComputeSummary(tools, checks, 4)
	if sum.ToolsTotal != 3 || sum.ToolsInstalled != 2 || sum.ToolsMissing != 1 || sum.ToolsShadowed != 1 {
		t.Fatalf("unexpected tool counts: %+v", sum)
	}
	if sum.ChecksPass != 1 || sum.ChecksWarn != 1 || sum.ChecksFail != 1 || sum.PortsListening != 4 {
		t.Fatalf("unexpected check/port counts: %+v", sum)
	}
	if sum.HealthScore < 0 || sum.HealthScore > 100 {
		t.Fatalf("health score out of bounds: %d", sum.HealthScore)
	}
	// Deterministic expectation: (1.6/3)*70 + (2/3)*30 - 2 = 37.333 + 20 - 2 = 55.333 -> 55
	if sum.HealthScore != 55 {
		t.Fatalf("got health score %d, want 55", sum.HealthScore)
	}
}

func TestRunDoctorRedactedSchema(t *testing.T) {
	snap := RunDoctor(Options{
		Redact:       true,
		IncludePorts: false,
		GeneratedAt:  "2026-12-21T12:00:00Z",
	})
	if snap.Schema != "serixenv/v1" {
		t.Fatalf("got schema %q, want serixenv/v1", snap.Schema)
	}
	if snap.Version != "2.0.0" {
		t.Fatalf("got version %q, want 2.0.0", snap.Version)
	}
	if snap.GeneratedAt != "2026-12-21T12:00:00Z" {
		t.Fatalf("unexpected generated_at: %q", snap.GeneratedAt)
	}
	if !snap.Redacted || (snap.System.Hostname != "wsl-host" && snap.System.Hostname != "linux-host") || snap.System.User != "user" {
		t.Fatalf("redaction fields invalid: redacted=%v host=%q user=%q", snap.Redacted, snap.System.Hostname, snap.System.User)
	}
	if snap.Ports == nil {
		t.Fatal("expected non-nil Ports slice")
	}

	rawUser := detectRealUser()
	raw, err := json.Marshal(snap)
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}
	if rawUser != "" && rawUser != "user" {
		if strings.Contains(string(raw), "/home/"+rawUser) {
			t.Fatalf("redacted snapshot leaked /home/%s", rawUser)
		}
	}
}

func TestClassifyToolSourceAndBreakdownV2(t *testing.T) {
	cases := map[string]string{
		"/opt/homebrew/bin/go":                                       "homebrew",
		`C:\Users\alice\scoop\shims\node.exe`:                        "scoop",
		`C:\Users\alice\AppData\Local\Microsoft\WinGet\Links\rg.exe`: "winget",
		`C:\ProgramData\chocolatey\bin\make.exe`:                     "choco",
	}
	for p, want := range cases {
		if got := ClassifyToolSource(p); got != want {
			t.Errorf("ClassifyToolSource(%q) = %q, want %q", p, got, want)
		}
	}

	hb := ComputeHealthBreakdown(
		[]ToolInfo{{Name: "git", Installed: true, Required: true}},
		[]DoctorCheck{{ID: "os", Category: "system", Status: "pass"}},
		nil,
		nil,
		nil,
	)
	if hb.Grade != "A" || hb.Total != 100 {
		t.Fatalf("expected grade A / 100, got %+v", hb)
	}
}
