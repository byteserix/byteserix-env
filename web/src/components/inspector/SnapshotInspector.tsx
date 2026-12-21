"use client";

import {
  useCallback,
  useMemo,
  useRef,
  useState,
  type ChangeEvent,
  type DragEvent,
} from "react";
import {
  ArrowLeftRight,
  ArrowRight,
  ChevronDown,
  ChevronUp,
  FileCode2,
  FileUp,
  RotateCcw,
} from "lucide-react";
import {
  computeSnapshotDiff,
  renderSnapshotMarkdown,
} from "@/lib/snapshot/diff";
import { parseSnapshotJson } from "@/lib/snapshot/parser";
import {
  SAMPLE_DRIFT_SNAPSHOT,
  SAMPLE_FEDORA_SNAPSHOT,
} from "@/lib/snapshot/presets";
import type { SerixSnapshot, ToolDriftItem } from "@/lib/snapshot/types";
import { SnapshotView } from "@/components/inspector/SnapshotView";
import {
  ActionButton,
  CopyButton,
  DownloadButton,
  MonoBadge,
  NoticeBanner,
  Pane,
  PaneHeader,
  SegmentedControl,
  StatPill,
  type BadgeTone,
} from "@/components/ui/Primitives";

type InspectorMode = "single" | "diff";
type DriftFilter = "all" | ToolDriftItem["kind"];

interface SnapshotSlotState {
  snapshot: SerixSnapshot;
  rawText: string;
  sourceLabel: string;
  error: string | null;
  editorOpen: boolean;
}

function serializeSnapshot(snapshot: SerixSnapshot): string {
  return JSON.stringify(snapshot, null, 2);
}

function sanitizeFilenamePart(value: string): string {
  const cleaned = value
    .toLowerCase()
    .replace(/[^a-z0-9_-]+/g, "-")
    .replace(/^-+|-+$/g, "");
  return cleaned || "snapshot";
}

function buildExportBaseName(snapshot: SerixSnapshot): string {
  const osPart = sanitizeFilenamePart(snapshot.system.os_id || "env");
  const datePart = sanitizeFilenamePart(snapshot.generated_at.slice(0, 10));
  return `serixenv-${osPart}-${datePart}`;
}

function formatSignedNumber(value: number, suffix = ""): string {
  if (value > 0) return `+${value}${suffix}`;
  if (value < 0) return `${value}${suffix}`;
  return `0${suffix}`;
}

function deltaTone(
  value: number,
  positiveTone: BadgeTone,
  negativeTone: BadgeTone
): BadgeTone {
  if (value > 0) return positiveTone;
  if (value < 0) return negativeTone;
  return "default";
}

function driftKindTone(kind: ToolDriftItem["kind"]): BadgeTone {
  switch (kind) {
    case "added":
      return "ok";
    case "removed":
      return "err";
    case "changed":
      return "accent";
    case "source_changed":
      return "warn";
  }
}

function driftKindLabel(kind: ToolDriftItem["kind"]): string {
  switch (kind) {
    case "added":
      return "added";
    case "removed":
      return "removed";
    case "changed":
      return "changed";
    case "source_changed":
      return "source changed";
  }
}

function createInitialSlot(
  snapshot: SerixSnapshot,
  sourceLabel: string
): SnapshotSlotState {
  return {
    snapshot,
    rawText: serializeSnapshot(snapshot),
    sourceLabel,
    error: null,
    editorOpen: false,
  };
}

interface SnapshotSourceCardProps {
  title: string;
  subtitle: string;
  slot: SnapshotSlotState;
  onLoadPreset: (preset: SerixSnapshot, label: string) => void;
  onRawChange: (nextRaw: string) => void;
  onToggleEditor: () => void;
  onFileLoaded: (content: string, filename: string) => void;
  onFileError: (message: string) => void;
  onFormatJson: () => void;
  onResetRaw: () => void;
  extraActions?: React.ReactNode;
}

