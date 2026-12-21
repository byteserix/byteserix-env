import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "ByteSerix Env",
  description: "WSL & Fedora dev environment manager and local snapshot inspector",
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
