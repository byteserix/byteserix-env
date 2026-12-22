import type {
  EnvDiffItem,
  EnvDiffReport,
  SerixSnapshot,
  SnapshotDiff,
  ToolDriftItem,
  ToolInfo,
} from "./types";

function roundTo(value: number, decimals: number): number {
  const factor = Math.pow(10, decimals);
  return Math.round(value * factor) / factor;
}

export function computeSnapshotDiff(
  before: SerixSnapshot,
  after: SerixSnapshot
): SnapshotDiff {
  const beforeMap = new Map<string, ToolInfo>();
  const afterMap = new Map<string, ToolInfo>();
  const allNames = new Set<string>();

  for (const tool of before.tools) {
    beforeMap.set(tool.name, tool);
    allNames.add(tool.name);
  }
  for (const tool of after.tools) {
    afterMap.set(tool.name, tool);
    allNames.add(tool.name);
  }

  const sortedNames = Array.from(allNames).sort((a, b) => a.localeCompare(b));
  const tool_drift: ToolDriftItem[] = [];
  let unchanged_tools = 0;

  for (const name of sortedNames) {
    const prev = beforeMap.get(name);
    const next = afterMap.get(name);
    const prevInstalled = Boolean(prev?.installed);
    const nextInstalled = Boolean(next?.installed);

    if (!prevInstalled && nextInstalled && next) {
      tool_drift.push({
        name,
        category: next.category,
        kind: "added",
        before_version: prev?.version ?? "",
        after_version: next.version,
        before_source: prev?.source ?? "missing",
        after_source: next.source,
      });
      continue;
    }

    if (prevInstalled && !nextInstalled && prev) {
      tool_drift.push({
        name,
        category: prev.category,
        kind: "removed",
        before_version: prev.version,
        after_version: next?.version ?? "",
        before_source: prev.source,
        after_source: next?.source ?? "missing",
      });
      continue;
    }

    if (prev && next && prevInstalled && nextInstalled) {
      if (prev.version !== next.version) {
        tool_drift.push({
          name,
          category: next.category || prev.category,
          kind: "changed",
          before_version: prev.version,
          after_version: next.version,
          before_source: prev.source,
          after_source: next.source,
        });
      } else if (prev.source !== next.source) {
        tool_drift.push({
          name,
          category: next.category || prev.category,
          kind: "source_changed",
          before_version: prev.version,
          after_version: next.version,
          before_source: prev.source,
          after_source: next.source,
        });
      } else {
        unchanged_tools += 1;
      }
      continue;
    }

    unchanged_tools += 1;
  }

  const osChanged =
    before.system.os_name !== after.system.os_name ||
    before.system.os_id !== after.system.os_id ||
    before.system.os_version !== after.system.os_version;

  return {
    health_delta: after.summary.health_score - before.summary.health_score,
    before_health: before.summary.health_score,
    after_health: after.summary.health_score,
    installed_delta:
      after.summary.tools_installed - before.summary.tools_installed,
    memory_delta_mb: after.system.memory.used_mb - before.system.memory.used_mb,
    disk_delta_gb: roundTo(
      after.system.disk.used_gb - before.system.disk.used_gb,
      2
    ),
    os_changed: osChanged,
    kernel_changed: before.system.kernel !== after.system.kernel,
    tool_drift,
    unchanged_tools,
  };
}

function escapeCell(value: string): string {
  return value.replaceAll("|", "\\|").replaceAll("\n", " ");
}

function yamlQuote(value: string): string {
  const escaped = value.replaceAll("\\", "\\\\").replaceAll('"', '\\"');
  return `"${escaped}"`;
}

