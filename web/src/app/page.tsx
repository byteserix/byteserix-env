import Link from "next/link";
import { ArrowRight, ArrowUpRight, FileJson, Terminal } from "lucide-react";
import fedora45SnapshotJson from "@/data/fedora45-snapshot.json";
import type { SerixSnapshot } from "@/lib/snapshot/types";
import { SAMPLE_FEDORA_SNAPSHOT } from "@/lib/snapshot/presets";
import { SnapshotView } from "@/components/inspector/SnapshotView";
import { CopyButton, MonoBadge, Pane } from "@/components/ui/Primitives";

const INSTALL_COMMAND =
  "git clone https://github.com/byteserix/byteserix-env && cd byteserix-env && make install";

const ENGINEERING_PRINCIPLES = [
  {
    index: "01",
    title: "Zero Go Dependencies",
    code: "go.mod: stdlib only",
    description:
      "Compiled as a single static binary with Go 1.27 standard library packages. No transitive supply-chain tree, no cgo runtime requirement, and fast startup in fresh WSL2 containers.",
  },
  {
    index: "02",
    title: "Direct Linux /proc Parsing",
    code: "/proc/meminfo · /proc/net/*",
    description:
      "Reads memory pressure, root filesystem headroom, WSL kernel metadata, and listening TCP/UDP sockets directly from kernel pseudo-files instead of shelling out to ss, netstat, or free.",
  },
  {
    index: "03",
    title: "Redacted Snapshot Diffing",
    code: "schema: serixenv/v1",
    description:
      "Exports deterministic JSON with hostname, email, and user identity scrubbed before sharing. Compare two machines in the browser to surface missing binaries, version drift, and PATH shadowing.",
  },
] as const;

