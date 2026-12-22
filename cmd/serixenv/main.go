package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/byteserix/byteserix-env/internal/dockercheck"
	"github.com/byteserix/byteserix-env/internal/doctor"
	"github.com/byteserix/byteserix-env/internal/envfile"
	"github.com/byteserix/byteserix-env/internal/history"
	"github.com/byteserix/byteserix-env/internal/manifest"
	"github.com/byteserix/byteserix-env/internal/pathaudit"
	"github.com/byteserix/byteserix-env/internal/ports"
	"github.com/byteserix/byteserix-env/internal/report"
	"github.com/byteserix/byteserix-env/internal/tui"
)

var version = doctor.DefaultVersion

const (
	exitOK    = 0
	exitErr   = 1
	exitUsage = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stdout)
		return exitOK
	}

	switch args[0] {
	case "doctor":
		return cmdDoctor(args[1:], stdout, stderr)
	case "path":
		return cmdPath(args[1:], stdout, stderr)
	case "docker":
		return cmdDocker(args[1:], stdout, stderr)
	case "ports":
		return cmdPorts(args[1:], stdout, stderr)
	case "env":
		return cmdEnv(args[1:], stdout, stderr)
	case "snapshot":
		return cmdSnapshot(args[1:], stdout, stderr)
	case "diff":
		return cmdDiff(args[1:], stdout, stderr)
	case "history":
		return cmdHistory(args[1:], stdout, stderr)
	case "ci":
		return cmdCI(args[1:], stdout, stderr)
	case "init":
		return cmdInit(args[1:], stdout, stderr)
	case "check":
		return cmdCheck(args[1:], stdout, stderr)
	case "tui":
		return cmdTUI(args[1:], stderr)
	case "version", "--version", "-v":
		fmt.Fprintf(stdout, "serixenv %s\n", version)
		return exitOK
	case "help", "--help", "-h":
		printUsage(stdout)
		return exitOK
	default:
		fmt.Fprintf(stderr, "serixenv: unknown command %q\n\n", args[0])
		printUsage(stderr)
		return exitUsage
	}
}

func cmdDoctor(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "emit serixenv/v1 JSON")
	redact := fs.Bool("redact", false, "redact username, hostname, and email")
	noColor := fs.Bool("no-color", defaultNoColor(), "disable ANSI colors")
	workDir := fs.String("dir", ".", "working directory for Docker Compose inspection")
	noDocker := fs.Bool("no-docker", false, "skip Docker/Podman and Compose inspection")

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) > 0 {
		fmt.Fprintf(stderr, "doctor: unexpected argument %q\n", pos[0])
		return exitUsage
	}

	snap := doctor.RunDoctor(doctor.Options{
		Redact:        *redact,
		IncludePorts:  true,
		IncludeDocker: !*noDocker,
		WorkDir:       *workDir,
		Version:       version,
	})
	if *asJSON {
		return writeJSON(stdout, stderr, snap)
	}
	fmt.Fprint(stdout, report.FormatDoctorTable(snap, *noColor))
	return exitOK
}

func cmdPath(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("path", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "emit JSON report")
	noColor := fs.Bool("no-color", defaultNoColor(), "disable ANSI colors")

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) > 0 {
		fmt.Fprintf(stderr, "path: unexpected argument %q\n", pos[0])
		return exitUsage
	}

	specs := doctor.DefaultToolSpecs()
	names := make([]string, 0, len(specs))
	for _, s := range specs {
		names = append(names, s.Name)
	}
	res := pathaudit.AuditPath(os.Getenv("PATH"), runtime.GOOS, names)
	if *asJSON {
		return writeJSON(stdout, stderr, res)
	}
	fmt.Fprint(stdout, report.FormatPathAudit(res, *noColor))
	return exitOK
}

