import type {
  CheckStatus,
  DiskInfo,
  DockerEnvInfo,
  DoctorCheck,
  HealthBreakdown,
  MemoryInfo,
  PathAuditResult,
  PortConflict,
  PortEntry,
  SerixSnapshot,
  SnapshotSummary,
  SystemInfo,
  ToolInfo,
  ToolSource,
} from "./types";

export type ParseSnapshotResult =
  | { ok: true; snapshot: SerixSnapshot }
  | { ok: false; error: string };

const TOOL_SOURCES = new Set<ToolSource>([
  "mise",
  "cargo",
  "homebrew",
  "scoop",
  "winget",
  "choco",
  "system",
  "local",
  "missing",
]);

const CHECK_STATUSES = new Set<CheckStatus>(["pass", "warn", "fail"]);
const PORT_PROTOCOLS = new Set<PortEntry["protocol"]>(["tcp", "tcp6", "udp"]);

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function readString(
  obj: Record<string, unknown>,
  key: string,
  path: string
): { ok: true; value: string } | { ok: false; error: string } {
  const val = obj[key];
  if (typeof val !== "string") {
    return { ok: false, error: `Field "${path}.${key}" must be a string.` };
  }
  return { ok: true, value: val };
}

function readNumber(
  obj: Record<string, unknown>,
  key: string,
  path: string
): { ok: true; value: number } | { ok: false; error: string } {
  const val = obj[key];
  if (typeof val !== "number" || !Number.isFinite(val)) {
    return {
      ok: false,
      error: `Field "${path}.${key}" must be a finite number.`,
    };
  }
  return { ok: true, value: val };
}

function readBoolean(
  obj: Record<string, unknown>,
  key: string,
  path: string
): { ok: true; value: boolean } | { ok: false; error: string } {
  const val = obj[key];
  if (typeof val !== "boolean") {
    return { ok: false, error: `Field "${path}.${key}" must be a boolean.` };
  }
  return { ok: true, value: val };
}

function parseMemory(
  raw: unknown
): { ok: true; value: MemoryInfo } | { ok: false; error: string } {
  if (!isRecord(raw)) {
    return { ok: false, error: 'Field "system.memory" must be an object.' };
  }
  const path = "system.memory";
  const total_mb = readNumber(raw, "total_mb", path);
  if (!total_mb.ok) return total_mb;
  const available_mb = readNumber(raw, "available_mb", path);
  if (!available_mb.ok) return available_mb;
  const used_mb = readNumber(raw, "used_mb", path);
  if (!used_mb.ok) return used_mb;
  const used_percent = readNumber(raw, "used_percent", path);
  if (!used_percent.ok) return used_percent;

  return {
    ok: true,
    value: {
      total_mb: total_mb.value,
      available_mb: available_mb.value,
      used_mb: used_mb.value,
      used_percent: used_percent.value,
    },
  };
}

function parseDisk(
  raw: unknown
): { ok: true; value: DiskInfo } | { ok: false; error: string } {
  if (!isRecord(raw)) {
    return { ok: false, error: 'Field "system.disk" must be an object.' };
  }
  const pathPrefix = "system.disk";
  const path = readString(raw, "path", pathPrefix);
  if (!path.ok) return path;
  const total_gb = readNumber(raw, "total_gb", pathPrefix);
  if (!total_gb.ok) return total_gb;
  const available_gb = readNumber(raw, "available_gb", pathPrefix);
  if (!available_gb.ok) return available_gb;
  const used_gb = readNumber(raw, "used_gb", pathPrefix);
  if (!used_gb.ok) return used_gb;
  const used_percent = readNumber(raw, "used_percent", pathPrefix);
  if (!used_percent.ok) return used_percent;

  return {
    ok: true,
    value: {
      path: path.value,
      total_gb: total_gb.value,
      available_gb: available_gb.value,
      used_gb: used_gb.value,
      used_percent: used_percent.value,
    },
  };
}

