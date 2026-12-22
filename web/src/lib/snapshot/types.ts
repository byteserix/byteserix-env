export type CheckStatus = "pass" | "warn" | "fail";
export type ToolSource =
  | "mise"
  | "cargo"
  | "homebrew"
  | "scoop"
  | "winget"
  | "choco"
  | "system"
  | "local"
  | "missing";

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
  platform?: string;
  distro_family?: string;
  package_manager?: string;
  init_system?: string;
  is_container?: boolean;
  ci_provider?: string;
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

export interface PortOwnerRef {
  pid: number;
  process: string;
  local_ip: string;
}

export interface PortConflict {
  port: number;
  protocol: string;
  service_hint?: string;
  reason: string;
  processes: PortOwnerRef[];
  suggestions: string[];
  next_free_port: number;
}

export interface PathConflict {
  tool: string;
  active_path: string;
  shadowed_paths: string[];
  suggestion: string;
}

export interface PathAuditResult {
  total_entries: number;
  unique_dirs: number;
  missing_dirs: string[];
  duplicate_dirs: string[];
  relative_entries: string[];
  conflicts: PathConflict[];
  healthy: boolean;
  summary: string;
}

export interface ComposePortMapping {
  host_port: number;
  container_port: number;
  protocol: string;
  raw: string;
}

export interface ComposeServiceAudit {
  file: string;
  name: string;
  image?: string;
  build?: string;
  ports?: ComposePortMapping[];
  env_files?: string[];
  missing_env_files?: string[];
  has_healthcheck: boolean;
  depends_on?: string[];
  port_conflicts?: number[];
  status?: string;
}

export interface DockerEnvInfo {
  available: boolean;
  engine: string;
  daemon_running: boolean;
  version?: string;
  rootless?: boolean;
  context?: string;
  containers_running: number;
  containers_stopped: number;
  images_count: number;
  compose_files?: string[];
  compose_services?: ComposeServiceAudit[];
  warnings?: string[];
}

export interface HealthBreakdown {
  total: number;
  grade: string;
  system_score: number;
  toolchain_score: number;
  path_score: number;
  container_score: number;
  security_score: number;
  top_fixes?: string[];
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
  path_audit?: PathAuditResult;
  docker?: DockerEnvInfo;
  port_conflicts?: PortConflict[];
  health_breakdown?: HealthBreakdown;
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

export interface EnvDiffItem {
  key: string;
  kind: "added" | "removed" | "changed";
  before: string;
  after: string;
}

export interface EnvDiffReport {
  items: EnvDiffItem[];
  added: number;
  removed: number;
  changed: number;
  unchanged: number;
  empty_keys: string[];
  weak_defaults: string[];
  secret_keys: string[];
}
