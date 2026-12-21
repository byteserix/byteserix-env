import { describe, expect, it } from "vitest";
import { parseSnapshotJson } from "../parser";
import { computeSnapshotDiff, renderSnapshotMarkdown } from "../diff";
import { SAMPLE_DRIFT_SNAPSHOT, SAMPLE_FEDORA_SNAPSHOT } from "../presets";
import type { SerixSnapshot } from "../types";

function cloneSnapshot(snap: SerixSnapshot): SerixSnapshot {
  return JSON.parse(JSON.stringify(snap)) as SerixSnapshot;
}

describe("preset fixtures consistency", () => {
  it("matches summary counts for SAMPLE_FEDORA_SNAPSHOT", () => {
    const s = SAMPLE_FEDORA_SNAPSHOT;
    expect(s.summary.tools_total).toBe(s.tools.length);
    expect(s.summary.tools_installed).toBe(
      s.tools.filter((t) => t.installed).length
    );
    expect(s.summary.tools_missing).toBe(
      s.tools.filter((t) => !t.installed).length
    );
    expect(s.summary.tools_shadowed).toBe(
      s.tools.filter((t) => t.shadowed).length
    );
    expect(s.summary.checks_pass).toBe(
      s.checks.filter((c) => c.status === "pass").length
    );
    expect(s.summary.checks_warn).toBe(
      s.checks.filter((c) => c.status === "warn").length
    );
    expect(s.summary.checks_fail).toBe(
      s.checks.filter((c) => c.status === "fail").length
    );
    expect(s.summary.ports_listening).toBe(s.ports.length);
  });

  it("matches summary counts for SAMPLE_DRIFT_SNAPSHOT", () => {
    const s = SAMPLE_DRIFT_SNAPSHOT;
    expect(s.summary.tools_total).toBe(s.tools.length);
    expect(s.summary.tools_installed).toBe(
      s.tools.filter((t) => t.installed).length
    );
    expect(s.summary.tools_missing).toBe(
      s.tools.filter((t) => !t.installed).length
    );
    expect(s.summary.tools_shadowed).toBe(
      s.tools.filter((t) => t.shadowed).length
    );
    expect(s.summary.checks_pass).toBe(
      s.checks.filter((c) => c.status === "pass").length
    );
    expect(s.summary.checks_warn).toBe(
      s.checks.filter((c) => c.status === "warn").length
    );
    expect(s.summary.checks_fail).toBe(
      s.checks.filter((c) => c.status === "fail").length
    );
    expect(s.summary.ports_listening).toBe(s.ports.length);
  });
});

describe("parseSnapshotJson", () => {
  it("parses valid SAMPLE_FEDORA_SNAPSHOT and SAMPLE_DRIFT_SNAPSHOT", () => {
    const r1 = parseSnapshotJson(JSON.stringify(SAMPLE_FEDORA_SNAPSHOT));
    expect(r1.ok).toBe(true);
    if (r1.ok) {
      expect(r1.snapshot.schema).toBe("serixenv/v1");
      expect(r1.snapshot.tools.length).toBe(15);
      expect(r1.snapshot.redacted).toBe(true);
    }

    const r2 = parseSnapshotJson(JSON.stringify(SAMPLE_DRIFT_SNAPSHOT));
    expect(r2.ok).toBe(true);
    if (r2.ok) {
      expect(r2.snapshot.summary.health_score).toBe(94);
    }
  });

  it("rejects empty input and malformed JSON", () => {
    const empty = parseSnapshotJson("   ");
    expect(empty.ok).toBe(false);

    const broken = parseSnapshotJson("{ not valid json");
    expect(broken.ok).toBe(false);
    if (!broken.ok) {
      expect(broken.error).toContain("Invalid JSON");
    }
  });

  it("rejects non-object JSON roots", () => {
    expect(parseSnapshotJson("[]").ok).toBe(false);
    expect(parseSnapshotJson("null").ok).toBe(false);
    expect(parseSnapshotJson('"hello"').ok).toBe(false);
  });

  it("rejects unsupported schema versions", () => {
    const bad = { ...cloneSnapshot(SAMPLE_FEDORA_SNAPSHOT), schema: "serixenv/v2" };
    const res = parseSnapshotJson(JSON.stringify(bad));
    expect(res.ok).toBe(false);
    if (!res.ok) {
      expect(res.error).toContain("serixenv/v1");
    }
  });

  it("rejects missing or invalid nested system fields", () => {
    const raw = cloneSnapshot(SAMPLE_FEDORA_SNAPSHOT) as unknown as Record<
      string,
      unknown
    >;
    const sys = raw.system as Record<string, unknown>;
    const mem = sys.memory as Record<string, unknown>;
    mem.total_mb = "32768";

    const res = parseSnapshotJson(JSON.stringify(raw));
    expect(res.ok).toBe(false);
    if (!res.ok) {
      expect(res.error).toContain("system.memory.total_mb");
    }
  });

  it("rejects invalid tool source enums", () => {
    const snap = cloneSnapshot(SAMPLE_FEDORA_SNAPSHOT) as unknown as {
      tools: Array<{ source: string }>;
    };
    snap.tools[0].source = "brew";
    const res = parseSnapshotJson(JSON.stringify(snap));
    expect(res.ok).toBe(false);
    if (!res.ok) {
      expect(res.error).toContain("tools[0].source");
    }
  });

  it("rejects invalid check status enums", () => {
    const snap = cloneSnapshot(SAMPLE_FEDORA_SNAPSHOT) as unknown as {
      checks: Array<{ status: string }>;
    };
    snap.checks[0].status = "skip";
    const res = parseSnapshotJson(JSON.stringify(snap));
    expect(res.ok).toBe(false);
    if (!res.ok) {
      expect(res.error).toContain("checks[0].status");
    }
  });

  it("rejects invalid port protocol or out-of-range port", () => {
    const badProto = cloneSnapshot(SAMPLE_FEDORA_SNAPSHOT) as unknown as {
      ports: Array<{ protocol: string; port: number }>;
    };
    badProto.ports[0].protocol = "sctp";
    const r1 = parseSnapshotJson(JSON.stringify(badProto));
    expect(r1.ok).toBe(false);
    if (!r1.ok) {
      expect(r1.error).toContain("ports[0].protocol");
    }

    const badPort = cloneSnapshot(SAMPLE_FEDORA_SNAPSHOT);
    badPort.ports[0].port = 70000;
    const r2 = parseSnapshotJson(JSON.stringify(badPort));
    expect(r2.ok).toBe(false);
    if (!r2.ok) {
      expect(r2.error).toContain("ports[0].port");
    }
  });

  it("rejects non-array tools, checks, or ports", () => {
    const snap = cloneSnapshot(SAMPLE_FEDORA_SNAPSHOT) as unknown as Record<
      string,
      unknown
    >;
    snap.tools = {};
    const res = parseSnapshotJson(JSON.stringify(snap));
    expect(res.ok).toBe(false);
    if (!res.ok) {
      expect(res.error).toContain('"tools"');
    }
  });
});

