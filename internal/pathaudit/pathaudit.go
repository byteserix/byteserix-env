package pathaudit

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// PathConflict reports a shadowed executable found in multiple PATH directories.
type PathConflict struct {
	Tool          string   `json:"tool"`
	ActivePath    string   `json:"active_path"`
	ShadowedPaths []string `json:"shadowed_paths"`
	Suggestion    string   `json:"suggestion"`
}

// PathAuditResult summarizes missing, duplicate, relative, and conflicting PATH entries.
type PathAuditResult struct {
	TotalEntries    int            `json:"total_entries"`
	UniqueDirs      int            `json:"unique_dirs"`
	MissingDirs     []string       `json:"missing_dirs"`
	DuplicateDirs   []string       `json:"duplicate_dirs"`
	RelativeEntries []string       `json:"relative_entries"`
	Conflicts       []PathConflict `json:"conflicts"`
	Healthy         bool           `json:"healthy"`
	Summary         string         `json:"summary"`
}

// AuditPath inspects a PATH string for missing directories, duplicates (including symlinks),
// relative/empty entries, and executable shadowing across watchTools.
func AuditPath(pathEnv string, platform string, watchTools []string) PathAuditResult {
	sep := ":"
	if platform == "windows" {
		sep = ";"
	}
	parts := strings.Split(pathEnv, sep)
	res := PathAuditResult{
		TotalEntries:    len(parts),
		MissingDirs:     make([]string, 0),
		DuplicateDirs:   make([]string, 0),
		RelativeEntries: make([]string, 0),
		Conflicts:       make([]PathConflict, 0),
	}

	if strings.TrimSpace(pathEnv) == "" {
		res.TotalEntries = 0
		res.Healthy = false
		res.Summary = "PATH is empty"
		return res
	}

	seenReal := make(map[string]string, len(parts))
	uniqueDirs := make([]string, 0, len(parts))
	missingSeen := make(map[string]struct{})
	dupSeen := make(map[string]struct{})

	for _, raw := range parts {
		entry := strings.TrimSpace(raw)
		if entry == "" || entry == "." || (!isAbsForPlatform(entry, platform)) {
			res.RelativeEntries = append(res.RelativeEntries, raw)
			continue
		}

		clean := filepath.Clean(entry)
		key := clean
		if platform == "windows" {
			key = strings.ToLower(clean)
		}

		st, err := os.Stat(clean)
		if err != nil || !st.IsDir() {
			if _, seen := missingSeen[key]; !seen {
				missingSeen[key] = struct{}{}
				res.MissingDirs = append(res.MissingDirs, clean)
			}
			continue
		}

		real := clean
		if resolved, rErr := filepath.EvalSymlinks(clean); rErr == nil {
			real = resolved
		}
		realKey := real
		if platform == "windows" {
			realKey = strings.ToLower(real)
		}
		if _, dup := seenReal[realKey]; dup {
			if _, recorded := dupSeen[key]; !recorded {
				dupSeen[key] = struct{}{}
				res.DuplicateDirs = append(res.DuplicateDirs, clean)
			}
			continue
		}
		seenReal[realKey] = clean
		uniqueDirs = append(uniqueDirs, clean)
	}

	res.UniqueDirs = len(uniqueDirs)

	// Detect executable shadowing across unique PATH directories
	for _, tool := range watchTools {
		matches := findToolInDirs(tool, uniqueDirs, platform)
		if len(matches) > 1 {
			res.Conflicts = append(res.Conflicts, PathConflict{
				Tool:          tool,
				ActivePath:    matches[0],
				ShadowedPaths: matches[1:],
				Suggestion:    fmt.Sprintf("Verify %q order in PATH so the intended %s version runs first.", filepath.Dir(matches[0]), tool),
			})
		}
	}

	sort.Slice(res.Conflicts, func(i, j int) bool {
		return res.Conflicts[i].Tool < res.Conflicts[j].Tool
	})

	issues := len(res.MissingDirs) + len(res.DuplicateDirs) + len(res.RelativeEntries) + len(res.Conflicts)
	res.Healthy = issues == 0
	if res.Healthy {
		res.Summary = fmt.Sprintf("PATH clean (%d unique directories, 0 issues)", res.UniqueDirs)
	} else {
		res.Summary = fmt.Sprintf("%d missing, %d duplicate, %d relative, %d shadowed",
			len(res.MissingDirs), len(res.DuplicateDirs), len(res.RelativeEntries), len(res.Conflicts))
	}
	return res
}

func isAbsForPlatform(p string, platform string) bool {
	if platform == "windows" {
		if len(p) >= 3 && ((p[0] >= 'A' && p[0] <= 'Z') || (p[0] >= 'a' && p[0] <= 'z')) && p[1] == ':' && (p[2] == '\\' || p[2] == '/') {
			return true
		}
		return strings.HasPrefix(p, `\\`)
	}
	return strings.HasPrefix(p, "/")
}

func findToolInDirs(name string, dirs []string, platform string) []string {
	exts := []string{""}
	if platform == "windows" {
		pat := os.Getenv("PATHEXT")
		if pat == "" {
			pat = ".COM;.EXE;.BAT;.CMD"
		}
		exts = make([]string, 0, 5)
		for _, e := range strings.Split(pat, ";") {
			e = strings.TrimSpace(strings.ToLower(e))
			if e != "" {
				exts = append(exts, e)
			}
		}
		exts = append(exts, "")
	}

	out := make([]string, 0)
	seen := make(map[string]struct{})
	for _, dir := range dirs {
		for _, ext := range exts {
			cand := filepath.Join(dir, name+ext)
			st, err := os.Stat(cand)
			if err != nil || st.IsDir() {
				continue
			}
			if platform != "windows" && st.Mode()&0o111 == 0 {
				continue
			}
			k := cand
			if platform == "windows" {
				k = strings.ToLower(cand)
			}
			if _, dup := seen[k]; dup {
				continue
			}
			seen[k] = struct{}{}
			out = append(out, cand)
			break
		}
	}
	return out
}
