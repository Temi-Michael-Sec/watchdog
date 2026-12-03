import { describe, it, expect } from "vitest";
import { groupIssuances } from "@/lib/present";
import type { CtIssuance } from "@/lib/types";

const cert = (fp: string, names: string[], issued: string, issuer = "Let's Encrypt"): CtIssuance => ({
  fingerprint: fp,
  dns_names: names,
  issuer,
  not_before: issued,
  not_after: "",
  first_seen: "2026-12-03T18:00:00Z",
});

// Shaped like a real domain: a subdomain renewing, a CDN rotating its wildcard
// across two CAs, and two one-off certificates.
const reverseDev = [
  cert("m1", ["mcp.example.dev"], "2026-11-30T00:00:00Z"),
  cert("m2", ["mcp.example.dev"], "2026-11-28T00:00:00Z"),
  cert("w1", ["*.example.dev", "example.dev"], "2026-11-05T00:00:00Z", "Sectigo"),
  cert("w2", ["example.dev", "*.example.dev"], "2026-10-22T00:00:00Z"),
  cert("m3", ["mcp.example.dev"], "2026-10-01T00:00:00Z"),
  cert("p1", ["pay.example.dev", "www.pay.example.dev"], "2026-09-12T00:00:00Z", "GoDaddy"),
  cert("r1", ["example.dev"], "2026-07-17T00:00:00Z", "GoDaddy"),
];

describe("groupIssuances", () => {
  it("collapses renewals of the same names into one group", () => {
    const groups = groupIssuances(reverseDev);
    expect(groups.map((g) => g.key)).toEqual([
      "mcp.example.dev",
      "*.example.dev,example.dev",
      "pay.example.dev,www.pay.example.dev",
      "example.dev",
    ]);
  });

  it("keeps the newest certificate on top and the rest newest-first", () => {
    const mcp = groupIssuances(reverseDev)[0];
    expect(mcp.latest.fingerprint).toBe("m1");
    expect(mcp.earlier.map((c) => c.fingerprint)).toEqual(["m2", "m3"]);
  });

  // The same certificate set listed in a different order, or case, by another
  // CA or aggregator is still the same names.
  it("treats name order and case as irrelevant", () => {
    const groups = groupIssuances([
      cert("a", ["*.Example.dev", "example.dev"], "2026-11-05T00:00:00Z"),
      cert("b", ["example.dev", "*.example.dev"], "2026-10-22T00:00:00Z"),
    ]);
    expect(groups).toHaveLength(1);
    expect(groups[0].earlier).toHaveLength(1);
  });

  it("orders an undated certificate by when it was first seen", () => {
    const undated = { ...cert("u", ["new.example.dev"], ""), first_seen: "2026-12-01T00:00:00Z" };
    const groups = groupIssuances([cert("o", ["old.example.dev"], "2026-01-01T00:00:00Z"), undated]);
    expect(groups[0].key).toBe("new.example.dev");
  });

  it("returns nothing for no certificates", () => {
    expect(groupIssuances([])).toEqual([]);
  });
});