function parseSystem(
  raw: unknown
): { ok: true; value: SystemInfo } | { ok: false; error: string } {
  if (!isRecord(raw)) {
    return { ok: false, error: 'Field "system" must be an object.' };
  }
  const path = "system";
  const os_name = readString(raw, "os_name", path);
  if (!os_name.ok) return os_name;
  const os_id = readString(raw, "os_id", path);
  if (!os_id.ok) return os_id;
  const os_version = readString(raw, "os_version", path);
  if (!os_version.ok) return os_version;
  const kernel = readString(raw, "kernel", path);
  if (!kernel.ok) return kernel;
  const arch = readString(raw, "arch", path);
  if (!arch.ok) return arch;
  const hostname = readString(raw, "hostname", path);
  if (!hostname.ok) return hostname;
  const user = readString(raw, "user", path);
  if (!user.ok) return user;
  const cpu_count = readNumber(raw, "cpu_count", path);
  if (!cpu_count.ok) return cpu_count;
  const is_wsl = readBoolean(raw, "is_wsl", path);
  if (!is_wsl.ok) return is_wsl;
  const wsl_version = readString(raw, "wsl_version", path);
  if (!wsl_version.ok) return wsl_version;
  const wsl_distro = readString(raw, "wsl_distro", path);
  if (!wsl_distro.ok) return wsl_distro;
  const systemd_enabled = readBoolean(raw, "systemd_enabled", path);
  if (!systemd_enabled.ok) return systemd_enabled;
  const mnt_c_mounted = readBoolean(raw, "mnt_c_mounted", path);
  if (!mnt_c_mounted.ok) return mnt_c_mounted;
  const shell = readString(raw, "shell", path);
  if (!shell.ok) return shell;
  const memory = parseMemory(raw.memory);
  if (!memory.ok) return memory;
  const disk = parseDisk(raw.disk);
  if (!disk.ok) return disk;

  const value: SystemInfo = {
    os_name: os_name.value,
    os_id: os_id.value,
    os_version: os_version.value,
    kernel: kernel.value,
    arch: arch.value,
    hostname: hostname.value,
    user: user.value,
    cpu_count: cpu_count.value,
    is_wsl: is_wsl.value,
    wsl_version: wsl_version.value,
    wsl_distro: wsl_distro.value,
    systemd_enabled: systemd_enabled.value,
    mnt_c_mounted: mnt_c_mounted.value,
    shell: shell.value,
    memory: memory.value,
    disk: disk.value,
  };
  if (typeof raw.platform === "string") value.platform = raw.platform;
  if (typeof raw.distro_family === "string")
    value.distro_family = raw.distro_family;
  if (typeof raw.package_manager === "string")
    value.package_manager = raw.package_manager;
  if (typeof raw.init_system === "string") value.init_system = raw.init_system;
  if (typeof raw.is_container === "boolean")
    value.is_container = raw.is_container;
  if (typeof raw.ci_provider === "string") value.ci_provider = raw.ci_provider;

  return { ok: true, value };
}

function parseSummary(
  raw: unknown
): { ok: true; value: SnapshotSummary } | { ok: false; error: string } {
  if (!isRecord(raw)) {
    return { ok: false, error: 'Field "summary" must be an object.' };
  }
  const path = "summary";
  const health_score = readNumber(raw, "health_score", path);
  if (!health_score.ok) return health_score;
  const tools_total = readNumber(raw, "tools_total", path);
  if (!tools_total.ok) return tools_total;
  const tools_installed = readNumber(raw, "tools_installed", path);
  if (!tools_installed.ok) return tools_installed;
  const tools_missing = readNumber(raw, "tools_missing", path);
  if (!tools_missing.ok) return tools_missing;
  const tools_shadowed = readNumber(raw, "tools_shadowed", path);
  if (!tools_shadowed.ok) return tools_shadowed;
  const checks_pass = readNumber(raw, "checks_pass", path);
  if (!checks_pass.ok) return checks_pass;
  const checks_warn = readNumber(raw, "checks_warn", path);
  if (!checks_warn.ok) return checks_warn;
  const checks_fail = readNumber(raw, "checks_fail", path);
  if (!checks_fail.ok) return checks_fail;
  const ports_listening = readNumber(raw, "ports_listening", path);
  if (!ports_listening.ok) return ports_listening;

  return {
    ok: true,
    value: {
      health_score: health_score.value,
      tools_total: tools_total.value,
      tools_installed: tools_installed.value,
      tools_missing: tools_missing.value,
      tools_shadowed: tools_shadowed.value,
      checks_pass: checks_pass.value,
      checks_warn: checks_warn.value,
      checks_fail: checks_fail.value,
      ports_listening: ports_listening.value,
    },
  };
}

