package ports

import (
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
)

// PortEntry represents a listening TCP/UDP socket, matching serixenv/v1.
type PortEntry struct {
	Protocol string `json:"protocol"`
	LocalIP  string `json:"local_ip"`
	Port     int    `json:"port"`
	PID      int    `json:"pid"`
	Process  string `json:"process"`
	Inode    string `json:"inode"`
}

// PortOwnerRef identifies one process bound to a conflicting or busy port.
type PortOwnerRef struct {
	PID     int    `json:"pid"`
	Process string `json:"process"`
	LocalIP string `json:"local_ip"`
}

// PortConflict reports a port collision or occupied common dev port with OS-aware resolution steps.
type PortConflict struct {
	Port         int            `json:"port"`
	Protocol     string         `json:"protocol"`
	ServiceHint  string         `json:"service_hint,omitempty"`
	Reason       string         `json:"reason"`
	Processes    []PortOwnerRef `json:"processes"`
	Suggestions  []string       `json:"suggestions"`
	NextFreePort int            `json:"next_free_port"`
}

var commonDevPorts = map[int]string{
	3000:  "Next.js / Node dev",
	3001:  "Secondary web dev",
	4173:  "Vite preview",
	5173:  "Vite dev server",
	5432:  "PostgreSQL",
	6379:  "Redis",
	8000:  "Python / API dev",
	8080:  "HTTP / Go API",
	27017: "MongoDB",
}

// ParseProcNetTable parses a Linux /proc/net/{tcp,tcp6,udp} table and returns
// listening sockets (TCP state "0A", UDP state "07").
func ParseProcNetTable(raw string, protocol string) []PortEntry {
	proto := strings.ToLower(strings.TrimSpace(protocol))
	wantState := "0A"
	if proto == "udp" || proto == "udp6" {
		wantState = "07"
	}

	entries := make([]PortEntry, 0)
	lines := strings.Split(raw, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || (i == 0 && strings.HasPrefix(line, "sl")) {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 10 {
			continue
		}
		state := strings.ToUpper(fields[3])
		if state != wantState {
			continue
		}
		ip, port, ok := parseHexAddrPort(fields[1])
		if !ok || port <= 0 {
			continue
		}
		inode := fields[9]
		entries = append(entries, PortEntry{
			Protocol: proto,
			LocalIP:  ip,
			Port:     port,
			Inode:    inode,
		})
	}
	return entries
}

// ParseWindowsTasklistCSV parses `tasklist /FO CSV /NH` output into a PID->image name map.
func ParseWindowsTasklistCSV(raw string) map[int]string {
	out := make(map[int]string)
	r := csv.NewReader(strings.NewReader(raw))
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil {
		return out
	}
	for _, row := range rows {
		if len(row) < 2 {
			continue
		}
		pid, err := strconv.Atoi(strings.TrimSpace(row[1]))
		if err != nil || pid <= 0 {
			continue
		}
		out[pid] = strings.TrimSpace(row[0])
	}
	return out
}

// ParseWindowsNetstat parses `netstat -ano` output into listening PortEntry records.
func ParseWindowsNetstat(raw string, pidNames map[int]string) []PortEntry {
	entries := make([]PortEntry, 0)
	seen := make(map[string]struct{})
	for _, line := range strings.Split(raw, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) < 4 {
			continue
		}
		proto := strings.ToLower(fields[0])
		if proto != "tcp" && proto != "udp" {
			continue
		}
		localAddr := fields[1]
		var pidStr string
		if proto == "tcp" {
			if len(fields) < 5 || !strings.EqualFold(fields[3], "LISTENING") {
				continue
			}
			pidStr = fields[4]
		} else {
			pidStr = fields[3]
		}
		ip, port, ok := splitHostPortFlexible(localAddr)
		if !ok || port <= 0 {
			continue
		}
		if strings.Contains(ip, ":") && proto == "tcp" {
			proto = "tcp6"
		}
		pid, _ := strconv.Atoi(pidStr)
		procName := ""
		if pidNames != nil {
			procName = pidNames[pid]
		}
		key := fmt.Sprintf("%s|%s|%d", proto, ip, port)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		entries = append(entries, PortEntry{
			Protocol: proto,
			LocalIP:  ip,
			Port:     port,
			PID:      pid,
			Process:  procName,
		})
	}
	return entries
}

// ParseLsofPorts parses `lsof -nP -iTCP -sTCP:LISTEN` and `lsof -nP -iUDP` output on macOS.
func ParseLsofPorts(raw string) []PortEntry {
	entries := make([]PortEntry, 0)
	seen := make(map[string]struct{})
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "COMMAND") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 9 {
			continue
		}
		procName := fields[0]
		pid, _ := strconv.Atoi(fields[1])
		ipType := strings.ToLower(fields[4])
		proto := strings.ToLower(fields[7])
		if proto == "tcp" && strings.Contains(ipType, "6") {
			proto = "tcp6"
		}
		nameField := fields[8]
		if idx := strings.Index(nameField, "->"); idx >= 0 {
			nameField = nameField[:idx]
		}
		ip, port, ok := splitHostPortFlexible(nameField)
		if !ok || port <= 0 {
			continue
		}
		if ip == "*" {
			if proto == "tcp6" {
				ip = "::"
			} else {
				ip = "0.0.0.0"
			}
		}
		key := fmt.Sprintf("%s|%s|%d", proto, ip, port)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		entries = append(entries, PortEntry{
			Protocol: proto,
			LocalIP:  ip,
			Port:     port,
			PID:      pid,
			Process:  procName,
		})
	}
	return entries
}

