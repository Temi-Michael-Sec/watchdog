import { describe, it, expect } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { CertificateGroups } from "@/components/CertificateGroups";
import { groupIssuances } from "@/lib/present";
import type { CtIssuance } from "@/lib/types";

const cert = (fp: string, names: string | string[], day: number): CtIssuance => ({
  fingerprint: fp,
  dns_names: Array.isArray(names) ? names : [names],
  issuer: "Let's Encrypt",
  not_before: new Date(Date.UTC(2026, 10, day)).toISOString(),
  not_after: "",
  first_seen: new Date().toISOString(),
});

const hostRows = () => screen.getAllByText(/^host\d+\.example\.dev$/);

describe("CertificateGroups", () => {
  it("shows one row per name set and hides earlier certificates until asked", async () => {
    const groups = groupIssuances([
      cert("m1", "mcp.example.dev", 30),
      cert("m2", "mcp.example.dev", 28),
      cert("m3", "mcp.example.dev", 1),
      cert("w1", "www.example.dev", 14),
    ]);
    render(<CertificateGroups groups={groups} />);

    expect(screen.getAllByText("mcp.example.dev")).toHaveLength(1);
    expect(screen.queryAllByText("earlier certificate")).toHaveLength(0);

    const toggle = screen.getByRole("button", { name: "Show 2 earlier certificates" });
    expect(toggle).toHaveAttribute("aria-expanded", "false");
    await userEvent.click(toggle);

    expect(screen.getAllByText("earlier certificate")).toHaveLength(2);
    expect(screen.getByRole("button", { name: "Hide 2 earlier certificates" })).toHaveAttribute(
      "aria-expanded",
      "true"
    );
  });

  it("offers no toggle for a certificate that was never renewed", () => {
    render(<CertificateGroups groups={groupIssuances([cert("w1", "www.example.dev", 14)])} />);
    expect(screen.queryByRole("button", { name: /earlier/ })).toBeNull();
  });

  // Numbered pages, not an ever-growing "show more": the table stays one
  // page tall however many certificates a domain has.
  it("shows one page at a time and moves between pages", async () => {
    const many = Array.from({ length: 23 }, (_, i) => cert(`c${i}`, `host${i}.example.dev`, i + 1));
    render(<CertificateGroups groups={groupIssuances(many)} pageSize={10} />);

    expect(hostRows()).toHaveLength(10);
    expect(screen.getByText("Showing 1–10 of 23")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Page 1" })).toHaveAttribute("aria-current", "page");

    await userEvent.click(screen.getByRole("button", { name: "Page 3" }));
    expect(hostRows()).toHaveLength(3);
    expect(screen.getByText("Showing 21–23 of 23")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Next page" })).toBeDisabled();

    await userEvent.click(screen.getByRole("button", { name: "Previous page" }));
    expect(hostRows()).toHaveLength(10);
    expect(screen.getByText("Showing 11–20 of 23")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /more \(/ })).toBeNull();
  });

  it("has no pagination when everything fits on one page", () => {
    render(<CertificateGroups groups={groupIssuances([cert("w1", "www.example.dev", 14)])} />);
    expect(screen.queryByRole("navigation")).toBeNull();
  });

  // One shared certificate can cover hundreds of names; as plain text it
  // swallows the table.
  it("folds a long name list behind '+N more names'", async () => {
    const names = Array.from({ length: 150 }, (_, i) => `svc${i}.example.dev`);
    render(<CertificateGroups groups={groupIssuances([cert("big", names, 4)])} />);

    expect(screen.queryByText(/svc149\.example\.dev/)).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "+147 more names" }));
    expect(screen.getByText(/svc149\.example\.dev/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Show fewer names" }));
    expect(screen.queryByText(/svc149\.example\.dev/)).toBeNull();
  });
});
