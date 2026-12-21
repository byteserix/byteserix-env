package tui

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"unsafe"

	"github.com/byteserix/byteserix-env/internal/doctor"
)

// Tab identifies an active panel in the serixenv TUI dashboard.
type Tab int

const (
	TabDoctor Tab = iota
	TabPorts
	TabResources
	TabSnapshot
	TabCount
)

// ByteSerix Carbon Bench + Signal Vermilion ANSI truecolor palette.
const (
	ansiReset   = "\x1b[0m"
	ansiBold    = "\x1b[1m"
	ansiDim     = "\x1b[2m"
	ansiClear   = "\x1b[2J\x1b[H"
	ansiAltOn   = "\x1b[?1049h"
	ansiAltOff  = "\x1b[?1049l"
	ansiHideCur = "\x1b[?25l"
	ansiShowCur = "\x1b[?25h"

	fgText      = "\x1b[38;2;237;237;234m" // #EDEDEA warm off-white
	fgMuted     = "\x1b[38;2;140;140;135m" // #8C8C87 muted carbon label
	fgDimRule   = "\x1b[38;2;62;62;58m"    // #3E3E3A hairline rule
	fgVermilion = "\x1b[38;2;255;79;0m"    // #FF4F00 Signal Vermilion
	bgVermilion = "\x1b[48;2;255;79;0m"    // #FF4F00 active pill
	bgSurface   = "\x1b[48;2;36;36;34m"    // #242422 Carbon Bench bar
	fgCarbon    = "\x1b[38;2;20;20;19m"    // #141413 ink on vermilion
	fgGreen     = "\x1b[38;2;67;197;130m"  // #43C582 pass
	fgAmber     = "\x1b[38;2;245;176;65m"  // #F5B041 warn
	fgRed       = "\x1b[38;2;239;83;80m"   // #EF5350 fail
	fgCyan      = "\x1b[38;2;92;196;214m"  // #5CC4D6 info
)

const (
	defaultWidth   = 96
	minWidth       = 60
	maxJSONLines   = 28
	tabDoctorLabel = "[1] Doctor"
	tabPortsLabel  = "[2] Ports"
	tabResLabel    = "[3] Resources"
	tabSnapLabel   = "[4] Snapshot JSON"
)

// Run launches the interactive pure-Go ANSI terminal dashboard.
// When stdin or stdout is not a TTY (or terminal raw mode cannot be initialized),
// it prints a concise static summary and returns nil.
func Run(opts doctor.Options) error {
	snap := doctor.RunDoctor(opts)
	if !isTerminal(os.Stdout) || !isTerminal(os.Stdin) {
		fmt.Print(RenderSummary(snap))
		return nil
	}

	restore, err := enableRawMode()
	if err != nil {
		fmt.Print(RenderSummary(snap))
		return nil
	}
	defer restore()

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	keyCh := make(chan byte, 16)
	go func() {
		buf := make([]byte, 1)
		for {
			n, readErr := os.Stdin.Read(buf)
			if readErr != nil || n == 0 {
				close(keyCh)
				return
			}
			keyCh <- buf[0]
		}
	}()

	fmt.Print(ansiAltOn + ansiHideCur)
	defer fmt.Print(ansiShowCur + ansiAltOff)

	tab := TabDoctor
	draw := func() {
		frame := RenderFrame(snap, tab, terminalWidth(os.Stdout))
		// Raw mode disables OPOST newline translation, so emit CRLF explicitly.
		fmt.Print(ansiClear + strings.ReplaceAll(frame, "\n", "\r\n"))
	}

	draw()
	for {
		select {
		case <-sigCh:
			return nil
		case b, ok := <-keyCh:
			if !ok {
				return nil
			}
			switch b {
			case 'q', 'Q', 0x03: // q or Ctrl-C
				return nil
			case '1':
				tab = TabDoctor
				draw()
			case '2':
				tab = TabPorts
				draw()
			case '3':
				tab = TabResources
				draw()
			case '4':
				tab = TabSnapshot
				draw()
			case '\t':
				tab = (tab + 1) % TabCount
				draw()
			case 'r', 'R':
				snap = doctor.RunDoctor(opts)
				draw()
			}
		}
	}
}

