package dockercheck

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/byteserix/byteserix-env/internal/ports"
)

// ComposePortMapping captures one host:container port binding declared in Compose.
type ComposePortMapping struct {
	HostPort      int    `json:"host_port"`
	ContainerPort int    `json:"container_port"`
	Protocol      string `json:"protocol"`
	Raw           string `json:"raw"`
}

// ComposeServiceAudit captures static and live status for one Docker Compose service.
type ComposeServiceAudit struct {
	File            string               `json:"file"`
	Name            string               `json:"name"`
	Image           string               `json:"image,omitempty"`
	Build           string               `json:"build,omitempty"`
	Ports           []ComposePortMapping `json:"ports,omitempty"`
	EnvFiles        []string             `json:"env_files,omitempty"`
	MissingEnvFiles []string             `json:"missing_env_files,omitempty"`
	HasHealthcheck  bool                 `json:"has_healthcheck"`
	DependsOn       []string             `json:"depends_on,omitempty"`
	PortConflicts   []int                `json:"port_conflicts,omitempty"`
	Status          string               `json:"status,omitempty"`
}

// DockerEnvInfo captures Docker/Podman runtime state and Compose service audits.
type DockerEnvInfo struct {
	Available         bool                  `json:"available"`
	Engine            string                `json:"engine"` // "docker", "podman", "none"
	DaemonRunning     bool                  `json:"daemon_running"`
	Version           string                `json:"version,omitempty"`
	Rootless          bool                  `json:"rootless,omitempty"`
	Context           string                `json:"context,omitempty"`
	ContainersRunning int                   `json:"containers_running"`
	ContainersStopped int                   `json:"containers_stopped"`
	ImagesCount       int                   `json:"images_count"`
	ComposeFiles      []string              `json:"compose_files,omitempty"`
	ComposeServices   []ComposeServiceAudit `json:"compose_services,omitempty"`
	Warnings          []string              `json:"warnings,omitempty"`
}

var (
	semverRe      = regexp.MustCompile(`\d+(?:\.\d+)+`)
	composeNames  = []string{"compose.yaml", "compose.yml", "docker-compose.yml", "docker-compose.yaml"}
	portMappingRe = regexp.MustCompile(`^(?:\d+\.\d+\.\d+\.\d+:)?(\d+):(\d+)(?:/(tcp|udp))?$`)
)

// ParseComposeFile extracts service definitions from a Docker Compose YAML file (zero deps).
func ParseComposeFile(raw string) []ComposeServiceAudit {
	lines := strings.Split(raw, "\n")
	services := make([]ComposeServiceAudit, 0)

	inServices := false
	servicesIndent := -1
	svcIndent := -1
	propIndent := -1
	var current *ComposeServiceAudit
	currentListProp := ""

	flush := func() {
		if current != nil {
			services = append(services, *current)
			current = nil
		}
	}

	for _, rawLine := range lines {
		lineNoComment := stripYAMLComment(rawLine)
		trimmed := strings.TrimSpace(lineNoComment)
		if trimmed == "" {
			continue
		}
		indent := countLeadingSpaces(lineNoComment)

		if indent == 0 && strings.HasSuffix(trimmed, ":") {
			flush()
			key := strings.TrimSuffix(trimmed, ":")
			inServices = key == "services"
			servicesIndent = indent
			svcIndent = -1
			propIndent = -1
			currentListProp = ""
			continue
		}
		if !inServices || indent <= servicesIndent {
			continue
		}

		// Service header
		if svcIndent == -1 || (indent == svcIndent && !strings.HasPrefix(trimmed, "-")) {
			if strings.HasSuffix(trimmed, ":") {
				flush()
				svcIndent = indent
				propIndent = -1
				currentListProp = ""
				name := strings.TrimSpace(strings.TrimSuffix(trimmed, ":"))
				current = &ComposeServiceAudit{
					Name:   name,
					Status: "defined",
				}
				continue
			}
		}
		if current == nil {
			continue
		}

		// List item under ports / env_file / depends_on
		if strings.HasPrefix(trimmed, "-") && currentListProp != "" {
			val := unquote(strings.TrimSpace(strings.TrimPrefix(trimmed, "-")))
			switch currentListProp {
			case "ports":
				if pm, ok := parsePortMapping(val); ok {
					current.Ports = append(current.Ports, pm)
				}
			case "env_file":
				// Ignore map-style `- path:` handled simply below
				if strings.HasPrefix(val, "path:") {
					val = unquote(strings.TrimSpace(strings.TrimPrefix(val, "path:")))
				}
				if val != "" {
					current.EnvFiles = append(current.EnvFiles, val)
				}
			case "depends_on":
				if idx := strings.Index(val, ":"); idx >= 0 {
					val = strings.TrimSpace(val[:idx])
				}
				if val != "" {
					current.DependsOn = append(current.DependsOn, val)
				}
			}
			continue
		}

		// Property line under current service
		if propIndent == -1 {
			propIndent = indent
		}
		if indent == propIndent {
			currentListProp = ""
			k, v, ok := strings.Cut(trimmed, ":")
			if !ok {
				continue
			}
			key := strings.TrimSpace(k)
			val := unquote(strings.TrimSpace(v))
			switch key {
			case "image":
				current.Image = val
			case "build":
				if val == "" {
					current.Build = "."
				} else {
					current.Build = val
				}
			case "healthcheck":
				current.HasHealthcheck = true
			case "ports":
				currentListProp = "ports"
			case "env_file":
				if val != "" {
					current.EnvFiles = append(current.EnvFiles, val)
				} else {
					currentListProp = "env_file"
				}
			case "depends_on":
				currentListProp = "depends_on"
			}
		}
	}
	flush()
	return services
}