func cmdDocker(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("docker", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "emit JSON report")
	workDir := fs.String("dir", ".", "directory to scan for Compose files")
	noColor := fs.Bool("no-color", defaultNoColor(), "disable ANSI colors")

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) > 1 {
		fmt.Fprintln(stderr, "usage: serixenv docker [dir] [--json] [--no-color]")
		return exitUsage
	}
	dir := *workDir
	if len(pos) == 1 {
		dir = pos[0]
	}

	listening, _ := ports.ScanListeningPorts("")
	info := dockercheck.InspectDocker(dir, listening)
	if *asJSON {
		return writeJSON(stdout, stderr, info)
	}
	fmt.Fprint(stdout, report.FormatDockerReport(info, *noColor))
	return exitOK
}

func cmdPorts(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ports", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "emit JSON array")
	filter := fs.String("filter", "", "case-insensitive port, process, protocol, or IP filter")
	suggest := fs.Bool("suggest", false, "analyze conflicts and suggest OS-aware fixes")
	checkPorts := fs.String("check", "", "comma-separated target ports to verify are free (exit 1 if occupied)")
	noColor := fs.Bool("no-color", defaultNoColor(), "disable ANSI colors")

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) > 0 {
		fmt.Fprintf(stderr, "ports: unexpected argument %q\n", pos[0])
		return exitUsage
	}

	entries, err := ports.ScanListeningPorts(*filter)
	if err != nil {
		fmt.Fprintf(stderr, "ports: %v\n", err)
		return exitErr
	}

	var targets []int
	if strings.TrimSpace(*checkPorts) != "" {
		targets, err = parsePortList(*checkPorts)
		if err != nil {
			fmt.Fprintf(stderr, "ports: %v\n", err)
			return exitUsage
		}
	}

	if *suggest || len(targets) > 0 {
		conflicts := ports.AnalyzePortConflicts(entries, targets, runtime.GOOS)
		if *asJSON {
			code := writeJSON(stdout, stderr, conflicts)
			if code != exitOK {
				return code
			}
		} else {
			fmt.Fprint(stdout, report.FormatPortConflicts(conflicts, *noColor))
		}
		if len(targets) > 0 {
			for _, c := range conflicts {
				for _, t := range targets {
					if c.Port == t {
						return exitErr
					}
				}
			}
		}
		return exitOK
	}

	if *asJSON {
		return writeJSON(stdout, stderr, entries)
	}
	fmt.Fprint(stdout, report.FormatPortsTable(entries, *noColor))
	return exitOK
}

func cmdEnv(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: serixenv env <audit|diff|check-process> ...")
		return exitUsage
	}
	switch args[0] {
	case "audit":
		return cmdEnvAudit(args[1:], stdout, stderr)
	case "diff":
		return cmdEnvDiff(args[1:], stdout, stderr)
	case "check-process":
		return cmdEnvCheckProcess(args[1:], stdout, stderr)
	case "help", "--help", "-h":
		fmt.Fprintln(stdout, "usage:")
		fmt.Fprintln(stdout, "  serixenv env audit [dir] [--json]")
		fmt.Fprintln(stdout, "  serixenv env diff <a.env> <b.env> [--json] [--detailed] [--md] [--fail-on-drift]")
		fmt.Fprintln(stdout, "  serixenv env check-process [example.env] [--json] [--fail-on-missing]")
		return exitOK
	default:
		fmt.Fprintf(stderr, "env: unknown subcommand %q (expected audit, diff, or check-process)\n", args[0])
		return exitUsage
	}
}

func cmdEnvAudit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("env audit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "emit JSON result")

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) > 1 {
		fmt.Fprintln(stderr, "usage: serixenv env audit [dir] [--json]")
		return exitUsage
	}
	dir := "."
	if len(pos) == 1 {
		dir = pos[0]
	}

	res, err := envfile.AuditDir(dir)
	if err != nil {
		fmt.Fprintf(stderr, "env audit: %v\n", err)
		return exitErr
	}
	if *asJSON {
		return writeJSON(stdout, stderr, res)
	}
	fmt.Fprint(stdout, report.FormatEnvAudit(res))
	return exitOK
}