// RenderFrame renders a single dashboard frame for the given snapshot, tab, and width.
// It is pure and deterministic so it can be unit-tested without a real TTY.
func RenderFrame(snap doctor.SerixSnapshot, tab Tab, width int) string {
	if width <= 0 {
		width = defaultWidth
	} else if width < minWidth {
		width = minWidth
	}
	if tab < 0 || tab >= TabCount {
		tab = TabDoctor
	}

	var b strings.Builder
	rule := fgDimRule + strings.Repeat("─", width) + ansiReset

	// Header strip
	badge := bgVermilion + fgCarbon + ansiBold + " SERIXENV " + ansiReset
	redactedTag := ""
	if snap.Redacted {
		redactedTag = "  " + fgAmber + "[REDACTED]" + ansiReset
	}
	healthColor := scoreColor(snap.Summary.HealthScore)
	osLabel := snap.System.OSName
	if osLabel == "" {
		osLabel = "Linux"
	}
	fmt.Fprintf(&b, "%s  %s%s%s  %s%s%s  %shealth %s%d/100%s%s\n",
		badge,
		fgText+ansiBold, osLabel, ansiReset,
		fgMuted, snap.System.Kernel, ansiReset,
		fgMuted, healthColor+ansiBold, snap.Summary.HealthScore, ansiReset,
		redactedTag,
	)
	b.WriteString(rule + "\n")

	// Tab bar
	b.WriteString(renderTabBar(tab) + "\n")
	b.WriteString(rule + "\n\n")

	// Body
	switch tab {
	case TabDoctor:
		b.WriteString(renderDoctorTab(snap, width))
	case TabPorts:
		b.WriteString(renderPortsTab(snap))
	case TabResources:
		b.WriteString(renderResourcesTab(snap, width))
	case TabSnapshot:
		b.WriteString(renderSnapshotTab(snap))
	}

	// Footer
	b.WriteString("\n" + rule + "\n")
	gen := snap.GeneratedAt
	if gen == "" {
		gen = "n/a"
	}
	fmt.Fprintf(&b, "%s%s[1-4]%s %stabs  %s[Tab]%s %snext  %s[r]%s %srefresh  %s[q/Ctrl-C]%s %squit   %s│ %s%s\n",
		bgSurface,
		fgVermilion, ansiReset+bgSurface, fgText,
		fgVermilion, ansiReset+bgSurface, fgText,
		fgVermilion, ansiReset+bgSurface, fgText,
		fgVermilion, ansiReset+bgSurface, fgText,
		fgMuted, gen, ansiReset,
	)
	return b.String()
}

// RenderSummary returns a concise non-ANSI summary suitable for non-TTY output.
func RenderSummary(snap doctor.SerixSnapshot) string {
	var b strings.Builder
	osLabel := snap.System.OSName
	if osLabel == "" {
		osLabel = "Linux"
	}
	fmt.Fprintf(&b, "serixenv summary  health %d/100  tools %d/%d  checks %d pass / %d warn / %d fail  ports %d\n",
		snap.Summary.HealthScore,
		snap.Summary.ToolsInstalled, snap.Summary.ToolsTotal,
		snap.Summary.ChecksPass, snap.Summary.ChecksWarn, snap.Summary.ChecksFail,
		snap.Summary.PortsListening,
	)
	fmt.Fprintf(&b, "system: %s  kernel %s  %s  %d CPU  RAM %d/%d MiB (%d%%)  Disk %.1f/%.1f GiB (%d%%)\n",
		osLabel, snap.System.Kernel, snap.System.Arch, snap.System.CPUCount,
		snap.System.Memory.UsedMB, snap.System.Memory.TotalMB, snap.System.Memory.UsedPercent,
		snap.System.Disk.UsedGB, snap.System.Disk.TotalGB, snap.System.Disk.UsedPercent,
	)
	for _, c := range snap.Checks {
		fmt.Fprintf(&b, "  [%-4s] %-28s %s\n", strings.ToUpper(c.Status), c.Label, c.Detail)
	}
	return b.String()
}

func renderTabBar(active Tab) string {
	labels := [TabCount]string{tabDoctorLabel, tabPortsLabel, tabResLabel, tabSnapLabel}
	parts := make([]string, TabCount)
	for i, lbl := range labels {
		if Tab(i) == active {
			parts[i] = bgVermilion + fgCarbon + ansiBold + " " + lbl + " " + ansiReset
		} else {
			parts[i] = bgSurface + fgMuted + " " + lbl + " " + ansiReset
		}
	}
	return strings.Join(parts, "  ")
}

