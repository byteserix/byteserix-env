//go:build darwin

package ports

import (
	"context"
	"os/exec"
	"sort"
	"strings"
	"time"
)

// ScanListeningPorts queries listening sockets on macOS via lsof.
func ScanListeningPorts(filter string) ([]PortEntry, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	outTCP, errTCP := exec.CommandContext(ctx, "lsof", "-nP", "-iTCP", "-sTCP:LISTEN").Output()
	outUDP, errUDP := exec.CommandContext(ctx, "lsof", "-nP", "-iUDP").Output()
	if errTCP != nil && errUDP != nil {
		return []PortEntry{}, errTCP
	}

	raw := ParseLsofPorts(string(outTCP) + "\n" + string(outUDP))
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
