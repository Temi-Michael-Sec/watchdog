# Design tokens

The Figma file ([Bella Designs](https://www.figma.com/design/TFaM0Jh81177qWjKUO6LBa/Bella-Designs))
builds on Figma's **Simple Design System** rather than a hand-rolled token set.
SDS is open source at <https://github.com/figma/sds>, so these names have a
direct code counterpart when the Next.js frontend is built.

Nothing in the design hardcodes a hex value; every colour, space and radius
below is a bound variable.

## Colour — collection `Color`

| Token | Used for |
| --- | --- |
| `Background/Default/Default` | Page and card surface |
| `Background/Default/Secondary` | App canvas behind cards, sidebar |
| `Background/Default/Tertiary` | Table header, inset rows |
| `Background/Positive/Tertiary` | Healthy state fill |
| `Background/Warning/Tertiary` | Expiring-soon state fill |
| `Background/Danger/Tertiary` | Expired / unreachable state fill |
| `Background/Brand/Default` | Primary action |
| `Border/Default/Default` | Card and table borders |
| `Border/Default/Secondary` | Row dividers |
| `Text/Default/Default` | Body copy |
| `Text/Default/Secondary` | Labels, secondary metrics |
| `Text/Default/Tertiary` | Timestamps, hints |
| `Text/Positive/Default` | "ok" verdict |
| `Text/Warning/Default` | "expiring" verdict |
| `Text/Danger/Default` | "expired" / "mismatch" verdict |
| `Text/Brand/Default` | Links |

## Size — collection `Size`

`Space/050 … Space/2400`, `Radius/100`, `Radius/200`, `Radius/400`,
`Radius/Full`, `Stroke/Border`.

## Status mapping

The scanner's `Severity` maps one-to-one onto the SDS `Tag` component's
`Scheme` property, which is why no custom status palette was needed:

| `scanner.Severity` | Tag `Scheme` |
| --- | --- |
| `ok` | `Positive` |
| `warning` | `Warning` |
| `critical` | `Danger` |
| unknown registration expiry | `Neutral` |

`Neutral` is deliberate. An unknown RDAP result is not a warning — see the
README on why a guessed date is worse than a missing one.

## Typography

**Geist Mono throughout** — the app font, not just the figure font.

A monospaced UI suits an infrastructure tool: a domain looks identical wherever
it appears, columns of figures align by construction, and a transposed digit
stays visible. Inter is no longer loaded by the app at all.

In code the token is still named `--font-sans`, because that is the alias every
component already references. It resolves to Geist Mono.

The two families disagree on weight names — Geist Mono uses `SemiBold`, Inter
uses `Semi Bold`. The build scripts strip the space. Text inside Simple Design
System component instances stays in the library's own font; only text we author
is retyped.
