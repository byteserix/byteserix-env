export type CheckStatus = "pass" | "warn" | "fail";
export type ToolSource = "mise" | "cargo" | "system" | "local" | "missing";

export interface MemoryInfo {
  total_mb: number;
  available_mb: number;
  used_mb: number;
  used_percent: number;
}

export interface DiskInfo {
  path: string;
  total_gb: number;
  available_gb: number;
  used_gb: number;
  used_percent: number;
}

export interface SystemInfo {
  os_name: string;
  os_id: string;
  os_version: string;
  kernel: string;
  arch: string;
  hostname: string;
  user: string;
  cpu_count: number;
  is_wsl: boolean;
  wsl_version: string;
  wsl_distro: string;
  systemd_enabled: boolean;
  mnt_c_mounted: boolean;
  shell: string;
  memory: MemoryInfo;
  disk: DiskInfo;
}

export interface ToolInfo {
  name: string;
  category: string;
  installed: boolean;
  version: string;
  path: string;
  source: ToolSource;
  shadowed: boolean;
  shadow_paths?: string[];
  required?: boolean;
}

export interface DoctorCheck {
  id: string;
  category: string;
  label: string;
  status: CheckStatus;
  detail: string;
  hint?: string;
}

export interface PortEntry {
  protocol: "tcp" | "tcp6" | "udp";
  local_ip: string;
  port: number;
  pid: number;
  process: string;
  inode: string;
}

export interface SnapshotSummary {
  health_score: number;
  tools_total: number;
  tools_installed: number;
  tools_missing: number;
  tools_shadowed: number;
  checks_pass: number;
  checks_warn: number;
  checks_fail: number;
  ports_listening: number;
}

export interface SerixSnapshot {
  schema: "serixenv/v1";
  version: string;
  generated_at: string;
  redacted: boolean;
  system: SystemInfo;
  summary: SnapshotSummary;
  tools: ToolInfo[];
  checks: DoctorCheck[];
  ports: PortEntry[];
}

export interface ToolDriftItem {
  name: string;
  category: string;
  kind: "added" | "removed" | "changed" | "source_changed";
  before_version: string;
  after_version: string;
  before_source: string;
  after_source: string;
}

export interface SnapshotDiff {
  health_delta: number;
  before_health: number;
  after_health: number;
  installed_delta: number;
  memory_delta_mb: number;
  disk_delta_gb: number;
  os_changed: boolean;
  kernel_changed: boolean;
  tool_drift: ToolDriftItem[];
  unchanged_tools: number;
}