func cmdEnvDiff(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("env diff", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "emit JSON array (values always redacted)")
	detailed := fs.Bool("detailed", false, "emit detailed JSON report (empty keys, weak defaults, secret key names)")
	asMD := fs.Bool("md", false, "emit redacted Markdown diff report")
	failOnDrift := fs.Bool("fail-on-drift", false, "exit 1 if any differences are found")

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) != 2 {
		fmt.Fprintln(stderr, "usage: serixenv env diff <a.env> <b.env> [--json] [--detailed] [--md] [--fail-on-drift]")
		return exitUsage
	}

	rawA, err := os.ReadFile(pos[0])
	if err != nil {
		fmt.Fprintf(stderr, "env diff: read %s: %v\n", pos[0], err)
		return exitErr
	}
	rawB, err := os.ReadFile(pos[1])
	if err != nil {
		fmt.Fprintf(stderr, "env diff: read %s: %v\n", pos[1], err)
		return exitErr
	}
	rep := envfile.DiffEnvDetailed(envfile.ParseEnv(string(rawA)), envfile.ParseEnv(string(rawB)))

	if *asMD {
		fmt.Fprint(stdout, envfile.FormatEnvDiffMarkdown(pos[0], pos[1], rep))
	} else if *detailed {
		if code := writeJSON(stdout, stderr, rep); code != exitOK {
			return code
		}
	} else if *asJSON {
		if code := writeJSON(stdout, stderr, rep.Items); code != exitOK {
			return code
		}
	} else if len(rep.Items) == 0 {
		fmt.Fprintf(stdout, "env diff: %s vs %s — no differences (values redacted)\n", pos[0], pos[1])
	} else {
		fmt.Fprintf(stdout, "env diff: %s vs %s (+%d / -%d / ~%d, values redacted)\n", pos[0], pos[1], rep.Added, rep.Removed, rep.Changed)
		for _, item := range rep.Items {
			switch item.Kind {
			case "added":
				fmt.Fprintf(stdout, "  + %-28s %s\n", item.Key, emptyDash(item.After))
			case "removed":
				fmt.Fprintf(stdout, "  - %-28s %s\n", item.Key, emptyDash(item.Before))
			case "changed":
				fmt.Fprintf(stdout, "  ~ %-28s %s -> %s\n", item.Key, emptyDash(item.Before), emptyDash(item.After))
			}
		}
		if len(rep.WeakDefaults) > 0 {
			fmt.Fprintf(stdout, "  warn: weak defaults: %s\n", strings.Join(rep.WeakDefaults, ", "))
		}
		if len(rep.EmptyKeys) > 0 {
			fmt.Fprintf(stdout, "  warn: empty keys: %s\n", strings.Join(rep.EmptyKeys, ", "))
		}
	}

	if *failOnDrift && len(rep.Items) > 0 {
		return exitErr
	}
	return exitOK
}

func cmdEnvCheckProcess(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("env check-process", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "emit JSON result")
	failOnMissing := fs.Bool("fail-on-missing", true, "exit 1 if required keys are missing or empty")

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) > 1 {
		fmt.Fprintln(stderr, "usage: serixenv env check-process [example.env] [--json] [--fail-on-missing]")
		return exitUsage
	}
	examplePath := ".env.example"
	if len(pos) == 1 {
		examplePath = pos[0]
	}

	res, err := envfile.AuditProcessEnv(examplePath, os.LookupEnv)
	if err != nil {
		fmt.Fprintf(stderr, "env check-process: %v\n", err)
		return exitErr
	}
	if *asJSON {
		if code := writeJSON(stdout, stderr, res); code != exitOK {
			return code
		}
	} else {
		fmt.Fprint(stdout, report.FormatEnvAudit(res))
	}
	if *failOnMissing && (len(res.Missing) > 0 || len(res.Empty) > 0) {
		return exitErr
	}
	return exitOK
}

