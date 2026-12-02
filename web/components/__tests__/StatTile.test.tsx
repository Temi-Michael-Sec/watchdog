import { describe, it, expect } from "vitest";
import { render, screen } from "@testing-library/react";
import { StatTile } from "@/components/StatTile";

describe("StatTile", () => {
  it("renders the label, value and caption", () => {
    render(<StatTile label="DOMAINS MONITORED" value="12" caption="across 3 registrars" />);
    expect(screen.getByText("DOMAINS MONITORED")).toBeInTheDocument();
    expect(screen.getByText("12")).toBeInTheDocument();
    expect(screen.getByText("across 3 registrars")).toBeInTheDocument();
  });
});
