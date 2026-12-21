"use client";

import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type ButtonHTMLAttributes,
  type ReactNode,
} from "react";
import { Check, Copy, Download } from "lucide-react";

function cn(...parts: Array<string | false | null | undefined>): string {
  return parts.filter(Boolean).join(" ");
}

export type BadgeTone =
  | "default"
  | "accent"
  | "ok"
  | "warn"
  | "err"
  | "info"
  | "muted";

const BADGE_TONE_CLASSES: Record<BadgeTone, string> = {
  default: "border-border bg-surface-subtle text-ink-secondary",
  accent: "border-accent/40 bg-accent-soft text-accent",
  ok: "border-ok/35 bg-ok/10 text-ok",
  warn: "border-warn/35 bg-warn/10 text-warn",
  err: "border-err/35 bg-err/10 text-err",
  info: "border-info/35 bg-info/10 text-info",
  muted: "border-border bg-bg text-ink-muted",
};

export interface PaneProps {
  children: ReactNode;
  className?: string;
}

export function Pane({ children, className }: PaneProps) {
  return (
    <section
      className={cn(
        "rounded-lg border border-border bg-surface overflow-hidden",
        className
      )}
    >
      {children}
    </section>
  );
}

export interface PaneHeaderProps {
  title: string;
  subtitle?: string;
  meta?: ReactNode;
  actions?: ReactNode;
  className?: string;
}

export function PaneHeader({
  title,
  subtitle,
  meta,
  actions,
  className,
}: PaneHeaderProps) {
  return (
    <header
      className={cn(
        "flex flex-wrap items-center justify-between gap-3 border-b border-border bg-surface-subtle/50 px-4 py-3",
        className
      )}
    >
      <div className="min-w-0">
        <div className="flex flex-wrap items-center gap-2">
          <h2 className="font-display text-sm font-semibold tracking-tight text-ink">
            {title}
          </h2>
          {meta}
        </div>
        {subtitle ? (
          <p className="mt-0.5 text-xs text-ink-secondary">{subtitle}</p>
        ) : null}
      </div>
      {actions ? (
        <div className="flex flex-wrap items-center gap-2">{actions}</div>
      ) : null}
    </header>
  );
}

export interface ActionButtonProps
  extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: "primary" | "secondary" | "ghost" | "danger";
  size?: "sm" | "md";
}

const BUTTON_VARIANT_CLASSES: Record<
  NonNullable<ActionButtonProps["variant"]>,
  string
> = {
  primary:
    "border border-accent bg-accent text-white hover:border-accent-hover hover:bg-accent-hover",
  secondary:
    "border border-border bg-surface text-ink hover:border-border-strong hover:bg-surface-subtle",
  ghost:
    "border border-transparent bg-transparent text-ink-secondary hover:bg-surface-subtle hover:text-ink",
  danger: "border border-err/40 bg-err/10 text-err hover:bg-err/15",
};

const BUTTON_SIZE_CLASSES: Record<
  NonNullable<ActionButtonProps["size"]>,
  string
> = {
  sm: "h-7 px-2.5 text-xs gap-1.5",
  md: "h-9 px-3.5 text-sm gap-2",
};

export function ActionButton({
  variant = "secondary",
  size = "sm",
  type = "button",
  className,
  children,
  ...props
}: ActionButtonProps) {
  return (
    <button
      type={type}
      className={cn(
        "inline-flex items-center justify-center rounded-md font-medium transition-colors cursor-pointer disabled:cursor-not-allowed disabled:opacity-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/50",
        BUTTON_VARIANT_CLASSES[variant],
        BUTTON_SIZE_CLASSES[size],
        className
      )}
      {...props}
    >
      {children}
    </button>
  );
}

export interface CopyButtonProps {
  text: string;
  label?: string;
  copiedLabel?: string;
  size?: "sm" | "md";
  variant?: "secondary" | "ghost";
  className?: string;
}

export function CopyButton({
  text,
  label = "Copy",
  copiedLabel = "Copied",
  size = "sm",
  variant = "secondary",
  className,
}: CopyButtonProps) {
  const [copied, setCopied] = useState(false);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    return () => {
      if (timerRef.current) clearTimeout(timerRef.current);
    };
  }, []);

  const handleCopy = useCallback(async () => {
    try {
      await navigator.clipboard.writeText(text);
      setCopied(true);
      if (timerRef.current) clearTimeout(timerRef.current);
      timerRef.current = setTimeout(() => setCopied(false), 1600);
    } catch {
      // Clipboard API unavailable in restricted contexts.
    }
  }, [text]);

  return (
    <ActionButton
      variant={variant}
      size={size}
      onClick={handleCopy}
      aria-label={copied ? copiedLabel : label}
      className={cn("font-mono", className)}
    >
      {copied ? (
        <Check className="h-3.5 w-3.5 text-ok" aria-hidden="true" />
      ) : (
        <Copy className="h-3.5 w-3.5" aria-hidden="true" />
      )}
      <span>{copied ? copiedLabel : label}</span>
    </ActionButton>
  );
}

export interface DownloadButtonProps {
  content: string;
  filename: string;
  mimeType?: string;
  label?: string;
  size?: "sm" | "md";
  variant?: "primary" | "secondary" | "ghost";
  className?: string;
}