func cmdSnapshot(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("snapshot", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "emit serixenv/v1 JSON (default)")
	asMD := fs.Bool("md", false, "emit Obsidian-flavored Markdown report")
	redact := fs.Bool("redact", false, "redact username, hostname, and email")
	outPath := fs.String("out", "", "write output to file (creates parent dirs)")
	workDir := fs.String("dir", ".", "working directory for Docker Compose inspection")
	noDocker := fs.Bool("no-docker", false, "skip Docker/Podman inspection")

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) > 0 {
		fmt.Fprintf(stderr, "snapshot: unexpected argument %q\n", pos[0])
		return exitUsage
	}
	if *asJSON && *asMD {
		fmt.Fprintln(stderr, "snapshot: --json and --md are mutually exclusive")
		return exitUsage
	}

	snap := doctor.RunDoctor(doctor.Options{
		Redact:        *redact,
		IncludePorts:  true,
		IncludeDocker: !*noDocker,
		WorkDir:       *workDir,
		Version:       version,
	})

	var payload []byte
	if *asMD {
		payload = []byte(report.RenderObsidianMarkdown(snap))
	} else {
		payload, err = json.MarshalIndent(snap, "", "  ")
		if err != nil {
			fmt.Fprintf(stderr, "snapshot: encode json: %v\n", err)
			return exitErr
		}
		payload = append(payload, '\n')
	}

	if *outPath != "" {
		if err := writeFileWithDirs(*outPath, payload); err != nil {
			fmt.Fprintf(stderr, "snapshot: %v\n", err)
			return exitErr
		}
		fmt.Fprintf(stderr, "wrote %s (%d bytes)\n", *outPath, len(payload))
		return exitOK
	}

	if _, err := stdout.Write(payload); err != nil {
		fmt.Fprintf(stderr, "snapshot: write stdout: %v\n", err)
		return exitErr
	}
	return exitOK
}

func cmdDiff(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("diff", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "emit JSON diff")
	asMD := fs.Bool("md", false, "emit Markdown drift report")
	noColor := fs.Bool("no-color", defaultNoColor(), "disable ANSI colors")

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) != 2 {
		fmt.Fprintln(stderr, "usage: serixenv diff <snapA.json> <snapB.json> [--json] [--md] [--no-color]")
		return exitUsage
	}

	snapA, err := readSnapshot(pos[0])
	if err != nil {
		fmt.Fprintf(stderr, "diff: %v\n", err)
		return exitErr
	}
	snapB, err := readSnapshot(pos[1])
	if err != nil {
		fmt.Fprintf(stderr, "diff: %v\n", err)
		return exitErr
	}

	diff := report.DiffSnapshots(snapA, snapB)
	if *asMD {
		fmt.Fprint(stdout, report.RenderSnapshotDiffMarkdown(diff))
		return exitOK
	}
	if *asJSON {
		return writeJSON(stdout, stderr, diff)
	}
	fmt.Fprint(stdout, report.FormatSnapshotDiff(diff, *noColor))
	return exitOK
}

func cmdHistory(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: serixenv history <save|list|diff> ...")
		return exitUsage
	}
	switch args[0] {
	case "save":
		return cmdHistorySave(args[1:], stdout, stderr)
	case "list":
		return cmdHistoryList(args[1:], stdout, stderr)
	case "diff":
		return cmdHistoryDiff(args[1:], stdout, stderr)
	case "help", "--help", "-h":
		fmt.Fprintln(stdout, "usage:")
		fmt.Fprintln(stdout, "  serixenv history save [--label <name>] [--redact] [--dir <histDir>] [--json]")
		fmt.Fprintln(stdout, "  serixenv history list [--dir <histDir>] [--json]")
		fmt.Fprintln(stdout, "  serixenv history diff <idA> <idB> [--dir <histDir>] [--json] [--md] [--no-color]")
		return exitOK
	default:
		fmt.Fprintf(stderr, "history: unknown subcommand %q (expected save, list, or diff)\n", args[0])
		return exitUsage
	}
}

