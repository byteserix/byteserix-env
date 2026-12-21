import type { Metadata } from "next";
import Link from "next/link";
import { IBM_Plex_Sans, JetBrains_Mono, Space_Grotesk } from "next/font/google";
import {
  THEME_INIT_SCRIPT,
  ThemeProvider,
} from "@/components/providers/ThemeProvider";
import { Topbar } from "@/components/layout/Topbar";
import "./globals.css";

const spaceGrotesk = Space_Grotesk({
  subsets: ["latin"],
  variable: "--font-space-grotesk",
  display: "swap",
});

const ibmPlexSans = IBM_Plex_Sans({
  subsets: ["latin"],
  weight: ["400", "500", "600", "700"],
  variable: "--font-ibm-plex-sans",
  display: "swap",
});

const jetbrainsMono = JetBrains_Mono({
  subsets: ["latin"],
  weight: ["400", "500", "600"],
  variable: "--font-jetbrains-mono",
  display: "swap",
});

export const metadata: Metadata = {
  title: {
    default: "ByteSerix Env — WSL & Fedora Environment Manager",
    template: "%s · ByteSerix",
  },
  description:
    "Zero-dependency Go CLI/TUI for WSL2 & Fedora developer environments with a local-first JSON snapshot and drift inspector.",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html
      lang="en"
      suppressHydrationWarning
      className={`${spaceGrotesk.variable} ${ibmPlexSans.variable} ${jetbrainsMono.variable}`}
    >
      <head>
        <script dangerouslySetInnerHTML={{ __html: THEME_INIT_SCRIPT }} />
      </head>
      <body className="flex min-h-screen flex-col bg-bg font-sans text-ink antialiased">
        <ThemeProvider>
          <Topbar />
          <main className="flex-1">{children}</main>
          <footer className="border-t border-border bg-surface">
            <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-3 px-4 py-4 text-xs text-ink-secondary sm:px-6">
              <div className="flex flex-wrap items-center gap-2 font-mono">
                <span className="font-semibold text-ink">BYTESERIX ENV</span>
                <span className="text-ink-muted">·</span>
                <span>schema: serixenv/v1</span>
                <span className="text-ink-muted">·</span>
                <span>Local-first, zero telemetry</span>
              </div>
              <div className="flex flex-wrap items-center gap-4">
                <Link href="/" className="hover:text-ink">
                  Showcase
                </Link>
                <Link href="/inspector" className="hover:text-ink">
                  Inspector
                </Link>
                <Link href="/docs" className="hover:text-ink">
                  CLI Docs
                </Link>
                <a
                  href="https://github.com/byteserix/byteserix-env"
                  target="_blank"
                  rel="noreferrer"
                  className="hover:text-ink"
                >
                  GitHub
                </a>
                <a
                  href="https://byteserix-hub.vercel.app"
                  target="_blank"
                  rel="noreferrer"
                  className="hover:text-ink"
                >
                  Hub
                </a>
                <a
                  href="https://byteserix-roadmap.vercel.app"
                  target="_blank"
                  rel="noreferrer"
                  className="hover:text-ink"
                >
                  Roadmap
                </a>
              </div>
            </div>
          </footer>
        </ThemeProvider>
      </body>
    </html>
  );
}
