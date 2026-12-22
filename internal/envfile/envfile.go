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

// EnvDiffReport provides rich redacted environment diff diagnostics.
type EnvDiffReport struct {
	Items        []EnvDiffItem `json:"items"`
	Added        int           `json:"added"`
	Removed      int           `json:"removed"`
	Changed      int           `json:"changed"`
	Unchanged    int           `json:"unchanged"`
	EmptyKeys    []string      `json:"empty_keys"`
	WeakDefaults []string      `json:"weak_defaults"`
	SecretKeys   []string      `json:"secret_keys"`
}

var weakDefaultValues = map[string]bool{
	"changeme":    true,
	"change-me":   true,
	"todo":        true,
	"secret":      true,
	"password":    true,
	"password123": true,
	"your-key":    true,
	"xxx":         true,
}

func isSecretKeyName(key string) bool {
	upper := strings.ToUpper(key)
	for _, tok := range []string{"SECRET", "TOKEN", "PASSWORD", "PASSWD", "API_KEY", "PRIVATE_KEY", "DATABASE_URL", "AUTH"} {
		if strings.Contains(upper, tok) {
			return true
		}
	}
	return false
}

// DiffEnvDetailed compares two env maps and classifies drift, empty values, weak placeholders, and sensitive key names (values always redacted).
func DiffEnvDetailed(mapA, mapB map[string]string) EnvDiffReport {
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

	rep := EnvDiffReport{
		Items:        make([]EnvDiffItem, 0),
		EmptyKeys:    make([]string, 0),
		WeakDefaults: make([]string, 0),
		SecretKeys:   make([]string, 0),
	}

	for _, k := range keys {
		valA, okA := mapA[k]
		valB, okB := mapB[k]
		if isSecretKeyName(k) {
			rep.SecretKeys = append(rep.SecretKeys, k)
		}
		if okB && strings.TrimSpace(valB) == "" {
			rep.EmptyKeys = append(rep.EmptyKeys, k)
		} else if okB && weakDefaultValues[strings.ToLower(strings.TrimSpace(valB))] {
			rep.WeakDefaults = append(rep.WeakDefaults, k)
		}
		switch {
		case !okA && okB:
			rep.Added++
			rep.Items = append(rep.Items, EnvDiffItem{Key: k, Kind: "added", After: RedactValue(valB)})
		case okA && !okB:
			rep.Removed++
			rep.Items = append(rep.Items, EnvDiffItem{Key: k, Kind: "removed", Before: RedactValue(valA)})
		case valA != valB:
			rep.Changed++
			rep.Items = append(rep.Items, EnvDiffItem{Key: k, Kind: "changed", Before: RedactValue(valA), After: RedactValue(valB)})
		default:
			rep.Unchanged++
		}
	}
	return rep
}

// AuditProcessEnv verifies live process/CI environment variables against an .env.example template without revealing values.
func AuditProcessEnv(examplePath string, getenv func(string) (string, bool)) (EnvAuditResult, error) {
	b, err := os.ReadFile(examplePath)
	if err != nil {
		return EnvAuditResult{}, fmt.Errorf("read %s: %w", examplePath, err)
	}
	ref := ParseEnv(string(b))
	res := EnvAuditResult{
		Dir:           filepath.Dir(examplePath),
		ReferenceFile: filepath.Base(examplePath),
		TargetFile:    "<process env>",
		Missing:       make([]string, 0),
		Extra:         make([]string, 0),
		Empty:         make([]string, 0),
	}
	for k := range ref {
		val, ok := getenv(k)
		if !ok {
			res.Missing = append(res.Missing, k)
			continue
		}
		res.Matched++
		if strings.TrimSpace(val) == "" {
			res.Empty = append(res.Empty, k)
		}
	}
	sort.Strings(res.Missing)
	sort.Strings(res.Empty)
	return res, nil
}

// FormatEnvDiffMarkdown renders a redacted Markdown diff report for two env files.
func FormatEnvDiffMarkdown(pathA, pathB string, rep EnvDiffReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Environment Diff: `%s` → `%s`\n\n", pathA, pathB)
	fmt.Fprintf(&b, "> **+%d added** · **-%d removed** · **~%d changed** · %d unchanged *(values always redacted)*\n\n",
		rep.Added, rep.Removed, rep.Changed, rep.Unchanged)
	if len(rep.Items) > 0 {
		b.WriteString("| Key | Change | Before | After |\n| --- | --- | --- | --- |\n")
		for _, it := range rep.Items {
			before := it.Before
			if before == "" {
				before = "—"
			}
			after := it.After
			if after == "" {
				after = "—"
			}
			fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | `%s` |\n", it.Key, it.Kind, before, after)
		}
		b.WriteString("\n")
	}
	if len(rep.WeakDefaults) > 0 {
		fmt.Fprintf(&b, "- **Weak defaults:** %s\n", strings.Join(rep.WeakDefaults, ", "))
	}
	if len(rep.EmptyKeys) > 0 {
		fmt.Fprintf(&b, "- **Empty keys:** %s\n", strings.Join(rep.EmptyKeys, ", "))
	}
	return b.String()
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
