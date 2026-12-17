# pig-rea Parity & Core Adoption Gaps

## Upstream Interactive Reference
- **Upstream:** REA (`https://github.com/morluto/rea`, npm package `rea-agents` `7.1.0`, commit `57fb885602b99388366fd3a55d2c0dbf3ac12ac3`; recorded in `components/rea/CREDITS.md`, `components/rea/rea.lock.json`, and `piglets/pig-rea/PARITY.md`).
- **Interactive UI:** REA (`~/rea/scripts/rea.mjs`) is an MCP server (`--mcp` / `mcp`) and one-shot CLI (Incur command runner), not an interactive terminal chat harness. No standalone upstream interactive TUI exists. Therefore the interactive reference is **plain PiG** (`~/.local/bin/pig-0.9.0`).
- **Variants covered:** `pig-rea` (open) and `pig-rea-sealed` (`build.closed: true`, extends `pig-rea`).
- **Embedded REA payload:** `rea.lock.json` + `locks/rea-agents-7.1.0.package-lock.json` + `skills/pigpen-reverse-engineer-anything` + `rea-dashboard` (`doctor.go`) are refreshed to `rea-agents` `7.1.0` (`285` MCP tools, `6` prompts per `recordedCatalogDigests.js`). Held `#1`–`#3` / `#206` frontend overlay work (`piglets/pig-rea/frontend/`) remains untouched. Note: the visual parity captures below (`274` MCP tools) were recorded against the prior `7.0.0` fused payload before the `7.1.0` lockfile/metadata refresh; re-fusing `payload.mjs` + `pig piglet build` will update the runtime binary once `#1`–`#3` / `#206` unblocks.

## Surface Comparison (`pig-rea` & `pig-rea-sealed` vs plain PiG)

| Surface | Upstream (plain PiG) | Piglet (`pig-rea` / `pig-rea-sealed`) | Cause | Status |
| --- | --- | --- | --- | --- |
| Startup header & resource dump | PiG ASCII logo + version + shortcuts (rows 2-8) | `◆ REA 7.0.0 · 274 tools` (row 2), `Hopper ○  Ghidra ○  IDA ○  JADX ○  Kuna ○` (row 3), `✓ ready  ✗ failing  ○ not configured · /rea · alt+r` (row 4), first-run unpack notice (rows 7-8), `REA 7.0.0` status row 40 (cursor `0,35`); `[Skills]` and `[Extensions] builtin:piglet` suppressed by `quietStartup: header` | `rea` unpacks embedded payload & registers MCP server; `rea-dashboard` renders header + status; `quietStartup: header` removes resource dump | Fixed (verified) |
| Startup What's New (first run) | Silent | Silent (records `pig-rea` / `pig-rea-sealed` version `0.1.0` in `pigletChangelogVersions`) | `release.changelog: ./CHANGELOG.md` + `startupChangelogMode: summary` (inherited by `pig-rea-sealed`) | Fixed (verified) |
| Startup What's New (upgrade from `0.0.9`) | Shows PiG changelog | Framed `What's New` block below unpack notice: `pig-rea` shows `Updated to v0.1.0 · 4 changes in 1 release` / `4 added · Use /changelog for details.`; `pig-rea-sealed` shows `Updated to v0.1.0 · 3 changes in 1 release` / `3 added · Use /changelog for details.` | Per-manifest `release.changelog` + `startupNoticeStyle: framed` + `startupChangelogMode: summary` | Fixed (verified) |
| Slash menu (`/`) | Classic 5-row list (`→` marker, `(1/27)`, cursor `1,30`) | Modern 10-row list (`❯` marker, `█`/`│` scrollbar, cursor `1,25`, 33 commands including `/rea`, `/rea-runtime`, and 3 `skill:pigpen-*` entries) | Shared core `autocompleteStyle: modern` + `autocompleteMaxVisible: 10`; REA extensions & skills | Fixed (pending `CoreSlashMenu` re-record for `[t]`/icons) |
| Slash scroll (`/` + 3×Down) | Classic list scrolled to `thinking` `(4/27)` | Modern 10-row list scrolled to `thinking` with scrollbar | Shared core modern autocomplete | Fixed (intended) |
| Slash filter (`/rea`) | Matches `reload` only (cursor `4,35`) | Matches `rea`, `rea-runtime`, `reload`, `skill:pigpen-derive-a-harness`, `skill:pigpen-reverse-engineer-…` (cursor `4,30`) | REA extensions & bundled skills | Intended |
| File mention (`@not`) | `→ notes.txt` (cursor `4,35`) | `❯ notes.txt` (cursor `4,34` due to 1-row REA status bar) | Modern autocomplete marker `❯` + REA status row | Intended |
| Plain text (`hello world`) | Editor row at y=36 (cursor `11,36`) | Editor row at y=35 (cursor `11,35`) | 1-row REA status bar at row 40 | Intended |
| Shell mode (`!echo hi`) | Editor row at y=36 (cursor `8,36`) | Editor row at y=35 (cursor `8,35`) | 1-row REA status bar at row 40 | Intended |
| Help (`/hotkeys`) | Standard PiG hotkeys table | Adds `Extensions` table with `Option+R \| Open the REA dashboard` | `rea-dashboard` registers `Alt+R` / `Option+R` shortcut | Intended |
| REA overlay (`/rea` tabs) | Plain PiG has no `/rea` | All 4 tabs verified: `Investigation` (empty timeline prompt), `Targets` (empty targets prompt), `Providers` (`○ Hopper/Ghidra/IDA/JADX/Kuna not configured`, `r recheck`), `About` (`REA 7.0.0`, `rea-agents-7.0.0`, commit `fc6867c5…`, `Node 24.22.2`, `darwin/arm64`, `11753 · 285.6 MB`, `274 MCP tools`) | `rea-dashboard` overlay component | Verified |
| Model turns (`turn_rea_tool` + standard turns) | Standard PiG `bash`, `read`, `edit` tool cards | `turn_rea_tool` calls `mcp__rea__inspect_artifact` via codemode, returns structured REA error for plain text `notes.txt`, and renders live REA investigation widget row (`↳✗ inspect_artifact /private/tmp/fleet-parity/pig-rea/work/notes.txt 525ms`) above composer | Embedded REA MCP server + `rea-dashboard` live widget | Verified |

## Core Hooks Needed
None required for `pig-rea` or `pig-rea-sealed`. Note: `pig-rea-sealed` inherits `settings` cleanly via `extends`, while overriding `release.changelog` with its own `./CHANGELOG.md` so each variant displays its own release notes.
