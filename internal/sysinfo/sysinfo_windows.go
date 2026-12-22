//go:build windows

package sysinfo

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

type memoryStatusEx struct {
	dwLength                uint32
	dwMemoryLoad            uint32
	ullTotalPhys            uint64
	ullAvailPhys            uint64
	ullTotalPageFile        uint64
	ullAvailPageFile        uint64
	ullTotalVirtual         uint64
	ullAvailVirtual         uint64
	ullAvailExtendedVirtual uint64
}

var (
	modKernel32              = syscall.NewLazyDLL("kernel32.dll")
	procGlobalMemoryStatusEx = modKernel32.NewProc("GlobalMemoryStatusEx")
	procGetDiskFreeSpaceExW  = modKernel32.NewProc("GetDiskFreeSpaceExW")
)

func windowsMemory() MemoryInfo {
	var ms memoryStatusEx
	ms.dwLength = uint32(unsafe.Sizeof(ms))
	r, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&ms)))
	if r == 0 || ms.ullTotalPhys == 0 {
		return MemoryInfo{}
	}
	const mib = 1024 * 1024
	totalMB := int(ms.ullTotalPhys / mib)
	availMB := int(ms.ullAvailPhys / mib)
	usedMB := totalMB - availMB
	if usedMB < 0 {
		usedMB = 0
	}
	return MemoryInfo{
		TotalMB:     totalMB,
		AvailableMB: availMB,
		UsedMB:      usedMB,
		UsedPercent: clampPercent(int(ms.dwMemoryLoad)),
	}
}

// CollectDiskInfo queries Windows volume space via kernel32.dll GetDiskFreeSpaceExW.
func CollectDiskInfo(path string) DiskInfo {
	if path == "" || path == "/" {
		if sysDrive := os.Getenv("SystemDrive"); sysDrive != "" {
			path = sysDrive + `\`
		} else {
			path = `C:\`
		}
	}
	info := DiskInfo{Path: path}
	pPtr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return info
	}
	var freeAvail, totalBytes, totalFree uint64
	r, _, _ := procGetDiskFreeSpaceExW.Call(
		uintptr(unsafe.Pointer(pPtr)),
		uintptr(unsafe.Pointer(&freeAvail)),
		uintptr(unsafe.Pointer(&totalBytes)),
		uintptr(unsafe.Pointer(&totalFree)),
	)
	if r == 0 || totalBytes == 0 {
		return info
	}
	const gib = 1024.0 * 1024.0 * 1024.0
	total := float64(totalBytes) / gib
	avail := float64(freeAvail) / gib
	used := total - avail
	if used < 0 {
		used = 0
	}
	info.TotalGB = round1(total)
	info.AvailableGB = round1(avail)
	info.UsedGB = round1(used)
	info.UsedPercent = clampPercent(int(round0(used / total * 100)))
	return info
}

func detectWindowsPkgManager() string {
	for _, candidate := range []string{"winget", "scoop", "choco"} {
		if _, err := exec.LookPath(candidate); err == nil {
			return candidate
		}
	}
	return ""
}

// CollectSystemInfo gathers native Windows host, memory, disk, and package manager telemetry.
func CollectSystemInfo(redact bool) SystemInfo {
	verOut := runTrim("cmd", "/c", "ver")
	osName, osVer := ParseWindowsVer(verOut)
	if osName == "" {
		osName = "Microsoft Windows"
	}

	hostname, _ := os.Hostname()
	username := detectUsername()
	shell := os.Getenv("COMSPEC")
	if os.Getenv("PSModulePath") != "" && strings.Contains(strings.ToLower(os.Getenv("TERM_PROGRAM")), "vscode") {
		shell = "powershell.exe"
	}

	if redact {
		if username != "" && username != "user" {
			shell = strings.ReplaceAll(shell, `C:\Users\`+username, `C:\Users\user`)
			shell = strings.ReplaceAll(shell, username, "user")
		}
		hostname = "win-host"
		username = "user"
	}

	mem := windowsMemory()
	disk := CollectDiskInfo(`C:\`)

	return SystemInfo{
		OSName:         osName,
		OSID:           "windows",
		OSVersion:      osVer,
		Kernel:         osVer,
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
		Platform:       "windows",
		DistroFamily:   "windows",
		PackageManager: detectWindowsPkgManager(),
		InitSystem:     "windows-scm",
		IsContainer:    false,
		CIProvider:     DetectCIProvider(os.Getenv),
	}
}
