//go:build linux

package sysinfo

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
)

// CollectDiskInfo queries filesystem capacity via statfs on Linux.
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

func detectLinuxPackageManager(distroFamily string) string {
	order := []string{"dnf", "apt-get", "apt", "pacman", "apk", "zypper", "nix"}
	switch distroFamily {
	case "fedora":
		order = []string{"dnf", "rpm-ostree", "yum"}
	case "debian":
		order = []string{"apt", "apt-get"}
	case "arch":
		order = []string{"pacman", "yay", "paru"}
	case "alpine":
		order = []string{"apk"}
	case "suse":
		order = []string{"zypper"}
	case "nixos":
		order = []string{"nix", "nix-env"}
	}
	for _, pm := range order {
		if _, err := exec.LookPath(pm); err == nil {
			if pm == "apt-get" {
				return "apt"
			}
			return pm
		}
	}
	return ""
}

func detectContainer() bool {
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}
	if _, err := os.Stat("/run/.containerenv"); err == nil {
		return true
	}
	if cg := readFileTrim("/proc/1/cgroup"); strings.Contains(cg, "docker") || strings.Contains(cg, "containerd") || strings.Contains(cg, "kubepods") {
		return true
	}
	return false
}

func detectLinuxInit(systemdEnabled, isContainer bool) string {
	if systemdEnabled {
		return "systemd"
	}
	if _, err := os.Stat("/run/openrc"); err == nil {
		return "openrc"
	}
	if _, err := os.Stat("/etc/runit"); err == nil {
		return "runit"
	}
	if isContainer {
		return "container"
	}
	return "none"
}

// CollectSystemInfo gathers Linux/WSL2 host, distro family, package manager, memory, and disk telemetry.
func CollectSystemInfo(redact bool) SystemInfo {
	osReleaseRaw := readFileTrim("/etc/os-release")
	osName, osID, idLike, osVersion := ParseOSReleaseFull(osReleaseRaw)
	distroFamily := ClassifyDistroFamily(osID, idLike)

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

	isContainer := detectContainer()
	initSystem := detectLinuxInit(systemdEnabled, isContainer)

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
		if isWSL {
			hostname = "wsl-host"
		} else {
			hostname = "linux-host"
		}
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
		Platform:       "linux",
		DistroFamily:   distroFamily,
		PackageManager: detectLinuxPackageManager(distroFamily),
		InitSystem:     initSystem,
		IsContainer:    isContainer,
		CIProvider:     DetectCIProvider(os.Getenv),
	}
}
