package doctor

import (
	"context"
	"fmt"
	"math"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/byteserix/byteserix-env/internal/ports"
	"github.com/byteserix/byteserix-env/internal/sysinfo"
)

const (
	SchemaVersion  = "serixenv/v1"
	DefaultVersion = "1.0.0"
	cmdTimeout     = 2 * time.Second
)

// ToolInfo captures installation, version, source, and PATH shadowing state.
type ToolInfo struct {
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Installed   bool     `json:"installed"`
	Version     string   `json:"version"`
	Path        string   `json:"path"`
	Source      string   `json:"source"`
	Shadowed    bool     `json:"shadowed"`
	ShadowPaths []string `json:"shadow_paths,omitempty"`
	Required    bool     `json:"required,omitempty"`
}

// DoctorCheck represents a single diagnostic check matching serixenv/v1.
type DoctorCheck struct {
	ID       string `json:"id"`
	Category string `json:"category"`
	Label    string `json:"label"`
	Status   string `json:"status"`
	Detail   string `json:"detail"`
	Hint     string `json:"hint,omitempty"`
}

// SnapshotSummary holds aggregated snapshot metrics matching serixenv/v1.
type SnapshotSummary struct {
	HealthScore    int `json:"health_score"`
	ToolsTotal     int `json:"tools_total"`
	ToolsInstalled int `json:"tools_installed"`
	ToolsMissing   int `json:"tools_missing"`
	ToolsShadowed  int `json:"tools_shadowed"`
	ChecksPass     int `json:"checks_pass"`
	ChecksWarn     int `json:"checks_warn"`
	ChecksFail     int `json:"checks_fail"`
	PortsListening int `json:"ports_listening"`
}

// SerixSnapshot is the top-level serixenv/v1 JSON document.
type SerixSnapshot struct {
	Schema      string             `json:"schema"`
	Version     string             `json:"version"`
	GeneratedAt string             `json:"generated_at"`
	Redacted    bool               `json:"redacted"`
	System      sysinfo.SystemInfo `json:"system"`
	Summary     SnapshotSummary    `json:"summary"`
	Tools       []ToolInfo         `json:"tools"`
	Checks      []DoctorCheck      `json:"checks"`
	Ports       []ports.PortEntry  `json:"ports"`
}

// Options configures a RunDoctor audit run.
type Options struct {
	Redact       bool
	IncludePorts bool
	Version      string
	GeneratedAt  string
}

// ToolSpec defines a developer tool audited by RunDoctor.
type ToolSpec struct {
	Name        string
	Category    string
	VersionArgs []string
	Required    bool
}

var semverTokenRe = regexp.MustCompile(`\d+(?:\.\d+)+[a-zA-Z0-9._-]*`)

// DefaultToolSpecs returns the 15 audited developer runtimes and utilities.
func DefaultToolSpecs() []ToolSpec {
	return []ToolSpec{
		{Name: "git", Category: "vcs", VersionArgs: []string{"--version"}, Required: true},
		{Name: "gh", Category: "vcs", VersionArgs: []string{"--version"}, Required: false},
		{Name: "node", Category: "runtime", VersionArgs: []string{"--version"}, Required: true},
		{Name: "pnpm", Category: "runtime", VersionArgs: []string{"--version"}, Required: true},
		{Name: "go", Category: "runtime", VersionArgs: []string{"version"}, Required: true},
		{Name: "rustc", Category: "runtime", VersionArgs: []string{"--version"}, Required: false},
		{Name: "cargo", Category: "runtime", VersionArgs: []string{"--version"}, Required: false},
		{Name: "python3", Category: "runtime", VersionArgs: []string{"--version"}, Required: true},
		{Name: "uv", Category: "runtime", VersionArgs: []string{"--version"}, Required: false},
		{Name: "mise", Category: "manager", VersionArgs: []string{"--version"}, Required: true},
		{Name: "podman", Category: "container", VersionArgs: []string{"--version"}, Required: false},
		{Name: "vercel", Category: "deploy", VersionArgs: []string{"--version"}, Required: false},
		{Name: "zsh", Category: "shell", VersionArgs: []string{"--version"}, Required: false},
		{Name: "tmux", Category: "shell", VersionArgs: []string{"-V"}, Required: false},
		{Name: "nvim", Category: "editor", VersionArgs: []string{"--version"}, Required: false},
	}
}