function parseTools(
  raw: unknown
): { ok: true; value: ToolInfo[] } | { ok: false; error: string } {
  if (!Array.isArray(raw)) {
    return { ok: false, error: 'Field "tools" must be an array.' };
  }
  const items: ToolInfo[] = [];
  for (let i = 0; i < raw.length; i++) {
    const entry = raw[i];
    const path = `tools[${i}]`;
    if (!isRecord(entry)) {
      return { ok: false, error: `Field "${path}" must be an object.` };
    }
    const name = readString(entry, "name", path);
    if (!name.ok) return name;
    const category = readString(entry, "category", path);
    if (!category.ok) return category;
    const installed = readBoolean(entry, "installed", path);
    if (!installed.ok) return installed;
    const version = readString(entry, "version", path);
    if (!version.ok) return version;
    const toolPath = readString(entry, "path", path);
    if (!toolPath.ok) return toolPath;
    const sourceRaw = readString(entry, "source", path);
    if (!sourceRaw.ok) return sourceRaw;
    if (!TOOL_SOURCES.has(sourceRaw.value as ToolSource)) {
      return {
        ok: false,
        error: `Field "${path}.source" must be one of: mise, cargo, homebrew, scoop, winget, choco, system, local, missing.`,
      };
    }
    const shadowed = readBoolean(entry, "shadowed", path);
    if (!shadowed.ok) return shadowed;

    const item: ToolInfo = {
      name: name.value,
      category: category.value,
      installed: installed.value,
      version: version.value,
      path: toolPath.value,
      source: sourceRaw.value as ToolSource,
      shadowed: shadowed.value,
    };

    if (entry.shadow_paths !== undefined) {
      if (
        !Array.isArray(entry.shadow_paths) ||
        !entry.shadow_paths.every((p): p is string => typeof p === "string")
      ) {
        return {
          ok: false,
          error: `Field "${path}.shadow_paths" must be an array of strings.`,
        };
      }
      item.shadow_paths = entry.shadow_paths;
    }

    if (entry.required !== undefined) {
      if (typeof entry.required !== "boolean") {
        return {
          ok: false,
          error: `Field "${path}.required" must be a boolean.`,
        };
      }
      item.required = entry.required;
    }

    items.push(item);
  }
  return { ok: true, value: items };
}

function parseChecks(
  raw: unknown
): { ok: true; value: DoctorCheck[] } | { ok: false; error: string } {
  if (!Array.isArray(raw)) {
    return { ok: false, error: 'Field "checks" must be an array.' };
  }
  const items: DoctorCheck[] = [];
  for (let i = 0; i < raw.length; i++) {
    const entry = raw[i];
    const path = `checks[${i}]`;
    if (!isRecord(entry)) {
      return { ok: false, error: `Field "${path}" must be an object.` };
    }
    const id = readString(entry, "id", path);
    if (!id.ok) return id;
    const category = readString(entry, "category", path);
    if (!category.ok) return category;
    const label = readString(entry, "label", path);
    if (!label.ok) return label;
    const statusRaw = readString(entry, "status", path);
    if (!statusRaw.ok) return statusRaw;
    if (!CHECK_STATUSES.has(statusRaw.value as CheckStatus)) {
      return {
        ok: false,
        error: `Field "${path}.status" must be one of: pass, warn, fail.`,
      };
    }
    const detail = readString(entry, "detail", path);
    if (!detail.ok) return detail;

    const item: DoctorCheck = {
      id: id.value,
      category: category.value,
      label: label.value,
      status: statusRaw.value as CheckStatus,
      detail: detail.value,
    };

    if (entry.hint !== undefined) {
      if (typeof entry.hint !== "string") {
        return { ok: false, error: `Field "${path}.hint" must be a string.` };
      }
      item.hint = entry.hint;
    }

    items.push(item);
  }
  return { ok: true, value: items };
}

