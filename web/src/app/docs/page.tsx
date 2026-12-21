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
    "Installation, subcommand reference, flags, redaction guarantees, and serixenv/v1 JSON schema documentation.",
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
    usage: "serixenv doctor [--json] [--redact] [--ports] [--no-color]",
    summary:
      "Audits OS/WSL2 runtime, systemd, /mnt/c mount, RAM/disk headroom, Git identity, SSH key presence, PATH shadowing, and 15 developer runtimes.",
    flags: ["--json", "--redact", "--ports", "--no-color"],
    example: "serixenv doctor --ports --redact",
  },
  {
    name: "ports",
    usage: "serixenv ports [--filter <query>] [--json] [--no-color]",
    summary:
      "Reads /proc/net/{tcp,tcp6,udp} directly in pure Go stdlib and maps socket inodes to PID and process name via /proc/<pid>/fd.",
    flags: ["--filter", "--json", "--no-color"],
    example: "serixenv ports --filter 3000",
  },
  {
    name: "env audit",
    usage: "serixenv env audit [--dir <path>] [--json]",
    summary:
      "Compares .env.example against .env or .env.local to report missing, extra, and empty keys without printing secret values.",
    flags: ["--dir", "--json"],
    example: "serixenv env audit --dir ./web",
  },
  {
    name: "env diff",
    usage: "serixenv env diff <fileA> <fileB> [--json]",
    summary:
      "Diffs two dotenv files by key name and change kind. All values are redacted to length tokens by default.",
    flags: ["--json"],
    example: "serixenv env diff .env.example .env.local",
  },
  {
    name: "snapshot",
    usage: "serixenv snapshot [-o <file>] [--redact] [--md]",
    summary:
      "Exports a reproducible serixenv/v1 JSON snapshot (or Obsidian-compatible Markdown with --md) for archiving and drift checks.",
    flags: ["-o", "--redact", "--md", "--ports"],
    example: "serixenv snapshot --redact --ports -o baseline.json",
  },
  {
    name: "diff",
    usage: "serixenv diff <before.json> <after.json> [--json] [--no-color]",
    summary:
      "Compares two serixenv/v1 snapshots and reports health score delta, resource deltas, OS/kernel changes, and tool drift (added, removed, changed, source_changed).",
    flags: ["--json", "--no-color"],
    example: "serixenv diff baseline.json current.json",
  },
  {
    name: "init",
    usage: "serixenv init [-o <manifest.json>] [--redact]",
    summary:
      "Generates a baseline environment manifest capturing currently installed tools and versions as minimum requirements.",
    flags: ["-o", "--redact"],
    example: "serixenv init -o serixenv.manifest.json",
  },
  {
    name: "check",
    usage: "serixenv check <manifest.json> [--json] [--no-color]",
    summary:
      "Validates the live environment against a manifest using semver comparison and exits non-zero when required tools are missing or outdated.",
    flags: ["--json", "--no-color"],
    example: "serixenv check serixenv.manifest.json",
  },
  {
    name: "tui",
    usage: "serixenv tui [--redact]",
    summary:
      "Launches the interactive terminal workbench built with pure Go stdlib and raw ANSI control sequences (zero external dependencies).",
    flags: ["--redact"],
    example: "serixenv tui",
  },
];

