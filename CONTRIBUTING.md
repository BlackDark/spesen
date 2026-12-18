# Contributing

Requires [mise](https://mise.jdx.dev) and Docker (for container builds and S3 tests). Repo conventions and CI presets: [agent-presets](https://github.com/BlackDark/agent-presets).

```bash
git clone https://github.com/BlackDark/spesen && cd spesen
mise install && pnpm --dir web install
mise run dev          # API on :8080; `pnpm --dir web dev` for UI on :5173
mise run check
```

Extra tasks:
- `pnpm --dir web exec playwright install chromium` (once, for browser tests)
- `mise run e2e` after UI changes
- `mise run test:s3` to run S3 storage tests against a temporary VersityGW container
- `mise run gen` after API changes (updates `web/openapi.json` and `web/src/api/gen`)
- `mise run screenshots` when a view shown in the README changes visibly (requires `cwebp`)

## Pull requests

- `mise run check` green before you push.
- Conventional Commits; one topic per PR.
- UI change visible in the README or `docs/`: `mise run screenshots` in the same PR.
