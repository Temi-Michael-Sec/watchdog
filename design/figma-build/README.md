# Figma build — staged scripts

The design is being assembled in
[Bella Designs](https://www.figma.com/design/TFaM0Jh81177qWjKUO6LBa/Bella-Designs)
on top of Figma's **Simple Design System**, which the file already subscribes to.

Work stopped partway because the Figma account hit the **Starter-plan MCP tool
call limit**. These three scripts are the remaining work, batched into as few
calls as possible — the limit counts calls, not the size of each one.

## Already in the file

| Node | ID | State |
| --- | --- | --- |
| `1 · Sign in` | `2008:58` | empty frame |
| `2 · Dashboard` | `2008:59` | empty frame |
| `3 · Add domain` | `2008:60` | empty frame |
| `4 · Domain detail` | `2008:61` | empty frame |
| `5 · Settings` | `2008:62` | empty frame |
| `App Sidebar` | `2009:82` | built |
| `Stat Tile` | `2012:139` | built |
| `Domain Row` | `2012:143` | built |

Three defects are outstanding and are fixed by `01-dashboard.js`, which runs
first for that reason:

1. All five frames still carry the in-progress shimmer (`placeholder = true`).
2. `Domain Row` tags show a remove "×" that should be off.
3. Sidebar nav labels are centred instead of left-aligned.

## Running them

Each file is the `code` argument to one `use_figma` call against file key
`TFaM0Jh81177qWjKUO6LBa`. Run in order — `01` clears the defects and
`03` creates two components the same script then instances.

| Script | Builds | Calls |
| --- | --- | --- |
| `01-dashboard.js` | pending fixes + Dashboard | 1 |
| `02-signin-add-domain.js` | Sign in, Add domain | 1 |
| `03-detail-settings.js` | Metric Card + Header Check Row components, Domain detail, Settings | 1 |

Each ends with `screenshot()` calls so the result can be checked without
spending an extra call, and returns the created node IDs.

## Content

The dashboard and detail screens use **real output from `go run ./cmd/watchdog`**,
not lorem ipsum — including gtbank.com genuinely sitting 22 days from expiry and
google.com genuinely scoring F on headers. If those numbers drift before the
scripts run, re-run the CLI and update the `rows` array in `01-dashboard.js`.