func cmdHistorySave(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("history save", flag.ContinueOnError)
	fs.SetOutput(stderr)
	label := fs.String("label", "", "human label for this snapshot")
	redact := fs.Bool("redact", false, "redact username, hostname, and email")
	histDir := fs.String("dir", history.DefaultDir(), "history storage directory")
	asJSON := fs.Bool("json", false, "emit saved metadata JSON")

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) > 0 {
		fmt.Fprintf(stderr, "history save: unexpected argument %q\n", pos[0])
		return exitUsage
	}

	snap := doctor.RunDoctor(doctor.Options{
		Redact:        *redact,
		IncludePorts:  true,
		IncludeDocker: true,
		WorkDir:       ".",
		Version:       version,
	})
	raw, err := json.Marshal(snap)
	if err != nil {
		fmt.Fprintf(stderr, "history save: encode: %v\n", err)
		return exitErr
	}
	meta, err := history.Save(*histDir, raw, *label)
	if err != nil {
		fmt.Fprintf(stderr, "history save: %v\n", err)
		return exitErr
	}
	if *asJSON {
		return writeJSON(stdout, stderr, meta)
	}
	fmt.Fprintf(stdout, "saved snapshot %s (%s, health %d/100)\n", meta.ID, meta.Label, meta.HealthScore)
	return exitOK
}

func cmdHistoryList(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("history list", flag.ContinueOnError)
	fs.SetOutput(stderr)
	histDir := fs.String("dir", history.DefaultDir(), "history storage directory")
	asJSON := fs.Bool("json", false, "emit JSON array")

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) > 0 {
		fmt.Fprintf(stderr, "history list: unexpected argument %q\n", pos[0])
		return exitUsage
	}

	items, err := history.List(*histDir)
	if err != nil {
		fmt.Fprintf(stderr, "history list: %v\n", err)
		return exitErr
	}
	if *asJSON {
		return writeJSON(stdout, stderr, items)
	}
	if len(items) == 0 {
		fmt.Fprintln(stdout, "No saved snapshots yet. Run `serixenv history save --label baseline`.")
		return exitOK
	}
	fmt.Fprintf(stdout, "%-28s %-8s %-10s %-18s %s\n", "ID", "HEALTH", "TOOLS", "PLATFORM", "LABEL")
	for _, it := range items {
		plat := it.Platform
		if plat == "" {
			plat = it.OSName
		}
		fmt.Fprintf(stdout, "%-28s %3d/100  %2d/%-7d %-18s %s\n",
			it.ID, it.HealthScore, it.ToolsInstalled, it.ToolsTotal, plat, it.Label,
		)
	}
	return exitOK
}

func cmdHistoryDiff(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("history diff", flag.ContinueOnError)
	fs.SetOutput(stderr)
	histDir := fs.String("dir", history.DefaultDir(), "history storage directory")
	asJSON := fs.Bool("json", false, "emit JSON diff")
	asMD := fs.Bool("md", false, "emit Markdown diff")
	noColor := fs.Bool("no-color", defaultNoColor(), "disable ANSI colors")

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) != 2 {
		fmt.Fprintln(stderr, "usage: serixenv history diff <idA> <idB> [--dir <histDir>] [--json] [--md]")
		return exitUsage
	}

	rawA, err := history.Load(*histDir, pos[0])
	if err != nil {
		fmt.Fprintf(stderr, "history diff: load %s: %v\n", pos[0], err)
		return exitErr
	}
	rawB, err := history.Load(*histDir, pos[1])
	if err != nil {
		fmt.Fprintf(stderr, "history diff: load %s: %v\n", pos[1], err)
		return exitErr
	}
	var snapA, snapB doctor.SerixSnapshot
	if err := json.Unmarshal(rawA, &snapA); err != nil {
		fmt.Fprintf(stderr, "history diff: parse %s: %v\n", pos[0], err)
		return exitErr
	}
	if err := json.Unmarshal(rawB, &snapB); err != nil {
		fmt.Fprintf(stderr, "history diff: parse %s: %v\n", pos[1], err)
		return exitErr
	}

	diff := report.DiffSnapshots(snapA, snapB)
	if *asMD {
		fmt.Fprint(stdout, report.RenderSnapshotDiffMarkdown(diff))
		return exitOK
	}
	if *asJSON {
		return writeJSON(stdout, stderr, diff)
	}
	fmt.Fprint(stdout, report.FormatSnapshotDiff(diff, *noColor))
	return exitOK
}

