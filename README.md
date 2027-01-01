<p align="center">
  <img src="https://raw.githubusercontent.com/Pi-in-Go/pig-rea/main/assets/card.webp" alt="pig-rea — PiG Piglet" width="100%">
</p>

<h1 align="center">pig-rea</h1>

<p align="center">
  REA (Reverse Engineer Anything) and a pinned Node.js runtime packaged as a fused PiG Piglet.
</p>

<p align="center">
  <a href="https://github.com/Pi-in-Go/pig-rea/actions/workflows/ci.yml"><img src="https://github.com/Pi-in-Go/pig-rea/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8" alt="Go: 1.26+">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue" alt="License: MIT"></a>
  <br>
  <a href="https://github.com/morluto/rea"><img src="https://img.shields.io/badge/Upstream-rea--agents%207.2.0-8A2BE2" alt="Upstream: rea-agents 7.2.0"></a>
  <a href="https://pi-in-go.dev"><img src="https://img.shields.io/badge/PiG-pi--in--go.dev-25c99b" alt="PiG: pi-in-go.dev"></a>
</p>

---

`pig-rea` packages [REA (Reverse Engineer Anything)](https://github.com/morluto/rea) (`rea-agents` `7.2.0`, MIT) with a pinned Node.js runtime inside a single fused [PiG](https://github.com/Pi-in-Go/PiG) binary, plus a live investigation dashboard and sealed variant.

## Build and run

Requires Go 1.26+, a matching `pig` binary, and Node.js 24+ (if embedding the REA payload).

```sh
# Optional: embed the pinned rea-agents + Node payload for your host target
node components/rea/scripts/payload.mjs

# Stage the local package under the Piglet anchor
mkdir -p dist/staged/piglets/pig-rea/packages dist/staged/piglets/pig-rea-sealed
cp -R piglets/pig-rea/. dist/staged/piglets/pig-rea/
cp -R components/rea dist/staged/piglets/pig-rea/packages/rea
sed 's|local:\.\./\.\./components/rea|local:./packages/rea|g' \
  piglets/pig-rea/piglet.yaml > dist/staged/piglets/pig-rea/piglet.yaml
cp -R piglets/pig-rea-sealed/. dist/staged/piglets/pig-rea-sealed/

pig piglet validate dist/staged/piglets/pig-rea/piglet.yaml
pig piglet validate dist/staged/piglets/pig-rea-sealed/piglet.yaml

pig piglet build dist/staged/piglets/pig-rea/piglet.yaml --format binary --out ./pig-rea
pig piglet build dist/staged/piglets/pig-rea-sealed/piglet.yaml --format binary --out ./pig-rea-sealed
./pig-rea
```

## What is included

| Path | Role |
| --- | --- |
| `components/rea` | Go extensions `rea` (payload unpack, MCP registration, `/rea-runtime`) and `rea-dashboard` (`/rea` overlay, investigation widget), plus REA skills and payload builder |
| `piglets/pig-rea` | Open fused Piglet manifest allowing overlays at launch, plus terminal/Tern frontend, `PARITY.md`, and `proof/` |
| `piglets/pig-rea-sealed` | Closed (`build.closed: true`) variant refusing overlays, `-e`, `mcp.json`, and installs |

## Test

```sh
go -C components/rea/extensions/rea test -count=1 ./...
go -C components/rea/extensions/rea-dashboard test -count=1 ./...
go -C piglets/pig-rea/frontend test -count=1 ./...
```

## Upstream and license

Licensed under [MIT](LICENSE). Upstream notices and third-party licenses are in [`components/rea/CREDITS.md`](components/rea/CREDITS.md), [`components/rea/provenance.json`](components/rea/provenance.json), and `components/rea/licenses/`.
