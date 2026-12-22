//go:build darwin

package sysinfo

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

// CollectDiskInfo queries filesystem capacity via statfs on macOS.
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
		usedPct = clampPercent(int(round0(used / total * 100)))
	}
	info.TotalGB = round1(total)
	info.AvailableGB = round1(avail)
	info.UsedGB = round1(used)
	info.UsedPercent = usedPct
	return info
}

// CollectSystemInfo gathers macOS host, hardware, memory, disk, and Homebrew metadata.
func CollectSystemInfo(redact bool) SystemInfo {
	productName := runTrim("sw_vers", "-productName")
	productVer := runTrim("sw_vers", "-productVersion")
	if productName == "" {
		productName = "macOS"
	}
	osName := strings.TrimSpace(productName + " " + productVer)
	kernel := runTrim("uname", "-r")

	var totalBytes uint64
	if raw := runTrim("sysctl", "-n", "hw.memsize"); raw != "" {
		if parsed, err := strconv.ParseUint(raw, 10, 64); err == nil {
			totalBytes = parsed
		}
	}
	mem := ParseDarwinVMStat(runTrim("vm_stat"), totalBytes)
	disk := CollectDiskInfo("/")

	pkgMgr := ""
	if _, err := exec.LookPath("brew"); err == nil {
		pkgMgr = "brew"
	}

	hostname, _ := os.Hostname()
	username := detectUsername()
	shell := os.Getenv("SHELL")

	if redact {
		if username != "" && username != "user" {
			shell = strings.ReplaceAll(shell, "/Users/"+username, "/Users/user")
			shell = strings.ReplaceAll(shell, username, "user")
		}
		hostname = "mac-host"
		username = "user"
	}

	return SystemInfo{
		OSName:         osName,
		OSID:           "darwin",
		OSVersion:      productVer,
		Kernel:         kernel,
		Arch:           runtime.GOARCH,
		Hostname:       hostname,
		User:           username,
		CPUCount:       runtime.NumCPU(),
		IsWSL:          false,
		SystemdEnabled: false,
		MntCMounted:    false,
		Shell:          shell,
		Memory:         mem,
		Disk:           disk,
		Platform:       "darwin",
		DistroFamily:   "macos",
		PackageManager: pkgMgr,
		InitSystem:     "launchd",
		IsContainer:    false,
		CIProvider:     DetectCIProvider(os.Getenv),
	}
}
