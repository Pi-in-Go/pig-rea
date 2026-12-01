# pig-rea

The REA harness: [REA (Reverse Engineer Anything)](https://github.com/morluto/rea) (`rea-agents` `6.8.0`, MIT License) and a pinned Node.js runtime packaged as a single fused [PiG](https://github.com/MichaelKinsy/PiG) (`v0.9.0`) Piglet.

## What It Ships

- **`components/rea`** — Go extensions `rea` (unpacks the embedded `rea-agents` + pinned Node payload on first start, registers REA's MCP server, `/rea-runtime status|verify|gc`) and `rea-dashboard` (live investigation widget, `/rea` overlay, tool cards), plus REA's skills (`pigpen-reverse-engineer-anything`, `pigpen-derive-a-harness`, `pigpen-audit-app-traffic`) and payload builder (`scripts/payload.mjs`).
- **`piglets/pig-rea`** — Open fused Piglet manifest (`piglet.yaml`) that allows overlays at launch without a rebuild.
- **`piglets/pig-rea-sealed`** — Closed (`build.closed: true`) variant extending `pig-rea` that refuses overlays, `-e`, `mcp.json`, and installs for a fixed tool surface across machines.

## Build and Run

Requires PiG `v0.9.0` (`pig`), Go `1.26+`, and Node.js `24+` (if building the embedded REA payload):

```bash
# Optional: embed the pinned rea-agents + Node payload for your host target
# (Without this step, the binary builds and starts, reporting that it carries no REA payload.)
node components/rea/scripts/payload.mjs

# Stage the local package under the Piglet anchor
mkdir -p dist/staged/piglets/pig-rea/packages dist/staged/piglets/pig-rea-sealed
cp -R piglets/pig-rea/. dist/staged/piglets/pig-rea/
cp -R components/rea dist/staged/piglets/pig-rea/packages/rea
sed 's|local:\.\./\.\./components/rea|local:./packages/rea|g' \
  piglets/pig-rea/piglet.yaml > dist/staged/piglets/pig-rea/piglet.yaml
cp -R piglets/pig-rea-sealed/. dist/staged/piglets/pig-rea-sealed/

# Validate both Piglet manifests
pig piglet validate dist/staged/piglets/pig-rea/piglet.yaml
pig piglet validate dist/staged/piglets/pig-rea-sealed/piglet.yaml

# Build fused Piglet binaries for your host platform
pig piglet build dist/staged/piglets/pig-rea/piglet.yaml --format binary --out ./pig-rea
pig piglet build dist/staged/piglets/pig-rea-sealed/piglet.yaml --format binary --out ./pig-rea-sealed

# Run
./pig-rea
```

## Development & Verification

```bash
go -C components/rea/extensions/rea test -count=1 -race ./...
go -C components/rea/extensions/rea-dashboard test -count=1 -race ./...
```

## License & Attribution

- This repository is licensed under the [MIT License](LICENSE).
- Upstream attribution and third-party license notices are in `components/rea/CREDITS.md` and `components/rea/licenses/` (`rea-agents-LICENSE`, `node-LICENSE`, `klauspost-compress-LICENSE`).
