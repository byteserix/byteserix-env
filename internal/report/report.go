package report

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/byteserix/byteserix-env/internal/doctor"
	"github.com/byteserix/byteserix-env/internal/envfile"
	"github.com/byteserix/byteserix-env/internal/ports"
)

const (
	ansiReset  = "\x1b[0m"
	ansiBold   = "\x1b[1m"
	ansiDim    = "\x1b[2m"
	ansiGreen  = "\x1b[32m"
	ansiYellow = "\x1b[33m"
	ansiRed    = "\x1b[31m"
	ansiCyan   = "\x1b[36m"
)

// ToolDriftItem describes a single tool change between two snapshots, matching serixenv/v1.
type ToolDriftItem struct {
	Name          string `json:"name"`
	Category      string `json:"category"`
	Kind          string `json:"kind"` // "added", "removed", "changed", "source_changed"
	BeforeVersion string `json:"before_version"`
	AfterVersion  string `json:"after_version"`
	BeforeSource  string `json:"before_source"`
	AfterSource   string `json:"after_source"`
}

// SnapshotDiff summarizes differences between two serixenv/v1 snapshots.
type SnapshotDiff struct {
	HealthDelta    int             `json:"health_delta"`
	BeforeHealth   int             `json:"before_health"`
	AfterHealth    int             `json:"after_health"`
	InstalledDelta int             `json:"installed_delta"`
	MemoryDeltaMB  int             `json:"memory_delta_mb"`
	DiskDeltaGB    float64         `json:"disk_delta_gb"`
	OSChanged      bool            `json:"os_changed"`
	KernelChanged  bool            `json:"kernel_changed"`
	ToolDrift      []ToolDriftItem `json:"tool_drift"`
	UnchangedTools int             `json:"unchanged_tools"`
}

// FormatDoctorTable renders a human-readable CLI report for a SerixSnapshot.
func FormatDoctorTable(snap doctor.SerixSnapshot, noColor bool) string {
	var b strings.Builder

	fmt.Fprintf(&b, "%s  health %d/100  |  tools %d/%d  |  checks %d pass / %d warn / %d fail  |  ports %d\n",
		colorize("serixenv doctor", ansiBold, noColor),
		snap.Summary.HealthScore,
		snap.Summary.ToolsInstalled, snap.Summary.ToolsTotal,
		snap.Summary.ChecksPass, snap.Summary.ChecksWarn, snap.Summary.ChecksFail,
		snap.Summary.PortsListening,
	)
	fmt.Fprintf(&b, "%s  %s  kernel %s  %s  %d CPU  RAM %d/%d MiB (%d%%)  Disk %.1f/%.1f GiB (%d%%)\n\n",
		colorize("system", ansiCyan, noColor),
		snap.System.OSName,
		snap.System.Kernel,
		snap.System.Arch,
		snap.System.CPUCount,
		snap.System.Memory.UsedMB, snap.System.Memory.TotalMB, snap.System.Memory.UsedPercent,
		snap.System.Disk.UsedGB, snap.System.Disk.TotalGB, snap.System.Disk.UsedPercent,
	)

	b.WriteString(colorize("TOOLCHAIN\n", ansiBold, noColor))
	fmt.Fprintf(&b, "%-10s %-10s %-12s %-8s %s\n", "TOOL", "CATEGORY", "VERSION", "SOURCE", "PATH")
	for _, t := range snap.Tools {
		ver := t.Version
		if !t.Installed {
			ver = "missing"
		} else if ver == "" {
			ver = "unknown"
		}
		path := t.Path
		if t.Shadowed {
			path += " [shadowed]"
		}
		src := t.Source
		if !t.Installed {
			src = colorize("missing", ansiRed, noColor)
		} else if t.Shadowed {
			src = colorize(t.Source, ansiYellow, noColor)
		} else {
			src = colorize(t.Source, ansiGreen, noColor)
		}
		fmt.Fprintf(&b, "%-10s %-10s %-12s %-8s %s\n", t.Name, t.Category, ver, src, path)
	}

	b.WriteString("\n" + colorize("CHECKS\n", ansiBold, noColor))
	for _, c := range snap.Checks {
		badge := statusBadge(c.Status, noColor)
		fmt.Fprintf(&b, "%s  %-28s %s\n", badge, c.Label, c.Detail)
		if c.Hint != "" {
			fmt.Fprintf(&b, "        %s\n", colorize("hint: "+c.Hint, ansiDim, noColor))
		}
	}
	return b.String()
}

