import { describe, it, expect, vi } from "vitest";
import { render, screen } from "@testing-library/react";

vi.mock("next/navigation", () => ({ usePathname: () => "/domains" }));

const { AppSidebar } = await import("@/components/AppSidebar");

describe("AppSidebar account footer", () => {
  it("renders the account menu it is given", () => {
    render(<AppSidebar account={<button>Account menu</button>} />);
    expect(screen.getByRole("button", { name: "Account menu" })).toBeInTheDocument();
  });

  it("shows the email once when the account has no name", () => {
    const email = "you@example.com";
    render(<AppSidebar user={{ name: email, email }} />);
    expect(screen.getAllByText(email)).toHaveLength(1);
  });

  it("shows name and email when both exist", () => {
    render(<AppSidebar user={{ name: "Ada", email: "you@example.com" }} />);
    expect(screen.getByText("Ada")).toBeInTheDocument();
    expect(screen.getByText("you@example.com")).toBeInTheDocument();
  });
});
