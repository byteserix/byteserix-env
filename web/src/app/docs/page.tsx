import type { Metadata } from "next";
import Link from "next/link";
import { ArrowRight, ShieldCheck, Terminal } from "lucide-react";
import {
  CopyButton,
  MonoBadge,
  NoticeBanner,
  Pane,
  PaneHeader,
} from "@/components/ui/Primitives";

export const metadata: Metadata = {
  title: "CLI Docs",
  description:
    "Cross-platform CLI reference, Docker/PATH/port auditors, CI gate mode, redaction guarantees, and serixenv/v1 additive JSON schema documentation.",
};

interface SubcommandDoc {
  name: string;
  usage: string;
  summary: string;
  flags: string[];
  example: string;
}

const SUBCOMMANDS: SubcommandDoc[] = [
  {
    name: "doctor",
    usage: "serixenv doctor [--json] [--redact] [--dir <path>] [--no-docker] [--no-color]",
    summary:
      "Audits OS/WSL2/macOS/Windows host details, distro family, package manager, init system, 5-pillar health breakdown, PATH hygiene, Docker/Compose, and 15 developer runtimes.",
    flags: ["--json", "--redact", "--dir", "--no-docker", "--no-color"],
    example: "serixenv doctor --redact",
  },
  {
    name: "path",
    usage: "serixenv path [--json] [--no-color]",
    summary:
      "Inspects PATH for missing directories, symlink-resolved duplicates, relative/empty entries, and shadowed binaries (honors PATHEXT and ';' on Windows).",
    flags: ["--json", "--no-color"],
    example: "serixenv path",
  },
  {
    name: "docker",
    usage: "serixenv docker [dir] [--json] [--no-color]",
    summary:
      "Checks Docker or Podman availability, daemon health, rootless mode, container/image counts, and parses Compose files for missing env_file entries and host port conflicts.",
    flags: ["--dir", "--json", "--no-color"],
    example: "serixenv docker .",
  },
  {
    name: "ports",
    usage: "serixenv ports [--filter <q>] [--suggest] [--check 3000,5432] [--json] [--no-color]",
    summary:
      "Lists listening sockets across Linux (/proc/net), macOS (lsof), and Windows (netstat + tasklist), or runs OS-aware conflict analysis with next free port suggestions.",
    flags: ["--filter", "--suggest", "--check", "--json", "--no-color"],
    example: "serixenv ports --suggest --check 3000,5432",
  },
  {
    name: "env audit",
    usage: "serixenv env audit [dir] [--json]",
    summary:
      "Compares .env.example against .env or .env.local to report missing, extra, and empty keys without printing secret values.",
    flags: ["--json"],
    example: "serixenv env audit ./web",
  },
  {
    name: "env diff",
    usage: "serixenv env diff <a.env> <b.env> [--json] [--detailed] [--md] [--fail-on-drift]",
    summary:
      "Diffs two dotenv files with values redacted to length tokens. Detects empty keys, weak placeholder defaults, and secret key names.",
    flags: ["--json", "--detailed", "--md", "--fail-on-drift"],
    example: "serixenv env diff .env.example .env.local --md",
  },
  {
    name: "env check-process",
    usage: "serixenv env check-process [example.env] [--json] [--fail-on-missing]",
    summary:
      "Validates live process or CI environment variables against an .env.example template without revealing secret values.",
    flags: ["--json", "--fail-on-missing"],
    example: "serixenv env check-process .env.example",
  },
  {
    name: "snapshot",
    usage: "serixenv snapshot [--json|--md] [--redact] [--dir <path>] [--no-docker] [--out <file>]",
    summary:
      "Exports a reproducible serixenv/v1 JSON snapshot (with optional v2 additive sections) or Obsidian-flavored Markdown report.",
    flags: ["--json", "--md", "--redact", "--out", "--dir", "--no-docker"],
    example: "serixenv snapshot --redact --out baseline.json",
  },
  {
    name: "diff",
    usage: "serixenv diff <snapA.json> <snapB.json> [--json] [--md] [--no-color]",
    summary:
      "Compares two serixenv/v1 snapshots and reports health score delta, resource deltas, OS/kernel changes, and tool drift.",
    flags: ["--json", "--md", "--no-color"],
    example: "serixenv diff baseline.json current.json --md",
  },
  {
    name: "history",
    usage: "serixenv history <save|list|diff> [--label <name>] [--dir <histDir>] [--json] [--md]",
    summary:
      "Saves snapshots locally under ~/.serixenv/history, lists metadata newest-first, and compares any two historical captures.",
    flags: ["--label", "--redact", "--dir", "--json", "--md"],
    example: "serixenv history save --label pre-upgrade",
  },
  {
    name: "ci",
    usage: "serixenv ci [--min-health N] [--fail-on-warn] [--fail-on-shadow] [--fail-on-port-conflict] [--manifest <file>] [--redact] [--report-json <f>] [--report-md <f>] [--github-summary]",
    summary:
      "Runs environment inspection in CI mode with threshold gates, automatic ANSI disabling, redacted JSON/Markdown reports, and GitHub Step Summary support.",
    flags: ["--min-health", "--fail-on-warn", "--fail-on-shadow", "--fail-on-port-conflict", "--manifest", "--report-json", "--report-md", "--github-summary"],
    example: "serixenv ci --redact --min-health 75 --report-md env-report.md --github-summary",
  },
  {
    name: "init / check / tui",
    usage: "serixenv init [--out serixenv.json] | check [--manifest serixenv.json] | tui [--redact]",
    summary:
      "Generate declarative toolchain manifests, enforce semver drift checks, or open the zero-dependency interactive terminal dashboard.",
    flags: ["--out", "--manifest", "--redact"],
    example: "serixenv check --manifest serixenv.json",
  },
];