// FormatPortsTable renders a table of listening sockets.
func FormatPortsTable(entries []ports.PortEntry, noColor bool) string {
	if len(entries) == 0 {
		return "No listening ports matched.\n"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", colorize(fmt.Sprintf("%-6s %-22s %-7s %-7s %s", "PROTO", "LOCAL IP", "PORT", "PID", "PROCESS"), ansiBold, noColor))
	for _, e := range entries {
		pidStr := "-"
		if e.PID > 0 {
			pidStr = fmt.Sprintf("%d", e.PID)
		}
		proc := e.Process
		if proc == "" {
			proc = "-"
		}
		fmt.Fprintf(&b, "%-6s %-22s %-7d %-7s %s\n", e.Protocol, e.LocalIP, e.Port, pidStr, proc)
	}
	return b.String()
}

// FormatEnvAudit renders a concise report for an envfile.EnvAuditResult.
func FormatEnvAudit(res envfile.EnvAuditResult) string {
	var b strings.Builder
	target := res.TargetFile
	if target == "" {
		target = "(none)"
	}
	fmt.Fprintf(&b, "env audit: %s\n", res.Dir)
	fmt.Fprintf(&b, "  reference: %s | target: %s | matched: %d\n", res.ReferenceFile, target, res.Matched)
	fmt.Fprintf(&b, "  missing (%d): %s\n", len(res.Missing), joinOrNone(res.Missing))
	fmt.Fprintf(&b, "  extra   (%d): %s\n", len(res.Extra), joinOrNone(res.Extra))
	fmt.Fprintf(&b, "  empty   (%d): %s\n", len(res.Empty), joinOrNone(res.Empty))
	return b.String()
}

// DiffSnapshots computes structured drift between baseline snapshot a and target snapshot b.
func DiffSnapshots(a, b doctor.SerixSnapshot) SnapshotDiff {
	diff := SnapshotDiff{
		BeforeHealth:   a.Summary.HealthScore,
		AfterHealth:    b.Summary.HealthScore,
		HealthDelta:    b.Summary.HealthScore - a.Summary.HealthScore,
		InstalledDelta: b.Summary.ToolsInstalled - a.Summary.ToolsInstalled,
		MemoryDeltaMB:  b.System.Memory.TotalMB - a.System.Memory.TotalMB,
		DiskDeltaGB:    math.Round((b.System.Disk.TotalGB-a.System.Disk.TotalGB)*10) / 10,
		OSChanged:      a.System.OSName != b.System.OSName || a.System.OSVersion != b.System.OSVersion,
		KernelChanged:  a.System.Kernel != b.System.Kernel,
		ToolDrift:      make([]ToolDriftItem, 0),
	}

	mapA := make(map[string]doctor.ToolInfo, len(a.Tools))
	for _, t := range a.Tools {
		mapA[t.Name] = t
	}
	mapB := make(map[string]doctor.ToolInfo, len(b.Tools))
	for _, t := range b.Tools {
		mapB[t.Name] = t
	}

	nameSet := make(map[string]struct{}, len(mapA)+len(mapB))
	for n := range mapA {
		nameSet[n] = struct{}{}
	}
	for n := range mapB {
		nameSet[n] = struct{}{}
	}
	names := make([]string, 0, len(nameSet))
	for n := range nameSet {
		names = append(names, n)
	}
	sort.Strings(names)

	for _, name := range names {
		ta, okA := mapA[name]
		tb, okB := mapB[name]
		installedA := okA && ta.Installed
		installedB := okB && tb.Installed

		switch {
		case !installedA && installedB:
			diff.ToolDrift = append(diff.ToolDrift, ToolDriftItem{
				Name:         name,
				Category:     tb.Category,
				Kind:         "added",
				AfterVersion: tb.Version,
				AfterSource:  tb.Source,
			})
		case installedA && !installedB:
			diff.ToolDrift = append(diff.ToolDrift, ToolDriftItem{
				Name:          name,
				Category:      ta.Category,
				Kind:          "removed",
				BeforeVersion: ta.Version,
				BeforeSource:  ta.Source,
			})
		case !installedA && !installedB:
			diff.UnchangedTools++
		case ta.Version != tb.Version:
			diff.ToolDrift = append(diff.ToolDrift, ToolDriftItem{
				Name:          name,
				Category:      tb.Category,
				Kind:          "changed",
				BeforeVersion: ta.Version,
				AfterVersion:  tb.Version,
				BeforeSource:  ta.Source,
				AfterSource:   tb.Source,
			})
		case ta.Source != tb.Source:
			diff.ToolDrift = append(diff.ToolDrift, ToolDriftItem{
				Name:          name,
				Category:      tb.Category,
				Kind:          "source_changed",
				BeforeVersion: ta.Version,
				AfterVersion:  tb.Version,
				BeforeSource:  ta.Source,
				AfterSource:   tb.Source,
			})
		default:
			diff.UnchangedTools++
		}
	}
	return diff
}

// FormatSnapshotDiff renders a readable summary of SnapshotDiff.
func FormatSnapshotDiff(d SnapshotDiff, noColor bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s  health %d -> %d (%+d)  |  installed %+d  |  memory %+d MiB  |  disk %+.1f GiB\n",
		colorize("snapshot diff", ansiBold, noColor),
		d.BeforeHealth, d.AfterHealth, d.HealthDelta,
		d.InstalledDelta, d.MemoryDeltaMB, d.DiskDeltaGB,
	)
	if d.OSChanged {
		b.WriteString("  os: changed\n")
	}
	if d.KernelChanged {
		b.WriteString("  kernel: changed\n")
	}
	if len(d.ToolDrift) == 0 {
		fmt.Fprintf(&b, "  no tool drift (%d unchanged)\n", d.UnchangedTools)
		return b.String()
	}

	fmt.Fprintf(&b, "  tool drift (%d changed, %d unchanged):\n", len(d.ToolDrift), d.UnchangedTools)
	for _, item := range d.ToolDrift {
		switch item.Kind {
		case "added":
			fmt.Fprintf(&b, "    %s %-10s %s (%s)\n", colorize("+", ansiGreen, noColor), item.Name, item.AfterVersion, item.AfterSource)
		case "removed":
			fmt.Fprintf(&b, "    %s %-10s %s (%s)\n", colorize("-", ansiRed, noColor), item.Name, item.BeforeVersion, item.BeforeSource)
		case "changed":
			fmt.Fprintf(&b, "    %s %-10s %s -> %s\n", colorize("~", ansiYellow, noColor), item.Name, item.BeforeVersion, item.AfterVersion)
		case "source_changed":
			fmt.Fprintf(&b, "    %s %-10s source %s -> %s (%s)\n", colorize("@", ansiCyan, noColor), item.Name, item.BeforeSource, item.AfterSource, item.AfterVersion)
		}
	}
	return b.String()
}