export function DownloadButton({
  content,
  filename,
  mimeType = "text/plain;charset=utf-8",
  label = "Download",
  size = "sm",
  variant = "secondary",
  className,
}: DownloadButtonProps) {
  const handleDownload = useCallback(() => {
    const blob = new Blob([content], { type: mimeType });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = filename;
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
  }, [content, filename, mimeType]);

  return (
    <ActionButton
      variant={variant}
      size={size}
      onClick={handleDownload}
      className={cn("font-mono", className)}
    >
      <Download className="h-3.5 w-3.5" aria-hidden="true" />
      <span>{label}</span>
    </ActionButton>
  );
}

export interface SegmentedOption<T extends string> {
  value: T;
  label: string;
  count?: number;
}

export interface SegmentedControlProps<T extends string> {
  options: Array<SegmentedOption<T>>;
  value: T;
  onChange: (value: T) => void;
  ariaLabel?: string;
  className?: string;
}

export function SegmentedControl<T extends string>({
  options,
  value,
  onChange,
  ariaLabel = "Filter options",
  className,
}: SegmentedControlProps<T>) {
  return (
    <div
      role="radiogroup"
      aria-label={ariaLabel}
      className={cn(
        "inline-flex flex-wrap items-center gap-0.5 rounded-md border border-border bg-bg p-0.5",
        className
      )}
    >
      {options.map((opt) => {
        const active = opt.value === value;
        return (
          <button
            key={opt.value}
            type="button"
            role="radio"
            aria-checked={active}
            onClick={() => onChange(opt.value)}
            className={cn(
              "inline-flex items-center gap-1.5 rounded-[5px] px-2.5 py-1 text-xs font-medium transition-colors cursor-pointer focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/50",
              active
                ? "bg-surface text-ink border border-border"
                : "border border-transparent text-ink-secondary hover:text-ink"
            )}
          >
            <span>{opt.label}</span>
            {opt.count !== undefined ? (
              <span
                className={cn(
                  "font-mono text-[11px] tabular-nums",
                  active ? "text-accent" : "text-ink-muted"
                )}
              >
                {opt.count}
              </span>
            ) : null}
          </button>
        );
      })}
    </div>
  );
}

export interface MonoBadgeProps {
  children: ReactNode;
  tone?: BadgeTone;
  className?: string;
  title?: string;
}

export function MonoBadge({
  children,
  tone = "default",
  className,
  title,
}: MonoBadgeProps) {
  return (
    <span
      title={title}
      className={cn(
        "inline-flex items-center gap-1 whitespace-nowrap rounded border px-1.5 py-0.5 font-mono text-[10px] font-medium uppercase tracking-wide",
        BADGE_TONE_CLASSES[tone],
        className
      )}
    >
      {children}
    </span>
  );
}

export interface StatPillProps {
  label: string;
  value: string | number;
  hint?: string;
  tone?: BadgeTone;
  className?: string;
}

const STAT_VALUE_CLASSES: Record<BadgeTone, string> = {
  default: "text-ink",
  accent: "text-accent",
  ok: "text-ok",
  warn: "text-warn",
  err: "text-err",
  info: "text-info",
  muted: "text-ink-muted",
};

export function StatPill({
  label,
  value,
  hint,
  tone = "default",
  className,
}: StatPillProps) {
  return (
    <div
      className={cn(
        "flex flex-col gap-0.5 rounded-md border border-border bg-bg px-3 py-2",
        className
      )}
    >
      <span className="font-mono text-[10px] font-medium uppercase tracking-wider text-ink-muted">
        {label}
      </span>
      <span
        className={cn(
          "font-mono text-base font-semibold leading-tight tabular-nums",
          STAT_VALUE_CLASSES[tone]
        )}
      >
        {value}
      </span>
      {hint ? (
        <span className="text-[11px] text-ink-secondary">{hint}</span>
      ) : null}
    </div>
  );
}

export interface NoticeBannerProps {
  tone?: Exclude<BadgeTone, "default" | "muted">;
  title?: string;
  children: ReactNode;
  className?: string;
}

const NOTICE_CLASSES: Record<
  Exclude<BadgeTone, "default" | "muted">,
  string
> = {
  accent: "border-accent/40 bg-accent-soft text-ink",
  ok: "border-ok/35 bg-ok/10 text-ink",
  warn: "border-warn/35 bg-warn/10 text-ink",
  err: "border-err/35 bg-err/10 text-ink",
  info: "border-info/35 bg-info/10 text-ink",
};

const NOTICE_TITLE_CLASSES: Record<
  Exclude<BadgeTone, "default" | "muted">,
  string
> = {
  accent: "text-accent",
  ok: "text-ok",
  warn: "text-warn",
  err: "text-err",
  info: "text-info",
};

export function NoticeBanner({
  tone = "info",
  title,
  children,
  className,
}: NoticeBannerProps) {
  return (
    <div
      role="note"
      className={cn(
        "rounded-md border px-3.5 py-2.5 text-xs leading-relaxed",
        NOTICE_CLASSES[tone],
        className
      )}
    >
      {title ? (
        <p
          className={cn(
            "mb-0.5 font-mono text-[11px] font-semibold uppercase tracking-wide",
            NOTICE_TITLE_CLASSES[tone]
          )}
        >
          {title}
        </p>
      ) : null}
      <div className="text-ink-secondary">{children}</div>
    </div>
  );
}
