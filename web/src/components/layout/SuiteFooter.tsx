import { ByteSerixMark } from "@/components/brand/ByteSerixMark";

export type SuiteAppId = "hub" | "roadmap" | "env" | "api" | "focus";

const SUITE_LINKS: { id: SuiteAppId; label: string; href: string }[] = [
  { id: "hub", label: "Hub", href: "https://byteserix-hub.vercel.app" },
  { id: "roadmap", label: "Roadmap", href: "https://byteserix-roadmap.vercel.app" },
  { id: "env", label: "Env", href: "https://byteserix-env.vercel.app" },
  { id: "api", label: "API", href: "https://byteserix-api.vercel.app" },
  { id: "focus", label: "Focus", href: "https://byteserix-focus.vercel.app" },
];

export interface SuiteFooterProps {
  appId: SuiteAppId;
  moduleLabel: string;
  repoUrl: string;
}

export function SuiteFooter({ appId, moduleLabel, repoUrl }: SuiteFooterProps) {
  return (
    <footer className="border-t border-border bg-surface-subtle/40">
      <div className="mx-auto flex w-full max-w-[1440px] flex-col items-start justify-between gap-3 px-4 py-5 sm:flex-row sm:items-center sm:px-6 lg:px-8">
        <div className="flex flex-wrap items-center gap-2 font-mono text-[11px] tracking-[0.05em] text-ink-muted">
          <ByteSerixMark size={16} className="text-ink" />
          <span className="font-semibold uppercase tracking-[0.1em] text-ink">
            ByteSerix
          </span>
          <span className="text-border-strong">/</span>
          <span className="uppercase text-ink-secondary">{moduleLabel}</span>
          <span className="text-border-strong">·</span>
          <span className="tabular-nums uppercase">Local · 0 KB Sent</span>
          <span className="text-border-strong">·</span>
          <span>MIT</span>
        </div>

        <nav
          aria-label="ByteSerix Studio Suite"
          className="flex flex-wrap items-center gap-x-4 gap-y-1.5 font-mono text-[11px] uppercase tracking-[0.05em] text-ink-secondary"
        >
          {SUITE_LINKS.map((item) =>
            item.id === appId ? (
              <span
                key={item.id}
                aria-current="page"
                className="font-semibold text-accent"
              >
                {item.label}
              </span>
            ) : (
              <a
                key={item.id}
                href={item.href}
                target="_blank"
                rel="noopener noreferrer"
                className="transition-colors hover:text-ink"
              >
                {item.label}
              </a>
            ),
          )}
          <span className="text-border-strong" aria-hidden="true">
            |
          </span>
          <a
            href={repoUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="transition-colors hover:text-ink"
          >
            GitHub
          </a>
        </nav>
      </div>
    </footer>
  );
}