function SnapshotSourceCard({
  title,
  subtitle,
  slot,
  onLoadPreset,
  onRawChange,
  onToggleEditor,
  onFileLoaded,
  onFileError,
  onFormatJson,
  onResetRaw,
  extraActions,
}: SnapshotSourceCardProps) {
  const fileInputRef = useRef<HTMLInputElement | null>(null);
  const [dragging, setDragging] = useState(false);

  const readFile = useCallback(
    (file: File) => {
      if (!file.name.toLowerCase().endsWith(".json") && file.type && !file.type.includes("json")) {
        onFileError(`Unsupported file "${file.name}". Expected a .json snapshot.`);
        return;
      }
      const reader = new FileReader();
      reader.onload = () => {
        const text = typeof reader.result === "string" ? reader.result : "";
        onFileLoaded(text, file.name);
      };
      reader.onerror = () => {
        onFileError(`Failed to read "${file.name}".`);
      };
      reader.readAsText(file);
    },
    [onFileError, onFileLoaded]
  );

  const handleFileChange = useCallback(
    (event: ChangeEvent<HTMLInputElement>) => {
      const file = event.target.files?.[0];
      if (file) readFile(file);
      event.target.value = "";
    },
    [readFile]
  );

  const handleDragOver = useCallback((event: DragEvent<HTMLDivElement>) => {
    event.preventDefault();
    event.stopPropagation();
    setDragging(true);
  }, []);

  const handleDragLeave = useCallback((event: DragEvent<HTMLDivElement>) => {
    event.preventDefault();
    event.stopPropagation();
    setDragging(false);
  }, []);

  const handleDrop = useCallback(
    (event: DragEvent<HTMLDivElement>) => {
      event.preventDefault();
      event.stopPropagation();
      setDragging(false);
      const file = event.dataTransfer.files?.[0];
      if (file) readFile(file);
    },
    [readFile]
  );

  return (
    <Pane>
      <PaneHeader
        title={title}
        subtitle={subtitle}
        meta={<MonoBadge tone="muted">{slot.sourceLabel}</MonoBadge>}
        actions={
          <div className="flex flex-wrap items-center gap-1.5">
            {extraActions}
            <ActionButton
              variant="secondary"
              size="sm"
              onClick={() => onLoadPreset(SAMPLE_FEDORA_SNAPSHOT, "Preset: Fedora 45 WSL")}
            >
              Fedora 45 WSL
            </ActionButton>
            <ActionButton
              variant="secondary"
              size="sm"
              onClick={() =>
                onLoadPreset(SAMPLE_DRIFT_SNAPSHOT, "Preset: Fresh Machine (Drift)")
              }
            >
              Fresh Machine (Drift)
            </ActionButton>
          </div>
        }
      />

      <div className="space-y-3 p-4">
        {/* Dropzone + Active Metadata */}
        <div
          onDragOver={handleDragOver}
          onDragLeave={handleDragLeave}
          onDrop={handleDrop}
          className={`flex flex-wrap items-center justify-between gap-3 rounded-md border border-dashed px-3.5 py-3 transition-colors ${
            dragging
              ? "border-accent bg-accent-soft"
              : "border-border-strong bg-bg"
          }`}
        >
          <div className="min-w-0 flex-1 space-y-0.5">
            <p className="text-xs font-medium text-ink">
              Drop a <code className="font-mono text-[11px]">.json</code> snapshot
              here or browse local disk
            </p>
            <p className="truncate font-mono text-[11px] text-ink-muted tabular-nums">
              Active: {slot.snapshot.system.os_name} · health{" "}
              {slot.snapshot.summary.health_score}/100 ·{" "}
              {slot.snapshot.summary.tools_installed}/
              {slot.snapshot.summary.tools_total} tools ·{" "}
              {slot.snapshot.generated_at}
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <input
              ref={fileInputRef}
              type="file"
              accept=".json,application/json"
              onChange={handleFileChange}
              className="hidden"
              aria-label={`Upload snapshot JSON for ${title}`}
            />
            <ActionButton
              variant="secondary"
              size="sm"
              onClick={() => fileInputRef.current?.click()}
            >
              <FileUp className="h-3.5 w-3.5" aria-hidden="true" />
              <span>Upload .json</span>
            </ActionButton>
            <ActionButton
              variant="ghost"
              size="sm"
              onClick={onToggleEditor}
              aria-expanded={slot.editorOpen}
            >
              <FileCode2 className="h-3.5 w-3.5" aria-hidden="true" />
              <span>{slot.editorOpen ? "Hide JSON" : "Paste JSON"}</span>
              {slot.editorOpen ? (
                <ChevronUp className="h-3.5 w-3.5" aria-hidden="true" />
              ) : (
                <ChevronDown className="h-3.5 w-3.5" aria-hidden="true" />
              )}
            </ActionButton>
          </div>
        </div>

        {/* Validation Error Banner */}
        {slot.error ? (
          <NoticeBanner tone="err" title="Validation Error">
            <p className="font-mono text-[11px] text-ink">{slot.error}</p>
            <p className="mt-1 text-[11px] text-ink-secondary">
              Displaying the last valid snapshot until valid{" "}
              <code className="font-mono">serixenv/v1</code> JSON is provided.
            </p>
          </NoticeBanner>
        ) : null}

        {/* Collapsible Compact JSON Editor */}
        {slot.editorOpen ? (
          <div className="space-y-2 rounded-md border border-border bg-bg p-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="font-mono text-[10px] font-medium uppercase tracking-wider text-ink-muted">
                Raw JSON Input (serixenv doctor --json)
              </span>
              <div className="flex items-center gap-1.5">
                <ActionButton
                  variant="ghost"
                  size="sm"
                  onClick={onFormatJson}
                >
                  Format
                </ActionButton>
                <ActionButton
                  variant="ghost"
                  size="sm"
                  onClick={onResetRaw}
                  title="Restore active valid snapshot JSON"
                >
                  <RotateCcw className="h-3 w-3" aria-hidden="true" />
                  <span>Revert</span>
                </ActionButton>
              </div>
            </div>
            <textarea
              value={slot.rawText}
              onChange={(e) => onRawChange(e.target.value)}
              spellCheck={false}
              rows={9}
              aria-label={`${title} JSON payload`}
              placeholder='Paste {"schema": "serixenv/v1", ...} output here'
              className="w-full resize-y rounded border border-border bg-surface p-2.5 font-mono text-[11px] leading-relaxed text-ink placeholder:text-ink-muted focus:border-accent focus:outline-none"
            />
          </div>
        ) : null}
      </div>
    </Pane>
  );
}

