import { describe, it, expect } from "vitest";
import { render, screen } from "@testing-library/react";
import { CertificateLog } from "@/components/CertificateLog";
import type { CertificateLog as Log } from "@/lib/types";

const empty = (checked_at: string | null): Log => ({
  certificates: [],
  hostnames: [],
  checked_at,
});

describe("CertificateLog", () => {
  // The product's rule: unknown is said as unknown, with the reason. Before the
  // logs are read, "no other hostnames" would be a claim nobody verified.
  it("says 'not checked yet' instead of 'none' when the logs were never read", () => {
    render(<CertificateLog log={empty(null)} watched="gtbank.com" />);
    expect(screen.getByText("Not checked yet")).toBeInTheDocument();
    expect(screen.getByText(/unknown — not absent/)).toBeInTheDocument();
    expect(screen.queryByText(/No other hostnames/)).toBeNull();
    expect(screen.queryByText(/held no certificates/)).toBeNull();
  });

  it("reports an empty result as empty once the logs were read", () => {
    render(<CertificateLog log={empty(new Date().toISOString())} watched="gtbank.com" />);
    expect(screen.getByText(/No other hostnames appeared/)).toBeInTheDocument();
    expect(screen.getByText(/Logs last read/)).toBeInTheDocument();
    expect(screen.queryByText("Not checked yet")).toBeNull();
  });

  it("lists discovered hostnames other than the watched one", () => {
    render(
      <CertificateLog
        log={{
          certificates: [],
          hostnames: ["admin.gtbank.com", "api.gtbank.com", "gtbank.com"],
          checked_at: new Date().toISOString(),
        }}
        watched="gtbank.com"
      />
    );
    expect(screen.getByText("admin.gtbank.com")).toBeInTheDocument();
    expect(screen.getByText("api.gtbank.com")).toBeInTheDocument();
    expect(screen.getByText(/2 other hostnames/)).toBeInTheDocument();
  });
});
