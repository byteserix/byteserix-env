package ports

import (
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"path/filepath"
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

type procOwner struct {
	pid     int
	process string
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

// ScanListeningPorts reads /proc/net/{tcp,tcp6,udp}, resolves socket owners via
// /proc/<pid>/fd and /proc/<pid>/comm, deduplicates, sorts by port then protocol,
// and applies an optional case-insensitive substring/port filter.
func ScanListeningPorts(filter string) ([]PortEntry, error) {
	sources := []struct {
		path     string
		protocol string
	}{
		{"/proc/net/tcp", "tcp"},
		{"/proc/net/tcp6", "tcp6"},
		{"/proc/net/udp", "udp"},
	}

	var rawEntries []PortEntry
	readOK := 0
	var lastErr error
	for _, src := range sources {
		b, err := os.ReadFile(src.path)
		if err != nil {
			lastErr = err
			continue
		}
		readOK++
		rawEntries = append(rawEntries, ParseProcNetTable(string(b), src.protocol)...)
	}
	if readOK == 0 && lastErr != nil {
		return []PortEntry{}, lastErr
	}

	owners := buildInodeOwnerMap("/proc")
	needle := strings.ToLower(strings.TrimSpace(filter))

	seen := make(map[string]struct{}, len(rawEntries))
	result := make([]PortEntry, 0, len(rawEntries))
	for _, e := range rawEntries {
		if e.Inode != "" && e.Inode != "0" {
			if owner, ok := owners[e.Inode]; ok {
				e.PID = owner.pid
				e.Process = owner.process
			}
		}
		key := fmt.Sprintf("%s|%s|%d", e.Protocol, e.LocalIP, e.Port)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}

		if needle != "" && !matchesFilter(e, needle) {
			continue
		}
		result = append(result, e)
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Port != result[j].Port {
			return result[i].Port < result[j].Port
		}
		if result[i].Protocol != result[j].Protocol {
			return result[i].Protocol < result[j].Protocol
		}
		return result[i].LocalIP < result[j].LocalIP
	})
	return result, nil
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
		// /proc/net stores IPv4 addresses as little-endian 32-bit hex.
		return net.IPv4(b[3], b[2], b[1], b[0]).String(), true
	case 16:
		// /proc/net stores IPv6 addresses as four little-endian 32-bit words.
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

func buildInodeOwnerMap(procRoot string) map[string]procOwner {
	owners := make(map[string]procOwner)
	procEntries, err := os.ReadDir(procRoot)
	if err != nil {
		return owners
	}

	for _, entry := range procEntries {
		if !entry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 0 {
			continue
		}
		fdDir := filepath.Join(procRoot, entry.Name(), "fd")
		fds, err := os.ReadDir(fdDir)
		if err != nil {
			continue
		}
		var procName string
		for _, fd := range fds {
			target, err := os.Readlink(filepath.Join(fdDir, fd.Name()))
			if err != nil {
				continue
			}
			if !strings.HasPrefix(target, "socket:[") || !strings.HasSuffix(target, "]") {
				continue
			}
			inode := target[len("socket:[") : len(target)-1]
			if _, exists := owners[inode]; exists {
				continue
			}
			if procName == "" {
				commBytes, err := os.ReadFile(filepath.Join(procRoot, entry.Name(), "comm"))
				if err == nil {
					procName = strings.TrimSpace(string(commBytes))
				}
			}
			owners[inode] = procOwner{pid: pid, process: procName}
		}
	}
	return owners
}
