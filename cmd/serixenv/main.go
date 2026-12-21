package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/byteserix/byteserix-env/internal/doctor"
	"github.com/byteserix/byteserix-env/internal/envfile"
	"github.com/byteserix/byteserix-env/internal/manifest"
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
	case "ports":
		return cmdPorts(args[1:], stdout, stderr)
	case "env":
		return cmdEnv(args[1:], stdout, stderr)
	case "snapshot":
		return cmdSnapshot(args[1:], stdout, stderr)
	case "diff":
		return cmdDiff(args[1:], stdout, stderr)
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

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) > 0 {
		fmt.Fprintf(stderr, "doctor: unexpected argument %q\n", pos[0])
		return exitUsage
	}

	snap := doctor.RunDoctor(doctor.Options{
		Redact:       *redact,
		IncludePorts: true,
		Version:      version,
	})
	if *asJSON {
		return writeJSON(stdout, stderr, snap)
	}
	fmt.Fprint(stdout, report.FormatDoctorTable(snap, *noColor))
	return exitOK
}

func cmdPorts(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ports", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "emit JSON array")
	filter := fs.String("filter", "", "case-insensitive port, process, protocol, or IP filter")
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
	if *asJSON {
		return writeJSON(stdout, stderr, entries)
	}
	fmt.Fprint(stdout, report.FormatPortsTable(entries, *noColor))
	return exitOK
}

func cmdEnv(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: serixenv env <audit|diff> ...")
		return exitUsage
	}
	switch args[0] {
	case "audit":
		return cmdEnvAudit(args[1:], stdout, stderr)
	case "diff":
		return cmdEnvDiff(args[1:], stdout, stderr)
	case "help", "--help", "-h":
		fmt.Fprintln(stdout, "usage:")
		fmt.Fprintln(stdout, "  serixenv env audit [dir] [--json]")
		fmt.Fprintln(stdout, "  serixenv env diff <a.env> <b.env> [--json]")
		return exitOK
	default:
		fmt.Fprintf(stderr, "env: unknown subcommand %q (expected audit or diff)\n", args[0])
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

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) != 2 {
		fmt.Fprintln(stderr, "usage: serixenv env diff <a.env> <b.env> [--json]")
		return exitUsage
	}

	items, err := envfile.DiffEnvFiles(pos[0], pos[1])
	if err != nil {
		fmt.Fprintf(stderr, "env diff: %v\n", err)
		return exitErr
	}
	if *asJSON {
		return writeJSON(stdout, stderr, items)
	}
	if len(items) == 0 {
		fmt.Fprintf(stdout, "env diff: %s vs %s — no differences (values redacted)\n", pos[0], pos[1])
		return exitOK
	}
	fmt.Fprintf(stdout, "env diff: %s vs %s (%d differences, values redacted)\n", pos[0], pos[1], len(items))
	for _, item := range items {
		switch item.Kind {
		case "added":
			fmt.Fprintf(stdout, "  + %-28s %s\n", item.Key, emptyDash(item.After))
		case "removed":
			fmt.Fprintf(stdout, "  - %-28s %s\n", item.Key, emptyDash(item.Before))
		case "changed":
			fmt.Fprintf(stdout, "  ~ %-28s %s -> %s\n", item.Key, emptyDash(item.Before), emptyDash(item.After))
		}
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
		Redact:       *redact,
		IncludePorts: true,
		Version:      version,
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
	noColor := fs.Bool("no-color", defaultNoColor(), "disable ANSI colors")

	pos, err := parseInterspersed(fs, args)
	if err != nil {
		return usageExitCode(err)
	}
	if len(pos) != 2 {
		fmt.Fprintln(stderr, "usage: serixenv diff <snapA.json> <snapB.json> [--json] [--no-color]")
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
	if *asJSON {
		return writeJSON(stdout, stderr, diff)
	}
	fmt.Fprint(stdout, report.FormatSnapshotDiff(diff, *noColor))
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
		Redact:       *redact,
		IncludePorts: true,
		Version:      version,
	}); err != nil {
		fmt.Fprintf(stderr, "tui: %v\n", err)
		return exitErr
	}
	return exitOK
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
	return os.Getenv("NO_COLOR") != ""
}

func emptyDash(s string) string {
	if s == "" {
		return "(empty)"
	}
	return s
}

func printUsage(w io.Writer) {
	fmt.Fprintf(w, `serixenv %s — local-first developer environment doctor, TUI & drift inspector

Usage:
  serixenv <command> [flags]

Commands:
  doctor [--json] [--redact] [--no-color]
      Audit OS/WSL2, resources, toolchain versions, PATH shadowing, and checks.

  ports [--json] [--filter <q>] [--no-color]
      List active listening TCP/UDP sockets with owning PID and process name.

  env audit [dir] [--json]
      Compare .env.example against .env (or .env.local) in dir (default ".").

  env diff <a.env> <b.env> [--json]
      Show key-level diffs between two dotenv files (values always redacted).

  snapshot [--json|--md] [--redact] [--out <file>]
      Emit a deterministic serixenv/v1 JSON snapshot or Obsidian Markdown report.

  diff <snapA.json> <snapB.json> [--json] [--no-color]
      Compare two serixenv/v1 snapshots and report health/toolchain drift.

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
  0  ok / manifest check passed
  1  manifest drift or runtime error
  2  usage or flag error
`, version)
}
