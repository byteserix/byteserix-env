package envfile

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

// EnvEntry represents a single parsed line from a dotenv file.
type EnvEntry struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Line    int    `json:"line"`
	Comment bool   `json:"comment"`
}

// EnvAuditResult summarizes parity between a reference env file and target env file.
type EnvAuditResult struct {
	Dir           string   `json:"dir"`
	ReferenceFile string   `json:"reference_file"`
	TargetFile    string   `json:"target_file"`
	Missing       []string `json:"missing"`
	Extra         []string `json:"extra"`
	Empty         []string `json:"empty"`
	Matched       int      `json:"matched"`
}

// EnvDiffItem describes a redacted key-level difference between two env files.
type EnvDiffItem struct {
	Key    string `json:"key"`
	Kind   string `json:"kind"` // "added", "removed", "changed"
	Before string `json:"before"`
	After  string `json:"after"`
}

// ParseEnv parses dotenv content into a key/value map, handling comments,
// optional `export ` prefixes, and single/double quoted values.
func ParseEnv(raw string) map[string]string {
	out := make(map[string]string)
	for _, entry := range ParseEnvEntries(raw) {
		if entry.Comment || entry.Key == "" {
			continue
		}
		out[entry.Key] = entry.Value
	}
	return out
}

// ParseEnvEntries parses dotenv content into structured line entries.
func ParseEnvEntries(raw string) []EnvEntry {
	lines := strings.Split(raw, "\n")
	entries := make([]EnvEntry, 0, len(lines))

	for idx, rawLine := range lines {
		lineNum := idx + 1
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			entries = append(entries, EnvEntry{Line: lineNum, Comment: true, Value: trimmed})
			continue
		}
		if strings.HasPrefix(trimmed, "export ") || strings.HasPrefix(trimmed, "export\t") {
			trimmed = strings.TrimSpace(trimmed[len("export"):])
		}
		key, val, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		val = parseValue(strings.TrimSpace(val))
		entries = append(entries, EnvEntry{
			Key:   key,
			Value: val,
			Line:  lineNum,
		})
	}
	return entries
}

// RedactValue replaces any non-empty secret value with a length-only placeholder
// so zero secret characters are leaked.
func RedactValue(v string) string {
	if v == "" {
		return ""
	}
	return fmt.Sprintf("<redacted:%dch>", utf8.RuneCountInString(v))
}

// AuditDir compares .env.example against .env (or .env.local fallback) in dir.
func AuditDir(dir string) (EnvAuditResult, error) {
	refPath := filepath.Join(dir, ".env.example")
	refBytes, err := os.ReadFile(refPath)
	if err != nil {
		return EnvAuditResult{}, fmt.Errorf("read reference .env.example: %w", err)
	}
	refMap := ParseEnv(string(refBytes))

	targetName := ""
	targetMap := make(map[string]string)
	for _, candidate := range []string{".env", ".env.local"} {
		candPath := filepath.Join(dir, candidate)
		b, readErr := os.ReadFile(candPath)
		if readErr == nil {
			targetName = candidate
			targetMap = ParseEnv(string(b))
			break
		}
	}

	res := EnvAuditResult{
		Dir:           dir,
		ReferenceFile: ".env.example",
		TargetFile:    targetName,
		Missing:       make([]string, 0),
		Extra:         make([]string, 0),
		Empty:         make([]string, 0),
	}

	for k := range refMap {
		val, ok := targetMap[k]
		if !ok {
			res.Missing = append(res.Missing, k)
			continue
		}
		res.Matched++
		if val == "" {
			res.Empty = append(res.Empty, k)
		}
	}
	for k := range targetMap {
		if _, ok := refMap[k]; !ok {
			res.Extra = append(res.Extra, k)
		}
	}

	sort.Strings(res.Missing)
	sort.Strings(res.Extra)
	sort.Strings(res.Empty)
	return res, nil
}

// DiffEnvFiles compares two dotenv files and returns sorted, redacted diff items.
func DiffEnvFiles(pathA, pathB string) ([]EnvDiffItem, error) {
	rawA, err := os.ReadFile(pathA)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", pathA, err)
	}
	rawB, err := os.ReadFile(pathB)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", pathB, err)
	}

	mapA := ParseEnv(string(rawA))
	mapB := ParseEnv(string(rawB))

	keySet := make(map[string]struct{}, len(mapA)+len(mapB))
	for k := range mapA {
		keySet[k] = struct{}{}
	}
	for k := range mapB {
		keySet[k] = struct{}{}
	}
	keys := make([]string, 0, len(keySet))
	for k := range keySet {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	items := make([]EnvDiffItem, 0)
	for _, k := range keys {
		valA, okA := mapA[k]
		valB, okB := mapB[k]
		switch {
		case !okA && okB:
			items = append(items, EnvDiffItem{
				Key:   k,
				Kind:  "added",
				After: RedactValue(valB),
			})
		case okA && !okB:
			items = append(items, EnvDiffItem{
				Key:    k,
				Kind:   "removed",
				Before: RedactValue(valA),
			})
		case valA != valB:
			items = append(items, EnvDiffItem{
				Key:    k,
				Kind:   "changed",
				Before: RedactValue(valA),
				After:  RedactValue(valB),
			})
		}
	}
	return items, nil
}

func parseValue(v string) string {
	if len(v) >= 2 && v[0] == '\'' && v[len(v)-1] == '\'' {
		return v[1 : len(v)-1]
	}
	if len(v) >= 2 && v[0] == '"' {
		if end := findClosingDoubleQuote(v); end > 0 {
			inner := v[1:end]
			r := strings.NewReplacer(`\n`, "\n", `\r`, "\r", `\t`, "\t", `\"`, `"`, `\\`, `\`)
			return r.Replace(inner)
		}
	}
	// Strip inline comment only when preceded by whitespace on unquoted values.
	for i := 1; i < len(v); i++ {
		if v[i] == '#' && (v[i-1] == ' ' || v[i-1] == '\t') {
			return strings.TrimSpace(v[:i])
		}
	}
	return v
}

func findClosingDoubleQuote(s string) int {
	escaped := false
	for i := 1; i < len(s); i++ {
		if escaped {
			escaped = false
			continue
		}
		if s[i] == '\\' {
			escaped = true
			continue
		}
		if s[i] == '"' {
			return i
		}
	}
	return -1
}