const SCHEMA_FIELDS = [
  { field: "schema", type: '"serixenv/v1"', description: "Fixed schema version identifier validated by parser and diff." },
  { field: "version", type: "string", description: 'CLI version that produced the snapshot (e.g. "2.0.0").' },
  { field: "generated_at", type: "string (RFC3339)", description: "UTC timestamp when the snapshot was captured." },
  { field: "redacted", type: "boolean", description: "True when sensitive host/user/path identifiers were scrubbed." },
  { field: "system", type: "SystemInfo", description: "OS, kernel, arch, WSL flags, plus optional platform, distro_family, package_manager, init_system, is_container, ci_provider." },
  { field: "summary", type: "SnapshotSummary", description: "Deterministic health_score (0-100) and aggregate counts." },
  { field: "tools", type: "ToolInfo[]", description: "Audited runtimes with source (mise | cargo | homebrew | scoop | winget | choco | local | system | missing)." },
  { field: "checks", type: "DoctorCheck[]", description: "Assertions including OS, init, resources, identity, SSH presence, PATH hygiene, and Docker engine." },
  { field: "ports", type: "PortEntry[]", description: "Listening sockets captured across Linux, macOS, and Windows." },
  { field: "path_audit?", type: "PathAuditResult", description: "Optional v2 PATH hygiene audit: missing, duplicate, relative entries, and shadowed tool conflicts." },
  { field: "docker?", type: "DockerEnvInfo", description: "Optional v2 container runtime telemetry and Compose service audits." },
  { field: "port_conflicts?", type: "PortConflict[]", description: "Optional v2 port collision advisories with OS-aware kill commands and next free port." },
  { field: "health_breakdown?", type: "HealthBreakdown", description: "Optional v2 5-pillar weighted score (System 25, Toolchain 30, PATH 15, Containers 15, Security 15), grade A-F, and top fixes." },
] as const;

const INSTALL_SNIPPET = `# Clone & build from source (Linux, macOS, Windows)
git clone https://github.com/byteserix/byteserix-env.git
cd byteserix-env
go build -o serixenv ./cmd/serixenv

# Cross-compile release binaries
GOOS=linux   GOARCH=amd64 go build -o serixenv-linux-amd64 ./cmd/serixenv
GOOS=darwin  GOARCH=arm64 go build -o serixenv-darwin-arm64 ./cmd/serixenv
GOOS=windows GOARCH=amd64 go build -o serixenv-windows-amd64.exe ./cmd/serixenv`;

const CI_WORKFLOW_SNIPPET = `- name: Inspect CI environment
  run: |
    ./bin/serixenv ci \\
      --redact \\
      --min-health 70 \\
      --report-json env-snapshot.json \\
      --report-md env-report.md \\
      --github-summary`;

