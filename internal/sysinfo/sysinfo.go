package sysinfo

import (
	"math"
	"os"
	"os/user"
	"runtime"
	"strconv"
	"strings"
	"syscall"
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
}

// ParseOSRelease parses /etc/os-release content into name, id, and version.
func ParseOSRelease(raw string) (name, id, version string) {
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
			id = v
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
	return name, id, version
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
		// Strip trailing inline comments.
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

// CollectDiskInfo queries filesystem capacity via statfs for the given path.
func CollectDiskInfo(path string) DiskInfo {
	info := DiskInfo{Path: path}
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return info
	}
	bsize := float64(st.Bsize)
	const gib = 1024.0 * 1024.0 * 1024.0
	total := float64(st.Blocks) * bsize / gib
	avail := float64(st.Bavail) * bsize / gib
	used := total - avail
	if used < 0 {
		used = 0
	}
	usedPct := 0
	if total > 0 {
		usedPct = clampPercent(int(math.Round(used / total * 100)))
	}
	info.TotalGB = round1(total)
	info.AvailableGB = round1(avail)
	info.UsedGB = round1(used)
	info.UsedPercent = usedPct
	return info
}

// CollectSystemInfo gathers host, OS, WSL2, memory, and root disk telemetry.
// When redact is true, Hostname is set to "wsl-host", User to "user", and any
// occurrence of the real username in Shell is replaced with "user".
func CollectSystemInfo(redact bool) SystemInfo {
	osReleaseRaw := readFileTrim("/etc/os-release")
	osName, osID, osVersion := ParseOSRelease(osReleaseRaw)

	procVersion := readFileTrim("/proc/version")
	kernel := readFileTrim("/proc/sys/kernel/osrelease")

	env := map[string]string{
		"WSL_DISTRO_NAME": os.Getenv("WSL_DISTRO_NAME"),
		"WSL_INTEROP":     os.Getenv("WSL_INTEROP"),
	}
	isWSL, wslVersion, wslDistro := DetectWSL(procVersion, env)

	systemdEnabled := false
	if raw, err := os.ReadFile("/etc/wsl.conf"); err == nil {
		systemdEnabled = ParseWSLConf(string(raw))
	} else if st, err := os.Stat("/run/systemd/system"); err == nil && st.IsDir() {
		systemdEnabled = true
	}

	mntCMounted := false
	if st, err := os.Stat("/mnt/c"); err == nil && st.IsDir() {
		mntCMounted = true
	}

	hostname, _ := os.Hostname()
	username := detectUsername()
	shell := os.Getenv("SHELL")

	if redact {
		if username != "" && username != "user" {
			shell = strings.ReplaceAll(shell, username, "user")
		}
		hostname = "wsl-host"
		username = "user"
	}

	mem := ParseMemInfo(readFileTrim("/proc/meminfo"))
	disk := CollectDiskInfo("/")

	return SystemInfo{
		OSName:         osName,
		OSID:           osID,
		OSVersion:      osVersion,
		Kernel:         kernel,
		Arch:           runtime.GOARCH,
		Hostname:       hostname,
		User:           username,
		CPUCount:       runtime.NumCPU(),
		IsWSL:          isWSL,
		WSLVersion:     wslVersion,
		WSLDistro:      wslDistro,
		SystemdEnabled: systemdEnabled,
		MntCMounted:    mntCMounted,
		Shell:          shell,
		Memory:         mem,
		Disk:           disk,
	}
}

func detectUsername() string {
	if u, err := user.Current(); err == nil && u.Username != "" {
		return u.Username
	}
	return os.Getenv("USER")
}

func readFileTrim(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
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

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}