export function SnapshotInspector() {
  const [mode, setMode] = useState<InspectorMode>("single");
  const [driftFilter, setDriftFilter] = useState<DriftFilter>("all");

  const [singleSlot, setSingleSlot] = useState<SnapshotSlotState>(() =>
    createInitialSlot(SAMPLE_FEDORA_SNAPSHOT, "Preset: Fedora 45 WSL")
  );
  const [beforeSlot, setBeforeSlot] = useState<SnapshotSlotState>(() =>
    createInitialSlot(SAMPLE_FEDORA_SNAPSHOT, "Preset: Fedora 45 WSL")
  );
  const [afterSlot, setAfterSlot] = useState<SnapshotSlotState>(() =>
    createInitialSlot(SAMPLE_DRIFT_SNAPSHOT, "Preset: Fresh Machine (Drift)")
  );

  const applyRawToSlot = useCallback(
    (
      setter: React.Dispatch<React.SetStateAction<SnapshotSlotState>>,
      rawText: string,
      sourceLabel?: string
    ) => {
      const result = parseSnapshotJson(rawText);
      setter((prev) => {
        if (result.ok) {
          return {
            ...prev,
            snapshot: result.snapshot,
            rawText,
            sourceLabel: sourceLabel ?? "Custom JSON",
            error: null,
          };
        }
        return {
          ...prev,
          rawText,
          sourceLabel: sourceLabel ?? prev.sourceLabel,
          error: result.error,
        };
      });
    },
    []
  );

  const loadPresetToSlot = useCallback(
    (
      setter: React.Dispatch<React.SetStateAction<SnapshotSlotState>>,
      preset: SerixSnapshot,
      label: string
    ) => {
      setter((prev) => ({
        snapshot: preset,
        rawText: serializeSnapshot(preset),
        sourceLabel: label,
        error: null,
        editorOpen: prev.editorOpen,
      }));
    },
    []
  );

  const toggleEditor = useCallback(
    (setter: React.Dispatch<React.SetStateAction<SnapshotSlotState>>) => {
      setter((prev) => ({ ...prev, editorOpen: !prev.editorOpen }));
    },
    []
  );

  const formatSlotJson = useCallback(
    (setter: React.Dispatch<React.SetStateAction<SnapshotSlotState>>) => {
      setter((prev) => {
        const result = parseSnapshotJson(prev.rawText);
        if (!result.ok) {
          return { ...prev, error: result.error };
        }
        return {
          ...prev,
          snapshot: result.snapshot,
          rawText: serializeSnapshot(result.snapshot),
          error: null,
        };
      });
    },
    []
  );

  const resetSlotRaw = useCallback(
    (setter: React.Dispatch<React.SetStateAction<SnapshotSlotState>>) => {
      setter((prev) => ({
        ...prev,
        rawText: serializeSnapshot(prev.snapshot),
        error: null,
      }));
    },
    []
  );

  const setSlotFileError = useCallback(
    (
      setter: React.Dispatch<React.SetStateAction<SnapshotSlotState>>,
      message: string
    ) => {
      setter((prev) => ({ ...prev, error: message }));
    },
    []
  );

  const handleSwapSides = useCallback(() => {
    setBeforeSlot(afterSlot);
    setAfterSlot(beforeSlot);
  }, [afterSlot, beforeSlot]);

  // Derived exports for Single Mode
  const singleMarkdown = useMemo(
    () => renderSnapshotMarkdown(singleSlot.snapshot),
    [singleSlot.snapshot]
  );
  const singleNormalizedJson = useMemo(
    () => serializeSnapshot(singleSlot.snapshot),
    [singleSlot.snapshot]
  );
  const singleBaseName = useMemo(
    () => buildExportBaseName(singleSlot.snapshot),
    [singleSlot.snapshot]
  );

  // Derived diff for Compare Mode
  const diff = useMemo(
    () => computeSnapshotDiff(beforeSlot.snapshot, afterSlot.snapshot),
    [beforeSlot.snapshot, afterSlot.snapshot]
  );

  const driftCounts = useMemo(() => {
    let added = 0;
    let removed = 0;
    let changed = 0;
    let source_changed = 0;
    for (const item of diff.tool_drift) {
      if (item.kind === "added") added += 1;
      else if (item.kind === "removed") removed += 1;
      else if (item.kind === "changed") changed += 1;
      else if (item.kind === "source_changed") source_changed += 1;
    }
    return {
      all: diff.tool_drift.length,
      added,
      removed,
      changed,
      source_changed,
    };
  }, [diff.tool_drift]);

  const filteredDrift = useMemo(() => {
    if (driftFilter === "all") return diff.tool_drift;
    return diff.tool_drift.filter((item) => item.kind === driftFilter);
  }, [diff.tool_drift, driftFilter]);

  return (
    <div className="space-y-6">
      {/* Mode Bar & Contextual Actions */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <SegmentedControl<InspectorMode>
          ariaLabel="Inspector mode"
          value={mode}
          onChange={setMode}
          options={[
            { value: "single", label: "Single Snapshot" },
            { value: "diff", label: "Compare Two Machines" },
          ]}
        />

        {mode === "single" ? (
          <div className="flex flex-wrap items-center gap-2">
            <CopyButton
              text={singleMarkdown}
              label="Copy Markdown"
              copiedLabel="Copied MD"
              size="sm"
            />
            <DownloadButton
              content={singleMarkdown}
              filename={`${singleBaseName}.md`}
              mimeType="text/markdown;charset=utf-8"
              label="Download .md"
              size="sm"
            />
            <CopyButton
              text={singleNormalizedJson}
              label="Copy JSON"
              copiedLabel="Copied JSON"
              size="sm"
            />
            <DownloadButton
              content={singleNormalizedJson}
              filename={`${singleBaseName}.json`}
              mimeType="application/json;charset=utf-8"
              label="Download .json"
              size="sm"
            />
          </div>
        ) : (
          <ActionButton
            variant="secondary"
            size="sm"
            onClick={handleSwapSides}
          >
            <ArrowLeftRight className="h-3.5 w-3.5" aria-hidden="true" />
            <span>Swap A ↔ B</span>
          </ActionButton>
        )}
      </div>

      {mode === "single" ? (
        <div className="space-y-5">
          <SnapshotSourceCard
            title="Snapshot Source"
            subtitle="Load a preset, drop a .json capture, or paste serixenv doctor --json output"
            slot={singleSlot}
            onLoadPreset={(preset, label) =>
              loadPresetToSlot(setSingleSlot, preset, label)
            }
            onRawChange={(raw) => applyRawToSlot(setSingleSlot, raw)}
            onToggleEditor={() => toggleEditor(setSingleSlot)}
            onFileLoaded={(content, filename) =>
              applyRawToSlot(setSingleSlot, content, `File: ${filename}`)
            }
            onFileError={(msg) => setSlotFileError(setSingleSlot, msg)}
            onFormatJson={() => formatSlotJson(setSingleSlot)}
            onResetRaw={() => resetSlotRaw(setSingleSlot)}
          />

          <SnapshotView snapshot={singleSlot.snapshot} />
        </div>
      ) : (
        <div className="space-y-5">
          {/* Two Source Cards */}
          <div className="grid gap-4 lg:grid-cols-2">
            <SnapshotSourceCard
              title="Before (Machine A)"
              subtitle="Baseline reference snapshot"
              slot={beforeSlot}
              onLoadPreset={(preset, label) =>
                loadPresetToSlot(setBeforeSlot, preset, label)
              }
              onRawChange={(raw) => applyRawToSlot(setBeforeSlot, raw)}
              onToggleEditor={() => toggleEditor(setBeforeSlot)}
              onFileLoaded={(content, filename) =>
                applyRawToSlot(setBeforeSlot, content, `File: ${filename}`)
              }
              onFileError={(msg) => setSlotFileError(setBeforeSlot, msg)}
              onFormatJson={() => formatSlotJson(setBeforeSlot)}
              onResetRaw={() => resetSlotRaw(setBeforeSlot)}
            />

            <SnapshotSourceCard
              title="After (Machine B)"
              subtitle="Target snapshot to compare against baseline"
              slot={afterSlot}
              onLoadPreset={(preset, label) =>
                loadPresetToSlot(setAfterSlot, preset, label)
              }
              onRawChange={(raw) => applyRawToSlot(setAfterSlot, raw)}
              onToggleEditor={() => toggleEditor(setAfterSlot)}
              onFileLoaded={(content, filename) =>
                applyRawToSlot(setAfterSlot, content, `File: ${filename}`)
              }
              onFileError={(msg) => setSlotFileError(setAfterSlot, msg)}
              onFormatJson={() => formatSlotJson(setAfterSlot)}
              onResetRaw={() => resetSlotRaw(setAfterSlot)}
            />
          </div>

          {/* Live Drift Summary */}
          <Pane>
            <PaneHeader
              title="Drift Summary"
              subtitle={`${beforeSlot.snapshot.system.os_name} → ${afterSlot.snapshot.system.os_name}`}
              meta={
                <>
                  <MonoBadge tone={diff.os_changed ? "warn" : "ok"}>
                    {diff.os_changed ? "OS CHANGED" : "OS SAME"}
                  </MonoBadge>
                  <MonoBadge tone={diff.kernel_changed ? "info" : "ok"}>
                    {diff.kernel_changed ? "KERNEL CHANGED" : "KERNEL SAME"}
                  </MonoBadge>
                </>
              }
              actions={
                <MonoBadge tone="default" className="tabular-nums">
                  {diff.tool_drift.length} drift · {diff.unchanged_tools} unchanged
                </MonoBadge>
              }
            />
            <div className="space-y-4 p-4">
              <div className="grid grid-cols-2 gap-2.5 sm:grid-cols-4">
                <StatPill
                  label="Health Delta"
                  value={formatSignedNumber(diff.health_delta)}
                  hint={`${diff.before_health} → ${diff.after_health} / 100`}
                  tone={deltaTone(diff.health_delta, "ok", "err")}
                />
                <StatPill
                  label="Installed Tools Delta"
                  value={formatSignedNumber(diff.installed_delta)}
                  hint={`${beforeSlot.snapshot.summary.tools_installed} → ${afterSlot.snapshot.summary.tools_installed} installed`}
                  tone={deltaTone(diff.installed_delta, "ok", "warn")}
                />
                <StatPill
                  label="RAM Used Delta"
                  value={formatSignedNumber(diff.memory_delta_mb, " MB")}
                  hint={`${beforeSlot.snapshot.system.memory.used_mb} → ${afterSlot.snapshot.system.memory.used_mb} MB`}
                  tone={deltaTone(diff.memory_delta_mb, "warn", "ok")}
                />
                <StatPill
                  label="Disk Used Delta"
                  value={formatSignedNumber(diff.disk_delta_gb, " GB")}
                  hint={`${beforeSlot.snapshot.system.disk.used_gb.toFixed(1)} → ${afterSlot.snapshot.system.disk.used_gb.toFixed(1)} GB`}
                  tone={deltaTone(diff.disk_delta_gb, "warn", "ok")}
                />
              </div>

              {diff.os_changed || diff.kernel_changed ? (
                <div className="grid gap-2.5 rounded-md border border-border bg-bg p-3 text-xs sm:grid-cols-2">
                  <div>
                    <p className="font-mono text-[10px] uppercase tracking-wider text-ink-muted">
                      OS Comparison
                    </p>
                    <p className="mt-1 flex flex-wrap items-center gap-1.5 font-mono text-[11px] text-ink">
                      <span>{beforeSlot.snapshot.system.os_name}</span>
                      <ArrowRight
                        className="h-3 w-3 shrink-0 text-ink-muted"
                        aria-hidden="true"
                      />
                      <span
                        className={
                          diff.os_changed ? "font-semibold text-warn" : "text-ink"
                        }
                      >
                        {afterSlot.snapshot.system.os_name}
                      </span>
                    </p>
                  </div>
                  <div>
                    <p className="font-mono text-[10px] uppercase tracking-wider text-ink-muted">
                      Kernel Comparison
                    </p>
                    <p className="mt-1 flex flex-wrap items-center gap-1.5 break-all font-mono text-[11px] text-ink">
                      <span>{beforeSlot.snapshot.system.kernel}</span>
                      <ArrowRight
                        className="h-3 w-3 shrink-0 text-ink-muted"
                        aria-hidden="true"
                      />
                      <span
                        className={
                          diff.kernel_changed
                            ? "font-semibold text-info"
                            : "text-ink"
                        }
                      >
                        {afterSlot.snapshot.system.kernel}
                      </span>
                    </p>
                  </div>
                </div>
              ) : null}
            </div>
          </Pane>

          {/* Structured Tool Drift Table */}
          <Pane>
            <PaneHeader
              title="Tool Drift"
              subtitle="Added, removed, version-changed, and source-changed binaries"
              meta={
                <MonoBadge tone="default" className="tabular-nums">
                  {filteredDrift.length} / {diff.tool_drift.length}
                </MonoBadge>
              }
              actions={
                <SegmentedControl<DriftFilter>
                  ariaLabel="Filter tool drift"
                  value={driftFilter}
                  onChange={setDriftFilter}
                  options={[
                    { value: "all", label: "All", count: driftCounts.all },
                    { value: "added", label: "Added", count: driftCounts.added },
                    {
                      value: "removed",
                      label: "Removed",
                      count: driftCounts.removed,
                    },
                    {
                      value: "changed",
                      label: "Changed",
                      count: driftCounts.changed,
                    },
                    {
                      value: "source_changed",
                      label: "Source",
                      count: driftCounts.source_changed,
                    },
                  ]}
                />
              }
            />
            <div className="overflow-x-auto">
              <table className="w-full min-w-[640px] border-collapse text-left text-xs">
                <thead>
                  <tr className="border-b border-border bg-bg font-mono text-[10px] uppercase tracking-wider text-ink-muted">
                    <th className="px-4 py-2.5 font-medium">Tool</th>
                    <th className="px-4 py-2.5 font-medium">Category</th>
                    <th className="px-4 py-2.5 font-medium">Change</th>
                    <th className="px-4 py-2.5 font-medium">Version</th>
                    <th className="px-4 py-2.5 font-medium">Source</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-border">
                  {filteredDrift.length === 0 ? (
                    <tr>
                      <td
                        colSpan={5}
                        className="px-4 py-8 text-center font-mono text-xs text-ink-muted"
                      >
                        {diff.tool_drift.length === 0
                          ? "No tool drift detected between Machine A and Machine B."
                          : "No drift entries match the active filter."}
                      </td>
                    </tr>
                  ) : (
                    filteredDrift.map((item) => {
                      const beforeVer = item.before_version || "missing";
                      const afterVer = item.after_version || "missing";
                      const sourceChanged =
                        item.before_source !== item.after_source;
                      return (
                        <tr
                          key={item.name}
                          className="transition-colors hover:bg-surface-subtle/40"
                        >
                          <td className="px-4 py-2.5 font-mono font-semibold text-ink">
                            {item.name}
                          </td>
                          <td className="px-4 py-2.5 font-mono text-ink-secondary">
                            {item.category}
                          </td>
                          <td className="px-4 py-2.5">
                            <MonoBadge tone={driftKindTone(item.kind)}>
                              {driftKindLabel(item.kind)}
                            </MonoBadge>
                          </td>
                          <td className="px-4 py-2.5 font-mono tabular-nums text-ink">
                            <span className="inline-flex flex-wrap items-center gap-1.5">
                              <span className="text-ink-secondary">
                                {beforeVer}
                              </span>
                              <ArrowRight
                                className="h-3 w-3 shrink-0 text-ink-muted"
                                aria-hidden="true"
                              />
                              <span className="font-medium text-ink">
                                {afterVer}
                              </span>
                            </span>
                          </td>
                          <td className="px-4 py-2.5 font-mono text-[11px] text-ink-secondary">
                            {sourceChanged ? (
                              <span className="inline-flex flex-wrap items-center gap-1.5">
                                <span>{item.before_source}</span>
                                <ArrowRight
                                  className="h-3 w-3 shrink-0 text-ink-muted"
                                  aria-hidden="true"
                                />
                                <span className="font-medium text-ink">
                                  {item.after_source}
                                </span>
                              </span>
                            ) : (
                              <span>{item.after_source}</span>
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
        </div>
      )}
    </div>
  );
}