func renderDoctorTab(snap doctor.SerixSnapshot, width int) string {
	var b strings.Builder

	barW := 28
	if width < 72 {
		barW = 18
	}
	hc := scoreColor(snap.Summary.HealthScore)
	fmt.Fprintf(&b, "%sHEALTH%s  %s  %s%d/100%s   %stools %d/%d  checks %d pass / %d warn / %d fail  shadowed %d%s\n\n",
		fgVermilion+ansiBold, ansiReset,
		renderBar(snap.Summary.HealthScore, barW, hc),
		hc+ansiBold, snap.Summary.HealthScore, ansiReset,
		fgMuted,
		snap.Summary.ToolsInstalled, snap.Summary.ToolsTotal,
		snap.Summary.ChecksPass, snap.Summary.ChecksWarn, snap.Summary.ChecksFail,
		snap.Summary.ToolsShadowed,
		ansiReset,
	)

	b.WriteString(fgVermilion + ansiBold + "CHECKS" + ansiReset + "\n")
	for _, c := range snap.Checks {
		badge := statusBadge(c.Status)
		fmt.Fprintf(&b, "  %s  %s%-28s%s %s%s%s\n",
			badge, fgText, c.Label, ansiReset, fgMuted, c.Detail, ansiReset,
		)
		if c.Hint != "" {
			fmt.Fprintf(&b, "          %s↳ %s%s\n", fgDimRule, c.Hint, ansiReset)
		}
	}

	b.WriteString("\n" + fgVermilion + ansiBold + "TOOLCHAIN" + ansiReset + "\n")
	fmt.Fprintf(&b, "  %s%-10s %-10s %-12s %-8s %s%s\n", fgMuted, "TOOL", "CATEGORY", "VERSION", "SOURCE", "PATH", ansiReset)
	for _, t := range snap.Tools {
		ver := t.Version
		if !t.Installed {
			ver = "missing"
		} else if ver == "" {
			ver = "unknown"
		}
		srcColor := fgGreen
		if !t.Installed {
			srcColor = fgRed
		} else if t.Shadowed {
			srcColor = fgAmber
		}
		path := t.Path
		if t.Shadowed {
			path += " [shadowed]"
		}
		fmt.Fprintf(&b, "  %s%-10s%s %s%-10s%s %-12s %s%-8s%s %s%s%s\n",
			fgText, t.Name, ansiReset,
			fgMuted, t.Category, ansiReset,
			ver,
			srcColor, t.Source, ansiReset,
			fgMuted, path, ansiReset,
		)
	}
	return b.String()
}

func renderPortsTab(snap doctor.SerixSnapshot) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%sLISTENING PORTS%s  %s%d sockets%s\n\n",
		fgVermilion+ansiBold, ansiReset,
		fgMuted, len(snap.Ports), ansiReset,
	)
	if len(snap.Ports) == 0 {
		b.WriteString("  " + fgMuted + "No listening ports captured in this snapshot." + ansiReset + "\n")
		return b.String()
	}

	fmt.Fprintf(&b, "  %s%-6s %-24s %-7s %-7s %s%s\n",
		fgMuted, "PROTO", "LOCAL IP", "PORT", "PID", "PROCESS", ansiReset,
	)
	for _, p := range snap.Ports {
		pid := "-"
		if p.PID > 0 {
			pid = fmt.Sprintf("%d", p.PID)
		}
		proc := p.Process
		if proc == "" {
			proc = "-"
		}
		fmt.Fprintf(&b, "  %s%-6s%s %-24s %s%-7d%s %-7s %s%s%s\n",
			fgCyan, p.Protocol, ansiReset,
			p.LocalIP,
			fgVermilion+ansiBold, p.Port, ansiReset,
			pid,
			fgText, proc, ansiReset,
		)
	}
	return b.String()
}

func renderResourcesTab(snap doctor.SerixSnapshot, width int) string {
	var b strings.Builder
	barW := 32
	if width < 72 {
		barW = 20
	}

	sys := snap.System
	b.WriteString(fgVermilion + ansiBold + "SYSTEM PROFILE" + ansiReset + "\n")
	writeKV(&b, "OS", fmt.Sprintf("%s (%s %s)", sys.OSName, sys.OSID, sys.OSVersion))
	writeKV(&b, "Kernel", sys.Kernel)
	writeKV(&b, "Arch / CPU", fmt.Sprintf("%s · %d cores", sys.Arch, sys.CPUCount))
	wslVal := "no (native Linux)"
	if sys.IsWSL {
		wslVal = fmt.Sprintf("yes · WSL%s (%s)", sys.WSLVersion, sys.WSLDistro)
	}
	writeKV(&b, "WSL", wslVal)
	writeKV(&b, "Systemd", boolLabel(sys.SystemdEnabled))
	writeKV(&b, "/mnt/c Mount", boolLabel(sys.MntCMounted))
	writeKV(&b, "Host / User", fmt.Sprintf("%s / %s", sys.Hostname, sys.User))
	writeKV(&b, "Shell", sys.Shell)

	memColor := usageColor(sys.Memory.UsedPercent)
	b.WriteString("\n" + fgVermilion + ansiBold + "MEMORY" + ansiReset + "\n")
	fmt.Fprintf(&b, "  %s  %s%d%%%s   %d MiB used / %d MiB total  (%d MiB available)\n",
		renderBar(sys.Memory.UsedPercent, barW, memColor),
		memColor+ansiBold, sys.Memory.UsedPercent, ansiReset,
		sys.Memory.UsedMB, sys.Memory.TotalMB, sys.Memory.AvailableMB,
	)

	diskColor := usageColor(sys.Disk.UsedPercent)
	diskPath := sys.Disk.Path
	if diskPath == "" {
		diskPath = "/"
	}
	fmt.Fprintf(&b, "\n%sDISK (%s)%s\n", fgVermilion+ansiBold, diskPath, ansiReset)
	fmt.Fprintf(&b, "  %s  %s%d%%%s   %.1f GiB used / %.1f GiB total  (%.1f GiB free)\n",
		renderBar(sys.Disk.UsedPercent, barW, diskColor),
		diskColor+ansiBold, sys.Disk.UsedPercent, ansiReset,
		sys.Disk.UsedGB, sys.Disk.TotalGB, sys.Disk.AvailableGB,
	)
	return b.String()
}

