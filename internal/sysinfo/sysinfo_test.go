package sysinfo

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestParseOSRelease(t *testing.T) {
	fixture := `
# Fedora WSL release fixture
NAME="Fedora Linux"
VERSION="45 (WSL)"
ID=fedora
VERSION_ID=45
PRETTY_NAME="Fedora Linux 45 (WSL)"
`
	name, id, ver := ParseOSRelease(fixture)
	if name != "Fedora Linux 45 (WSL)" {
		t.Fatalf("got name %q, want %q", name, "Fedora Linux 45 (WSL)")
	}
	if id != "fedora" {
		t.Fatalf("got id %q, want %q", id, "fedora")
	}
	if ver != "45" {
		t.Fatalf("got version %q, want %q", ver, "45")
	}

	// Fallback to NAME and VERSION when PRETTY_NAME and VERSION_ID are absent.
	name, id, ver = ParseOSRelease("NAME='Arch Linux'\nID=arch\nVERSION='rolling'\n")
	if name != "Arch Linux" || id != "arch" || ver != "rolling" {
		t.Fatalf("unexpected fallback parse: name=%q id=%q ver=%q", name, id, ver)
	}
}

func TestDetectWSL(t *testing.T) {
	tests := []struct {
		name        string
		procVersion string
		env         map[string]string
		wantWSL     bool
		wantVer     string
		wantDistro  string
	}{
		{
			name:        "wsl2 kernel and distro",
			procVersion: "Linux version 6.6.87.2-microsoft-standard-WSL2 (root@runner)",
			env:         map[string]string{"WSL_DISTRO_NAME": "FedoraLinux-45", "WSL_INTEROP": "/run/WSL/123_interop"},
			wantWSL:     true,
			wantVer:     "2",
			wantDistro:  "FedoraLinux-45",
		},
		{
			name:        "wsl1 kernel",
			procVersion: "Linux version 4.4.0-19041-Microsoft (Microsoft@Microsoft.com)",
			env:         map[string]string{"WSL_DISTRO_NAME": "Ubuntu"},
			wantWSL:     true,
			wantVer:     "1",
			wantDistro:  "Ubuntu",
		},
		{
			name:        "native linux",
			procVersion: "Linux version 6.12.1-300.fc45.x86_64 (mockbuild@fedora)",
			env:         map[string]string{},
			wantWSL:     false,
			wantVer:     "",
			wantDistro:  "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			isWSL, ver, distro := DetectWSL(tc.procVersion, tc.env)
			if isWSL != tc.wantWSL || ver != tc.wantVer || distro != tc.wantDistro {
				t.Fatalf("got (%v, %q, %q), want (%v, %q, %q)",
					isWSL, ver, distro, tc.wantWSL, tc.wantVer, tc.wantDistro)
			}
		})
	}
}

func TestParseWSLConf(t *testing.T) {
	if !ParseWSLConf("[boot]\nsystemd=true # enable systemd\n") {
		t.Fatal("expected systemd=true to be detected")
	}
	if ParseWSLConf("[boot]\nsystemd = false\n") {
		t.Fatal("expected systemd=false to return false")
	}
	if ParseWSLConf("[automount]\nsystemd=true\n") {
		t.Fatal("expected systemd outside [boot] section to be ignored")
	}
	if ParseWSLConf("[BOOT]\nSYSTEMD = TRUE\n") != true {
		t.Fatal("expected case-insensitive [BOOT] SYSTEMD=TRUE to return true")
	}
}