export default function DocsPage() {
  return (
    <div className="mx-auto max-w-5xl space-y-6 px-4 py-8 sm:px-6 sm:py-10">
      <div className="flex flex-wrap items-end justify-between gap-4 border-b border-border pb-6">
        <div className="max-w-2xl">
          <div className="mb-2 flex flex-wrap items-center gap-2">
            <MonoBadge tone="accent">v2.0 REFERENCE</MonoBadge>
            <MonoBadge tone="default">LINUX · MACOS · WINDOWS</MonoBadge>
            <MonoBadge tone="ok">ZERO DEPS</MonoBadge>
          </div>
          <h1 className="font-display text-3xl font-bold tracking-tight text-ink sm:text-4xl">
            CLI Documentation
          </h1>
          <p className="mt-2 text-sm leading-relaxed text-ink-secondary">
            Reference manual for <code className="font-mono text-ink">serixenv</code> —
            a cross-platform Developer Environment Inspector built with pure Go stdlib.
            Inspect machines locally, audit Docker/PATH/ports, enforce CI gates, and compare snapshots in the browser with zero uploads.
          </p>
        </div>
        <Link
          href="/inspector"
          className="inline-flex h-9 items-center gap-2 rounded-md border border-accent bg-accent px-3.5 text-sm font-medium text-white transition-colors hover:border-accent-hover hover:bg-accent-hover"
        >
          <span>Open Inspector</span>
          <ArrowRight className="h-4 w-4" aria-hidden="true" />
        </Link>
      </div>

      <Pane>
        <PaneHeader
          title="Cross-Platform Installation & Build"
          subtitle="Pure Go 1.24+ stdlib — zero CGO, zero external dependencies"
          meta={<MonoBadge tone="default">3 OS TARGETS</MonoBadge>}
          actions={<CopyButton text={INSTALL_SNIPPET} label="Copy commands" />}
        />
        <div className="space-y-4 p-4">
          <p className="flex items-center gap-1.5 font-mono text-[10px] font-medium uppercase tracking-wider text-ink-muted">
            <Terminal className="h-3.5 w-3.5" aria-hidden="true" />
            Build &amp; Cross-Compile
          </p>
          <pre className="overflow-x-auto rounded-md border border-border bg-bg p-3 font-mono text-xs leading-relaxed text-ink">
            <code>{INSTALL_SNIPPET}</code>
          </pre>
        </div>
      </Pane>

      <Pane>
        <PaneHeader
          title="Subcommands"
          subtitle="Cross-platform diagnostics, PATH hygiene, Docker/Compose, port advisor, history, and CI gates"
          meta={<MonoBadge tone="default">{SUBCOMMANDS.length}</MonoBadge>}
        />
        <div className="divide-y divide-border">
          {SUBCOMMANDS.map((cmd) => (
            <div key={cmd.name} className="p-4">
              <div className="flex flex-wrap items-start justify-between gap-2">
                <div className="flex flex-wrap items-center gap-2">
                  <code className="rounded border border-border bg-surface-subtle px-2 py-0.5 font-mono text-xs font-semibold text-ink">
                    {cmd.name}
                  </code>
                  {cmd.flags.map((flag) => (
                    <MonoBadge key={flag} tone="muted">
                      {flag}
                    </MonoBadge>
                  ))}
                </div>
                <CopyButton text={cmd.example} label="Copy example" variant="ghost" />
              </div>
              <p className="mt-2 text-xs leading-relaxed text-ink-secondary">
                {cmd.summary}
              </p>
              <code className="mt-2.5 block overflow-x-auto rounded border border-border bg-bg px-2.5 py-1.5 font-mono text-[11px] text-ink">
                {cmd.usage}
              </code>
            </div>
          ))}
        </div>
      </Pane>

      <Pane>
        <PaneHeader
          title="GitHub Actions CI Integration"
          subtitle="Enforce minimum health score and publish redacted Markdown reports to Step Summary"
          meta={<MonoBadge tone="accent">serixenv ci</MonoBadge>}
          actions={<CopyButton text={CI_WORKFLOW_SNIPPET} label="Copy YAML" />}
        />
        <div className="p-4">
          <pre className="overflow-x-auto rounded-md border border-border bg-bg p-3 font-mono text-xs leading-relaxed text-ink">
            <code>{CI_WORKFLOW_SNIPPET}</code>
          </pre>
        </div>
      </Pane>

      <Pane>
        <PaneHeader
          title="Privacy & --redact Guarantee"
          subtitle="Safe to share in bug reports, CI logs, or browser inspections"
          meta={
            <MonoBadge tone="ok">
              <ShieldCheck className="h-3 w-3" aria-hidden="true" />
              ZERO TELEMETRY
            </MonoBadge>
          }
        />
        <div className="space-y-3 p-4">
          <NoticeBanner tone="ok" title="Local-first execution">
            Both the Go CLI and the companion web inspector perform all parsing,
            validation, diffing, history storage, and Markdown rendering locally.
          </NoticeBanner>
          <p className="text-xs text-ink-secondary">
            With <code className="font-mono text-ink">--redact</code>,{" "}
            <code className="font-mono text-ink">/home/&lt;user&gt;</code>,{" "}
            <code className="font-mono text-ink">/Users/&lt;user&gt;</code>, and{" "}
            <code className="font-mono text-ink">C:\Users\&lt;user&gt;</code> paths are normalized,
            git emails become <code className="font-mono text-ink">[redacted]</code>, and dotenv
            values are masked as <code className="font-mono text-ink">&lt;redacted:Nch&gt;</code>.
          </p>
        </div>
      </Pane>

      <Pane>
        <PaneHeader
          title="serixenv/v1 Schema (with additive v2 fields)"
          subtitle="Backward-compatible contract between Go structs and the TypeScript inspector"
          meta={<MonoBadge tone="accent">serixenv/v1</MonoBadge>}
        />
        <div className="overflow-x-auto">
          <table className="w-full min-w-[560px] border-collapse text-left text-xs">
            <thead>
              <tr className="border-b border-border bg-bg font-mono text-[10px] uppercase tracking-wider text-ink-muted">
                <th className="px-4 py-2 font-medium">Key</th>
                <th className="px-4 py-2 font-medium">Type</th>
                <th className="px-4 py-2 font-medium">Description</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {SCHEMA_FIELDS.map((item) => (
                <tr key={item.field} className="hover:bg-surface-subtle/40">
                  <td className="px-4 py-2 font-mono font-semibold text-ink">
                    {item.field}
                  </td>
                  <td className="px-4 py-2 font-mono text-[11px] text-accent">
                    {item.type}
                  </td>
                  <td className="px-4 py-2 text-ink-secondary">
                    {item.description}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </Pane>
    </div>
  );
}
