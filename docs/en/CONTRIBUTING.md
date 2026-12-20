# Contributing

> This document is machine-translated from the Chinese original. [中文](../../CONTRIBUTING.md)

## Feature Development

Large feature PRs are currently not accepted. Please open an Issue first if you have a request.

## Integrating with Seshat

[openapi.yaml](../api/openapi.yaml) and [design.md](../api/design.md) are intended for developers integrating with Seshat.

## Building

GitHub Release packages are built by GitHub Actions.  
Local builds require `go`, `rust`, `pnpm`, and `uv`.

```bash
pnpm install
uv run scripts/build.py server/desktop/sdev/dev
```