// SuggestNextFreePort returns the smallest TCP/UDP port >= start that is not present in entries.
func SuggestNextFreePort(entries []PortEntry, start int) int {
	if start < 1024 {
		start = 3000
	}
	used := make(map[int]struct{}, len(entries))
	for _, e := range entries {
		used[e.Port] = struct{}{}
	}
	for p := start; p <= 65535; p++ {
		if _, busy := used[p]; !busy {
			return p
		}
	}
	return start
}

// AnalyzePortConflicts inspects listening sockets for duplicate/multi-process bindings and
// occupied common dev ports (or caller-provided targetPorts), producing OS-specific resolution steps.
func AnalyzePortConflicts(entries []PortEntry, targetPorts []int, platform string) []PortConflict {
	byPort := make(map[int][]PortEntry)
	for _, e := range entries {
		byPort[e.Port] = append(byPort[e.Port], e)
	}
	targetSet := make(map[int]struct{}, len(targetPorts))
	for _, p := range targetPorts {
		if p > 0 {
			targetSet[p] = struct{}{}
		}
	}

	conflicts := make([]PortConflict, 0)
	for port, group := range byPort {
		_, isTarget := targetSet[port]
		svcHint := commonDevPorts[port]

		pidSet := make(map[int]struct{})
		refs := make([]PortOwnerRef, 0, len(group))
		for _, g := range group {
			if g.PID > 0 {
				pidSet[g.PID] = struct{}{}
			}
			refs = append(refs, PortOwnerRef{
				PID:     g.PID,
				Process: g.Process,
				LocalIP: g.LocalIP,
			})
		}

		multiProc := len(pidSet) > 1
		if !multiProc && !isTarget && svcHint == "" {
			continue
		}

		reason := fmt.Sprintf("Port %d is currently in use", port)
		if multiProc {
			reason = fmt.Sprintf("Multiple processes (%d PIDs) bound to port %d", len(pidSet), port)
		} else if isTarget {
			reason = fmt.Sprintf("Requested port %d is already occupied", port)
		} else if svcHint != "" {
			reason = fmt.Sprintf("Common dev port %d (%s) is occupied", port, svcHint)
		}

		nextFree := SuggestNextFreePort(entries, port+1)
		suggestions := buildPortSuggestions(refs, port, nextFree, platform)
		conflicts = append(conflicts, PortConflict{
			Port:         port,
			Protocol:     group[0].Protocol,
			ServiceHint:  svcHint,
			Reason:       reason,
			Processes:    refs,
			Suggestions:  suggestions,
			NextFreePort: nextFree,
		})
	}

	sort.Slice(conflicts, func(i, j int) bool {
		return conflicts[i].Port < conflicts[j].Port
	})
	return conflicts
}

func buildPortSuggestions(refs []PortOwnerRef, port, nextFree int, platform string) []string {
	out := make([]string, 0, 3)
	for _, ref := range refs {
		if ref.PID <= 0 {
			continue
		}
		if platform == "windows" {
			out = append(out, fmt.Sprintf("Stop owning process: Stop-Process -Id %d -Force", ref.PID))
		} else {
			out = append(out, fmt.Sprintf("Stop owning process: kill -15 %d  # (%s)", ref.PID, nonEmpty(ref.Process, "process")))
		}
		break
	}
	out = append(out, fmt.Sprintf("Switch service to next free port: PORT=%d", nextFree))
	if port == 5432 || port == 6379 || port == 27017 {
		out = append(out, "If running in Docker/Podman, remap host port or stop the conflicting container.")
	}
	return out
}

func splitHostPortFlexible(addr string) (string, int, bool) {
	if addr == "" {
		return "", 0, false
	}
	if strings.HasPrefix(addr, "[") {
		end := strings.Index(addr, "]:")
		if end == -1 {
			return "", 0, false
		}
		ip := addr[1:end]
		port, err := strconv.Atoi(addr[end+2:])
		if err != nil {
			return "", 0, false
		}
		return ip, port, true
	}
	idx := strings.LastIndex(addr, ":")
	if idx == -1 {
		return "", 0, false
	}
	ip := addr[:idx]
	port, err := strconv.Atoi(addr[idx+1:])
	if err != nil {
		return "", 0, false
	}
	return ip, port, true
}

func nonEmpty(val, fallback string) string {
	if strings.TrimSpace(val) == "" {
		return fallback
	}
	return val
}

func matchesFilter(e PortEntry, needle string) bool {
	if strings.Contains(strconv.Itoa(e.Port), needle) {
		return true
	}
	if strings.Contains(strings.ToLower(e.Process), needle) {
		return true
	}
	if strings.Contains(strings.ToLower(e.Protocol), needle) {
		return true
	}
	return strings.Contains(strings.ToLower(e.LocalIP), needle)
}

func parseHexAddrPort(addrPort string) (string, int, bool) {
	ipHex, portHex, ok := strings.Cut(addrPort, ":")
	if !ok {
		return "", 0, false
	}
	portVal, err := strconv.ParseUint(portHex, 16, 16)
	if err != nil {
		return "", 0, false
	}
	ip, ok := decodeProcHexIP(ipHex)
	if !ok {
		return "", 0, false
	}
	return ip, int(portVal), true
}

func decodeProcHexIP(ipHex string) (string, bool) {
	b, err := hex.DecodeString(ipHex)
	if err != nil {
		return "", false
	}
	switch len(b) {
	case 4:
		return net.IPv4(b[3], b[2], b[1], b[0]).String(), true
	case 16:
		out := make(net.IP, 16)
		for i := 0; i < 16; i += 4 {
			out[i] = b[i+3]
			out[i+1] = b[i+2]
			out[i+2] = b[i+1]
			out[i+3] = b[i]
		}
		return out.String(), true
	default:
		return "", false
	}
}