export function renderSnapshotMarkdown(snap: SerixSnapshot): string {
  const { system, summary, tools, checks, ports } = snap;
  const datePart = snap.generated_at.slice(0, 10) || "unknown";

  const lines: string[] = [
    "---",
    `title: ${yamlQuote(`Environment Snapshot — ${system.os_name} (${datePart})`)}`,
    `schema: ${snap.schema}`,
    `version: ${yamlQuote(snap.version)}`,
    `generated_at: ${yamlQuote(snap.generated_at)}`,
    `redacted: ${snap.redacted ? "true" : "false"}`,
    `health_score: ${summary.health_score}`,
    `os: ${yamlQuote(system.os_name)}`,
    `wsl_version: ${yamlQuote(system.wsl_version || "native")}`,
    "tags:",
    "  - byteserix",
    "  - serixenv",
    "  - snapshot",
    "---",
    "",
    `# ByteSerix Env Snapshot — ${system.os_name}`,
    "",
    `> **Health Score:** \`${summary.health_score}/100\` | **Tools:** \`${summary.tools_installed}/${summary.tools_total}\` installed (\`${summary.tools_shadowed}\` shadowed) | **Checks:** \`${summary.checks_pass}\` pass / \`${summary.checks_warn}\` warn / \`${summary.checks_fail}\` fail | **Ports:** \`${summary.ports_listening}\` listening`,
    "",
    "## System Metadata",
    "",
    "| Field | Value |",
    "| --- | --- |",
    `| OS | ${escapeCell(`${system.os_name} (${system.os_id} ${system.os_version})`)} |`,
    `| Kernel | \`${escapeCell(system.kernel)}\` |`,
    `| Architecture | \`${escapeCell(system.arch)}\` |`,
    `| Environment | ${system.is_wsl ? `WSL ${escapeCell(system.wsl_version)} (${escapeCell(system.wsl_distro)})` : "Native Linux"} |`,
    `| Hostname / User | \`${escapeCell(system.hostname)}\` / \`${escapeCell(system.user)}\` |`,
    `| CPU Cores | \`${system.cpu_count}\` |`,
    `| Shell | \`${escapeCell(system.shell)}\` |`,
    `| Systemd | ${system.systemd_enabled ? "enabled" : "disabled"} |`,
    `| /mnt/c Mounted | ${system.mnt_c_mounted ? "yes" : "no"} |`,
    `| Redacted | ${snap.redacted ? "yes" : "no"} |`,
    "",
    "## Resource Utilization",
    "",
    "| Resource | Used | Available | Total | Usage |",
    "| --- | ---: | ---: | ---: | ---: |",
    `| Memory | ${system.memory.used_mb} MB | ${system.memory.available_mb} MB | ${system.memory.total_mb} MB | ${system.memory.used_percent.toFixed(1)}% |`,
    `| Disk (\`${escapeCell(system.disk.path)}\`) | ${system.disk.used_gb.toFixed(1)} GB | ${system.disk.available_gb.toFixed(1)} GB | ${system.disk.total_gb.toFixed(1)} GB | ${system.disk.used_percent.toFixed(1)}% |`,
    "",
    "## Toolchain Audit",
    "",
    "| Tool | Category | Status | Version | Source | Path |",
    "| --- | --- | --- | --- | --- | --- |",
  ];

  for (const tool of tools) {
    const status = !tool.installed
      ? "missing"
      : tool.shadowed
        ? "shadowed"
        : "installed";
    const version = tool.version ? `\`${escapeCell(tool.version)}\`` : "—";
    const pathParts = tool.path ? `\`${escapeCell(tool.path)}\`` : "—";
    const shadowNote =
      tool.shadowed && tool.shadow_paths && tool.shadow_paths.length > 0
        ? ` (shadows: ${tool.shadow_paths.map((p) => `\`${escapeCell(p)}\``).join(", ")})`
        : "";
    lines.push(
      `| \`${escapeCell(tool.name)}\` | ${escapeCell(tool.category)} | ${status} | ${version} | \`${tool.source}\` | ${pathParts}${shadowNote} |`
    );
  }

  lines.push("", "## Doctor Checks", "");
  lines.push("| Status | Category | Check | Detail | Hint |");
  lines.push("| --- | --- | --- | --- | --- |");

  for (const check of checks) {
    const hint = check.hint ? escapeCell(check.hint) : "—";
    lines.push(
      `| \`${check.status}\` | ${escapeCell(check.category)} | ${escapeCell(check.label)} | ${escapeCell(check.detail)} | ${hint} |`
    );
  }

  lines.push("", "## Listening Ports", "");
  if (ports.length === 0) {
    lines.push("No listening sockets detected.");
  } else {
    lines.push("| Protocol | Local IP | Port | PID | Process | Inode |");
    lines.push("| --- | --- | ---: | ---: | --- | --- |");
    for (const port of ports) {
      lines.push(
        `| \`${port.protocol}\` | \`${escapeCell(port.local_ip)}\` | ${port.port} | ${port.pid} | \`${escapeCell(port.process)}\` | \`${escapeCell(port.inode)}\` |`
      );
    }
  }

  if (snap.path_audit) {
    const pa = snap.path_audit;
    lines.push("", "## PATH Audit", "");
    lines.push(`- **Summary:** ${escapeCell(pa.summary)}`);
    lines.push(`- **Entries:** ${pa.total_entries} total / ${pa.unique_dirs} unique`);
    if (pa.missing_dirs.length > 0) {
      lines.push(`- **Missing:** ${pa.missing_dirs.map((d) => `\`${escapeCell(d)}\``).join(", ")}`);
    }
    if (pa.duplicate_dirs.length > 0) {
      lines.push(`- **Duplicates:** ${pa.duplicate_dirs.map((d) => `\`${escapeCell(d)}\``).join(", ")}`);
    }
  }

  if (snap.docker) {
    const dk = snap.docker;
    lines.push("", "## Docker & Compose", "");
    if (!dk.available) {
      lines.push("No container engine detected.");
    } else {
      lines.push(`- **Engine:** \`${escapeCell(dk.engine)} ${escapeCell(dk.version ?? "")}\` (running: \`${dk.daemon_running}\`)`);
      lines.push(`- **Containers:** ${dk.containers_running} running / ${dk.containers_stopped} stopped · **Images:** ${dk.images_count}`);
      if (dk.compose_services && dk.compose_services.length > 0) {
        lines.push("", "| Service | Status | Image / Build | Healthcheck |");
        lines.push("| --- | --- | --- | --- |");
        for (const svc of dk.compose_services) {
          lines.push(`| \`${escapeCell(svc.name)}\` | \`${escapeCell(svc.status ?? "defined")}\` | \`${escapeCell(svc.image || `build:${svc.build ?? "."}`)}\` | \`${svc.has_healthcheck}\` |`);
        }
      }
    }
  }

  if (snap.health_breakdown) {
    const hb = snap.health_breakdown;
    lines.push("", "## Health Breakdown", "");
    lines.push("| Pillar | Score | Max |");
    lines.push("| --- | ---: | ---: |");
    lines.push(`| System | ${hb.system_score} | 25 |`);
    lines.push(`| Toolchain | ${hb.toolchain_score} | 30 |`);
    lines.push(`| PATH Hygiene | ${hb.path_score} | 15 |`);
    lines.push(`| Containers | ${hb.container_score} | 15 |`);
    lines.push(`| Security | ${hb.security_score} | 15 |`);
    lines.push(`| **Total (${hb.grade})** | **${hb.total}** | **100** |`);
  }

  if (snap.port_conflicts && snap.port_conflicts.length > 0) {
    lines.push("", "## Port Conflicts & Suggestions", "");
    for (const c of snap.port_conflicts) {
      lines.push(`- **:${c.port}/${c.protocol}** — ${escapeCell(c.reason)} (next free: \`${c.next_free_port}\`)`);
      for (const s of c.suggestions) {
        lines.push(`  - ${escapeCell(s)}`);
      }
    }
  }

  lines.push("");
  return lines.join("\n");
}