describe("computeSnapshotDiff", () => {
  it("computes zero drift for identical snapshots", () => {
    const diff = computeSnapshotDiff(
      SAMPLE_FEDORA_SNAPSHOT,
      cloneSnapshot(SAMPLE_FEDORA_SNAPSHOT)
    );
    expect(diff.health_delta).toBe(0);
    expect(diff.installed_delta).toBe(0);
    expect(diff.memory_delta_mb).toBe(0);
    expect(diff.disk_delta_gb).toBe(0);
    expect(diff.os_changed).toBe(false);
    expect(diff.kernel_changed).toBe(false);
    expect(diff.tool_drift).toEqual([]);
    expect(diff.unchanged_tools).toBe(SAMPLE_FEDORA_SNAPSHOT.tools.length);
  });

  it("detects added, version changed, source changed, and deltas between presets", () => {
    const diff = computeSnapshotDiff(
      SAMPLE_FEDORA_SNAPSHOT,
      SAMPLE_DRIFT_SNAPSHOT
    );
    expect(diff.before_health).toBe(86);
    expect(diff.after_health).toBe(94);
    expect(diff.health_delta).toBe(8);
    expect(diff.installed_delta).toBe(1);
    expect(diff.memory_delta_mb).toBe(1504);
    expect(diff.disk_delta_gb).toBe(3.2);
    expect(diff.os_changed).toBe(false);
    expect(diff.kernel_changed).toBe(true);

    const byName = new Map(diff.tool_drift.map((item) => [item.name, item]));
    expect(byName.get("podman")?.kind).toBe("added");
    expect(byName.get("go")).toMatchObject({
      kind: "changed",
      before_version: "1.27.4",
      after_version: "1.27.5",
    });
    expect(byName.get("node")).toMatchObject({
      kind: "changed",
      before_version: "22.14.0",
      after_version: "22.16.0",
    });
    expect(byName.get("uv")?.kind).toBe("changed");
    expect(byName.get("pnpm")).toMatchObject({
      kind: "source_changed",
      before_source: "local",
      after_source: "mise",
    });
    expect(diff.unchanged_tools).toBe(10);
  });

  it("detects removed tools and OS changes", () => {
    const before = cloneSnapshot(SAMPLE_FEDORA_SNAPSHOT);
    const after = cloneSnapshot(SAMPLE_FEDORA_SNAPSHOT);
    after.system.os_version = "46";
    after.summary.tools_installed -= 1;
    const tmux = after.tools.find((t) => t.name === "tmux");
    if (tmux) {
      tmux.installed = false;
      tmux.version = "";
      tmux.path = "";
      tmux.source = "missing";
    }

    const diff = computeSnapshotDiff(before, after);
    expect(diff.os_changed).toBe(true);
    expect(diff.installed_delta).toBe(-1);
    expect(diff.tool_drift).toHaveLength(1);
    expect(diff.tool_drift[0]).toMatchObject({
      name: "tmux",
      kind: "removed",
      before_version: "3.5a",
      after_version: "",
      before_source: "system",
      after_source: "missing",
    });
  });
});

describe("renderSnapshotMarkdown", () => {
  it("renders YAML frontmatter and all required sections", () => {
    const md = renderSnapshotMarkdown(SAMPLE_FEDORA_SNAPSHOT);
    expect(md.startsWith("---\n")).toBe(true);
    expect(md).toContain("schema: serixenv/v1");
    expect(md).toContain("health_score: 86");
    expect(md).toContain("redacted: true");
    expect(md).toContain("## System Metadata");
    expect(md).toContain("## Resource Utilization");
    expect(md).toContain("## Toolchain Audit");
    expect(md).toContain("shadows: `/usr/bin/node`");
    expect(md).toContain("## Doctor Checks");
    expect(md).toContain("## Listening Ports");
    expect(md).toContain("`next-server`");
  });

  it("handles snapshots with no listening ports cleanly", () => {
    const emptyPorts = cloneSnapshot(SAMPLE_FEDORA_SNAPSHOT);
    emptyPorts.ports = [];
    emptyPorts.summary.ports_listening = 0;

    const md = renderSnapshotMarkdown(emptyPorts);
    expect(md).toContain("No listening sockets detected.");
  });
});