// ClassifyToolSource classifies an executable path as mise, cargo, local, system, or missing.
func ClassifyToolSource(path string) string {
	p := filepath.ToSlash(strings.TrimSpace(path))
	if p == "" {
		return "missing"
	}
	switch {
	case strings.Contains(p, "mise/shims") || strings.Contains(p, "mise/installs"):
		return "mise"
	case strings.Contains(p, ".cargo/bin"):
		return "cargo"
	case strings.Contains(p, "/.local/bin"):
		return "local"
	default:
		return "system"
	}
}

// FindExecutablePaths scans every directory in pathEnv for executable matches
// of name, deduplicating symlinked parent directories (e.g., /bin -> /usr/bin on Fedora).
func FindExecutablePaths(name string, pathEnv string) []string {
	dirs := filepath.SplitList(pathEnv)
	seenDirs := make(map[string]struct{}, len(dirs))
	seenPaths := make(map[string]struct{})
	found := make([]string, 0)

	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		cleanDir := filepath.Clean(dir)
		realDir := cleanDir
		if resolved, err := filepath.EvalSymlinks(cleanDir); err == nil {
			realDir = resolved
		}
		if _, dup := seenDirs[realDir]; dup {
			continue
		}
		seenDirs[realDir] = struct{}{}

		candidate := filepath.Join(cleanDir, name)
		st, err := os.Stat(candidate)
		if err != nil || st.IsDir() {
			continue
		}
		if st.Mode()&0o111 == 0 {
			continue
		}
		if _, dup := seenPaths[candidate]; dup {
			continue
		}
		seenPaths[candidate] = struct{}{}
		found = append(found, candidate)
	}
	return found
}

// ExtractVersion extracts a clean version token from tool --version output.
func ExtractVersion(raw string) string {
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if match := semverTokenRe.FindString(line); match != "" {
			return strings.TrimRight(match, ",.;:)")
		}
		return line
	}
	return ""
}

// RedactText scrubs /home/<username>, email, and username occurrences for safe sharing.
func RedactText(s, username, email string) string {
	if s == "" {
		return ""
	}
	out := s
	if username != "" && username != "user" {
		out = strings.ReplaceAll(out, "/home/"+username, "/home/user")
	}
	if email != "" {
		out = strings.ReplaceAll(out, email, "[redacted]")
	}
	if username != "" && username != "user" {
		out = strings.ReplaceAll(out, username, "user")
	}
	return out
}

// ComputeSummary calculates deterministic snapshot counts and a 0..100 health score.
func ComputeSummary(tools []ToolInfo, checks []DoctorCheck, portCount int) SnapshotSummary {
	sum := SnapshotSummary{
		ToolsTotal:     len(tools),
		PortsListening: portCount,
	}
	for _, t := range tools {
		if t.Installed {
			sum.ToolsInstalled++
		} else {
			sum.ToolsMissing++
		}
		if t.Shadowed {
			sum.ToolsShadowed++
		}
	}

	checkScore := 0.0
	for _, c := range checks {
		switch c.Status {
		case "pass":
			sum.ChecksPass++
			checkScore += 1.0
		case "warn":
			sum.ChecksWarn++
			checkScore += 0.6
		default:
			sum.ChecksFail++
		}
	}

	score := 0.0
	if len(checks) > 0 {
		score += (checkScore / float64(len(checks))) * 70.0
	} else {
		score += 70.0
	}
	if sum.ToolsTotal > 0 {
		score += (float64(sum.ToolsInstalled) / float64(sum.ToolsTotal)) * 30.0
	} else {
		score += 30.0
	}
	shadowPenalty := sum.ToolsShadowed * 2
	if shadowPenalty > 10 {
		shadowPenalty = 10
	}
	score -= float64(shadowPenalty)

	health := int(math.Round(score))
	if health < 0 {
		health = 0
	}
	if health > 100 {
		health = 100
	}
	sum.HealthScore = health
	return sum
}