export default function HomePage() {
  const rawSnapshot = fedora45SnapshotJson as SerixSnapshot;
  const usingFallback = rawSnapshot.tools.length === 0;
  const snapshot: SerixSnapshot = usingFallback
    ? SAMPLE_FEDORA_SNAPSHOT
    : rawSnapshot;

  return (
    <div className="bg-bg">
      {/* Architectural Hero */}
      <section className="bg-bench-grid border-b border-border">
        <div className="mx-auto max-w-7xl px-4 py-12 sm:px-6 sm:py-16">
          <div className="grid items-start gap-8 lg:grid-cols-12">
            <div className="min-w-0 space-y-6 lg:col-span-8">
              <div className="flex flex-wrap items-center gap-2">
                <MonoBadge tone="accent">serixenv/v1</MonoBadge>
                <MonoBadge tone="default">Go 1.27 · Stdlib Only</MonoBadge>
                <MonoBadge tone="ok">Local-First Inspector</MonoBadge>
              </div>

              <div className="space-y-3">
                <h1 className="font-display text-3xl font-bold tracking-tight text-ink sm:text-5xl sm:leading-[1.08]">
                  Audit, inspect, and diff WSL &amp; Fedora dev environments.
                </h1>
                <p className="max-w-2xl text-sm leading-relaxed text-ink-secondary sm:text-base">
                  A zero-dependency Go 1.27 CLI and TUI that inspects toolchains,
                  PATH shadowing, doctor checks, and listening sockets on Linux.
                  Pair it with this 100% browser-local snapshot inspector—no
                  uploads, no server state, no telemetry.
                </p>
              </div>

              {/* Copyable One-Liner Install Box */}
              <div className="min-w-0 max-w-2xl overflow-hidden rounded-md border border-border-strong bg-surface">
                <div className="flex items-center justify-between gap-2 border-b border-border bg-surface-subtle/60 px-3 py-1.5">
                  <div className="flex items-center gap-1.5 font-mono text-[10px] uppercase tracking-wider text-ink-muted">
                    <Terminal className="h-3.5 w-3.5" aria-hidden="true" />
                    <span>Install from source</span>
                  </div>
                  <CopyButton
                    text={INSTALL_COMMAND}
                    label="Copy"
                    copiedLabel="Copied"
                    size="sm"
                    variant="ghost"
                  />
                </div>
                <pre className="overflow-x-auto px-3.5 py-3 font-mono text-xs text-ink">
                  <code>
                    <span className="mr-2 select-none text-accent">$</span>
                    {INSTALL_COMMAND}
                  </code>
                </pre>
              </div>

              {/* Primary CTAs */}
              <div className="flex flex-wrap items-center gap-2.5">
                <Link
                  href="/inspector"
                  className="inline-flex h-9 items-center justify-center gap-2 rounded-md border border-accent bg-accent px-3.5 text-sm font-medium text-white transition-colors hover:border-accent-hover hover:bg-accent-hover focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/50"
                >
                  <FileJson className="h-4 w-4" aria-hidden="true" />
                  <span>Open Inspector</span>
                  <ArrowRight className="h-3.5 w-3.5" aria-hidden="true" />
                </Link>
                <Link
                  href="/docs"
                  className="inline-flex h-9 items-center justify-center gap-2 rounded-md border border-border bg-surface px-3.5 text-sm font-medium text-ink transition-colors hover:border-border-strong hover:bg-surface-subtle focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/50"
                >
                  <span>CLI Docs</span>
                </Link>
                <a
                  href="https://github.com/byteserix/byteserix-env"
                  target="_blank"
                  rel="noreferrer"
                  className="inline-flex h-9 items-center justify-center gap-1.5 rounded-md border border-border bg-surface px-3.5 text-sm font-medium text-ink-secondary transition-colors hover:border-border-strong hover:bg-surface-subtle hover:text-ink focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/50"
                >
                  <span>GitHub</span>
                  <ArrowUpRight className="h-3.5 w-3.5" aria-hidden="true" />
                </a>
              </div>
            </div>

            {/* Compact System Spec Readout */}
            <Pane className="min-w-0 lg:col-span-4">
              <div className="flex items-center justify-between border-b border-border bg-surface-subtle/60 px-4 py-2.5">
                <span className="font-mono text-[10px] font-semibold uppercase tracking-wider text-ink-secondary">
                  Target Profile
                </span>
                <MonoBadge tone={snapshot.redacted ? "ok" : "warn"}>
                  {snapshot.redacted ? "REDACTED" : "RAW"}
                </MonoBadge>
              </div>
              <dl className="divide-y divide-border font-mono text-xs">
                <div className="flex items-center justify-between gap-3 px-4 py-2.5">
                  <dt className="text-ink-muted">Distro</dt>
                  <dd className="text-right text-ink">
                    {snapshot.system.wsl_distro || snapshot.system.os_id}
                  </dd>
                </div>
                <div className="flex items-center justify-between gap-3 px-4 py-2.5">
                  <dt className="text-ink-muted">Runtime</dt>
                  <dd className="text-right text-ink">
                    {snapshot.system.is_wsl
                      ? `WSL ${snapshot.system.wsl_version || "2"}`
                      : "Native Linux"}
                  </dd>
                </div>
                <div className="flex items-center justify-between gap-3 px-4 py-2.5">
                  <dt className="text-ink-muted">Arch / CPUs</dt>
                  <dd className="text-right tabular-nums text-ink">
                    {snapshot.system.arch} · {snapshot.system.cpu_count}c
                  </dd>
                </div>
                <div className="flex items-center justify-between gap-3 px-4 py-2.5">
                  <dt className="text-ink-muted">Health Score</dt>
                  <dd className="text-right font-semibold tabular-nums text-ok">
                    {snapshot.summary.health_score} / 100
                  </dd>
                </div>
                <div className="flex items-center justify-between gap-3 px-4 py-2.5">
                  <dt className="text-ink-muted">Tools Audited</dt>
                  <dd className="text-right tabular-nums text-ink">
                    {snapshot.summary.tools_installed}/
                    {snapshot.summary.tools_total} installed
                  </dd>
                </div>
                <div className="flex items-center justify-between gap-3 px-4 py-2.5">
                  <dt className="text-ink-muted">Ports Open</dt>
                  <dd className="text-right tabular-nums text-ink">
                    {snapshot.summary.ports_listening} listening
                  </dd>
                </div>
              </dl>
            </Pane>
          </div>
        </div>
      </section>

      {/* Engineering Principles */}
      <section className="mx-auto max-w-7xl px-4 py-10 sm:px-6">
        <div className="grid gap-4 md:grid-cols-3">
          {ENGINEERING_PRINCIPLES.map((item) => (
            <div
              key={item.index}
              className="flex flex-col justify-between rounded-lg border border-border bg-surface p-5"
            >
              <div>
                <div className="flex items-center justify-between gap-2">
                  <span className="font-mono text-[11px] font-semibold tabular-nums text-accent">
                    {item.index}
                  </span>
                  <span className="rounded border border-border bg-bg px-1.5 py-0.5 font-mono text-[10px] text-ink-muted">
                    {item.code}
                  </span>
                </div>
                <h2 className="mt-3 font-display text-base font-semibold tracking-tight text-ink">
                  {item.title}
                </h2>
                <p className="mt-1.5 text-xs leading-relaxed text-ink-secondary">
                  {item.description}
                </p>
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* Live Dogfooded Snapshot Section */}
      <section className="border-t border-border bg-bg">
        <div className="mx-auto max-w-7xl px-4 py-10 sm:px-6 sm:py-12">
          <div className="mb-5 flex flex-wrap items-end justify-between gap-4">
            <div className="space-y-1">
              <div className="flex flex-wrap items-center gap-2">
                <span className="font-mono text-[10px] font-semibold uppercase tracking-wider text-accent">
                  Live Snapshot Showcase
                </span>
                <MonoBadge tone="default">FedoraLinux-45</MonoBadge>
                {usingFallback ? (
                  <MonoBadge tone="warn">Sample Baseline</MonoBadge>
                ) : (
                  <MonoBadge tone="ok">Dogfood Output</MonoBadge>
                )}
              </div>
              <h2 className="font-display text-xl font-bold tracking-tight text-ink sm:text-2xl">
                Generated by <code className="font-mono text-lg text-ink sm:text-xl">serixenv snapshot --redact</code>
              </h2>
              <p className="text-xs text-ink-secondary">
                {usingFallback
                  ? "Showing the bundled serixenv/v1 baseline snapshot for FedoraLinux-45 until the live capture JSON is populated."
                  : "Static output captured directly on FedoraLinux-45 with sensitive fields redacted before commit."}
              </p>
            </div>
            <Link
              href="/inspector"
              className="inline-flex h-8 items-center justify-center gap-1.5 rounded-md border border-border bg-surface px-3 font-mono text-xs font-medium text-ink transition-colors hover:border-border-strong hover:bg-surface-subtle focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/50"
            >
              <span>Inspect or diff your own</span>
              <ArrowRight className="h-3.5 w-3.5" aria-hidden="true" />
            </Link>
          </div>

          <SnapshotView snapshot={snapshot} />
        </div>
      </section>
    </div>
  );
}
