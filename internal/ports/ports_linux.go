//go:build linux

package ports

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type procOwner struct {
	pid     int
	process string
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
