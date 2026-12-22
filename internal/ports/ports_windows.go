//go:build windows

package ports

import (
	"context"
	"os/exec"
	"sort"
	"strings"
	"time"
)

// ScanListeningPorts queries listening sockets on native Windows via netstat -ano and tasklist.
func ScanListeningPorts(filter string) ([]PortEntry, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	netstatOut, err := exec.CommandContext(ctx, "netstat", "-ano").Output()
	if err != nil {
		return []PortEntry{}, err
	}
	taskOut, _ := exec.CommandContext(ctx, "tasklist", "/FO", "CSV", "/NH").Output()
	pidNames := ParseWindowsTasklistCSV(string(taskOut))
	raw := ParseWindowsNetstat(string(netstatOut), pidNames)

	needle := strings.ToLower(strings.TrimSpace(filter))
	out := make([]PortEntry, 0, len(raw))
	for _, e := range raw {
		if needle != "" && !matchesFilter(e, needle) {
			continue
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Port != out[j].Port {
			return out[i].Port < out[j].Port
		}
		return out[i].Protocol < out[j].Protocol
	})
	return out, nil
}
