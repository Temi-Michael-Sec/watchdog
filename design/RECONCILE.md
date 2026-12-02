# Applying the Figma design to the app

The app was built before the Figma design was finished, deliberately. This is
the checklist for closing the loop when the Figma file is complete.

## Why this is cheap

The app never hardcodes a colour, radius or font. Every screen composes
components, and every component references a token from the `@theme` block in
[`web/app/globals.css`](../web/app/globals.css). Each token carries a comment
naming the Simple Design System variable it stands for.

Component names were chosen to match the Figma layer names one-for-one:

| Figma | Code |
| --- | --- |
| SDS `Button` | `components/ui/Button.tsx` |
| SDS `Tag` | `components/ui/Tag.tsx` |
| SDS `Input Field` | `components/ui/InputField.tsx` |
| SDS `Switch Field` | `components/ui/SwitchField.tsx` |
| SDS `Navigation Button` | `components/ui/NavButton.tsx` |
| `App Sidebar` | `components/AppSidebar.tsx` |
| `Stat Tile` | `components/StatTile.tsx` |
| `Domain Row` | `components/DomainRow.tsx` |
| `Metric Card` | `components/MetricCard.tsx` |
| `Header Check Row` | `components/HeaderCheckRow.tsx` |

## Steps

1. **Finish the Figma file** by running the three scripts in
   [`figma-build/`](figma-build/README.md). Needs 3 MCP tool calls.

2. **Pull the real token values.** Call `get_variable_defs` on a finished
   screen node to get resolved hex values for every bound variable, then
   replace the values — not the names — in the `@theme` block.

3. **Diff the components.** Screenshot each Figma screen and compare against
   the running app at the same 1440px width. Expect differences in padding and
   type scale, since the code used judgement where the design did not exist
   yet. Fix in the component, never in the screen.

4. **Consider Code Connect.** Once the components line up,
   `add_code_connect_map` ties each Figma component to its `.tsx` file so the
   mapping survives. That tool is exempt from the MCP rate limit.

## What must not drift

The hardcoded rows in `figma-build/01-dashboard.js` came from a real run of the
Go scanner. The app no longer ships any sample data, so nothing keeps the two in
step automatically — regenerate the numbers with `go run ./cmd/watchdog -json`
if the design starts telling a different story from the app.

Note the header rubric moved to version 2 (the HTTP→HTTPS redirect check), so
the grades baked into those scripts are from version 1 and will not match a
fresh scan.
