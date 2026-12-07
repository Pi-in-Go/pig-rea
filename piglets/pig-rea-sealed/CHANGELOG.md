# Changelog

## [0.1.0]

### Added
- Sealed (`build.closed: true`) variant extending `pig-rea` that refuses overlays, `-e`, `mcp.json`, and installs, and strips sidecar extension runtimes for a fixed tool surface across machines.
- Upgraded embedded upstream `rea-agents` to 7.0.0 (274 tools) with compact-answer and evidence-paging tool-card metadata, plus pig-porter v4.0 instrumentation and context-aware cancellation.
- Shared PiG core startup UX defaults (`quietStartup: header`, `startupNoticeStyle: framed`, `startupChangelogMode: summary`, modern slash-command menu) inherited from `pig-rea`.