const FLAGS_TABLE = [
  {
    flag: "--redact",
    scope: "doctor, snapshot, init, tui",
    defaultVal: "false",
    description:
      "Scrubs hostname, username, /home/<user> paths, and git email before writing output.",
  },
  {
    flag: "--json",
    scope: "doctor, ports, env, diff, check",
    defaultVal: "false",
    description: "Emits machine-readable JSON instead of tabular terminal output.",
  },
  {
    flag: "--ports",
    scope: "doctor, snapshot",
    defaultVal: "true",
    description: "Includes listening TCP/TCP6/UDP sockets in the audit snapshot.",
  },
  {
    flag: "-o, --output",
    scope: "snapshot, init",
    defaultVal: "stdout",
    description: "Writes generated JSON or Markdown output to a file path.",
  },
  {
    flag: "--md",
    scope: "snapshot",
    defaultVal: "false",
    description:
      "Renders an Obsidian-compatible Markdown report with YAML frontmatter.",
  },
  {
    flag: "--filter",
    scope: "ports",
    defaultVal: '""',
    description: "Case-insensitive substring or port number filter.",
  },
  {
    flag: "--dir",
    scope: "env audit",
    defaultVal: ".",
    description: "Target directory containing .env.example and .env files.",
  },
  {
    flag: "--no-color",
    scope: "global",
    defaultVal: "false",
    description: "Disables ANSI color escape codes for logs and CI pipelines.",
  },
] as const;

const SCHEMA_FIELDS = [
  {
    field: "schema",
    type: '"serixenv/v1"',
    description: "Fixed schema version identifier validated by parser and diff.",
  },
  {
    field: "version",
    type: "string",
    description: "CLI version that produced the snapshot (e.g. \"1.0.0\").",
  },
  {
    field: "generated_at",
    type: "string (RFC3339)",
    description: "UTC timestamp when the snapshot was captured.",
  },
  {
    field: "redacted",
    type: "boolean",
    description: "True when sensitive host/user identifiers were scrubbed.",
  },
  {
    field: "system",
    type: "SystemInfo",
    description:
      "OS release, kernel, arch, CPU count, WSL2 flags, systemd state, shell, memory, and root disk stats.",
  },
  {
    field: "summary",
    type: "SnapshotSummary",
    description:
      "Deterministic health_score (0-100) and aggregate counts for tools, checks, and ports.",
  },
  {
    field: "tools",
    type: "ToolInfo[]",
    description:
      "Audited runtimes with version, source (mise | cargo | local | system | missing), path, and shadow_paths.",
  },
  {
    field: "checks",
    type: "DoctorCheck[]",
    description:
      "Assertions with id, category, label, status (pass | warn | fail), detail, and optional hint.",
  },
  {
    field: "ports",
    type: "PortEntry[]",
    description:
      "Listening sockets with protocol (tcp | tcp6 | udp), local_ip, port, pid, process, and inode.",
  },
] as const;

const INSTALL_SNIPPET = `git clone https://github.com/byteserix/byteserix-env.git
cd byteserix-env
make install
~/.local/bin/serixenv doctor --redact`;

const MAKEFILE_TARGETS = `make build      # Build stripped binary to bin/serixenv
make install    # Build and copy to ~/.local/bin/serixenv
make test       # Run go test -v ./...
make test-race  # Run go test -v -race ./...
make vet        # Run go vet ./...
make clean      # Remove bin/`;

const SCHEMA_EXAMPLE = `{
  "schema": "serixenv/v1",
  "version": "1.0.0",
  "generated_at": "2026-12-21T10:15:00Z",
  "redacted": true,
  "system": { "os_name": "Fedora Linux 45", "is_wsl": true, "wsl_version": "2", ... },
  "summary": { "health_score": 94, "tools_installed": 14, "tools_total": 15, ... },
  "tools": [ { "name": "go", "version": "1.27.5", "source": "mise", "shadowed": false } ],
  "checks": [ { "id": "os-wsl2", "status": "pass", "detail": "WSL 2 active" } ],
  "ports": [ { "protocol": "tcp", "local_ip": "127.0.0.1", "port": 3000, "process": "next-server" } ]
}`;