func cmdCI(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ci", flag.ContinueOnError)
	fs.SetOutput(stderr)
	minHealth := fs.Int("min-health", 0, "fail if health score is below this threshold (0..100)")
	failOnWarn := fs.Bool("fail-on-warn", false, "fail if any doctor check is warn or fail")
	failOnShadow := fs.Bool("fail-on-shadow", false, "fail if any audited tool is PATH-shadowed")
	failOnPortConflict := fs.Bool("fail-on-port-conflict", false, "fail if multi-process port conflicts exist")
	manifestPath := fs.String("manifest", "", "optional serixenv.json manifest path to validate")
	redact := fs.Bool("redact", true, "redact username, hostname, and email (default true in CI)")
	workDir := fs.String("dir", ".", "working directory for Docker Compose inspection")
	reportJSON := fs.String("report-json", "", "write serixenv/v1 JSON snapshot to path")
	reportMD := fs.String("report-md", "", "write Markdown summary report to path")
	githubSummary := fs.Bool("github-summary", false, "append Markdown report to $GITHUB_STEP_SUMMARY")

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) > 0 {
		fmt.Fprintf(stderr, "ci: unexpected argument %q\n", pos[0])
		return exitUsage
	}

	snap := doctor.RunDoctor(doctor.Options{
		Redact:        *redact,
		IncludePorts:  true,
		IncludeDocker: true,
		WorkDir:       *workDir,
		Version:       version,
	})

	md := report.RenderObsidianMarkdown(snap)
	if *reportJSON != "" {
		raw, mErr := json.MarshalIndent(snap, "", "  ")
		if mErr != nil {
			fmt.Fprintf(stderr, "ci: encode json: %v\n", mErr)
			return exitErr
		}
		if wErr := writeFileWithDirs(*reportJSON, append(raw, '\n')); wErr != nil {
			fmt.Fprintf(stderr, "ci: %v\n", wErr)
			return exitErr
		}
	}
	if *reportMD != "" {
		if wErr := writeFileWithDirs(*reportMD, []byte(md)); wErr != nil {
			fmt.Fprintf(stderr, "ci: %v\n", wErr)
			return exitErr
		}
	}
	if *githubSummary {
		if sumPath := os.Getenv("GITHUB_STEP_SUMMARY"); sumPath != "" {
			f, oErr := os.OpenFile(sumPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
			if oErr == nil {
				_, _ = f.WriteString(md + "\n")
				_ = f.Close()
			}
		}
	}

	failures := make([]string, 0)
	if *minHealth > 0 && snap.Summary.HealthScore < *minHealth {
		failures = append(failures, fmt.Sprintf("health score %d is below --min-health %d", snap.Summary.HealthScore, *minHealth))
	}
	if *failOnWarn && (snap.Summary.ChecksWarn > 0 || snap.Summary.ChecksFail > 0) {
		failures = append(failures, fmt.Sprintf("checks had %d warn and %d fail (--fail-on-warn)", snap.Summary.ChecksWarn, snap.Summary.ChecksFail))
	}
	if *failOnShadow && snap.Summary.ToolsShadowed > 0 {
		failures = append(failures, fmt.Sprintf("%d shadowed tool(s) detected (--fail-on-shadow)", snap.Summary.ToolsShadowed))
	}
	if *failOnPortConflict {
		multi := 0
		for _, c := range snap.PortConflicts {
			if strings.HasPrefix(c.Reason, "Multiple processes") {
				multi++
			}
		}
		if multi > 0 {
			failures = append(failures, fmt.Sprintf("%d multi-process port conflict(s) detected (--fail-on-port-conflict)", multi))
		}
	}
	if *manifestPath != "" {
		raw, rErr := os.ReadFile(*manifestPath)
		if rErr != nil {
			failures = append(failures, fmt.Sprintf("read manifest %s: %v", *manifestPath, rErr))
		} else {
			var m manifest.Manifest
			if jErr := json.Unmarshal(raw, &m); jErr != nil {
				failures = append(failures, fmt.Sprintf("parse manifest %s: %v", *manifestPath, jErr))
			} else if _, passed := manifest.CheckManifest(m, snap); !passed {
				failures = append(failures, fmt.Sprintf("manifest %s drift detected", *manifestPath))
			}
		}
	}

	fmt.Fprint(stdout, report.FormatDoctorTable(snap, true))
	if len(failures) > 0 {
		fmt.Fprintln(stdout, "\nCI CHECK: FAIL")
		for _, msg := range failures {
			fmt.Fprintf(stdout, "  - %s\n", msg)
		}
		return exitErr
	}
	fmt.Fprintln(stdout, "\nCI CHECK: PASS")
	return exitOK
}