export function renderDiffMarkdown(
  diff: SnapshotDiff,
  beforeLabel = "Before",
  afterLabel = "After"
): string {
  const lines: string[] = [
    `## Snapshot Drift Report: ${beforeLabel} → ${afterLabel}`,
    "",
    `> **Health:** ${diff.before_health} → ${diff.after_health} (**${diff.health_delta >= 0 ? "+" : ""}${diff.health_delta}**) · **Tools Installed:** ${diff.installed_delta >= 0 ? "+" : ""}${diff.installed_delta} · **RAM Used:** ${diff.memory_delta_mb >= 0 ? "+" : ""}${diff.memory_delta_mb} MB · **Disk Used:** ${diff.disk_delta_gb >= 0 ? "+" : ""}${diff.disk_delta_gb} GB`,
    "",
  ];
  if (diff.tool_drift.length === 0) {
    lines.push(`No tool drift detected (${diff.unchanged_tools} unchanged).`, "");
    return lines.join("\n");
  }
  lines.push("| Tool | Category | Change | Before | After |");
  lines.push("| --- | --- | --- | --- | --- |");
  for (const item of diff.tool_drift) {
    const before = item.before_version ? `\`${item.before_version}\` (${item.before_source})` : "—";
    const after = item.after_version ? `\`${item.after_version}\` (${item.after_source})` : "—";
    lines.push(`| \`${escapeCell(item.name)}\` | ${escapeCell(item.category)} | \`${item.kind}\` | ${before} | ${after} |`);
  }
  lines.push("");
  return lines.join("\n");
}

