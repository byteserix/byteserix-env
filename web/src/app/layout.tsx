import type { Metadata, Viewport } from "next";
import { IBM_Plex_Sans, JetBrains_Mono, Space_Grotesk } from "next/font/google";
import {
  THEME_INIT_SCRIPT,
  ThemeProvider,
} from "@/components/providers/ThemeProvider";
import { Topbar } from "@/components/layout/Topbar";
import { SuiteFooter } from "@/components/layout/SuiteFooter";
import "./globals.css";

export const viewport: Viewport = {
  themeColor: [
    { media: "(prefers-color-scheme: light)", color: "#F5F4F0" },
    { media: "(prefers-color-scheme: dark)", color: "#0E0F11" },
  ],
};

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
          <SuiteFooter
            appId="env"
            moduleLabel="serixenv/v1"
            repoUrl="https://github.com/byteserix/byteserix-env"
          />
        </ThemeProvider>
      </body>
    </html>
  );
}