// InspectDocker checks Docker/Podman availability, daemon health, counts, and audits Compose files in workDir.
func InspectDocker(workDir string, listeningPorts []ports.PortEntry) DockerEnvInfo {
	info := DockerEnvInfo{
		Engine:          "none",
		ComposeFiles:    make([]string, 0),
		ComposeServices: make([]ComposeServiceAudit, 0),
		Warnings:        make([]string, 0),
	}

	engine := ""
	for _, cand := range []string{"docker", "podman"} {
		if _, err := exec.LookPath(cand); err == nil {
			engine = cand
			break
		}
	}
	if engine != "" {
		info.Available = true
		info.Engine = engine
		if out, err := runCmd(engine, "--version"); err == nil {
			if m := semverRe.FindString(out); m != "" {
				info.Version = m
			} else {
				info.Version = out
			}
		}
		if out, err := runCmd(engine, "info", "--format", "{{json .}}"); err == nil && strings.HasPrefix(out, "{") {
			info.DaemonRunning = true
			var parsed struct {
				SecurityOptions []string `json:"SecurityOptions"`
				ContainersRun   int      `json:"ContainersRunning"`
				ContainersStop  int      `json:"ContainersStopped"`
				Images          int      `json:"Images"`
				Host            struct {
					Security struct {
						Rootless bool `json:"rootless"`
					} `json:"security"`
				} `json:"host"`
			}
			if jErr := json.Unmarshal([]byte(out), &parsed); jErr == nil {
				info.ContainersRunning = parsed.ContainersRun
				info.ContainersStopped = parsed.ContainersStop
				info.ImagesCount = parsed.Images
				info.Rootless = parsed.Host.Security.Rootless
				for _, opt := range parsed.SecurityOptions {
					if strings.Contains(strings.ToLower(opt), "rootless") {
						info.Rootless = true
					}
				}
			}
		} else if engine == "docker" {
			info.Warnings = append(info.Warnings, "Docker CLI is installed, but daemon is not reachable.")
		}
	}

	if workDir == "" {
		workDir = "."
	}
	busyPortSet := make(map[int]struct{}, len(listeningPorts))
	for _, p := range listeningPorts {
		busyPortSet[p.Port] = struct{}{}
	}

	for _, name := range composeNames {
		full := filepath.Join(workDir, name)
		b, err := os.ReadFile(full)
		if err != nil {
			continue
		}
		info.ComposeFiles = append(info.ComposeFiles, name)
		svcs := ParseComposeFile(string(b))
		for i := range svcs {
			svcs[i].File = name
			for _, ef := range svcs[i].EnvFiles {
				efPath := ef
				if !filepath.IsAbs(efPath) {
					efPath = filepath.Join(workDir, ef)
				}
				if _, sErr := os.Stat(efPath); sErr != nil {
					svcs[i].MissingEnvFiles = append(svcs[i].MissingEnvFiles, ef)
					info.Warnings = append(info.Warnings, fmt.Sprintf("Compose service %q references missing env_file %q", svcs[i].Name, ef))
				}
			}
			for _, pm := range svcs[i].Ports {
				if _, busy := busyPortSet[pm.HostPort]; busy {
					svcs[i].PortConflicts = append(svcs[i].PortConflicts, pm.HostPort)
					info.Warnings = append(info.Warnings, fmt.Sprintf("Compose service %q host port %d is already listening", svcs[i].Name, pm.HostPort))
				}
			}
		}
		info.ComposeServices = append(info.ComposeServices, svcs...)
	}

	// Best-effort live compose service states when daemon is running
	if info.DaemonRunning && len(info.ComposeFiles) > 0 && engine == "docker" {
		if out, err := runCmd("docker", "compose", "ps", "--format", "json"); err == nil && out != "" {
			applyComposePS(info.ComposeServices, out)
		}
	}

	return info
}

func applyComposePS(services []ComposeServiceAudit, raw string) {
	statusByName := make(map[string]string)
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var row struct {
			Service string `json:"Service"`
			Name    string `json:"Name"`
			State   string `json:"State"`
		}
		if err := json.Unmarshal([]byte(line), &row); err == nil {
			if row.Service != "" && row.State != "" {
				statusByName[row.Service] = row.State
			}
		}
	}
	for i := range services {
		if st, ok := statusByName[services[i].Name]; ok {
			services[i].Status = st
		}
	}
}

func parsePortMapping(raw string) (ComposePortMapping, bool) {
	m := portMappingRe.FindStringSubmatch(strings.TrimSpace(raw))
	if len(m) < 3 {
		return ComposePortMapping{}, false
	}
	hostP, err1 := strconv.Atoi(m[1])
	contP, err2 := strconv.Atoi(m[2])
	if err1 != nil || err2 != nil {
		return ComposePortMapping{}, false
	}
	proto := m[3]
	if proto == "" {
		proto = "tcp"
	}
	return ComposePortMapping{
		HostPort:      hostP,
		ContainerPort: contP,
		Protocol:      proto,
		Raw:           raw,
	}, true
}

func stripYAMLComment(s string) string {
	inSingle := false
	inDouble := false
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		case '#':
			if !inSingle && !inDouble && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t') {
				return s[:i]
			}
		}
	}
	return s
}

func countLeadingSpaces(s string) int {
	n := 0
	for n < len(s) && s[n] == ' ' {
		n++
	}
	return n
}

func unquote(s string) string {
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		return s[1 : len(s)-1]
	}
	return s
}

func runCmd(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
