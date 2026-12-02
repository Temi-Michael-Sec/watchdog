import { describe, it, expect } from "vitest";
import { render, screen } from "@testing-library/react";
import { Tag } from "@/components/ui/Tag";

describe("Tag", () => {
  it("renders its label", () => {
    render(<Tag scheme="positive">Healthy</Tag>);
    expect(screen.getByText("Healthy")).toBeInTheDocument();
  });

  it("applies a distinct class per scheme so colour carries meaning", () => {
    const { container: ok } = render(<Tag scheme="positive">A</Tag>);
    const { container: bad } = render(<Tag scheme="danger">B</Tag>);
    expect(ok.firstChild).not.toBeNull();
    expect((ok.firstChild as HTMLElement).className).not.toBe(
      (bad.firstChild as HTMLElement).className
    );
  });
});
