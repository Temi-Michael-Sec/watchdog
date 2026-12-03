import { describe, it, expect } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HostnameList } from "@/components/HostnameList";

const hosts = Array.from({ length: 65 }, (_, i) => `h${String(i).padStart(2, "0")}.example.dev`);

describe("HostnameList", () => {
  it("pages hundreds of hostnames instead of showing them all", async () => {
    render(<HostnameList hostnames={hosts} pageSize={30} />);
    expect(screen.getAllByText(/^h\d+\.example\.dev$/)).toHaveLength(30);
    expect(screen.getByText("Showing 1–30 of 65")).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: "Page 3" }));
    expect(screen.getAllByText(/^h\d+\.example\.dev$/)).toHaveLength(5);
    expect(screen.getByText("h64.example.dev")).toBeInTheDocument();
  });

  it("has no pagination for a short list", () => {
    render(<HostnameList hostnames={hosts.slice(0, 5)} />);
    expect(screen.queryByRole("navigation")).toBeNull();
  });
});
