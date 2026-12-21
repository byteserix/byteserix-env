import type { Metadata } from "next";
import { SnapshotInspector } from "@/components/inspector/SnapshotInspector";
import { MonoBadge } from "@/components/ui/Primitives";

export const metadata: Metadata = {
  title: "Inspector",
  description:
    "Inspect, validate, export, and compare serixenv/v1 environment snapshots entirely in your browser.",
};

export default function InspectorPage() {
  return (
    <div className="mx-auto max-w-7xl px-4 py-8 sm:px-6 sm:py-10">
      <header className="mb-6 flex flex-wrap items-end justify-between gap-4 border-b border-border pb-5">
        <div className="space-y-1.5">
          <div className="flex flex-wrap items-center gap-2">
            <span className="font-mono text-[10px] font-semibold uppercase tracking-wider text-accent">
              Browser-Local Workbench
            </span>
            <MonoBadge tone="default">serixenv/v1</MonoBadge>
            <MonoBadge tone="ok">Zero Uploads</MonoBadge>
          </div>
          <h1 className="font-display text-2xl font-bold tracking-tight text-ink sm:text-3xl">
            Snapshot Inspector
          </h1>
          <p className="max-w-2xl text-xs leading-relaxed text-ink-secondary sm:text-sm">
            Load a{" "}
            <code className="rounded border border-border bg-surface px-1 py-0.5 font-mono text-[11px] text-ink">
              serixenv doctor --json
            </code>{" "}
            or{" "}
            <code className="rounded border border-border bg-surface px-1 py-0.5 font-mono text-[11px] text-ink">
              serixenv snapshot --redact
            </code>{" "}
            payload to audit a single host, export Obsidian Markdown, or diff
            toolchain drift between two machines.
          </p>
        </div>
      </header>

      <SnapshotInspector />
    </div>
  );
}
