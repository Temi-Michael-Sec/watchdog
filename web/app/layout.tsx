import type { Metadata } from "next";
import type { ReactNode } from "react";
import { Geist_Mono } from "next/font/google";
import { authConfigured } from "@/lib/clerk";
import "./globals.css";

const geistMono = Geist_Mono({ variable: "--font-geist-mono", subsets: ["latin"] });

export const metadata: Metadata = {
  title: "Watchdog — certificate and domain monitoring",
  description:
    "Certificates, domain registration and security headers for every site you run, on one page.",
};

export default async function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en" className={`${geistMono.variable} h-full antialiased`}>
      <body className="min-h-full font-sans">
        <AuthProvider>{children}</AuthProvider>
      </body>
    </html>
  );
}

// Wrap in ClerkProvider only when configured; otherwise render as-is so a build
// or a dev run without keys is unaffected.
async function AuthProvider({ children }: { children: ReactNode }) {
  if (!authConfigured) return <>{children}</>;
  const { ClerkProvider } = await import("@clerk/nextjs");
  return <ClerkProvider>{children}</ClerkProvider>;
}
