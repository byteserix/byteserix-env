package report

import (
	"strings"
	"testing"

	"github.com/byteserix/byteserix-env/internal/doctor"
	"github.com/byteserix/byteserix-env/internal/envfile"
	"github.com/byteserix/byteserix-env/internal/ports"
	"github.com/byteserix/byteserix-env/internal/sysinfo"
)

func sampleSnapshot() doctor.SerixSnapshot {
	return doctor.SerixSnapshot{
		Schema:      "serixenv/v1",
		Version:     "1.0.0",
		GeneratedAt: "2026-12-21T12:00:00Z",
		Redacted:    true,
		System: sysinfo.SystemInfo{
			OSName:     "Fedora Linux 45 (WSL)",
			OSID:       "fedora",
			OSVersion:  "45",
			Kernel:     "6.6.87.2-microsoft-standard-WSL2",
			Arch:       "amd64",
			CPUCount:   16,
			IsWSL:      true,
			WSLVersion: "2",
			WSLDistro:  "FedoraLinux-45",
			Memory:     sysinfo.MemoryInfo{TotalMB: 16000, UsedMB: 4000, AvailableMB: 12000, UsedPercent: 25},
			Disk:       sysinfo.DiskInfo{Path: "/", TotalGB: 256.0, UsedGB: 64.0, AvailableGB: 192.0, UsedPercent: 25},
		},
		Summary: doctor.SnapshotSummary{
			HealthScore:    92,
			ToolsTotal:     4,
			ToolsInstalled: 3,
			ToolsMissing:   1,
			ChecksPass:     2,
			PortsListening: 1,
		},
		Tools: []doctor.ToolInfo{
			{Name: "git", Category: "vcs", Installed: true, Version: "2.47.1", Path: "/usr/bin/git", Source: "system"},
			{Name: "node", Category: "runtime", Installed: true, Version: "22.14.0", Path: "/home/user/.local/share/mise/shims/node", Source: "mise"},
			{Name: "go", Category: "runtime", Installed: true, Version: "1.27.5", Path: "/home/user/.local/share/mise/shims/go", Source: "mise"},
			{Name: "podman", Category: "container", Installed: false, Source: "missing"},
		},
		Checks: []doctor.DoctorCheck{
			{ID: "os-wsl", Category: "system", Label: "OS / WSL2", Status: "pass", Detail: "Fedora Linux 45 | WSL2"},
			{ID: "ssh-key", Category: "security", Label: "SSH Key", Status: "pass", Detail: "Found /home/user/.ssh/id_ed25519"},
		},
		Ports: []ports.PortEntry{
			{Protocol: "tcp", LocalIP: "127.0.0.1", Port: 3000, PID: 1234, Process: "node", Inode: "42111"},
		},
	}
}

func TestDiffSnapshots(t *testing.T) {
	a := sampleSnapshot()
	b := sampleSnapshot()
	b.Summary.HealthScore = 96
	b.Summary.ToolsInstalled = 4
	b.System.Kernel = "6.8.0-microsoft-standard-WSL2"
	b.System.Memory.TotalMB = 32000
	b.System.Disk.TotalGB = 512.0
	b.Tools = []doctor.ToolInfo{
		{Name: "git", Category: "vcs", Installed: true, Version: "2.47.1", Source: "mise"},           // source_changed
		{Name: "node", Category: "runtime", Installed: true, Version: "22.16.0", Source: "mise"},     // changed
		{Name: "go", Category: "runtime", Installed: false, Source: "missing"},                       // removed
		{Name: "podman", Category: "container", Installed: true, Version: "5.3.0", Source: "system"}, // added
	}

	diff := DiffSnapshots(a, b)
	if diff.HealthDelta != 4 || diff.InstalledDelta != 1 || diff.MemoryDeltaMB != 16000 || diff.DiskDeltaGB != 256.0 {
		t.Fatalf("unexpected scalar deltas: %+v", diff)
	}
	if !diff.KernelChanged || diff.OSChanged {
		t.Fatalf("unexpected os/kernel flags: %+v", diff)
	}
	if len(diff.ToolDrift) != 4 || diff.UnchangedTools != 0 {
		t.Fatalf("unexpected tool drift: %+v", diff)
	}

	byName := make(map[string]ToolDriftItem)
	for _, item := range diff.ToolDrift {
		byName[item.Name] = item
	}
	if byName["git"].Kind != "source_changed" || byName["node"].Kind != "changed" || byName["go"].Kind != "removed" || byName["podman"].Kind != "added" {
		t.Fatalf("unexpected drift kinds: %+v", byName)
	}

	rendered := FormatSnapshotDiff(diff, true)
	for _, want := range []string{"92 -> 96 (+4)", "kernel: changed", "+ podman", "- go", "~ node", "@ git"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("FormatSnapshotDiff missing %q in:\n%s", want, rendered)
		}
	}
}

func TestFormatters(t *testing.T) {
	snap := sampleSnapshot()
	docTable := FormatDoctorTable(snap, true)
	for _, want := range []string{"health 92/100", "TOOLCHAIN", "git", "podman", "[PASS]"} {
		if !strings.Contains(docTable, want) {
			t.Errorf("FormatDoctorTable missing %q", want)
		}
	}

	if !strings.Contains(FormatPortsTable(nil, true), "No listening ports") {
		t.Error("expected empty ports message")
	}
	portsTable := FormatPortsTable(snap.Ports, true)
	if !strings.Contains(portsTable, "127.0.0.1") || !strings.Contains(portsTable, "3000") || !strings.Contains(portsTable, "node") {
		t.Errorf("unexpected FormatPortsTable output:\n%s", portsTable)
	}

	audit := FormatEnvAudit(envfile.EnvAuditResult{
		Dir: "/app", ReferenceFile: ".env.example", TargetFile: ".env",
		Missing: []string{"PORT"}, Extra: []string{"OLD"}, Empty: []string{}, Matched: 3,
	})
	if !strings.Contains(audit, "missing (1): PORT") || !strings.Contains(audit, "empty   (0): none") {
		t.Errorf("unexpected FormatEnvAudit output:\n%s", audit)
	}
}

func TestRenderObsidianMarkdown(t *testing.T) {
	md := RenderObsidianMarkdown(sampleSnapshot())
	for _, want := range []string{
		"---\ntitle:",
		"date: 2026-12-21",
		"schema: serixenv/v1",
		"health_score: 92",
		"> [!summary] Health Score: 92/100",
		"## Toolchain",
		"Fedora Linux 45 \\| WSL2",
		"## Listening Ports",
		"| `tcp` | `127.0.0.1` | 3000 | 1234 | `node` |",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("RenderObsidianMarkdown missing %q in:\n%s", want, md)
		}
	}
}
