"use client";

import { useMemo, useState } from "react";
import { Search } from "lucide-react";
import type {
  CheckStatus,
  SerixSnapshot,
  ToolSource,
} from "@/lib/snapshot/types";
import {
  MonoBadge,
  Pane,
  PaneHeader,
  SegmentedControl,
  StatPill,
  type BadgeTone,
} from "@/components/ui/Primitives";

export interface SnapshotViewProps {
  snapshot: SerixSnapshot;
  className?: string;
}

type ToolFilter = "all" | "installed" | "missing" | "shadowed";

function sourceBadgeTone(source: ToolSource): BadgeTone {
  switch (source) {
    case "mise":
      return "accent";
    case "cargo":
      return "warn";
    case "homebrew":
    case "scoop":
    case "winget":
    case "choco":
      return "info";
    case "local":
      return "info";
    case "system":
      return "default";
    case "missing":
      return "err";
  }
}

function checkStatusTone(status: CheckStatus): BadgeTone {
  switch (status) {
    case "pass":
      return "ok";
    case "warn":
      return "warn";
    case "fail":
      return "err";
  }
}

function healthTone(score: number): {
  badge: BadgeTone;
  barClass: string;
  label: string;
} {
  if (score >= 85) {
    return { badge: "ok", barClass: "bg-ok", label: "HEALTHY" };
  }
  if (score >= 60) {
    return { badge: "warn", barClass: "bg-warn", label: "ATTENTION" };
  }
  return { badge: "err", barClass: "bg-err", label: "DEGRADED" };
}

function usageBarClass(percent: number): string {
  if (percent >= 85) return "bg-err";
  if (percent >= 70) return "bg-warn";
  return "bg-accent";
}

function clampPercent(value: number): number {
  if (!Number.isFinite(value)) return 0;
  return Math.max(0, Math.min(100, value));
}

function formatGb(gb: number): string {
  return `${gb.toFixed(1)} GB`;
}

function formatMb(mb: number): string {
  if (mb >= 1024) {
    return `${(mb / 1024).toFixed(1)} GB (${mb} MB)`;
  }
  return `${mb} MB`;
}