// RunDoctor executes the full environment audit and returns a serixenv/v1 snapshot.
func RunDoctor(opts Options) SerixSnapshot {
	version := strings.TrimSpace(opts.Version)
	if version == "" {
		version = DefaultVersion
	}
	generatedAt := strings.TrimSpace(opts.GeneratedAt)
	if generatedAt == "" {
		generatedAt = time.Now().UTC().Format(time.RFC3339)
	}

	rawUser := detectRealUser()
	homeDir, _ := os.UserHomeDir()
	pathEnv := os.Getenv("PATH")

	sys := sysinfo.CollectSystemInfo(opts.Redact)
	tools := auditTools(DefaultToolSpecs(), pathEnv)

	gitName, _ := runCommand("git", "config", "--get", "user.name")
	gitEmail, _ := runCommand("git", "config", "--get", "user.email")

	checks := buildChecks(sys, tools, homeDir, gitName, gitEmail, opts.Redact)

	listening := make([]ports.PortEntry, 0)
	if opts.IncludePorts {
		if scanned, err := ports.ScanListeningPorts(""); err == nil {
			listening = scanned
		}
	}

	if opts.Redact {
		for i := range tools {
			tools[i].Path = RedactText(tools[i].Path, rawUser, gitEmail)
			for j := range tools[i].ShadowPaths {
				tools[i].ShadowPaths[j] = RedactText(tools[i].ShadowPaths[j], rawUser, gitEmail)
			}
		}
		for i := range checks {
			checks[i].Detail = RedactText(checks[i].Detail, rawUser, gitEmail)
			checks[i].Hint = RedactText(checks[i].Hint, rawUser, gitEmail)
		}
	}

	summary := ComputeSummary(tools, checks, len(listening))
	return SerixSnapshot{
		Schema:      SchemaVersion,
		Version:     version,
		GeneratedAt: generatedAt,
		Redacted:    opts.Redact,
		System:      sys,
		Summary:     summary,
		Tools:       tools,
		Checks:      checks,
		Ports:       listening,
	}
}

func auditTools(specs []ToolSpec, pathEnv string) []ToolInfo {
	tools := make([]ToolInfo, 0, len(specs))
	for _, spec := range specs {
		paths := FindExecutablePaths(spec.Name, pathEnv)
		info := ToolInfo{
			Name:     spec.Name,
			Category: spec.Category,
			Required: spec.Required,
			Source:   "missing",
		}
		if len(paths) > 0 {
			info.Installed = true
			info.Path = paths[0]
			info.Source = ClassifyToolSource(paths[0])
			if len(paths) > 1 {
				info.Shadowed = true
				info.ShadowPaths = paths[1:]
			}
			if out, err := runCommand(paths[0], spec.VersionArgs...); err == nil {
				info.Version = ExtractVersion(out)
			}
		}
		tools = append(tools, info)
	}
	return tools
}