func renderSnapshotTab(snap doctor.SerixSnapshot) string {
	var b strings.Builder
	raw, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		fmt.Fprintf(&b, "  %sfailed to encode snapshot: %v%s\n", fgRed, err, ansiReset)
		return b.String()
	}

	lines := strings.Split(string(raw), "\n")
	fmt.Fprintf(&b, "%sSNAPSHOT JSON%s  %s%s · %d lines · %d bytes%s\n\n",
		fgVermilion+ansiBold, ansiReset,
		fgMuted, snap.Schema, len(lines), len(raw), ansiReset,
	)

	limit := len(lines)
	if limit > maxJSONLines {
		limit = maxJSONLines
	}
	for i := 0; i < limit; i++ {
		fmt.Fprintf(&b, "  %s%3d%s  %s%s%s\n", fgDimRule, i+1, ansiReset, fgText, lines[i], ansiReset)
	}
	if len(lines) > maxJSONLines {
		fmt.Fprintf(&b, "\n  %s... %d more lines (run `serixenv snapshot --json` for full output)%s\n",
			fgMuted, len(lines)-maxJSONLines, ansiReset,
		)
	}
	return b.String()
}

func writeKV(b *strings.Builder, key, val string) {
	if strings.TrimSpace(val) == "" {
		val = "-"
	}
	fmt.Fprintf(b, "  %s%-14s%s %s%s%s\n", fgMuted, key, ansiReset, fgText, val, ansiReset)
}

func renderBar(pct, width int, color string) string {
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	filled := (pct * width) / 100
	empty := width - filled
	return fgDimRule + "[" + ansiReset +
		color + strings.Repeat("█", filled) + ansiReset +
		fgDimRule + strings.Repeat("░", empty) + "]" + ansiReset
}

func statusBadge(status string) string {
	switch status {
	case "pass":
		return fgGreen + ansiBold + "[PASS]" + ansiReset
	case "warn":
		return fgAmber + ansiBold + "[WARN]" + ansiReset
	default:
		return fgRed + ansiBold + "[FAIL]" + ansiReset
	}
}

func scoreColor(score int) string {
	switch {
	case score >= 85:
		return fgGreen
	case score >= 60:
		return fgAmber
	default:
		return fgRed
	}
}

func usageColor(pct int) string {
	switch {
	case pct > 90:
		return fgRed
	case pct >= 75:
		return fgAmber
	default:
		return fgGreen
	}
}

func boolLabel(v bool) string {
	if v {
		return "enabled"
	}
	return "disabled"
}

func isTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	st, err := f.Stat()
	if err != nil || st.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	var termios syscall.Termios
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		f.Fd(),
		uintptr(syscall.TCGETS),
		uintptr(unsafe.Pointer(&termios)),
	)
	return errno == 0
}

type winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

func terminalWidth(f *os.File) int {
	if f == nil {
		return defaultWidth
	}
	var ws winsize
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		f.Fd(),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&ws)),
	)
	if errno != 0 || ws.Col == 0 {
		return defaultWidth
	}
	return int(ws.Col)
}

func enableRawMode() (func(), error) {
	saveCmd := exec.Command("stty", "-g")
	saveCmd.Stdin = os.Stdin
	savedBytes, err := saveCmd.Output()
	if err != nil {
		return nil, err
	}
	saved := strings.TrimSpace(string(savedBytes))
	if saved == "" {
		return nil, fmt.Errorf("empty stty state")
	}

	rawCmd := exec.Command("stty", "raw", "-echo")
	rawCmd.Stdin = os.Stdin
	if err := rawCmd.Run(); err != nil {
		return nil, err
	}

	return func() {
		restoreCmd := exec.Command("stty", saved)
		restoreCmd.Stdin = os.Stdin
		_ = restoreCmd.Run()
	}, nil
}
