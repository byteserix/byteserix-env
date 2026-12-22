import { describe, expect, it } from "vitest";
import { parseSnapshotJson } from "../parser";
import {
  diffDotEnvRedacted,
  renderDiffMarkdown,
  renderSnapshotMarkdown,
  computeSnapshotDiff,
} from "../diff";
import {
  SAMPLE_MACOS_SNAPSHOT,
  SAMPLE_WINDOWS_SNAPSHOT,
} from "../presets";

describe("ByteSerix Env v2 presets & parser", () => {
  it("parses Windows 11 and macOS 15 snapshots with v2 additive fields", () => {
    const win = parseSnapshotJson(JSON.stringify(SAMPLE_WINDOWS_SNAPSHOT));
    expect(win.ok).toBe(true);
    if (win.ok) {
      expect(win.snapshot.schema).toBe("serixenv/v1");
      expect(win.snapshot.system.platform).toBe("windows");
      expect(win.snapshot.system.package_manager).toBe("winget");
      expect(win.snapshot.path_audit?.missing_dirs).toHaveLength(1);
      expect(win.snapshot.docker?.compose_services).toHaveLength(2);
      expect(win.snapshot.port_conflicts?.length).toBeGreaterThan(0);
      expect(win.snapshot.health_breakdown?.grade).toBe("B");
    }

    const mac = parseSnapshotJson(JSON.stringify(SAMPLE_MACOS_SNAPSHOT));
    expect(mac.ok).toBe(true);
    if (mac.ok) {
      expect(mac.snapshot.system.platform).toBe("darwin");
      expect(mac.snapshot.system.package_manager).toBe("brew");
      expect(mac.snapshot.docker?.engine).toBe("podman");
      expect(mac.snapshot.health_breakdown?.grade).toBe("A");
    }
  });

  it("accepts cross-platform tool sources (homebrew, scoop, winget, choco)", () => {
    for (const source of ["homebrew", "scoop", "winget", "choco"]) {
      const clone = JSON.parse(JSON.stringify(SAMPLE_MACOS_SNAPSHOT));
      clone.tools[0].source = source;
      const res = parseSnapshotJson(JSON.stringify(clone));
      expect(res.ok).toBe(true);
    }
  });

  it("renders v2 sections in Markdown output", () => {
    const md = renderSnapshotMarkdown(SAMPLE_WINDOWS_SNAPSHOT);
    expect(md).toContain("## PATH Audit");
    expect(md).toContain("## Docker & Compose");
    expect(md).toContain("## Health Breakdown");
    expect(md).toContain("## Port Conflicts & Suggestions");
  });

  it("renders cross-platform snapshot diff Markdown", () => {
    const diff = computeSnapshotDiff(SAMPLE_WINDOWS_SNAPSHOT, SAMPLE_MACOS_SNAPSHOT);
    const md = renderDiffMarkdown(diff, "Windows 11", "macOS 15");
    expect(md).toContain("## Snapshot Drift Report: Windows 11 → macOS 15");
    expect(md).toContain("Health:");
  });
});

describe("diffDotEnvRedacted", () => {
  it("redacts values and flags empty, weak defaults, and secret key names", () => {
    const rep = diffDotEnvRedacted(
      "PORT=3000\nJWT_SECRET=oldsecretvalue\nKEEP=same\nREMOVED=1",
      "PORT=3001\nJWT_SECRET=changeme\nKEEP=same\nAPI_TOKEN="
    );
    expect(rep.added).toBe(1);
    expect(rep.removed).toBe(1);
    expect(rep.changed).toBe(2);
    expect(rep.unchanged).toBe(1);
    expect(rep.empty_keys).toEqual(["API_TOKEN"]);
    expect(rep.weak_defaults).toEqual(["JWT_SECRET"]);
    expect(rep.secret_keys).toEqual(["API_TOKEN", "JWT_SECRET"]);

    const serialized = JSON.stringify(rep);
    expect(serialized).not.toContain("oldsecretvalue");
    expect(serialized).not.toContain("changeme");
    expect(serialized).toContain("<redacted:");
  });
});