// RenderObsidianMarkdown renders a clean Obsidian-flavored Markdown note with YAML frontmatter.
func RenderObsidianMarkdown(snap doctor.SerixSnapshot) string {
	date := snap.GeneratedAt
	if len(date) >= 10 {
		date = date[:10]
	}
	var b strings.Builder

	b.WriteString("---\n")
	fmt.Fprintf(&b, "title: \"serixenv Environment Snapshot — %s\"\n", date)
	fmt.Fprintf(&b, "date: %s\n", date)
	b.WriteString("tags:\n  - byteserix\n  - serixenv\n  - wsl\n  - environment\n")
	fmt.Fprintf(&b, "schema: %s\n", snap.Schema)
	fmt.Fprintf(&b, "health_score: %d\n", snap.Summary.HealthScore)
	fmt.Fprintf(&b, "redacted: %t\n", snap.Redacted)
	b.WriteString("---\n\n")

	fmt.Fprintf(&b, "# serixenv Snapshot (%s)\n\n", date)
	fmt.Fprintf(&b, "> [!summary] Health Score: %d/100\n", snap.Summary.HealthScore)
	fmt.Fprintf(&b, "> OS: **%s** (`%s`, `%s`) · Installed: **%d/%d** · Checks: **%d pass / %d warn / %d fail** · Ports: **%d**\n\n",
		snap.System.OSName, snap.System.Kernel, snap.System.Arch,
		snap.Summary.ToolsInstalled, snap.Summary.ToolsTotal,
		snap.Summary.ChecksPass, snap.Summary.ChecksWarn, snap.Summary.ChecksFail,
		snap.Summary.PortsListening,
	)

	b.WriteString("## System\n\n")
	b.WriteString("| Field | Value |\n| --- | --- |\n")
	fmt.Fprintf(&b, "| OS | %s |\n", snap.System.OSName)
	fmt.Fprintf(&b, "| Kernel | `%s` |\n", snap.System.Kernel)
	fmt.Fprintf(&b, "| Arch / CPU | `%s` · %d cores |\n", snap.System.Arch, snap.System.CPUCount)
	fmt.Fprintf(&b, "| WSL | `%t` (v%s %s) |\n", snap.System.IsWSL, snap.System.WSLVersion, snap.System.WSLDistro)
	fmt.Fprintf(&b, "| Memory | %d / %d MiB (%d%%) |\n", snap.System.Memory.UsedMB, snap.System.Memory.TotalMB, snap.System.Memory.UsedPercent)
	fmt.Fprintf(&b, "| Disk (`/`) | %.1f / %.1f GiB (%d%%) |\n\n", snap.System.Disk.UsedGB, snap.System.Disk.TotalGB, snap.System.Disk.UsedPercent)

	b.WriteString("## Toolchain\n\n")
	b.WriteString("| Tool | Category | Version | Source | Shadowed |\n| --- | --- | --- | --- | --- |\n")
	for _, t := range snap.Tools {
		ver := t.Version
		if !t.Installed {
			ver = "missing"
		}
		shadow := "no"
		if t.Shadowed {
			shadow = "yes"
		}
		fmt.Fprintf(&b, "| `%s` | %s | `%s` | `%s` | %s |\n", t.Name, t.Category, ver, t.Source, shadow)
	}
	b.WriteString("\n")

	b.WriteString("## Doctor Checks\n\n")
	b.WriteString("| Status | Check | Detail |\n| --- | --- | --- |\n")
	for _, c := range snap.Checks {
		detail := strings.ReplaceAll(c.Detail, "|", `\|`)
		fmt.Fprintf(&b, "| `%s` | %s | %s |\n", strings.ToUpper(c.Status), c.Label, detail)
	}
	b.WriteString("\n")

	b.WriteString("## Listening Ports\n\n")
	if len(snap.Ports) == 0 {
		b.WriteString("No listening ports captured.\n")
	} else {
		b.WriteString("| Protocol | Local IP | Port | PID | Process |\n| --- | --- | --- | --- | --- |\n")
		for _, p := range snap.Ports {
			fmt.Fprintf(&b, "| `%s` | `%s` | %d | %d | `%s` |\n", p.Protocol, p.LocalIP, p.Port, p.PID, p.Process)
		}
	}
	return b.String()
}

func statusBadge(status string, noColor bool) string {
	switch status {
	case "pass":
		return colorize("[PASS]", ansiGreen, noColor)
	case "warn":
		return colorize("[WARN]", ansiYellow, noColor)
	default:
		return colorize("[FAIL]", ansiRed, noColor)
	}
}

func colorize(s, code string, noColor bool) string {
	if noColor {
		return s
	}
	return code + s + ansiReset
}

func joinOrNone(items []string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, ", ")
}