const WEAK_ENV_DEFAULTS = new Set([
  "changeme",
  "change-me",
  "todo",
  "secret",
  "password",
  "password123",
  "your-key",
  "xxx",
]);

function isSecretKeyName(key: string): boolean {
  const upper = key.toUpperCase();
  return ["SECRET", "TOKEN", "PASSWORD", "PASSWD", "API_KEY", "PRIVATE_KEY", "DATABASE_URL", "AUTH"].some(
    (tok) => upper.includes(tok)
  );
}

function redactEnvValue(val: string): string {
  if (!val) return "";
  return `<redacted:${val.length}ch>`;
}

export function parseDotEnv(raw: string): Record<string, string> {
  const out: Record<string, string> = {};
  for (const lineRaw of raw.split(/\r?\n/)) {
    let line = lineRaw.trim();
    if (!line || line.startsWith("#")) continue;
    if (line.startsWith("export ") || line.startsWith("export\t")) {
      line = line.slice("export".length).trim();
    }
    const idx = line.indexOf("=");
    if (idx <= 0) continue;
    const key = line.slice(0, idx).trim();
    let val = line.slice(idx + 1).trim();
    if (
      (val.startsWith('"') && val.endsWith('"') && val.length >= 2) ||
      (val.startsWith("'") && val.endsWith("'") && val.length >= 2)
    ) {
      val = val.slice(1, -1);
    }
    if (key) out[key] = val;
  }
  return out;
}

export function diffDotEnvRedacted(beforeRaw: string, afterRaw: string): EnvDiffReport {
  const mapA = parseDotEnv(beforeRaw);
  const mapB = parseDotEnv(afterRaw);
  const keys = Array.from(new Set([...Object.keys(mapA), ...Object.keys(mapB)])).sort((a, b) =>
    a.localeCompare(b)
  );
  const items: EnvDiffItem[] = [];
  const empty_keys: string[] = [];
  const weak_defaults: string[] = [];
  const secret_keys: string[] = [];
  let added = 0;
  let removed = 0;
  let changed = 0;
  let unchanged = 0;

  for (const k of keys) {
    const hasA = Object.prototype.hasOwnProperty.call(mapA, k);
    const hasB = Object.prototype.hasOwnProperty.call(mapB, k);
    const valA = hasA ? mapA[k] : "";
    const valB = hasB ? mapB[k] : "";

    if (isSecretKeyName(k)) secret_keys.push(k);
    if (hasB && valB.trim() === "") empty_keys.push(k);
    else if (hasB && WEAK_ENV_DEFAULTS.has(valB.trim().toLowerCase())) weak_defaults.push(k);

    if (!hasA && hasB) {
      added += 1;
      items.push({ key: k, kind: "added", before: "", after: redactEnvValue(valB) });
    } else if (hasA && !hasB) {
      removed += 1;
      items.push({ key: k, kind: "removed", before: redactEnvValue(valA), after: "" });
    } else if (valA !== valB) {
      changed += 1;
      items.push({
        key: k,
        kind: "changed",
        before: redactEnvValue(valA),
        after: redactEnvValue(valB),
      });
    } else {
      unchanged += 1;
    }
  }

  return { items, added, removed, changed, unchanged, empty_keys, weak_defaults, secret_keys };
}