export default function DocsPage() {
  return (
    <div className="mx-auto max-w-5xl space-y-6 px-4 py-8 sm:px-6 sm:py-10">
      {/* Page Header */}
      <div className="flex flex-wrap items-end justify-between gap-4 border-b border-border pb-6">
        <div className="max-w-2xl">
          <div className="mb-2 flex items-center gap-2">
            <MonoBadge tone="accent">REFERENCE</MonoBadge>
            <MonoBadge tone="default">GO 1.27 STDLIB</MonoBadge>
            <MonoBadge tone="ok">ZERO DEPS</MonoBadge>
          </div>
          <h1 className="font-display text-3xl font-bold tracking-tight text-ink sm:text-4xl">
            CLI Documentation
          </h1>
          <p className="mt-2 text-sm leading-relaxed text-ink-secondary">
            Reference manual for <code className="font-mono text-ink">serixenv</code> —
            a single-binary WSL2 and Fedora environment manager. Generate redacted
            snapshots locally, then inspect or diff them in the browser with zero
            server uploads.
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

      {/* Installation & Makefile */}
      <Pane>
        <PaneHeader
          title="Installation from Source"
          subtitle="Requires Go 1.27+ on Linux or WSL2"
          meta={<MonoBadge tone="default">MAKEFILE</MonoBadge>}
          actions={<CopyButton text={INSTALL_SNIPPET} label="Copy commands" />}
        />
        <div className="grid gap-4 p-4 lg:grid-cols-2">
          <div>
            <p className="mb-2 flex items-center gap-1.5 font-mono text-[10px] font-medium uppercase tracking-wider text-ink-muted">
              <Terminal className="h-3.5 w-3.5" aria-hidden="true" />
              Clone &amp; Install
            </p>
            <pre className="overflow-x-auto rounded-md border border-border bg-bg p-3 font-mono text-xs leading-relaxed text-ink">
              <code>{INSTALL_SNIPPET}</code>
            </pre>
            <p className="mt-2 text-xs text-ink-secondary">
              Installs the stripped static binary to{" "}
              <code className="font-mono text-ink">~/.local/bin/serixenv</code>.
              Ensure <code className="font-mono text-ink">$HOME/.local/bin</code>{" "}
              is on your <code className="font-mono text-ink">PATH</code>.
            </p>
          </div>
          <div>
            <p className="mb-2 font-mono text-[10px] font-medium uppercase tracking-wider text-ink-muted">
              Makefile Targets
            </p>
            <pre className="overflow-x-auto rounded-md border border-border bg-bg p-3 font-mono text-xs leading-relaxed text-ink">
              <code>{MAKEFILE_TARGETS}</code>
            </pre>
          </div>
        </div>
      </Pane>

      {/* Subcommands */}
      <Pane>
        <PaneHeader
          title="Subcommands"
          subtitle="9 commands covering diagnostics, sockets, dotenv auditing, manifests, and TUI"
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
              <div className="mt-2.5 flex flex-col gap-1.5 sm:flex-row sm:items-center sm:justify-between">
                <code className="overflow-x-auto rounded border border-border bg-bg px-2.5 py-1.5 font-mono text-[11px] text-ink">
                  {cmd.usage}
                </code>
              </div>
            </div>
          ))}
        </div>
      </Pane>

      {/* Flags Table */}
      <Pane>
        <PaneHeader
          title="Flags Reference"
          subtitle="Consistent CLI flags across subcommands"
        />
        <div className="overflow-x-auto">
          <table className="w-full min-w-[600px] border-collapse text-left text-xs">
            <thead>
              <tr className="border-b border-border bg-bg font-mono text-[10px] uppercase tracking-wider text-ink-muted">
                <th className="px-4 py-2.5 font-medium">Flag</th>
                <th className="px-4 py-2.5 font-medium">Applies To</th>
                <th className="px-4 py-2.5 font-medium">Default</th>
                <th className="px-4 py-2.5 font-medium">Description</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {FLAGS_TABLE.map((row) => (
                <tr key={row.flag} className="hover:bg-surface-subtle/40">
                  <td className="px-4 py-2.5 font-mono font-semibold text-accent">
                    {row.flag}
                  </td>
                  <td className="px-4 py-2.5 font-mono text-[11px] text-ink-secondary">
                    {row.scope}
                  </td>
                  <td className="px-4 py-2.5 font-mono text-[11px] text-ink-muted">
                    {row.defaultVal}
                  </td>
                  <td className="px-4 py-2.5 text-ink-secondary">
                    {row.description}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </Pane>

      {/* Privacy & Redaction Guarantee */}
      <Pane>
        <PaneHeader
          title="Privacy & --redact Guarantee"
          subtitle="Safe to share in bug reports, gists, or browser inspections"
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
            validation, diffing, and Markdown rendering locally. No snapshots,
            filenames, or metrics are transmitted to any external server.
          </NoticeBanner>
          <ul className="grid gap-2 text-xs text-ink-secondary sm:grid-cols-2">
            <li className="rounded-md border border-border bg-bg p-3">
              <span className="font-mono font-semibold text-ink">
                Host &amp; User Scrubbing
              </span>
              <p className="mt-1">
                With <code className="font-mono text-ink">--redact</code>,{" "}
                <code className="font-mono text-ink">hostname</code> becomes{" "}
                <code className="font-mono text-ink">wsl-host</code> and{" "}
                <code className="font-mono text-ink">user</code> becomes{" "}
                <code className="font-mono text-ink">user</code>.
              </p>
            </li>
            <li className="rounded-md border border-border bg-bg p-3">
              <span className="font-mono font-semibold text-ink">
                Path Normalization
              </span>
              <p className="mt-1">
                Every occurrence of{" "}
                <code className="font-mono text-ink">/home/&lt;user&gt;</code> in
                tool paths, shell paths, and check hints is rewritten to{" "}
                <code className="font-mono text-ink">/home/user</code>.
              </p>
            </li>
            <li className="rounded-md border border-border bg-bg p-3">
              <span className="font-mono font-semibold text-ink">
                Identity &amp; SSH Safety
              </span>
              <p className="mt-1">
                Git email addresses are replaced with{" "}
                <code className="font-mono text-ink">[redacted]</code>. SSH
                checks inspect file presence only — private key contents are
                never opened or read.
              </p>
            </li>
            <li className="rounded-md border border-border bg-bg p-3">
              <span className="font-mono font-semibold text-ink">
                Dotenv Value Redaction
              </span>
              <p className="mt-1">
                <code className="font-mono text-ink">env audit</code> and{" "}
                <code className="font-mono text-ink">env diff</code> replace
                non-empty values with length tokens such as{" "}
                <code className="font-mono text-ink">&lt;redacted:32ch&gt;</code>.
              </p>
            </li>
          </ul>
        </div>
      </Pane>

      {/* serixenv/v1 Schema Summary */}
      <Pane>
        <PaneHeader
          title="serixenv/v1 Schema Summary"
          subtitle="Strict 1:1 contract between Go structs and the TypeScript inspector"
          meta={<MonoBadge tone="accent">serixenv/v1</MonoBadge>}
          actions={<CopyButton text={SCHEMA_EXAMPLE} label="Copy sample" />}
        />
        <div className="space-y-4 p-4">
          <div className="overflow-x-auto rounded-md border border-border">
            <table className="w-full min-w-[540px] border-collapse text-left text-xs">
              <thead>
                <tr className="border-b border-border bg-bg font-mono text-[10px] uppercase tracking-wider text-ink-muted">
                  <th className="px-3 py-2 font-medium">Key</th>
                  <th className="px-3 py-2 font-medium">Type</th>
                  <th className="px-3 py-2 font-medium">Description</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {SCHEMA_FIELDS.map((item) => (
                  <tr key={item.field} className="hover:bg-surface-subtle/40">
                    <td className="px-3 py-2 font-mono font-semibold text-ink">
                      {item.field}
                    </td>
                    <td className="px-3 py-2 font-mono text-[11px] text-accent">
                      {item.type}
                    </td>
                    <td className="px-3 py-2 text-ink-secondary">
                      {item.description}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          <pre className="overflow-x-auto rounded-md border border-border bg-bg p-3 font-mono text-[11px] leading-relaxed text-ink">
            <code>{SCHEMA_EXAMPLE}</code>
          </pre>
        </div>
      </Pane>
    </div>
  );
}
