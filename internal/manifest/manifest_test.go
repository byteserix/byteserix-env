package manifest

import (
	"testing"

	"github.com/byteserix/byteserix-env/internal/doctor"
	"github.com/byteserix/byteserix-env/internal/sysinfo"
)

func TestCompareSemver(t *testing.T) {
	tests := []struct {
		actual string
		min    string
		want   int
	}{
		{"go1.27.5", "1.24.0", 1},
		{"v22.14.0", "22.14", 0},
		{"3.15.3", "3.15.4", -1},
		{"1.0.0-alpha.1", "1.0.0", -1},
		{"1.0.0", "1.0.0-rc.1", 1},
		{"2.47", "2.47.0", 0},
		{"10.0.0", "9.99.99", 1},
	}
	for _, tc := range tests {
		if got := CompareSemver(tc.actual, tc.min); got != tc.want {
			t.Errorf("CompareSemver(%q, %q) = %d, want %d", tc.actual, tc.min, got, tc.want)
		}
	}
}

func TestDefaultManifest(t *testing.T) {
	snap := doctor.SerixSnapshot{
		System: sysinfo.SystemInfo{OSID: "fedora"},
		Tools: []doctor.ToolInfo{
			{Name: "git", Installed: true, Version: "2.47.1", Required: true},
			{Name: "podman", Installed: false, Required: false},
			{Name: "go", Installed: false, Required: true},
		},
	}
	m := DefaultManifest(snap)
	if m.Schema != ManifestSchema || m.Name != "fedora-dev-baseline" {
		t.Fatalf("unexpected manifest header: %+v", m)
	}
	if len(m.Tools) != 2 {
		t.Fatalf("expected 2 tools (installed + required), got %+v", m.Tools)
	}
}

func TestCheckManifest(t *testing.T) {
	snap := doctor.SerixSnapshot{
		Tools: []doctor.ToolInfo{
			{Name: "git", Installed: true, Version: "2.47.1", Required: true},
			{Name: "go", Installed: true, Version: "1.23.0", Required: true},
			{Name: "nvim", Installed: true, Version: "", Required: false},
		},
	}
	m := Manifest{
		Schema: ManifestSchema,
		Name:   "test",
		Tools: []ToolRequirement{
			{Name: "git", MinVersion: "2.40.0", Required: true},
			{Name: "go", MinVersion: "1.24.0", Required: true},
			{Name: "nvim", MinVersion: "0.10.0", Required: false},
			{Name: "podman", Required: false},
		},
	}
	results, passed := CheckManifest(m, snap)
	if passed {
		t.Fatal("expected passed=false because required go is below minimum")
	}
	if len(results) != 4 {
		t.Fatalf("got %d results, want 4", len(results))
	}
	if results[0].Status != "pass" || results[1].Status != "fail" || results[2].Status != "warn" || results[3].Status != "warn" {
		t.Fatalf("unexpected statuses: %+v", results)
	}

	// Optional-only failures should still return passed=true.
	opt := Manifest{
		Schema: ManifestSchema,
		Name:   "optional-only",
		Tools: []ToolRequirement{
			{Name: "git", MinVersion: "2.40.0", Required: true},
			{Name: "podman", Required: false},
		},
	}
	_, passed = CheckManifest(opt, snap)
	if !passed {
		t.Fatal("expected passed=true when only optional tools are missing")
	}
}