func buildChecks(sys sysinfo.SystemInfo, tools []ToolInfo, homeDir, gitName, gitEmail string, redact bool) []DoctorCheck {
	checks := make([]DoctorCheck, 0, 10)

	// 1. OS / WSL2
	if sys.IsWSL {
		status := "pass"
		detail := fmt.Sprintf("%s on WSL%s", sys.OSName, sys.WSLVersion)
		hint := ""
		if sys.WSLDistro != "" {
			detail = fmt.Sprintf("%s (%s, WSL%s)", sys.OSName, sys.WSLDistro, sys.WSLVersion)
		}
		if sys.WSLVersion != "2" {
			status = "warn"
			hint = "Upgrade this distribution to WSL2 for better I/O and systemd support."
		}
		checks = append(checks, DoctorCheck{
			ID: "os-wsl", Category: "system", Label: "OS / WSL2 Environment",
			Status: status, Detail: detail, Hint: hint,
		})
	} else {
		detail := sys.OSName
		if detail == "" {
			detail = "Linux host"
		}
		checks = append(checks, DoctorCheck{
			ID: "os-wsl", Category: "system", Label: "OS / WSL2 Environment",
			Status: "pass", Detail: detail + " (native Linux)",
		})
	}

	// 2. Systemd
	if sys.SystemdEnabled {
		checks = append(checks, DoctorCheck{
			ID: "systemd", Category: "system", Label: "Systemd Init",
			Status: "pass", Detail: "systemd is enabled",
		})
	} else {
		checks = append(checks, DoctorCheck{
			ID: "systemd", Category: "system", Label: "Systemd Init",
			Status: "warn", Detail: "systemd is not enabled",
			Hint: "Set [boot] systemd=true in /etc/wsl.conf and restart WSL.",
		})
	}

	// 3. /mnt/c mount
	if sys.MntCMounted {
		checks = append(checks, DoctorCheck{
			ID: "mnt-c", Category: "system", Label: "Windows Drive Mount (/mnt/c)",
			Status: "pass", Detail: "/mnt/c is mounted and accessible",
		})
	} else {
		status := "pass"
		detail := "/mnt/c not mounted (native Linux)"
		hint := ""
		if sys.IsWSL {
			status = "warn"
			detail = "/mnt/c is not mounted"
			hint = "Enable automount in /etc/wsl.conf if Windows interop paths are needed."
		}
		checks = append(checks, DoctorCheck{
			ID: "mnt-c", Category: "system", Label: "Windows Drive Mount (/mnt/c)",
			Status: status, Detail: detail, Hint: hint,
		})
	}

	// 4. RAM headroom
	ramStatus := "pass"
	ramHint := ""
	switch {
	case sys.Memory.TotalMB == 0:
		ramStatus = "warn"
		ramHint = "Unable to read /proc/meminfo."
	case sys.Memory.UsedPercent > 92:
		ramStatus = "fail"
		ramHint = "Memory usage is critical. Increase memory in .wslconfig or stop idle processes."
	case sys.Memory.UsedPercent >= 80:
		ramStatus = "warn"
		ramHint = "Memory headroom is getting tight."
	}
	checks = append(checks, DoctorCheck{
		ID: "ram-headroom", Category: "resources", Label: "Memory Headroom",
		Status: ramStatus,
		Detail: fmt.Sprintf("%d MiB available / %d MiB total (%d%% used)", sys.Memory.AvailableMB, sys.Memory.TotalMB, sys.Memory.UsedPercent),
		Hint:   ramHint,
	})

	// 5. Disk headroom
	diskStatus := "pass"
	diskHint := ""
	switch {
	case sys.Disk.TotalGB <= 0:
		diskStatus = "warn"
		diskHint = "Unable to inspect root filesystem capacity."
	case sys.Disk.UsedPercent > 92 || sys.Disk.AvailableGB < 2:
		diskStatus = "fail"
		diskHint = "Free disk space on / immediately (prune caches or container images)."
	case sys.Disk.UsedPercent >= 80 || sys.Disk.AvailableGB < 10:
		diskStatus = "warn"
		diskHint = "Root filesystem free space is below recommended headroom."
	}
	checks = append(checks, DoctorCheck{
		ID: "disk-headroom", Category: "resources", Label: "Disk Headroom (/)",
		Status: diskStatus,
		Detail: fmt.Sprintf("%.1f GiB free / %.1f GiB total (%d%% used)", sys.Disk.AvailableGB, sys.Disk.TotalGB, sys.Disk.UsedPercent),
		Hint:   diskHint,
	})

	// 6. Git identity
	if gitName != "" && gitEmail != "" {
		detail := fmt.Sprintf("%s <%s>", gitName, gitEmail)
		if redact {
			detail = "user <[redacted]>"
		}
		checks = append(checks, DoctorCheck{
			ID: "git-identity", Category: "identity", Label: "Git Identity",
			Status: "pass", Detail: detail,
		})
	} else {
		checks = append(checks, DoctorCheck{
			ID: "git-identity", Category: "identity", Label: "Git Identity",
			Status: "warn", Detail: "user.name or user.email is not configured",
			Hint: "Run git config --global user.name and user.email.",
		})
	}

	// 7. SSH key presence (never reads key contents)
	sshKey := findSSHKeyPath(homeDir)
	if sshKey != "" {
		checks = append(checks, DoctorCheck{
			ID: "ssh-key", Category: "security", Label: "SSH Key Presence",
			Status: "pass", Detail: "Found " + sshKey,
		})
	} else {
		checks = append(checks, DoctorCheck{
			ID: "ssh-key", Category: "security", Label: "SSH Key Presence",
			Status: "warn", Detail: "No id_ed25519 or id_rsa key found in ~/.ssh",
			Hint: "Generate a key with ssh-keygen -t ed25519 for Git authentication.",
		})
	}

	// 8. mise on PATH
	miseInfo, hasMise := findTool(tools, "mise")
	if hasMise && miseInfo.Installed {
		checks = append(checks, DoctorCheck{
			ID: "mise-path", Category: "toolchain", Label: "mise Runtime Manager",
			Status: "pass", Detail: fmt.Sprintf("mise %s (%s)", miseInfo.Version, miseInfo.Path),
		})
	} else {
		checks = append(checks, DoctorCheck{
			ID: "mise-path", Category: "toolchain", Label: "mise Runtime Manager",
			Status: "warn", Detail: "mise not found on PATH",
			Hint: "Install mise and add ~/.local/share/mise/shims to PATH.",
		})
	}

	// 9. Core runtimes
	missingReq := make([]string, 0)
	for _, t := range tools {
		if t.Required && !t.Installed {
			missingReq = append(missingReq, t.Name)
		}
	}
	if len(missingReq) == 0 {
		checks = append(checks, DoctorCheck{
			ID: "core-runtimes", Category: "toolchain", Label: "Core Runtimes",
			Status: "pass", Detail: "All required core runtimes are installed",
		})
	} else {
		checks = append(checks, DoctorCheck{
			ID: "core-runtimes", Category: "toolchain", Label: "Core Runtimes",
			Status: "fail", Detail: "Missing required tools: " + strings.Join(missingReq, ", "),
			Hint: "Install missing runtimes via mise or system package manager.",
		})
	}

	// 10. PATH shadowing
	shadowed := make([]string, 0)
	for _, t := range tools {
		if t.Shadowed {
			shadowed = append(shadowed, t.Name)
		}
	}
	if len(shadowed) == 0 {
		checks = append(checks, DoctorCheck{
			ID: "path-shadowing", Category: "toolchain", Label: "PATH Shadowing",
			Status: "pass", Detail: "No shadowed executables detected",
		})
	} else {
		checks = append(checks, DoctorCheck{
			ID: "path-shadowing", Category: "toolchain", Label: "PATH Shadowing",
			Status: "warn", Detail: fmt.Sprintf("%d shadowed tool(s): %s", len(shadowed), strings.Join(shadowed, ", ")),
			Hint: "Review PATH order so mise shims or intended binaries take precedence.",
		})
	}

	return checks
}

func findSSHKeyPath(homeDir string) string {
	if homeDir == "" {
		return ""
	}
	for _, name := range []string{"id_ed25519", "id_rsa"} {
		candidate := filepath.Join(homeDir, ".ssh", name)
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			return candidate
		}
	}
	return ""
}

func findTool(tools []ToolInfo, name string) (ToolInfo, bool) {
	for _, t := range tools {
		if t.Name == name {
			return t, true
		}
	}
	return ToolInfo{}, false
}

func detectRealUser() string {
	if u, err := user.Current(); err == nil && u.Username != "" {
		return u.Username
	}
	return os.Getenv("USER")
}

func runCommand(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}
