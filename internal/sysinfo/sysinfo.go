package sysinfo

import (
	"context"
	"math"
	"os"
	"os/exec"
	"os/user"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// MemoryInfo represents host memory telemetry in MiB, matching serixenv/v1.
type MemoryInfo struct {
	TotalMB     int `json:"total_mb"`
	AvailableMB int `json:"available_mb"`
	UsedMB      int `json:"used_mb"`
	UsedPercent int `json:"used_percent"`
}

// DiskInfo represents filesystem usage telemetry in GiB, matching serixenv/v1.
type DiskInfo struct {
	Path        string  `json:"path"`
	TotalGB     float64 `json:"total_gb"`
	AvailableGB float64 `json:"available_gb"`
	UsedGB      float64 `json:"used_gb"`
	UsedPercent int     `json:"used_percent"`
}

// SystemInfo captures OS, WSL2, runtime, memory, and disk state for serixenv/v1.
type SystemInfo struct {
	OSName         string     `json:"os_name"`
	OSID           string     `json:"os_id"`
	OSVersion      string     `json:"os_version"`
	Kernel         string     `json:"kernel"`
	Arch           string     `json:"arch"`
	Hostname       string     `json:"hostname"`
	User           string     `json:"user"`
	CPUCount       int        `json:"cpu_count"`
	IsWSL          bool       `json:"is_wsl"`
	WSLVersion     string     `json:"wsl_version"`
	WSLDistro      string     `json:"wsl_distro"`
	SystemdEnabled bool       `json:"systemd_enabled"`
	MntCMounted    bool       `json:"mnt_c_mounted"`
	Shell          string     `json:"shell"`
	Memory         MemoryInfo `json:"memory"`
	Disk           DiskInfo   `json:"disk"`
	Platform       string     `json:"platform,omitempty"`
	DistroFamily   string     `json:"distro_family,omitempty"`
	PackageManager string     `json:"package_manager,omitempty"`
	InitSystem     string     `json:"init_system,omitempty"`
	IsContainer    bool       `json:"is_container,omitempty"`
	CIProvider     string     `json:"ci_provider,omitempty"`
}

// ParseOSRelease parses /etc/os-release content into name, id, and version.
func ParseOSRelease(raw string) (name, id, version string) {
	name, id, _, version = ParseOSReleaseFull(raw)
	return name, id, version
}

// ParseOSReleaseFull parses /etc/os-release content including ID_LIKE for distro family classification.
func ParseOSReleaseFull(raw string) (name, id, idLike, version string) {
	var prettyName, plainName, versionID, versionLong string

	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = unquoteSimple(strings.TrimSpace(v))

		switch k {
		case "PRETTY_NAME":
			prettyName = v
		case "NAME":
			plainName = v
		case "ID":
			id = strings.ToLower(v)
		case "ID_LIKE":
			idLike = strings.ToLower(v)
		case "VERSION_ID":
			versionID = v
		case "VERSION":
			versionLong = v
		}
	}

	if prettyName != "" {
		name = prettyName
	} else {
		name = plainName
	}
	if versionID != "" {
		version = versionID
	} else {
		version = versionLong
	}
	return name, id, idLike, version
}

// ClassifyDistroFamily normalizes Linux distribution IDs and ID_LIKE tokens into broad families.
func ClassifyDistroFamily(id, idLike string) string {
	combined := strings.ToLower(strings.TrimSpace(id + " " + idLike))
	switch {
	case strings.Contains(combined, "fedora") || strings.Contains(combined, "rhel") ||
		strings.Contains(combined, "centos") || strings.Contains(combined, "rocky") ||
		strings.Contains(combined, "almalinux"):
		return "fedora"
	case strings.Contains(combined, "debian") || strings.Contains(combined, "ubuntu") ||
		strings.Contains(combined, "linuxmint") || strings.Contains(combined, "pop") ||
		strings.Contains(combined, "kali"):
		return "debian"
	case strings.Contains(combined, "arch") || strings.Contains(combined, "manjaro") ||
		strings.Contains(combined, "endeavouros"):
		return "arch"
	case strings.Contains(combined, "alpine"):
		return "alpine"
	case strings.Contains(combined, "suse") || strings.Contains(combined, "sles"):
		return "suse"
	case strings.Contains(combined, "nixos"):
		return "nixos"
	case strings.Contains(combined, "darwin") || strings.Contains(combined, "macos"):
		return "macos"
	case strings.Contains(combined, "windows"):
		return "windows"
	default:
		return "other"
	}
}

// DetectWSL detects WSL status, version ("1" or "2"), and distro name from
// /proc/version content and environment variables.
func DetectWSL(procVersion string, env map[string]string) (isWSL bool, version string, distro string) {
	if env != nil {
		distro = strings.TrimSpace(env["WSL_DISTRO_NAME"])
	}
	interop := ""
	if env != nil {
		interop = strings.TrimSpace(env["WSL_INTEROP"])
	}

	pv := strings.ToLower(procVersion)
	hasMicrosoft := strings.Contains(pv, "microsoft")
	hasWSL2 := strings.Contains(pv, "wsl2")
	hasWSL := strings.Contains(pv, "wsl")

	if distro != "" || interop != "" || hasMicrosoft || hasWSL {
		isWSL = true
		switch {
		case hasWSL2 || interop != "":
			version = "2"
		case hasMicrosoft || hasWSL:
			version = "1"
		}
	}
	return isWSL, version, distro
}