func cmdInit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outPath := fs.String("out", "serixenv.json", "manifest output path")

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) > 0 {
		fmt.Fprintf(stderr, "init: unexpected argument %q\n", pos[0])
		return exitUsage
	}

	snap := doctor.RunDoctor(doctor.Options{
		IncludePorts: false,
		Version:      version,
	})
	m := manifest.DefaultManifest(snap)
	payload, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		fmt.Fprintf(stderr, "init: encode manifest: %v\n", err)
		return exitErr
	}
	payload = append(payload, '\n')

	if err := writeFileWithDirs(*outPath, payload); err != nil {
		fmt.Fprintf(stderr, "init: %v\n", err)
		return exitErr
	}
	fmt.Fprintf(stdout, "wrote %s (%d tool requirements)\n", *outPath, len(m.Tools))
	return exitOK
}

func cmdCheck(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	manifestPath := fs.String("manifest", "serixenv.json", "manifest file path")

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) > 0 {
		fmt.Fprintf(stderr, "check: unexpected argument %q\n", pos[0])
		return exitUsage
	}

	raw, err := os.ReadFile(*manifestPath)
	if err != nil {
		fmt.Fprintf(stderr, "check: read %s: %v\n", *manifestPath, err)
		return exitErr
	}
	var m manifest.Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		fmt.Fprintf(stderr, "check: parse %s: %v\n", *manifestPath, err)
		return exitErr
	}

	snap := doctor.RunDoctor(doctor.Options{
		IncludePorts: false,
		Version:      version,
	})
	results, passed := manifest.CheckManifest(m, snap)

	fmt.Fprintf(stdout, "serixenv check: %s (%s)\n", *manifestPath, m.Name)
	for _, r := range results {
		fmt.Fprintf(stdout, "  [%-4s] %-10s %-14s actual=%-12s %s\n",
			strings.ToUpper(r.Status), r.Name, r.Expected, r.Actual, r.Message,
		)
	}
	if !passed {
		fmt.Fprintln(stdout, "result: DRIFT DETECTED")
		return exitErr
	}
	fmt.Fprintln(stdout, "result: PASS")
	return exitOK
}

func cmdTUI(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("tui", flag.ContinueOnError)
	fs.SetOutput(stderr)
	redact := fs.Bool("redact", false, "redact username, hostname, and email")

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) > 0 {
		fmt.Fprintf(stderr, "tui: unexpected argument %q\n", pos[0])
		return exitUsage
	}

	if err := tui.Run(doctor.Options{
		Redact:        *redact,
		IncludePorts:  true,
		IncludeDocker: true,
		WorkDir:       ".",
		Version:       version,
	}); err != nil {
		fmt.Fprintf(stderr, "tui: %v\n", err)
		return exitErr
	}
	return exitOK
}

func parsePortList(raw string) ([]int, error) {
	parts := strings.Split(raw, ",")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		s := strings.TrimSpace(p)
		if s == "" {
			continue
		}
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > 65535 {
			return nil, fmt.Errorf("invalid port %q", s)
		}
		out = append(out, n)
	}
	return out, nil
}

func readSnapshot(path string) (doctor.SerixSnapshot, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return doctor.SerixSnapshot{}, fmt.Errorf("read %s: %w", path, err)
	}
	var snap doctor.SerixSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return doctor.SerixSnapshot{}, fmt.Errorf("parse %s: %w", path, err)
	}
	return snap, nil
}

