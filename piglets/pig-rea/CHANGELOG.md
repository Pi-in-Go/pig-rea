# Changelog

## [0.1.0]

### Added
- Retrofit with pig-porter v4.0 instrumentation (`portmap.json`, `inventory.json`, proof suite, and `PARITY.md`) and context-aware cancellation.
- Upgraded embedded upstream `rea-agents` from 6.8.0 to 7.0.0 (274 tools) and surfaced compact-answer and evidence-paging metadata on REA tool cards.
- Fused `rea` payload unpacker/MCP registration extension (`/rea-runtime status|verify|gc`), `rea-dashboard` UI (header, live investigation widget, `/rea` overlay, `Option+R` shortcut, compact tool cards), and bundled REA skills.
- Shared PiG core startup UX defaults (`quietStartup: header`, `startupNoticeStyle: framed`, `startupChangelogMode: summary`, modern slash-command menu).
