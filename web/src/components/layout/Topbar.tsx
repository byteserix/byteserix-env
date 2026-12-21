"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { ExternalLink, Moon, ShieldCheck, Sun } from "lucide-react";
import { ByteSerixMark } from "@/components/brand/ByteSerixMark";
import { useTheme } from "@/components/providers/ThemeProvider";
import { MonoBadge } from "@/components/ui/Primitives";

const NAV_LINKS = [
  { href: "/", label: "Showcase" },
  { href: "/inspector", label: "Inspector" },
  { href: "/docs", label: "CLI Docs" },
] as const;

const EXTERNAL_LINKS = [
  { href: "https://byteserix-hub.vercel.app", label: "Hub" },
  { href: "https://byteserix-roadmap.vercel.app", label: "Roadmap" },
  { href: "https://github.com/byteserix/byteserix-env", label: "GitHub" },
] as const;

export function Topbar() {
  const pathname = usePathname();
  const { theme, mounted, toggleTheme } = useTheme();

  const isActive = (href: string): boolean => {
    if (href === "/") return pathname === "/";
    return pathname === href || pathname.startsWith(`${href}/`);
  };

  return (
    <header className="sticky top-0 z-40 border-b border-border bg-surface">
      <div className="mx-auto flex h-14 max-w-7xl items-center justify-between gap-4 px-4 sm:px-6">
        <div className="flex min-w-0 items-center gap-6">
          <Link
            href="/"
            className="flex shrink-0 items-center gap-2 text-ink transition-opacity hover:opacity-85"
          >
            <ByteSerixMark size={20} className="text-ink" />
            <span className="font-display text-sm font-semibold tracking-[0.06em]">
              BYTESERIX
            </span>
            <MonoBadge tone="accent">ENV</MonoBadge>
          </Link>

          <nav
            aria-label="Primary navigation"
            className="hidden items-center gap-1 md:flex"
          >
            {NAV_LINKS.map((item) => {
              const active = isActive(item.href);
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  aria-current={active ? "page" : undefined}
                  className={`relative rounded-md px-2.5 py-1.5 text-xs font-medium transition-colors ${
                    active
                      ? "bg-surface-subtle text-ink"
                      : "text-ink-secondary hover:bg-surface-subtle/60 hover:text-ink"
                  }`}
                >
                  {item.label}
                  {active ? (
                    <span
                      aria-hidden="true"
                      className="absolute inset-x-2 -bottom-[11px] h-[2px] bg-accent"
                    />
                  ) : null}
                </Link>
              );
            })}
          </nav>
        </div>

        <div className="flex items-center gap-2 sm:gap-3">
          <MonoBadge
            tone="ok"
            className="hidden lg:inline-flex"
            title="All snapshot parsing and diffing execute in browser memory."
          >
            <ShieldCheck className="h-3 w-3" aria-hidden="true" />
            <span>LOCAL · 0 KB SENT</span>
          </MonoBadge>

          <div className="hidden items-center gap-3 border-l border-border pl-3 sm:flex">
            {EXTERNAL_LINKS.map((item) => (
              <a
                key={item.href}
                href={item.href}
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-1 text-xs font-medium text-ink-secondary transition-colors hover:text-ink"
              >
                <span>{item.label}</span>
                <ExternalLink
                  className="h-3 w-3 text-ink-muted"
                  aria-hidden="true"
                />
              </a>
            ))}
          </div>

          <button
            type="button"
            onClick={toggleTheme}
            aria-label={
              mounted
                ? theme === "dark"
                  ? "Switch to light theme"
                  : "Switch to dark theme"
                : "Toggle color theme"
            }
            className="inline-flex h-8 w-8 items-center justify-center rounded-md border border-border bg-surface text-ink-secondary transition-colors hover:border-border-strong hover:bg-surface-subtle hover:text-ink cursor-pointer focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/50"
          >
            {mounted && theme === "dark" ? (
              <Sun className="h-4 w-4" aria-hidden="true" />
            ) : (
              <Moon className="h-4 w-4" aria-hidden="true" />
            )}
          </button>
        </div>
      </div>

      <nav
        aria-label="Mobile navigation"
        className="flex items-center gap-1 overflow-x-auto border-t border-border bg-bg px-4 py-1.5 md:hidden"
      >
        {NAV_LINKS.map((item) => {
          const active = isActive(item.href);
          return (
            <Link
              key={item.href}
              href={item.href}
              aria-current={active ? "page" : undefined}
              className={`shrink-0 rounded-md px-2.5 py-1 text-xs font-medium transition-colors ${
                active
                  ? "bg-surface text-ink border border-border"
                  : "text-ink-secondary hover:text-ink"
              }`}
            >
              {item.label}
            </Link>
          );
        })}
        <span className="mx-1 h-3 w-px shrink-0 bg-border sm:hidden" />
        {EXTERNAL_LINKS.map((item) => (
          <a
            key={item.href}
            href={item.href}
            target="_blank"
            rel="noreferrer"
            className="inline-flex shrink-0 items-center gap-1 px-2 py-1 text-xs text-ink-secondary hover:text-ink sm:hidden"
          >
            {item.label}
          </a>
        ))}
      </nav>
    </header>
  );
}