func writeJSON(stdout, stderr io.Writer, v any) int {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Fprintf(stderr, "encode json: %v\n", err)
		return exitErr
	}
	data = append(data, '\n')
	if _, err := stdout.Write(data); err != nil {
		fmt.Fprintf(stderr, "write stdout: %v\n", err)
		return exitErr
	}
	return exitOK
}

func writeFileWithDirs(path string, data []byte) error {
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("mkdir %s: %w", dir, err)
		}
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// parseInterspersed allows flags to appear either before or after positional arguments.
func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var flags []string
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if len(a) >= 2 && a[0] == '-' {
			flags = append(flags, a)
			if !strings.Contains(a, "=") {
				name := strings.TrimLeft(a, "-")
				if f := fs.Lookup(name); f != nil {
					if bf, ok := f.Value.(interface{ IsBoolFlag() bool }); !ok || !bf.IsBoolFlag() {
						if i+1 < len(args) {
							i++
							flags = append(flags, args[i])
						}
					}
				}
			}
			continue
		}
		pos = append(pos, a)
	}
	if err := fs.Parse(flags); err != nil {
		return nil, err
	}
	pos = append(pos, fs.Args()...)
	return pos, nil
}

func usageExitCode(err error) int {
	if errors.Is(err, flag.ErrHelp) {
		return exitOK
	}
	return exitUsage
}

func defaultNoColor() bool {
	return os.Getenv("NO_COLOR") != "" || os.Getenv("CI") != ""
}

func emptyDash(s string) string {
	if s == "" {
		return "(empty)"
	}
	return s
}

func printUsage(w io.Writer) {
	fmt.Fprintf(w, `serixenv %s — cross-platform developer environment inspector & CI auditor

Usage:
  serixenv <command> [flags]

Commands:
  doctor [--json] [--redact] [--dir <path>] [--no-docker] [--no-color]
      Audit OS/WSL2/macOS/Windows, health breakdown, toolchain, PATH, Docker & ports.

  path [--json] [--no-color]
      Inspect PATH for missing, duplicate, relative/empty entries & shadowed binaries.

  docker [dir] [--json] [--no-color]
      Inspect Docker/Podman engine state and audit Compose services in dir.

  ports [--json] [--filter <q>] [--suggest] [--check 3000,5432] [--no-color]
      List active listening sockets or analyze conflicts with OS-aware fix hints.

  env audit [dir] [--json]
      Compare .env.example against .env (or .env.local) in dir (default ".").

  env diff <a.env> <b.env> [--json] [--detailed] [--md] [--fail-on-drift]
      Show redacted key-level diffs, weak defaults, and empty keys.

  env check-process [example.env] [--json] [--fail-on-missing]
      Verify live process/CI environment variables against a template file.

  snapshot [--json|--md] [--redact] [--dir <path>] [--no-docker] [--out <file>]
      Emit a deterministic serixenv/v1 JSON snapshot or Obsidian Markdown report.

  diff <snapA.json> <snapB.json> [--json] [--md] [--no-color]
      Compare two serixenv/v1 snapshots and report health/toolchain drift.

  history save [--label <name>] [--redact] [--dir <histDir>] [--json]
      Save the current environment snapshot to local history (~/.serixenv/history).

  history list [--dir <histDir>] [--json]
      List saved snapshot history entries.

  history diff <idA> <idB> [--dir <histDir>] [--json] [--md] [--no-color]
      Compare two saved history snapshots.

  ci [--min-health N] [--fail-on-warn] [--fail-on-shadow] [--fail-on-port-conflict]
     [--manifest <file>] [--redact] [--dir .] [--report-json <f>] [--report-md <f>]
     [--github-summary]
      Run environment verification in CI mode with threshold gates and reports.

  init [--out serixenv.json]
      Generate a declarative manifest from the current machine's toolchain.

  check [--manifest serixenv.json]
      Validate the current machine against a manifest (exit 0 pass, 1 drift).

  tui [--redact]
      Launch the interactive pure-Go terminal dashboard (static summary if non-TTY).

  version
      Print version information.

  help
      Show this help message.

Exit codes:
  0  ok / check passed
  1  drift, gate failure, port occupied, or runtime error
  2  usage or flag error
`, version)
}