func TestParseMemInfo(t *testing.T) {
	raw := `MemTotal:       16384000 kB
MemFree:         2048000 kB
MemAvailable:    8192000 kB
Buffers:          512000 kB
Cached:          4096000 kB
`
	m := ParseMemInfo(raw)
	if m.TotalMB != 16000 || m.AvailableMB != 8000 || m.UsedMB != 8000 || m.UsedPercent != 50 {
		t.Fatalf("unexpected MemoryInfo: %+v", m)
	}

	// Fallback when MemAvailable is absent.
	fallback := `MemTotal:       8192000 kB
MemFree:        1024000 kB
Buffers:        1024000 kB
Cached:         2048000 kB
`
	mf := ParseMemInfo(fallback)
	if mf.TotalMB != 8000 || mf.AvailableMB != 4000 || mf.UsedMB != 4000 || mf.UsedPercent != 50 {
		t.Fatalf("unexpected fallback MemoryInfo: %+v", mf)
	}
}

func TestCollectDiskInfo(t *testing.T) {
	d := CollectDiskInfo("/")
	if d.Path != "/" {
		t.Fatalf("got path %q, want /", d.Path)
	}
	if d.TotalGB <= 0 {
		t.Fatalf("expected positive total_gb on /, got %+v", d)
	}
	if d.UsedPercent < 0 || d.UsedPercent > 100 {
		t.Fatalf("used_percent out of range: %d", d.UsedPercent)
	}
}

func TestCollectSystemInfoRedaction(t *testing.T) {
	realUser := os.Getenv("USER")
	info := CollectSystemInfo(true)
	if info.Hostname != "wsl-host" && info.Hostname != "linux-host" {
		t.Fatalf("expected redacted hostname 'wsl-host' or 'linux-host', got %q", info.Hostname)
	}
	if info.User != "user" {
		t.Fatalf("expected redacted user 'user', got %q", info.User)
	}
	if realUser != "" && realUser != "user" && strings.Contains(info.Shell, realUser) {
		t.Fatalf("real username leaked in shell: %q", info.Shell)
	}

	// Verify exact JSON field names match serixenv/v1.
	raw, err := json.Marshal(info)
	if err != nil {
		t.Fatalf("marshal SystemInfo: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("unmarshal SystemInfo: %v", err)
	}
	for _, key := range []string{
		"os_name", "os_id", "os_version", "kernel", "arch", "hostname", "user",
		"cpu_count", "is_wsl", "wsl_version", "wsl_distro", "systemd_enabled",
		"mnt_c_mounted", "shell", "memory", "disk",
	} {
		if _, ok := m[key]; !ok {
			t.Errorf("missing expected JSON field %q", key)
		}
	}
}

func TestCrossPlatformParsersV2(t *testing.T) {
	if got := ClassifyDistroFamily("ubuntu", "debian"); got != "debian" {
		t.Fatalf("expected debian, got %q", got)
	}
	if got := ClassifyDistroFamily("fedora", ""); got != "fedora" {
		t.Fatalf("expected fedora, got %q", got)
	}
	if got := ClassifyDistroFamily("manjaro", "arch"); got != "arch" {
		t.Fatalf("expected arch, got %q", got)
	}
	if got := ClassifyDistroFamily("alpine", ""); got != "alpine" {
		t.Fatalf("expected alpine, got %q", got)
	}

	vmOut := "Mach Virtual Memory Statistics: (page size of 16384 bytes)\nPages free: 10000.\nPages inactive: 20000.\nPages speculative: 2768.\n"
	mem := ParseDarwinVMStat(vmOut, 16*1024*1024*1024)
	if mem.TotalMB != 16384 || mem.AvailableMB <= 0 || mem.UsedMB <= 0 {
		t.Fatalf("unexpected Darwin memory info: %+v", mem)
	}

	winName, winVer := ParseWindowsVer("Microsoft Windows [Version 10.0.26100.2894]")
	if winName != "Microsoft Windows 11" || winVer != "10.0.26100.2894" {
		t.Fatalf("unexpected Windows ver: %q %q", winName, winVer)
	}

	ci := DetectCIProvider(func(k string) string {
		if k == "GITHUB_ACTIONS" {
			return "true"
		}
		return ""
	})
	if ci != "github-actions" {
		t.Fatalf("expected github-actions, got %q", ci)
	}
}
