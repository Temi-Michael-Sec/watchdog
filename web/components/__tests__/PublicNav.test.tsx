import { describe, it, expect } from "vitest";
import { render, screen } from "@testing-library/react";
import { PublicNav } from "@/components/public/PublicNav";

describe("PublicNav", () => {
  it("offers Sign in to a signed-out visitor", () => {
    render(<PublicNav signedIn={false} />);
    expect(screen.getByRole("link", { name: "Sign in" })).toHaveAttribute("href", "/signin");
    expect(screen.queryByRole("link", { name: "Dashboard" })).toBeNull();
  });

  // A signed-in visitor clicking "Sign in" is bounced straight back to the
  // page they were on, which reads as a broken button.
  it("offers the dashboard, not Sign in, to a signed-in visitor", () => {
    render(<PublicNav signedIn />);
    expect(screen.getByRole("link", { name: "Dashboard" })).toHaveAttribute("href", "/domains");
    expect(screen.queryByRole("link", { name: "Sign in" })).toBeNull();
  });
});