export function SnapshotView({ snapshot, className = "" }: SnapshotViewProps) {
  const { system, summary, tools, checks, ports } = snapshot;
  const [toolFilter, setToolFilter] = useState<ToolFilter>("all");
  const [searchQuery, setSearchQuery] = useState("");

  const health = healthTone(summary.health_score);
  const healthWidth = clampPercent(summary.health_score);
  const memWidth = clampPercent(system.memory.used_percent);
  const diskWidth = clampPercent(system.disk.used_percent);

  const filterCounts = useMemo(() => {
    let installed = 0;
    let missing = 0;
    let shadowed = 0;
    for (const tool of tools) {
      if (tool.installed) installed += 1;
      else missing += 1;
      if (tool.shadowed) shadowed += 1;
    }
    return { all: tools.length, installed, missing, shadowed };
  }, [tools]);

  const filteredTools = useMemo(() => {
    const query = searchQuery.trim().toLowerCase();
    return tools.filter((tool) => {
      if (toolFilter === "installed" && !tool.installed) return false;
      if (toolFilter === "missing" && tool.installed) return false;
      if (toolFilter === "shadowed" && !tool.shadowed) return false;
      if (!query) return true;
      return (
        tool.name.toLowerCase().includes(query) ||
        tool.category.toLowerCase().includes(query) ||
        tool.source.toLowerCase().includes(query) ||
        tool.path.toLowerCase().includes(query) ||
        tool.version.toLowerCase().includes(query)
      );
    });
  }, [tools, toolFilter, searchQuery]);

  return (
    <div className={`space-y-4 ${className}`}>
      {/* Health & Summary Strip */}
      <Pane>
        <PaneHeader
          title="Environment Health"
          subtitle={`${system.os_name} · ${snapshot.generated_at}`}
          meta={
            <>
              <MonoBadge tone="default">{snapshot.schema}</MonoBadge>
              <MonoBadge tone={snapshot.redacted ? "ok" : "warn"}>
                {snapshot.redacted ? "REDACTED" : "UNREDACTED"}
              </MonoBadge>
            </>
          }
          actions={<MonoBadge tone={health.badge}>{health.label}</MonoBadge>}
        />
        <div className="grid gap-4 p-4 lg:grid-cols-12">
          <div className="flex flex-col justify-between rounded-md border border-border bg-bg p-4 lg:col-span-4">
            <div className="flex items-baseline justify-between gap-2">
              <span className="font-mono text-[10px] font-medium uppercase tracking-wider text-ink-muted">
                Health Score
              </span>
              <span className="font-mono text-xs text-ink-muted tabular-nums">
                v{snapshot.version}
              </span>
            </div>
            <div className="my-2 flex items-baseline gap-1.5">
              <span className="font-display text-4xl font-bold tracking-tight text-ink tabular-nums">
                {summary.health_score}
              </span>
              <span className="font-mono text-sm text-ink-muted tabular-nums">
                / 100
              </span>
            </div>
            <div
              className="h-2 w-full overflow-hidden rounded-sm bg-surface-subtle border border-border"
              role="progressbar"
              aria-valuenow={Math.round(healthWidth)}
              aria-valuemin={0}
              aria-valuemax={100}
              aria-label="Environment health score"
            >
              <div
                className={`h-full transition-[width] duration-300 ${health.barClass}`}
                style={{ width: `${healthWidth}%` }}
              />
            </div>
          </div>

          <div className="grid grid-cols-2 gap-2.5 sm:grid-cols-3 lg:col-span-8">
            <StatPill
              label="Installed Tools"
              value={`${summary.tools_installed}/${summary.tools_total}`}
              tone="ok"
            />
            <StatPill
              label="Missing Tools"
              value={summary.tools_missing}
              tone={summary.tools_missing > 0 ? "warn" : "default"}
            />
            <StatPill
              label="Shadowed PATH"
              value={summary.tools_shadowed}
              tone={summary.tools_shadowed > 0 ? "warn" : "default"}
            />
            <StatPill
              label="Checks Pass"
              value={summary.checks_pass}
              tone="ok"
            />
            <StatPill
              label="Checks Warn / Fail"
              value={`${summary.checks_warn} / ${summary.checks_fail}`}
              tone={
                summary.checks_fail > 0
                  ? "err"
                  : summary.checks_warn > 0
                    ? "warn"
                    : "default"
              }
            />
            <StatPill
              label="Listening Ports"
              value={summary.ports_listening}
              tone="info"
            />
          </div>
        </div>
        {snapshot.health_breakdown ? (
          <div className="border-t border-border bg-bg/60 p-4">
            <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
              <div className="flex items-center gap-2">
                <span className="font-mono text-[10px] font-semibold uppercase tracking-wider text-ink-muted">
                  5-Pillar Health Breakdown
                </span>
                <MonoBadge tone={health.badge}>
                  GRADE {snapshot.health_breakdown.grade}
                </MonoBadge>
              </div>
              <span className="font-mono text-[11px] text-ink-muted tabular-nums">
                Weighted score: {snapshot.health_breakdown.total}/100
              </span>
            </div>
            <div className="grid gap-3 sm:grid-cols-5">
              {[
                { label: "System", score: snapshot.health_breakdown.system_score, max: 25 },
                { label: "Toolchain", score: snapshot.health_breakdown.toolchain_score, max: 30 },
                { label: "PATH Hygiene", score: snapshot.health_breakdown.path_score, max: 15 },
                { label: "Containers", score: snapshot.health_breakdown.container_score, max: 15 },
                { label: "Security", score: snapshot.health_breakdown.security_score, max: 15 },
              ].map((pillar) => {
                const pct = clampPercent((pillar.score / pillar.max) * 100);
                return (
                  <div
                    key={pillar.label}
                    className="rounded-md border border-border bg-surface p-2.5"
                  >
                    <div className="flex items-baseline justify-between gap-1 font-mono text-[10px]">
                      <span className="uppercase tracking-wider text-ink-muted">
                        {pillar.label}
                      </span>
                      <span className="font-semibold text-ink tabular-nums">
                        {pillar.score}/{pillar.max}
                      </span>
                    </div>
                    <div className="mt-1.5 h-1.5 w-full overflow-hidden rounded-sm bg-bg">
                      <div
                        className={`h-full ${pct >= 80 ? "bg-ok" : pct >= 55 ? "bg-warn" : "bg-err"}`}
                        style={{ width: `${pct}%` }}
                      />
                    </div>
                  </div>
                );
              })}
            </div>
            {snapshot.health_breakdown.top_fixes &&
            snapshot.health_breakdown.top_fixes.length > 0 ? (
              <div className="mt-3 rounded-md border border-border bg-surface p-3">
                <p className="mb-1.5 font-mono text-[10px] font-semibold uppercase tracking-wider text-warn">
                  Top Prioritized Fixes
                </p>
                <ul className="space-y-1 text-xs text-ink-secondary">
                  {snapshot.health_breakdown.top_fixes.map((fix, i) => (
                    <li key={i} className="font-mono text-[11px]">
                      • {fix}
                    </li>
                  ))}
                </ul>
              </div>
            ) : null}
          </div>
        ) : null}
      </Pane>

      {/* System Metadata + Resource Bars */}
      <div className="grid gap-4 lg:grid-cols-12">
        <Pane className="lg:col-span-7">
          <PaneHeader
            title="System Metadata"
            meta={
              <>
                <MonoBadge tone={system.is_wsl ? "info" : "default"}>
                  {system.is_wsl
                    ? `WSL${system.wsl_version || "2"}`
                    : (system.platform || "NATIVE").toUpperCase()}
                </MonoBadge>
                {system.distro_family &&
                system.distro_family !== "other" &&
                system.distro_family.toLowerCase() !==
                  (system.platform || "").toLowerCase() ? (
                  <MonoBadge tone="muted">
                    {system.distro_family.toUpperCase()}
                  </MonoBadge>
                ) : null}
                {system.package_manager ? (
                  <MonoBadge tone="accent">
                    {system.package_manager.toUpperCase()}
                  </MonoBadge>
                ) : null}
                {system.init_system ? (
                  <MonoBadge tone="default">
                    {system.init_system.toUpperCase()}
                  </MonoBadge>
                ) : (
                  <MonoBadge tone={system.systemd_enabled ? "ok" : "warn"}>
                    {system.systemd_enabled ? "SYSTEMD ON" : "SYSTEMD OFF"}
                  </MonoBadge>
                )}
                {system.is_container ? (
                  <MonoBadge tone="info">CONTAINER</MonoBadge>
                ) : null}
                {system.ci_provider ? (
                  <MonoBadge tone="warn">
                    CI: {system.ci_provider.toUpperCase()}
                  </MonoBadge>
                ) : null}
                {snapshot.docker?.available ? (
                  <MonoBadge tone="info">
                    {snapshot.docker.engine.toUpperCase()}
                  </MonoBadge>
                ) : null}
              </>
            }
          />
          <dl className="grid grid-cols-1 gap-x-4 gap-y-3 p-4 sm:grid-cols-2">
            <div>
              <dt className="font-mono text-[10px] uppercase tracking-wider text-ink-muted">
                Operating System
              </dt>
              <dd className="mt-0.5 text-sm font-medium text-ink">
                {system.os_name}
              </dd>
            </div>
            <div>
              <dt className="font-mono text-[10px] uppercase tracking-wider text-ink-muted">
                Environment
              </dt>
              <dd className="mt-0.5 font-mono text-xs text-ink">
                {system.is_wsl
                  ? system.wsl_distro || "unknown"
                  : system.platform === "windows"
                    ? "native-windows"
                    : system.platform === "darwin"
                      ? "native-macos"
                      : "native-linux"}
              </dd>
            </div>
            <div className="sm:col-span-2">
              <dt className="font-mono text-[10px] uppercase tracking-wider text-ink-muted">
                Kernel
              </dt>
              <dd className="mt-0.5 break-all font-mono text-xs text-ink">
                {system.kernel}
              </dd>
            </div>
            <div>
              <dt className="font-mono text-[10px] uppercase tracking-wider text-ink-muted">
                Architecture / CPU
              </dt>
              <dd className="mt-0.5 font-mono text-xs text-ink tabular-nums">
                {system.arch} · {system.cpu_count} cores
              </dd>
            </div>
            <div>
              <dt className="font-mono text-[10px] uppercase tracking-wider text-ink-muted">
                Shell
              </dt>
              <dd className="mt-0.5 break-all font-mono text-xs text-ink">
                {system.shell}
              </dd>
            </div>
            <div>
              <dt className="font-mono text-[10px] uppercase tracking-wider text-ink-muted">
                Hostname
              </dt>
              <dd className="mt-0.5 font-mono text-xs text-ink">
                {system.hostname}
              </dd>
            </div>
            <div>
              <dt className="font-mono text-[10px] uppercase tracking-wider text-ink-muted">
                User
              </dt>
              <dd className="mt-0.5 font-mono text-xs text-ink">
                {system.user}
              </dd>
            </div>
          </dl>
        </Pane>

        <Pane className="lg:col-span-5">
          <PaneHeader title="Resource Utilization" subtitle="Memory & Root Disk" />
          <div className="space-y-5 p-4">
            <div>
              <div className="mb-1.5 flex items-baseline justify-between gap-2">
                <span className="font-mono text-[11px] font-medium uppercase tracking-wider text-ink-secondary">
                  Memory
                </span>
                <span className="font-mono text-xs font-semibold text-ink tabular-nums">
                  {system.memory.used_percent.toFixed(1)}%
                </span>
              </div>
              <div
                className="h-2.5 w-full overflow-hidden rounded-sm border border-border bg-bg"
                role="progressbar"
                aria-valuenow={Math.round(memWidth)}
                aria-valuemin={0}
                aria-valuemax={100}
                aria-label="Memory usage percentage"
              >
                <div
                  className={`h-full transition-[width] duration-300 ${usageBarClass(memWidth)}`}
                  style={{ width: `${memWidth}%` }}
                />
              </div>
              <div className="mt-1.5 flex flex-wrap justify-between gap-2 font-mono text-[11px] text-ink-muted tabular-nums">
                <span>Used: {formatMb(system.memory.used_mb)}</span>
                <span>Free: {formatMb(system.memory.available_mb)}</span>
                <span>Total: {formatMb(system.memory.total_mb)}</span>
              </div>
            </div>

            <div className="border-t border-border pt-4">
              <div className="mb-1.5 flex items-baseline justify-between gap-2">
                <span className="font-mono text-[11px] font-medium uppercase tracking-wider text-ink-secondary">
                  Disk ({system.disk.path})
                </span>
                <span className="font-mono text-xs font-semibold text-ink tabular-nums">
                  {system.disk.used_percent.toFixed(1)}%
                </span>
              </div>
              <div
                className="h-2.5 w-full overflow-hidden rounded-sm border border-border bg-bg"
                role="progressbar"
                aria-valuenow={Math.round(diskWidth)}
                aria-valuemin={0}
                aria-valuemax={100}
                aria-label="Disk usage percentage"
              >
                <div
                  className={`h-full transition-[width] duration-300 ${usageBarClass(diskWidth)}`}
                  style={{ width: `${diskWidth}%` }}
                />
              </div>
              <div className="mt-1.5 flex flex-wrap justify-between gap-2 font-mono text-[11px] text-ink-muted tabular-nums">
                <span>Used: {formatGb(system.disk.used_gb)}</span>
                <span>Free: {formatGb(system.disk.available_gb)}</span>
                <span>Total: {formatGb(system.disk.total_gb)}</span>
              </div>
            </div>
          </div>
        </Pane>
      </div>

      {/* Filterable Toolchain Table */}
      <Pane>
        <PaneHeader
          title="Toolchain Audit"
          subtitle="Installed binaries, version manager sources, and PATH shadowing"
          meta={
            <MonoBadge tone="default" className="tabular-nums">
              {filteredTools.length} / {tools.length}
            </MonoBadge>
          }
          actions={
            <div className="flex flex-wrap items-center gap-2">
              <SegmentedControl<ToolFilter>
                ariaLabel="Filter toolchain"
                value={toolFilter}
                onChange={setToolFilter}
                options={[
                  { value: "all", label: "All", count: filterCounts.all },
                  {
                    value: "installed",
                    label: "Installed",
                    count: filterCounts.installed,
                  },
                  {
                    value: "missing",
                    label: "Missing",
                    count: filterCounts.missing,
                  },
                  {
                    value: "shadowed",
                    label: "Shadowed",
                    count: filterCounts.shadowed,
                  },
                ]}
              />
              <label className="relative flex items-center">
                <Search
                  className="pointer-events-none absolute left-2.5 h-3.5 w-3.5 text-ink-muted"
                  aria-hidden="true"
                />
                <input
                  type="search"
                  value={searchQuery}
                  onChange={(e) => setSearchQuery(e.target.value)}
                  placeholder="Search tool or path..."
                  className="h-8 w-44 rounded-md border border-border bg-bg pl-8 pr-2.5 font-mono text-xs text-ink placeholder:text-ink-muted focus:border-accent focus:outline-none sm:w-52"
                />
              </label>
            </div>
          }
        />
        <div className="overflow-x-auto">
          <table className="w-full min-w-[640px] border-collapse text-left text-xs">
            <thead>
              <tr className="border-b border-border bg-bg text-[10px] font-mono uppercase tracking-wider text-ink-muted">
                <th className="px-4 py-2.5 font-medium">Tool</th>
                <th className="px-4 py-2.5 font-medium">Category</th>
                <th className="px-4 py-2.5 font-medium">Version</th>
                <th className="px-4 py-2.5 font-medium">Source</th>
                <th className="px-4 py-2.5 font-medium">Resolved Path</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {filteredTools.length === 0 ? (
                <tr>
                  <td
                    colSpan={5}
                    className="px-4 py-8 text-center font-mono text-xs text-ink-muted"
                  >
                    No tools match the active filter.
                  </td>
                </tr>
              ) : (
                filteredTools.map((tool) => {
                  const shadowList = tool.shadow_paths ?? [];
                  const shadowTooltip =
                    shadowList.length > 0
                      ? `Shadowed binaries: ${shadowList.join(", ")}`
                      : undefined;
                  return (
                    <tr
                      key={tool.name}
                      className="transition-colors hover:bg-surface-subtle/40"
                    >
                      <td className="px-4 py-2.5">
                        <div className="flex items-center gap-2">
                          <span className="font-mono font-semibold text-ink">
                            {tool.name}
                          </span>
                          {tool.required ? (
                            <MonoBadge tone="muted">REQ</MonoBadge>
                          ) : null}
                          {tool.shadowed ? (
                            <MonoBadge tone="warn" title={shadowTooltip}>
                              SHADOWED
                            </MonoBadge>
                          ) : null}
                        </div>
                      </td>
                      <td className="px-4 py-2.5 font-mono text-ink-secondary">
                        {tool.category}
                      </td>
                      <td className="px-4 py-2.5 font-mono tabular-nums text-ink">
                        {tool.installed && tool.version ? (
                          tool.version
                        ) : (
                          <span className="text-ink-muted">—</span>
                        )}
                      </td>
                      <td className="px-4 py-2.5">
                        <MonoBadge tone={sourceBadgeTone(tool.source)}>
                          {tool.source}
                        </MonoBadge>
                      </td>
                      <td className="px-4 py-2.5 font-mono text-[11px] text-ink-secondary">
                        {tool.path ? (
                          <div className="space-y-0.5">
                            <div className="break-all text-ink">
                              {tool.path}
                            </div>
                            {tool.shadowed && shadowList.length > 0 ? (
                              <div
                                className="break-all text-[10px] text-warn"
                                title={shadowTooltip}
                              >
                                shadows: {shadowList.join(", ")}
                              </div>
                            ) : null}
                          </div>
                        ) : (
                          <span className="text-ink-muted">not found in PATH</span>
                        )}
                      </td>
                    </tr>
                  );
                })
              )}
            </tbody>
          </table>
        </div>
      </Pane>

      {/* Doctor Checks + Listening Ports */}
      <div className="grid gap-4 lg:grid-cols-12">
        <Pane className="lg:col-span-7">
          <PaneHeader
            title="Doctor Checks"
            subtitle="Deterministic environment assertions"
            meta={
              <MonoBadge tone="default" className="tabular-nums">
                {checks.length}
              </MonoBadge>
            }
          />
          <ul className="divide-y divide-border">
            {checks.length === 0 ? (
              <li className="px-4 py-8 text-center font-mono text-xs text-ink-muted">
                No doctor checks recorded.
              </li>
            ) : (
              checks.map((check) => (
                <li key={check.id} className="px-4 py-3">
                  <div className="flex flex-wrap items-start justify-between gap-2">
                    <div className="min-w-0 flex-1">
                      <div className="flex flex-wrap items-center gap-2">
                        <MonoBadge tone={checkStatusTone(check.status)}>
                          {check.status}
                        </MonoBadge>
                        <span className="text-xs font-semibold text-ink">
                          {check.label}
                        </span>
                        <span className="font-mono text-[10px] uppercase tracking-wider text-ink-muted">
                          {check.category}
                        </span>
                      </div>
                      <p className="mt-1 font-mono text-xs text-ink-secondary">
                        {check.detail}
                      </p>
                      {check.hint ? (
                        <p className="mt-1.5 rounded border border-border bg-bg px-2.5 py-1.5 text-[11px] text-ink-secondary">
                          <span className="mr-1.5 font-mono text-[10px] font-semibold uppercase text-accent">
                            Hint:
                          </span>
                          {check.hint}
                        </p>
                      ) : null}
                    </div>
                  </div>
                </li>
              ))
            )}
          </ul>
        </Pane>

        <Pane className="lg:col-span-5">
          <PaneHeader
            title="Listening Ports"
            subtitle="Cross-platform listening sockets (procfs / lsof / netstat)"
            meta={
              <MonoBadge tone="info" className="tabular-nums">
                {ports.length}
              </MonoBadge>
            }
          />
          <div className="overflow-x-auto">
            <table className="w-full min-w-[380px] border-collapse text-left text-xs">
              <thead>
                <tr className="border-b border-border bg-bg font-mono text-[10px] uppercase tracking-wider text-ink-muted">
                  <th className="px-3 py-2.5 font-medium">Proto</th>
                  <th className="px-3 py-2.5 font-medium">Local IP</th>
                  <th className="px-3 py-2.5 font-medium text-right">Port</th>
                  <th className="px-3 py-2.5 font-medium text-right">PID</th>
                  <th className="px-3 py-2.5 font-medium">Process</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {ports.length === 0 ? (
                  <tr>
                    <td
                      colSpan={5}
                      className="px-4 py-8 text-center font-mono text-xs text-ink-muted"
                    >
                      No listening sockets detected.
                    </td>
                  </tr>
                ) : (
                  ports.map((entry) => (
                    <tr
                      key={`${entry.protocol}-${entry.local_ip}-${entry.port}-${entry.pid}-${entry.inode}`}
                      title={`inode: ${entry.inode}`}
                      className="transition-colors hover:bg-surface-subtle/40"
                    >
                      <td className="px-3 py-2.5">
                        <MonoBadge
                          tone={entry.protocol === "udp" ? "warn" : "info"}
                        >
                          {entry.protocol}
                        </MonoBadge>
                      </td>
                      <td className="px-3 py-2.5 font-mono text-[11px] text-ink-secondary">
                        {entry.local_ip}
                      </td>
                      <td className="px-3 py-2.5 text-right font-mono font-semibold text-ink tabular-nums">
                        {entry.port}
                      </td>
                      <td className="px-3 py-2.5 text-right font-mono text-ink-secondary tabular-nums">
                        {entry.pid}
                      </td>
                      <td className="px-3 py-2.5 font-mono text-[11px] text-ink">
                        {entry.process || "—"}
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        </Pane>
      </div>

      {/* PATH Audit & Docker/Compose Panels (v2 additive) */}
      {snapshot.path_audit || snapshot.docker ? (
        <div className="grid gap-4 lg:grid-cols-12">
          {snapshot.path_audit ? (
            <Pane className={snapshot.docker ? "lg:col-span-5" : "lg:col-span-12"}>
              <PaneHeader
                title="PATH Audit"
                subtitle={snapshot.path_audit.summary}
                meta={
                  <MonoBadge tone={snapshot.path_audit.healthy ? "ok" : "warn"}>
                    {snapshot.path_audit.healthy ? "CLEAN" : "ISSUES"}
                  </MonoBadge>
                }
              />
              <div className="space-y-3 p-4 text-xs">
                <div className="grid grid-cols-2 gap-2">
                  <StatPill
                    label="Entries"
                    value={snapshot.path_audit.total_entries}
                  />
                  <StatPill
                    label="Unique Dirs"
                    value={snapshot.path_audit.unique_dirs}
                    tone="ok"
                  />
                </div>
                {snapshot.path_audit.missing_dirs.length > 0 ? (
                  <div className="rounded border border-border bg-bg p-2.5">
                    <p className="mb-1 font-mono text-[10px] uppercase text-err">
                      Missing Directories ({snapshot.path_audit.missing_dirs.length})
                    </p>
                    <ul className="space-y-0.5 font-mono text-[11px] text-ink-secondary">
                      {snapshot.path_audit.missing_dirs.map((d) => (
                        <li key={d} className="break-all">- {d}</li>
                      ))}
                    </ul>
                  </div>
                ) : null}
                {snapshot.path_audit.duplicate_dirs.length > 0 ? (
                  <div className="rounded border border-border bg-bg p-2.5">
                    <p className="mb-1 font-mono text-[10px] uppercase text-warn">
                      Duplicate Entries ({snapshot.path_audit.duplicate_dirs.length})
                    </p>
                    <ul className="space-y-0.5 font-mono text-[11px] text-ink-secondary">
                      {snapshot.path_audit.duplicate_dirs.map((d) => (
                        <li key={d} className="break-all">~ {d}</li>
                      ))}
                    </ul>
                  </div>
                ) : null}
                {snapshot.path_audit.conflicts.length > 0 ? (
                  <div className="rounded border border-border bg-bg p-2.5">
                    <p className="mb-1 font-mono text-[10px] uppercase text-warn">
                      Shadowed Conflicts ({snapshot.path_audit.conflicts.length})
                    </p>
                    <div className="space-y-2">
                      {snapshot.path_audit.conflicts.map((c) => (
                        <div key={c.tool} className="font-mono text-[11px]">
                          <div className="font-semibold text-ink">{c.tool}</div>
                          <div className="break-all text-ink-secondary">
                            active: {c.active_path}
                          </div>
                          <div className="break-all text-warn">
                            shadowed: {c.shadowed_paths.join(", ")}
                          </div>
                        </div>
                      ))}
                    </div>
                  </div>
                ) : null}
              </div>
            </Pane>
          ) : null}

          {snapshot.docker ? (
            <Pane className={snapshot.path_audit ? "lg:col-span-7" : "lg:col-span-12"}>
              <PaneHeader
                title="Docker & Compose"
                subtitle={
                  snapshot.docker.available
                    ? `${snapshot.docker.engine} ${snapshot.docker.version || ""}`.trim()
                    : "No container engine detected"
                }
                meta={
                  snapshot.docker.available ? (
                    <>
                      <MonoBadge tone={snapshot.docker.daemon_running ? "ok" : "warn"}>
                        {snapshot.docker.daemon_running ? "DAEMON UP" : "DAEMON DOWN"}
                      </MonoBadge>
                      {snapshot.docker.rootless ? (
                        <MonoBadge tone="info">ROOTLESS</MonoBadge>
                      ) : null}
                    </>
                  ) : (
                    <MonoBadge tone="muted">UNAVAILABLE</MonoBadge>
                  )
                }
              />
              <div className="space-y-3 p-4 text-xs">
                {snapshot.docker.available ? (
                  <div className="grid grid-cols-3 gap-2">
                    <StatPill
                      label="Running"
                      value={snapshot.docker.containers_running}
                      tone="ok"
                    />
                    <StatPill
                      label="Stopped"
                      value={snapshot.docker.containers_stopped}
                    />
                    <StatPill
                      label="Images"
                      value={snapshot.docker.images_count}
                      tone="info"
                    />
                  </div>
                ) : null}
                {snapshot.docker.compose_services &&
                snapshot.docker.compose_services.length > 0 ? (
                  <div className="overflow-x-auto rounded border border-border">
                    <table className="w-full min-w-[440px] border-collapse text-left text-xs">
                      <thead>
                        <tr className="border-b border-border bg-bg font-mono text-[10px] uppercase tracking-wider text-ink-muted">
                          <th className="px-3 py-2 font-medium">Service</th>
                          <th className="px-3 py-2 font-medium">Status</th>
                          <th className="px-3 py-2 font-medium">Ports</th>
                          <th className="px-3 py-2 font-medium">Checks</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-border">
                        {snapshot.docker.compose_services.map((svc) => (
                          <tr key={`${svc.file}-${svc.name}`}>
                            <td className="px-3 py-2">
                              <div className="font-mono font-semibold text-ink">{svc.name}</div>
                              <div className="font-mono text-[10px] text-ink-muted">
                                {svc.image || `build:${svc.build || "."}`}
                              </div>
                            </td>
                            <td className="px-3 py-2">
                              <MonoBadge tone={svc.status === "running" ? "ok" : "muted"}>
                                {svc.status || "defined"}
                              </MonoBadge>
                            </td>
                            <td className="px-3 py-2 font-mono text-[11px] text-ink-secondary">
                              {svc.ports && svc.ports.length > 0
                                ? svc.ports.map((p) => `${p.host_port}:${p.container_port}`).join(", ")
                                : "—"}
                            </td>
                            <td className="px-3 py-2">
                              <div className="flex flex-wrap gap-1">
                                <MonoBadge tone={svc.has_healthcheck ? "ok" : "muted"}>
                                  {svc.has_healthcheck ? "HC" : "NO HC"}
                                </MonoBadge>
                                {svc.port_conflicts && svc.port_conflicts.length > 0 ? (
                                  <MonoBadge tone="err">
                                    CONFLICT :{svc.port_conflicts.join(",")}
                                  </MonoBadge>
                                ) : null}
                                {svc.missing_env_files && svc.missing_env_files.length > 0 ? (
                                  <MonoBadge tone="warn">MISSING ENV</MonoBadge>
                                ) : null}
                              </div>
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                ) : (
                  <p className="font-mono text-[11px] text-ink-muted">
                    No Compose services captured in this snapshot.
                  </p>
                )}
              </div>
            </Pane>
          ) : null}
        </div>
      ) : null}

      {/* Port Conflict Resolution Advisor */}
      {snapshot.port_conflicts && snapshot.port_conflicts.length > 0 ? (
        <Pane>
          <PaneHeader
            title="Port Conflict Advisor"
            subtitle="OS-aware remediation commands and next free port suggestions"
            meta={
              <MonoBadge tone="warn" className="tabular-nums">
                {snapshot.port_conflicts.length}
              </MonoBadge>
            }
          />
          <div className="divide-y divide-border">
            {snapshot.port_conflicts.map((conflict) => (
              <div key={`${conflict.port}-${conflict.protocol}`} className="p-4 text-xs">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex flex-wrap items-center gap-2">
                    <MonoBadge tone="warn">
                      :{conflict.port}/{conflict.protocol}
                    </MonoBadge>
                    <span className="font-medium text-ink">{conflict.reason}</span>
                  </div>
                  <MonoBadge tone="ok" className="tabular-nums">
                    Next Free: {conflict.next_free_port}
                  </MonoBadge>
                </div>
                <ul className="mt-2 space-y-1 rounded border border-border bg-bg p-2.5 font-mono text-[11px] text-ink-secondary">
                  {conflict.suggestions.map((sug, i) => (
                    <li key={i} className="break-all">→ {sug}</li>
                  ))}
                </ul>
              </div>
            ))}
          </div>
        </Pane>
      ) : null}
    </div>
  );
}