function parsePorts(
  raw: unknown
): { ok: true; value: PortEntry[] } | { ok: false; error: string } {
  if (!Array.isArray(raw)) {
    return { ok: false, error: 'Field "ports" must be an array.' };
  }
  const items: PortEntry[] = [];
  for (let i = 0; i < raw.length; i++) {
    const entry = raw[i];
    const path = `ports[${i}]`;
    if (!isRecord(entry)) {
      return { ok: false, error: `Field "${path}" must be an object.` };
    }
    const protocolRaw = readString(entry, "protocol", path);
    if (!protocolRaw.ok) return protocolRaw;
    if (!PORT_PROTOCOLS.has(protocolRaw.value as PortEntry["protocol"])) {
      return {
        ok: false,
        error: `Field "${path}.protocol" must be one of: tcp, tcp6, udp.`,
      };
    }
    const local_ip = readString(entry, "local_ip", path);
    if (!local_ip.ok) return local_ip;
    const port = readNumber(entry, "port", path);
    if (!port.ok) return port;
    if (!Number.isInteger(port.value) || port.value < 0 || port.value > 65535) {
      return {
        ok: false,
        error: `Field "${path}.port" must be an integer between 0 and 65535.`,
      };
    }
    const pid = readNumber(entry, "pid", path);
    if (!pid.ok) return pid;
    if (!Number.isInteger(pid.value) || pid.value < 0) {
      return {
        ok: false,
        error: `Field "${path}.pid" must be a non-negative integer.`,
      };
    }
    const process = readString(entry, "process", path);
    if (!process.ok) return process;
    const inode = readString(entry, "inode", path);
    if (!inode.ok) return inode;

    items.push({
      protocol: protocolRaw.value as PortEntry["protocol"],
      local_ip: local_ip.value,
      port: port.value,
      pid: pid.value,
      process: process.value,
      inode: inode.value,
    });
  }
  return { ok: true, value: items };
}

export function parseSnapshotJson(raw: string): ParseSnapshotResult {
  if (typeof raw !== "string" || raw.trim().length === 0) {
    return { ok: false, error: "Snapshot input is empty." };
  }

  let parsed: unknown;
  try {
    parsed = JSON.parse(raw);
  } catch (err) {
    const message = err instanceof Error ? err.message : "Malformed JSON input";
    return { ok: false, error: `Invalid JSON: ${message}` };
  }

  if (!isRecord(parsed)) {
    return { ok: false, error: "Snapshot root must be a JSON object." };
  }

  if (parsed.schema !== "serixenv/v1") {
    const got =
      typeof parsed.schema === "string" ? `"${parsed.schema}"` : typeof parsed.schema;
    return {
      ok: false,
      error: `Unsupported schema: expected "serixenv/v1", got ${got}.`,
    };
  }

  const version = readString(parsed, "version", "root");
  if (!version.ok) return version;
  const generated_at = readString(parsed, "generated_at", "root");
  if (!generated_at.ok) return generated_at;
  const redacted = readBoolean(parsed, "redacted", "root");
  if (!redacted.ok) return redacted;

  const system = parseSystem(parsed.system);
  if (!system.ok) return system;
  const summary = parseSummary(parsed.summary);
  if (!summary.ok) return summary;
  const tools = parseTools(parsed.tools);
  if (!tools.ok) return tools;
  const checks = parseChecks(parsed.checks);
  if (!checks.ok) return checks;
  const ports = parsePorts(parsed.ports);
  if (!ports.ok) return ports;

  const snapshot: SerixSnapshot = {
    schema: "serixenv/v1",
    version: version.value,
    generated_at: generated_at.value,
    redacted: redacted.value,
    system: system.value,
    summary: summary.value,
    tools: tools.value,
    checks: checks.value,
    ports: ports.value,
  };

  if (isRecord(parsed.path_audit)) {
    snapshot.path_audit = parsed.path_audit as unknown as PathAuditResult;
  }
  if (isRecord(parsed.docker)) {
    snapshot.docker = parsed.docker as unknown as DockerEnvInfo;
  }
  if (Array.isArray(parsed.port_conflicts)) {
    snapshot.port_conflicts = parsed.port_conflicts as unknown as PortConflict[];
  }
  if (isRecord(parsed.health_breakdown)) {
    snapshot.health_breakdown =
      parsed.health_breakdown as unknown as HealthBreakdown;
  }

  return {
    ok: true,
    snapshot,
  };
}
