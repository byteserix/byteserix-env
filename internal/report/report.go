package report

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/byteserix/byteserix-env/internal/dockercheck"
	"github.com/byteserix/byteserix-env/internal/doctor"
	"github.com/byteserix/byteserix-env/internal/envfile"
	"github.com/byteserix/byteserix-env/internal/pathaudit"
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

	gradePart := ""
	if snap.HealthBreakdown != nil && snap.HealthBreakdown.Grade != "" {
		gradePart = fmt.Sprintf(" (%s)", snap.HealthBreakdown.Grade)
	}
	fmt.Fprintf(&b, "%s  health %d/100%s  |  tools %d/%d  |  checks %d pass / %d warn / %d fail  |  ports %d\n",
		colorize("serixenv doctor", ansiBold, noColor),
		snap.Summary.HealthScore,
		gradePart,
		snap.Summary.ToolsInstalled, snap.Summary.ToolsTotal,
		snap.Summary.ChecksPass, snap.Summary.ChecksWarn, snap.Summary.ChecksFail,
		snap.Summary.PortsListening,
	)
	metaParts := make([]string, 0, 5)
	if snap.System.Platform != "" {
		metaParts = append(metaParts, snap.System.Platform)
	}
	if snap.System.DistroFamily != "" && snap.System.DistroFamily != "other" {
		metaParts = append(metaParts, snap.System.DistroFamily)
	}
	if snap.System.PackageManager != "" {
		metaParts = append(metaParts, "pkg:"+snap.System.PackageManager)
	}
	if snap.System.InitSystem != "" {
		metaParts = append(metaParts, "init:"+snap.System.InitSystem)
	}
	if snap.System.IsContainer {
		metaParts = append(metaParts, "container")
	}
	if snap.System.CIProvider != "" {
		metaParts = append(metaParts, "ci:"+snap.System.CIProvider)
	}
	metaStr := ""
	if len(metaParts) > 0 {
		metaStr = "  [" + strings.Join(metaParts, " · ") + "]"
	}
	fmt.Fprintf(&b, "%s  %s  kernel %s  %s  %d CPU  RAM %d/%d MiB (%d%%)  Disk %.1f/%.1f GiB (%d%%)%s\n\n",
		colorize("system", ansiCyan, noColor),
		snap.System.OSName,
		snap.System.Kernel,
		snap.System.Arch,
		snap.System.CPUCount,
		snap.System.Memory.UsedMB, snap.System.Memory.TotalMB, snap.System.Memory.UsedPercent,
		snap.System.Disk.UsedGB, snap.System.Disk.TotalGB, snap.System.Disk.UsedPercent,
		metaStr,
	)

	if snap.HealthBreakdown != nil {
		hb := snap.HealthBreakdown
		b.WriteString(colorize("HEALTH BREAKDOWN\n", ansiBold, noColor))
		fmt.Fprintf(&b, "  total %d/100 [%s]  |  sys %d/25  |  tools %d/30  |  path %d/15  |  container %d/15  |  sec %d/15\n",
			hb.Total, hb.Grade, hb.SystemScore, hb.ToolchainScore, hb.PathScore, hb.ContainerScore, hb.SecurityScore,
		)
		for _, fix := range hb.TopFixes {
			fmt.Fprintf(&b, "  %s %s\n", colorize("fix:", ansiYellow, noColor), fix)
		}
		b.WriteString("\n")
	}

	b.WriteString(colorize("TOOLCHAIN\n", ansiBold, noColor))
	fmt.Fprintf(&b, "%-10s %-10s %-12s %-10s %s\n", "TOOL", "CATEGORY", "VERSION", "SOURCE", "PATH")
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
		fmt.Fprintf(&b, "%-10s %-10s %-12s %-10s %s\n", t.Name, t.Category, ver, src, path)
	}

	b.WriteString("\n" + colorize("CHECKS\n", ansiBold, noColor))
	for _, c := range snap.Checks {
		badge := statusBadge(c.Status, noColor)
		fmt.Fprintf(&b, "%s  %-28s %s\n", badge, c.Label, c.Detail)
		if c.Hint != "" {
			fmt.Fprintf(&b, "        %s\n", colorize("hint: "+c.Hint, ansiDim, noColor))
		}
	}

	if snap.PathAudit != nil {
		b.WriteString("\n" + colorize("PATH AUDIT\n", ansiBold, noColor))
		fmt.Fprintf(&b, "  %s\n", snap.PathAudit.Summary)
	}

	if snap.Docker != nil {
		b.WriteString("\n" + colorize("CONTAINERS\n", ansiBold, noColor))
		if !snap.Docker.Available {
			b.WriteString("  no container engine detected (docker/podman)\n")
		} else {
			state := "stopped"
			if snap.Docker.DaemonRunning {
				state = "running"
			}
			fmt.Fprintf(&b, "  %s %s (%s)  |  %d running / %d stopped / %d images  |  %d compose services\n",
				snap.Docker.Engine, snap.Docker.Version, state,
				snap.Docker.ContainersRunning, snap.Docker.ContainersStopped, snap.Docker.ImagesCount,
				len(snap.Docker.ComposeServices),
			)
		}
	}

	if len(snap.PortConflicts) > 0 {
		b.WriteString("\n" + colorize("PORT CONFLICTS / ADVISORIES\n", ansiBold, noColor))
		for _, c := range snap.PortConflicts {
			fmt.Fprintf(&b, "  :%-5d %-5s %s (next free: %d)\n", c.Port, c.Protocol, c.Reason, c.NextFreePort)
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

// FormatPathAudit renders a detailed CLI report for pathaudit.PathAuditResult.
func FormatPathAudit(res pathaudit.PathAuditResult, noColor bool) string {
	var b strings.Builder
	badge := colorize("[CLEAN]", ansiGreen, noColor)
	if !res.Healthy {
		badge = colorize("[ISSUES]", ansiYellow, noColor)
	}
	fmt.Fprintf(&b, "%s %s  (%d total entries, %d unique dirs)\n",
		colorize("serixenv path", ansiBold, noColor),
		badge,
		res.TotalEntries,
		res.UniqueDirs,
	)
	fmt.Fprintf(&b, "  summary: %s\n", res.Summary)

	if len(res.MissingDirs) > 0 {
		b.WriteString("\n" + colorize("MISSING DIRECTORIES\n", ansiRed, noColor))
		for _, d := range res.MissingDirs {
			fmt.Fprintf(&b, "  - %s\n", d)
		}
	}
	if len(res.DuplicateDirs) > 0 {
		b.WriteString("\n" + colorize("DUPLICATE DIRECTORIES\n", ansiYellow, noColor))
		for _, d := range res.DuplicateDirs {
			fmt.Fprintf(&b, "  ~ %s\n", d)
		}
	}
	if len(res.RelativeEntries) > 0 {
		b.WriteString("\n" + colorize("RELATIVE / EMPTY ENTRIES\n", ansiRed, noColor))
		for _, d := range res.RelativeEntries {
			label := d
			if label == "" {
				label = "(empty)"
			}
			fmt.Fprintf(&b, "  ! %s\n", label)
		}
	}
	if len(res.Conflicts) > 0 {
		b.WriteString("\n" + colorize("SHADOWED EXECUTABLES\n", ansiYellow, noColor))
		for _, c := range res.Conflicts {
			fmt.Fprintf(&b, "  * %-10s active=%s\n", c.Tool, c.ActivePath)
			for _, sp := range c.ShadowedPaths {
				fmt.Fprintf(&b, "               shadow=%s\n", sp)
			}
			if c.Suggestion != "" {
				fmt.Fprintf(&b, "               %s\n", colorize("hint: "+c.Suggestion, ansiDim, noColor))
			}
		}
	}
	return b.String()
}

// FormatDockerReport renders container runtime state and Compose service audits.
func FormatDockerReport(info dockercheck.DockerEnvInfo, noColor bool) string {
	var b strings.Builder
	if !info.Available {
		fmt.Fprintf(&b, "%s  no container engine found (docker/podman)\n", colorize("serixenv docker", ansiBold, noColor))
	} else {
		state := colorize("stopped", ansiYellow, noColor)
		if info.DaemonRunning {
			state = colorize("running", ansiGreen, noColor)
		}
		rootless := ""
		if info.Rootless {
			rootless = " [rootless]"
		}
		fmt.Fprintf(&b, "%s  %s %s%s  (%s)  |  %d running / %d stopped / %d images\n",
			colorize("serixenv docker", ansiBold, noColor),
			info.Engine, info.Version, rootless, state,
			info.ContainersRunning, info.ContainersStopped, info.ImagesCount,
		)
	}

	if len(info.ComposeFiles) > 0 {
		fmt.Fprintf(&b, "\n%s (%s)\n", colorize("COMPOSE SERVICES", ansiBold, noColor), strings.Join(info.ComposeFiles, ", "))
		fmt.Fprintf(&b, "%-16s %-10s %-18s %-14s %s\n", "SERVICE", "STATUS", "PORTS", "HEALTHCHECK", "IMAGE / BUILD")
		for _, svc := range info.ComposeServices {
			portsList := make([]string, 0, len(svc.Ports))
			for _, pm := range svc.Ports {
				portsList = append(portsList, fmt.Sprintf("%d:%d/%s", pm.HostPort, pm.ContainerPort, pm.Protocol))
			}
			portStr := joinOrNone(portsList)
			hc := "no"
			if svc.HasHealthcheck {
				hc = "yes"
			}
			src := svc.Image
			if src == "" {
				src = "build:" + svc.Build
			}
			fmt.Fprintf(&b, "%-16s %-10s %-18s %-14s %s\n", svc.Name, svc.Status, portStr, hc, src)
			if len(svc.MissingEnvFiles) > 0 {
				fmt.Fprintf(&b, "  %s missing env_file: %s\n", colorize("warn:", ansiYellow, noColor), strings.Join(svc.MissingEnvFiles, ", "))
			}
			if len(svc.PortConflicts) > 0 {
				vals := make([]string, 0, len(svc.PortConflicts))
				for _, p := range svc.PortConflicts {
					vals = append(vals, fmt.Sprintf("%d", p))
				}
				fmt.Fprintf(&b, "  %s port already listening: %s\n", colorize("warn:", ansiRed, noColor), strings.Join(vals, ", "))
			}
		}
	} else {
		b.WriteString("\nNo compose.yaml / docker-compose.yml found in working directory.\n")
	}

	if len(info.Warnings) > 0 {
		b.WriteString("\n" + colorize("WARNINGS\n", ansiYellow, noColor))
		for _, w := range info.Warnings {
			fmt.Fprintf(&b, "  ! %s\n", w)
		}
	}
	return b.String()
}

// FormatPortConflicts renders OS-aware conflict analysis and remediation suggestions.
func FormatPortConflicts(conflicts []ports.PortConflict, noColor bool) string {
	if len(conflicts) == 0 {
		return colorize("No port conflicts or occupied common dev ports detected.\n", ansiGreen, noColor)
	}
	var b strings.Builder
	b.WriteString(colorize("PORT CONFLICT ADVISOR\n", ansiBold, noColor))
	for _, c := range conflicts {
		fmt.Fprintf(&b, "\n  %s %s (next free: %d)\n",
			colorize(fmt.Sprintf(":%d/%s", c.Port, c.Protocol), ansiYellow, noColor),
			c.Reason,
			c.NextFreePort,
		)
		for _, ref := range c.Processes {
			proc := ref.Process
			if proc == "" {
				proc = "unknown"
			}
			fmt.Fprintf(&b, "    owner: pid=%d process=%s local=%s\n", ref.PID, proc, ref.LocalIP)
		}
		for _, sug := range c.Suggestions {
			fmt.Fprintf(&b, "    %s %s\n", colorize("→", ansiCyan, noColor), sug)
		}
	}
	return b.String()
}

// RenderSnapshotDiffMarkdown renders a Markdown report for a SnapshotDiff.
func RenderSnapshotDiffMarkdown(d SnapshotDiff) string {
	var b strings.Builder
	b.WriteString("## Snapshot Drift Report\n\n")
	fmt.Fprintf(&b, "> **Health:** %d → %d (**%+d**) · **Tools Installed:** %+d · **Memory:** %+d MiB · **Disk:** %+.1f GiB\n\n",
		d.BeforeHealth, d.AfterHealth, d.HealthDelta, d.InstalledDelta, d.MemoryDeltaMB, d.DiskDeltaGB)
	if d.OSChanged || d.KernelChanged {
		b.WriteString("- **OS Changed:** " + fmt.Sprintf("%t", d.OSChanged) + "\n")
		b.WriteString("- **Kernel Changed:** " + fmt.Sprintf("%t", d.KernelChanged) + "\n\n")
	}
	if len(d.ToolDrift) == 0 {
		fmt.Fprintf(&b, "No tool drift detected (%d unchanged).\n", d.UnchangedTools)
		return b.String()
	}
	b.WriteString("| Tool | Category | Change | Before | After |\n| --- | --- | --- | --- | --- |\n")
	for _, item := range d.ToolDrift {
		before := item.BeforeVersion
		if item.BeforeSource != "" {
			before = fmt.Sprintf("%s (%s)", before, item.BeforeSource)
		}
		if before == "" {
			before = "—"
		}
		after := item.AfterVersion
		if item.AfterSource != "" {
			after = fmt.Sprintf("%s (%s)", after, item.AfterSource)
		}
		if after == "" {
			after = "—"
		}
		fmt.Fprintf(&b, "| `%s` | %s | `%s` | %s | %s |\n", item.Name, item.Category, item.Kind, before, after)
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
	b.WriteString("tags:\n  - byteserix\n  - serixenv\n  - environment\n")
	fmt.Fprintf(&b, "schema: %s\n", snap.Schema)
	fmt.Fprintf(&b, "health_score: %d\n", snap.Summary.HealthScore)
	if snap.HealthBreakdown != nil && snap.HealthBreakdown.Grade != "" {
		fmt.Fprintf(&b, "health_grade: %s\n", snap.HealthBreakdown.Grade)
	}
	if snap.System.Platform != "" {
		fmt.Fprintf(&b, "platform: %s\n", snap.System.Platform)
	}
	if snap.System.DistroFamily != "" {
		fmt.Fprintf(&b, "distro_family: %s\n", snap.System.DistroFamily)
	}
	if snap.System.PackageManager != "" {
		fmt.Fprintf(&b, "package_manager: %s\n", snap.System.PackageManager)
	}
	fmt.Fprintf(&b, "redacted: %t\n", snap.Redacted)
	b.WriteString("---\n\n")

	fmt.Fprintf(&b, "# serixenv Snapshot (%s)\n\n", date)
	gradeSuffix := ""
	if snap.HealthBreakdown != nil && snap.HealthBreakdown.Grade != "" {
		gradeSuffix = " (" + snap.HealthBreakdown.Grade + ")"
	}
	fmt.Fprintf(&b, "> [!summary] Health Score: %d/100%s\n", snap.Summary.HealthScore, gradeSuffix)
	fmt.Fprintf(&b, "> OS: **%s** (`%s`, `%s`) · Installed: **%d/%d** · Checks: **%d pass / %d warn / %d fail** · Ports: **%d**\n\n",
		snap.System.OSName, snap.System.Kernel, snap.System.Arch,
		snap.Summary.ToolsInstalled, snap.Summary.ToolsTotal,
		snap.Summary.ChecksPass, snap.Summary.ChecksWarn, snap.Summary.ChecksFail,
		snap.Summary.PortsListening,
	)

	if snap.HealthBreakdown != nil {
		hb := snap.HealthBreakdown
		b.WriteString("## Health Breakdown\n\n")
		b.WriteString("| Pillar | Score | Max |\n| --- | ---: | ---: |\n")
		fmt.Fprintf(&b, "| System | %d | 25 |\n", hb.SystemScore)
		fmt.Fprintf(&b, "| Toolchain | %d | 30 |\n", hb.ToolchainScore)
		fmt.Fprintf(&b, "| PATH Hygiene | %d | 15 |\n", hb.PathScore)
		fmt.Fprintf(&b, "| Containers | %d | 15 |\n", hb.ContainerScore)
		fmt.Fprintf(&b, "| Security | %d | 15 |\n", hb.SecurityScore)
		fmt.Fprintf(&b, "| **Total (%s)** | **%d** | **100** |\n\n", hb.Grade, hb.Total)
		if len(hb.TopFixes) > 0 {
			b.WriteString("**Top Fixes:**\n")
			for _, fix := range hb.TopFixes {
				fmt.Fprintf(&b, "- %s\n", fix)
			}
			b.WriteString("\n")
		}
	}

	b.WriteString("## System\n\n")
	b.WriteString("| Field | Value |\n| --- | --- |\n")
	fmt.Fprintf(&b, "| OS | %s |\n", snap.System.OSName)
	if snap.System.Platform != "" {
		fmt.Fprintf(&b, "| Platform | `%s` |\n", snap.System.Platform)
	}
	if snap.System.DistroFamily != "" {
		fmt.Fprintf(&b, "| Distro Family | `%s` |\n", snap.System.DistroFamily)
	}
	if snap.System.PackageManager != "" {
		fmt.Fprintf(&b, "| Package Manager | `%s` |\n", snap.System.PackageManager)
	}
	if snap.System.InitSystem != "" {
		fmt.Fprintf(&b, "| Init System | `%s` |\n", snap.System.InitSystem)
	}
	if snap.System.IsContainer {
		b.WriteString("| Container | `true` |\n")
	}
	if snap.System.CIProvider != "" {
		fmt.Fprintf(&b, "| CI Provider | `%s` |\n", snap.System.CIProvider)
	}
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

	if snap.PathAudit != nil {
		b.WriteString("## PATH Audit\n\n")
		fmt.Fprintf(&b, "- **Summary:** %s\n", snap.PathAudit.Summary)
		fmt.Fprintf(&b, "- **Entries:** %d total · %d unique\n", snap.PathAudit.TotalEntries, snap.PathAudit.UniqueDirs)
		if len(snap.PathAudit.MissingDirs) > 0 {
			fmt.Fprintf(&b, "- **Missing:** `%s`\n", strings.Join(snap.PathAudit.MissingDirs, "`, `"))
		}
		if len(snap.PathAudit.DuplicateDirs) > 0 {
			fmt.Fprintf(&b, "- **Duplicates:** `%s`\n", strings.Join(snap.PathAudit.DuplicateDirs, "`, `"))
		}
		if len(snap.PathAudit.RelativeEntries) > 0 {
			fmt.Fprintf(&b, "- **Relative/Empty:** `%d`\n", len(snap.PathAudit.RelativeEntries))
		}
		b.WriteString("\n")
	}

	if snap.Docker != nil {
		b.WriteString("## Docker & Compose\n\n")
		if !snap.Docker.Available {
			b.WriteString("No container engine detected.\n\n")
		} else {
			fmt.Fprintf(&b, "- **Engine:** `%s %s` (daemon running: `%t`, rootless: `%t`)\n",
				snap.Docker.Engine, snap.Docker.Version, snap.Docker.DaemonRunning, snap.Docker.Rootless)
			fmt.Fprintf(&b, "- **Counts:** %d running / %d stopped / %d images\n\n",
				snap.Docker.ContainersRunning, snap.Docker.ContainersStopped, snap.Docker.ImagesCount)
			if len(snap.Docker.ComposeServices) > 0 {
				b.WriteString("| Service | Status | Image/Build | Ports | Healthcheck |\n| --- | --- | --- | --- | --- |\n")
				for _, svc := range snap.Docker.ComposeServices {
					src := svc.Image
					if src == "" {
						src = "build:" + svc.Build
					}
					ps := make([]string, 0, len(svc.Ports))
					for _, pm := range svc.Ports {
						ps = append(ps, fmt.Sprintf("%d:%d", pm.HostPort, pm.ContainerPort))
					}
					fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | `%s` | `%t` |\n",
						svc.Name, svc.Status, src, joinOrNone(ps), svc.HasHealthcheck)
				}
				b.WriteString("\n")
			}
		}
	}

	b.WriteString("## Listening Ports\n\n")
	if len(snap.Ports) == 0 {
		b.WriteString("No listening ports captured.\n")
	} else {
		b.WriteString("| Protocol | Local IP | Port | PID | Process |\n| --- | --- | --- | --- | --- |\n")
		for _, p := range snap.Ports {
			fmt.Fprintf(&b, "| `%s` | `%s` | %d | %d | `%s` |\n", p.Protocol, p.LocalIP, p.Port, p.PID, p.Process)
		}
	}

	if len(snap.PortConflicts) > 0 {
		b.WriteString("\n## Port Conflicts & Suggestions\n\n")
		for _, c := range snap.PortConflicts {
			fmt.Fprintf(&b, "- **:%d/%s** — %s (next free: `%d`)\n", c.Port, c.Protocol, c.Reason, c.NextFreePort)
			for _, sug := range c.Suggestions {
				fmt.Fprintf(&b, "  - %s\n", sug)
			}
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