// ParseWSLConf inspects /etc/wsl.conf and returns true if [boot] systemd=true.
func ParseWSLConf(raw string) (systemdEnabled bool) {
	section := ""
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.TrimSpace(line[1 : len(line)-1]))
			continue
		}
		if section != "boot" {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		if idx := strings.IndexAny(v, "#;"); idx >= 0 {
			v = v[:idx]
		}
		if strings.EqualFold(strings.TrimSpace(k), "systemd") {
			systemdEnabled = strings.EqualFold(strings.TrimSpace(v), "true")
		}
	}
	return systemdEnabled
}

// ParseMemInfo parses /proc/meminfo content into MemoryInfo (in MiB).
func ParseMemInfo(raw string) MemoryInfo {
	var totalKB, availKB, freeKB, buffersKB, cachedKB int64
	hasAvail := false

	for _, line := range strings.Split(raw, "\n") {
		k, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			continue
		}
		val, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil {
			continue
		}
		switch strings.TrimSpace(k) {
		case "MemTotal":
			totalKB = val
		case "MemAvailable":
			availKB = val
			hasAvail = true
		case "MemFree":
			freeKB = val
		case "Buffers":
			buffersKB = val
		case "Cached":
			cachedKB = val
		}
	}

	if !hasAvail {
		availKB = freeKB + buffersKB + cachedKB
	}

	totalMB := int(totalKB / 1024)
	availMB := int(availKB / 1024)
	if availMB > totalMB {
		availMB = totalMB
	}
	if availMB < 0 {
		availMB = 0
	}
	usedMB := totalMB - availMB
	if usedMB < 0 {
		usedMB = 0
	}
	usedPct := 0
	if totalMB > 0 {
		usedPct = clampPercent(int(math.Round(float64(usedMB) / float64(totalMB) * 100)))
	}
	return MemoryInfo{
		TotalMB:     totalMB,
		AvailableMB: availMB,
		UsedMB:      usedMB,
		UsedPercent: usedPct,
	}
}

var darwinPageSizeRe = regexp.MustCompile(`page size of (\d+) bytes`)

// ParseDarwinVMStat computes macOS MemoryInfo from `vm_stat` output and hw.memsize bytes.
func ParseDarwinVMStat(vmStatOut string, totalBytes uint64) MemoryInfo {
	pageSize := uint64(4096)
	if m := darwinPageSizeRe.FindStringSubmatch(vmStatOut); len(m) == 2 {
		if parsed, err := strconv.ParseUint(m[1], 10, 64); err == nil && parsed > 0 {
			pageSize = parsed
		}
	}

	var freePages, inactivePages, speculativePages uint64
	for _, line := range strings.Split(vmStatOut, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		numStr := strings.TrimRight(strings.TrimSpace(v), ".")
		pages, err := strconv.ParseUint(numStr, 10, 64)
		if err != nil {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "pages free":
			freePages = pages
		case "pages inactive":
			inactivePages = pages
		case "pages speculative":
			speculativePages = pages
		}
	}

	const mib = 1024 * 1024
	totalMB := int(totalBytes / mib)
	availBytes := (freePages + inactivePages + speculativePages) * pageSize
	availMB := int(availBytes / mib)
	if totalMB > 0 && availMB > totalMB {
		availMB = totalMB
	}
	usedMB := totalMB - availMB
	if usedMB < 0 {
		usedMB = 0
	}
	usedPct := 0
	if totalMB > 0 {
		usedPct = clampPercent(int(math.Round(float64(usedMB) / float64(totalMB) * 100)))
	}
	return MemoryInfo{
		TotalMB:     totalMB,
		AvailableMB: availMB,
		UsedMB:      usedMB,
		UsedPercent: usedPct,
	}
}

var windowsVerRe = regexp.MustCompile(`(?i)version\s+(\d+\.\d+(?:\.\d+)*)`)

// ParseWindowsVer parses `cmd /c ver` output like "Microsoft Windows [Version 10.0.22631.4602]".
func ParseWindowsVer(raw string) (name, version string) {
	line := strings.TrimSpace(raw)
	if line == "" {
		return "", ""
	}
	name = "Microsoft Windows"
	if m := windowsVerRe.FindStringSubmatch(line); len(m) == 2 {
		version = m[1]
		if strings.HasPrefix(version, "10.0.22") || strings.HasPrefix(version, "10.0.26") {
			name = "Microsoft Windows 11"
		} else if strings.HasPrefix(version, "10.0.") {
			name = "Microsoft Windows 10"
		}
	}
	return name, version
}

// DetectCIProvider identifies the active CI runner from environment variables.
func DetectCIProvider(getenv func(string) string) string {
	if getenv == nil {
		return ""
	}
	switch {
	case getenv("GITHUB_ACTIONS") == "true":
		return "github-actions"
	case getenv("GITLAB_CI") == "true":
		return "gitlab-ci"
	case getenv("CIRCLECI") == "true":
		return "circleci"
	case getenv("JENKINS_URL") != "":
		return "jenkins"
	case strings.EqualFold(getenv("CI"), "true") || getenv("CI") == "1":
		return "generic-ci"
	default:
		return ""
	}
}

func detectUsername() string {
	if u, err := user.Current(); err == nil && u.Username != "" {
		if idx := strings.LastIndex(u.Username, `\`); idx >= 0 {
			return u.Username[idx+1:]
		}
		return u.Username
	}
	if v := os.Getenv("USER"); v != "" {
		return v
	}
	return os.Getenv("USERNAME")
}

func readFileTrim(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func runTrim(name string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func unquoteSimple(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

func clampPercent(p int) int {
	if p < 0 {
		return 0
	}
	if p > 100 {
		return 100
	}
	return p
}

func round0(v float64) float64 {
	return math.Round(v)
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}
