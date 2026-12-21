package manifest

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/byteserix/byteserix-env/internal/doctor"
)

const ManifestSchema = "serixenv-manifest/v1"

// ToolRequirement specifies a tool and optional minimum version requirement.
type ToolRequirement struct {
	Name       string `json:"name"`
	MinVersion string `json:"min_version,omitempty"`
	Required   bool   `json:"required"`
}

// Manifest declares the expected developer toolchain for a workspace or machine.
type Manifest struct {
	Schema string            `json:"schema"`
	Name   string            `json:"name"`
	Tools  []ToolRequirement `json:"tools"`
}

// CheckResult captures the evaluation of a single manifest ToolRequirement.
type CheckResult struct {
	Name     string `json:"name"`
	Required bool   `json:"required"`
	Status   string `json:"status"` // "pass", "warn", "fail"
	Expected string `json:"expected"`
	Actual   string `json:"actual"`
	Message  string `json:"message"`
}

var semverRe = regexp.MustCompile(`(\d+)(?:\.(\d+))?(?:\.(\d+))?(?:-([0-9A-Za-z.-]+))?`)

// DefaultManifest builds a baseline manifest from currently installed tools in snap.
func DefaultManifest(snap doctor.SerixSnapshot) Manifest {
	name := "serixenv-baseline"
	if snap.System.OSID != "" {
		name = snap.System.OSID + "-dev-baseline"
	}

	reqs := make([]ToolRequirement, 0, len(snap.Tools))
	for _, t := range snap.Tools {
		if !t.Installed && !t.Required {
			continue
		}
		reqs = append(reqs, ToolRequirement{
			Name:       t.Name,
			MinVersion: t.Version,
			Required:   t.Required,
		})
	}
	return Manifest{
		Schema: ManifestSchema,
		Name:   name,
		Tools:  reqs,
	}
}

// CompareSemver compares two version strings (handling prefixes like v1.2.3,
// go1.27.5, 3.15.3) and returns -1 if actual < minimum, 0 if equal, +1 if greater.
func CompareSemver(actual, minimum string) int {
	aParts, aPre, aOK := parseSemverParts(actual)
	mParts, mPre, mOK := parseSemverParts(minimum)
	if !aOK && !mOK {
		return 0
	}
	if !aOK {
		return -1
	}
	if !mOK {
		return 1
	}
	for i := 0; i < 3; i++ {
		if aParts[i] < mParts[i] {
			return -1
		}
		if aParts[i] > mParts[i] {
			return 1
		}
	}
	if aPre == mPre {
		return 0
	}
	if aPre == "" && mPre != "" {
		return 1
	}
	if aPre != "" && mPre == "" {
		return -1
	}
	if aPre < mPre {
		return -1
	}
	return 1
}

// CheckManifest evaluates every requirement in m against snap and returns
// per-tool results alongside passed=true when no check has status "fail".
func CheckManifest(m Manifest, snap doctor.SerixSnapshot) (results []CheckResult, passed bool) {
	byName := make(map[string]doctor.ToolInfo, len(snap.Tools))
	for _, t := range snap.Tools {
		byName[t.Name] = t
	}

	results = make([]CheckResult, 0, len(m.Tools))
	passed = true
	for _, req := range m.Tools {
		expected := "installed"
		if req.MinVersion != "" {
			expected = ">= " + req.MinVersion
		}
		tool, exists := byName[req.Name]
		if !exists || !tool.Installed {
			status := "warn"
			if req.Required {
				status = "fail"
				passed = false
			}
			results = append(results, CheckResult{
				Name:     req.Name,
				Required: req.Required,
				Status:   status,
				Expected: expected,
				Actual:   "missing",
				Message:  fmt.Sprintf("%s is not installed", req.Name),
			})
			continue
		}

		if req.MinVersion == "" {
			results = append(results, CheckResult{
				Name:     req.Name,
				Required: req.Required,
				Status:   "pass",
				Expected: expected,
				Actual:   tool.Version,
				Message:  fmt.Sprintf("%s is installed", req.Name),
			})
			continue
		}

		if tool.Version == "" {
			results = append(results, CheckResult{
				Name:     req.Name,
				Required: req.Required,
				Status:   "warn",
				Expected: expected,
				Actual:   "unknown",
				Message:  fmt.Sprintf("%s version could not be determined", req.Name),
			})
			continue
		}

		if CompareSemver(tool.Version, req.MinVersion) >= 0 {
			results = append(results, CheckResult{
				Name:     req.Name,
				Required: req.Required,
				Status:   "pass",
				Expected: expected,
				Actual:   tool.Version,
				Message:  fmt.Sprintf("%s %s satisfies %s", req.Name, tool.Version, expected),
			})
			continue
		}

		status := "warn"
		if req.Required {
			status = "fail"
			passed = false
		}
		results = append(results, CheckResult{
			Name:     req.Name,
			Required: req.Required,
			Status:   status,
			Expected: expected,
			Actual:   tool.Version,
			Message:  fmt.Sprintf("%s %s is below minimum %s", req.Name, tool.Version, req.MinVersion),
		})
	}
	return results, passed
}

func parseSemverParts(raw string) ([3]int, string, bool) {
	var parts [3]int
	s := strings.TrimSpace(raw)
	if s == "" {
		return parts, "", false
	}
	matches := semverRe.FindStringSubmatch(s)
	if len(matches) == 0 {
		return parts, "", false
	}
	for i := 0; i < 3; i++ {
		if matches[i+1] == "" {
			parts[i] = 0
			continue
		}
		v, err := strconv.Atoi(matches[i+1])
		if err != nil {
			return parts, "", false
		}
		parts[i] = v
	}
	return parts, matches[4], true
}
