package tui

import (
	"os"
	"strings"
	"testing"

	"github.com/byteserix/byteserix-env/internal/doctor"
	"github.com/byteserix/byteserix-env/internal/ports"
	"github.com/byteserix/byteserix-env/internal/sysinfo"
)

func sampleSnapshot() doctor.SerixSnapshot {
	return doctor.SerixSnapshot{
		Schema:      doctor.SchemaVersion,
		Version:     doctor.DefaultVersion,
		GeneratedAt: "2026-12-21T13:00:00Z",
		Redacted:    false,
		System: sysinfo.SystemInfo{
			OSName:         "Fedora Linux 45",
			OSID:           "fedora",
			OSVersion:      "45",
			Kernel:         "6.6.87-microsoft-standard-WSL2",
			Arch:           "amd64",
			Hostname:       "dev-box",
			User:           "alice",
			CPUCount:       8,
			IsWSL:          true,
			WSLVersion:     "2",
			WSLDistro:      "FedoraLinux-45",
			SystemdEnabled: true,
			MntCMounted:    true,
			Shell:          "/bin/zsh",
			Memory: sysinfo.MemoryInfo{
				TotalMB:     16384,
				AvailableMB: 10240,
				UsedMB:      6144,
				UsedPercent: 38,
			},
			Disk: sysinfo.DiskInfo{
				Path:        "/",
				TotalGB:     250.0,
				AvailableGB: 180.5,
				UsedGB:      69.5,
				UsedPercent: 28,
			},
		},
		Summary: doctor.SnapshotSummary{
			HealthScore:    92,
			ToolsTotal:     2,
			ToolsInstalled: 2,
			ToolsMissing:   0,
			ToolsShadowed:  1,
			ChecksPass:     2,
			ChecksWarn:     1,
			ChecksFail:     0,
			PortsListening: 2,
		},
		Tools: []doctor.ToolInfo{
			{
				Name:      "go",
				Category:  "runtime",
				Installed: true,
				Version:   "1.24.0",
				Path:      "/usr/local/go/bin/go",
				Source:    "system",
				Required:  true,
			},
			{
				Name:        "node",
				Category:    "runtime",
				Installed:   true,
				Version:     "22.12.0",
				Path:        "/home/alice/.local/share/mise/shims/node",
				Source:      "mise",
				Shadowed:    true,
				ShadowPaths: []string{"/usr/bin/node"},
				Required:    true,
			},
		},
		Checks: []doctor.DoctorCheck{
			{ID: "os-wsl", Category: "system", Label: "OS / WSL2 Environment", Status: "pass", Detail: "Fedora Linux 45 (WSL2)"},
			{ID: "path-shadowing", Category: "toolchain", Label: "PATH Shadowing", Status: "warn", Detail: "1 shadowed tool(s): node", Hint: "Review PATH order."},
			{ID: "disk-headroom", Category: "resources", Label: "Disk Headroom (/)", Status: "fail", Detail: "1.0 GiB free"},
		},
		Ports: []ports.PortEntry{
			{Protocol: "tcp", LocalIP: "127.0.0.1", Port: 3000, PID: 4242, Process: "next-server"},
			{Protocol: "tcp6", LocalIP: "::1", Port: 5432, PID: 1111, Process: "postgres"},
		},
	}
}

func TestRenderFrameAllTabs(t *testing.T) {
	snap := sampleSnapshot()

	t.Run("Doctor", func(t *testing.T) {
		out := RenderFrame(snap, TabDoctor, 100)
		for _, want := range []string{
			"SERIXENV",
			"[1] Doctor",
			"[2] Ports",
			"[3] Resources",
			"[4] Snapshot JSON",
			"92/100",
			"OS / WSL2 Environment",
			"PATH Shadowing",
			"Review PATH order.",
			"[PASS]",
			"[WARN]",
			"[FAIL]",
			"node",
			"[shadowed]",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("doctor tab missing %q", want)
			}
		}
	})

	t.Run("Ports", func(t *testing.T) {
		out := RenderFrame(snap, TabPorts, 100)
		for _, want := range []string{"LISTENING PORTS", "2 sockets", "tcp", "127.0.0.1", "3000", "4242", "next-server", "5432", "postgres"} {
			if !strings.Contains(out, want) {
				t.Errorf("ports tab missing %q", want)
			}
		}
	})

	t.Run("PortsEmpty", func(t *testing.T) {
		empty := sampleSnapshot()
		empty.Ports = nil
		out := RenderFrame(empty, TabPorts, 80)
		if !strings.Contains(out, "No listening ports captured") {
			t.Errorf("expected empty ports message, got:\n%s", out)
		}
	})

	t.Run("Resources", func(t *testing.T) {
		out := RenderFrame(snap, TabResources, 100)
		for _, want := range []string{
			"SYSTEM PROFILE",
			"Fedora Linux 45",
			"6.6.87-microsoft-standard-WSL2",
			"8 cores",
			"WSL2",
			"MEMORY",
			"6144 MiB used / 16384 MiB total",
			"DISK (/)",
			"69.5 GiB used / 250.0 GiB total",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("resources tab missing %q", want)
			}
		}
	})

	t.Run("SnapshotJSON", func(t *testing.T) {
		out := RenderFrame(snap, TabSnapshot, 100)
		for _, want := range []string{"SNAPSHOT JSON", `"schema": "serixenv/v1"`, "more lines"} {
			if !strings.Contains(out, want) {
				t.Errorf("snapshot tab missing %q", want)
			}
		}
	})
}

func TestRenderFrameEdgeCases(t *testing.T) {
	snap := sampleSnapshot()
	snap.Redacted = true

	out := RenderFrame(snap, Tab(99), 0)
	if !strings.Contains(out, "[REDACTED]") {
		t.Errorf("expected [REDACTED] badge")
	}
	if !strings.Contains(out, "TOOLCHAIN") {
		t.Errorf("expected out-of-range tab to fall back to Doctor tab")
	}

	narrow := RenderFrame(snap, TabResources, 10)
	if !strings.Contains(narrow, "SYSTEM PROFILE") {
		t.Errorf("narrow width render failed")
	}
}

func TestRenderSummaryNoANSI(t *testing.T) {
	out := RenderSummary(sampleSnapshot())
	if strings.Contains(out, "\x1b[") {
		t.Errorf("RenderSummary must not emit ANSI escape sequences")
	}
	for _, want := range []string{"serixenv summary", "health 92/100", "Fedora Linux 45", "OS / WSL2 Environment"} {
		if !strings.Contains(out, want) {
			t.Errorf("summary missing %q", want)
		}
	}
}

func TestIsTerminalNonTTY(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	defer r.Close()
	defer w.Close()

	if isTerminal(r) {
		t.Errorf("expected pipe reader not to be reported as TTY")
	}
}
