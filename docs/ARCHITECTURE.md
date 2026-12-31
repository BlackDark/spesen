# Architecture

## Technology choices

Decided with the owner on 2026-10-19 (see [ADR 0001](adr/0001-go-huma-hey-api-stack.md) for why Go with Huma, [ADR 0010](adr/0010-orval-client.md) for the client generator). The application is called "Spesen": binary `spesen`, image `ghcr.io/blackdark/spesen`.

| Area | Choice |
| --- | --- |
| Backend | Go (version pinned in `go.mod`/`mise.toml`), standard-library `net/http` with **Huma v2** for typed operations, request validation and a generated OpenAPI 3.1 document (code first, no hand-written spec). Structured logging with `log/slog`. One authoritative calculation package (`internal/calc`) without network/database dependencies. |
| Persistence | SQLite in WAL mode with the cgo-free `modernc.org/sqlite` driver, foreign keys on, transactions for domain changes. Plain `database/sql` queries; migrations with **goose** embedded in the binary. No sqlc (one fewer generator for ~20 tables). |
| Authentication | Password (Argon2id via `alexedwards/argon2id`) and OIDC (Pocket ID; `zitadel/oidc` relying party with PKCE, state and nonce). Own server-side session table, `http.CrossOriginProtection` for CSRF. |
| Frontend | React SPA built with Vite: TanStack Router (file-based), TanStack Query, shadcn/ui (Base UI) copied into the repo, Tailwind CSS 4, lucide icons. Go embeds and serves the built SPA. |
| Agents | MCP with the official Go SDK (`modelcontextprotocol/go-sdk`) in `internal/mcpserver`: stateless streamable HTTP with JSON responses at `/mcp`, a small set of task-shaped tools that call `internal/app` ([ADR 0009](adr/0009-mcp-for-agents.md)). |
| API contract | Huma generates `openapi.json`; **Orval** (`web/orval.config.ts`) generates the TypeScript client, Zod schemas and TanStack Query options. Generated files are never edited; CI regenerates and fails on a diff. Structured error codes are translated in the UI. |
| Localization | Paraglide JS with `messages/{de,en}.json`; locale-aware amounts and dates. German is the default UI language. |
| PDF | Typst CLI as a subprocess with fixed local templates and bundled fonts. Typst embeds receipt images and PDF pages, so the claim PDF can append every receipt page. |
| Tooling | `mise.toml` pins Go, Node and pnpm 12 (also in `packageManager`). pnpm's one-day minimum release age stays on; `minimumReleaseAgeExclude` in `pnpm-workspace.yaml` lists versions taken in on purpose earlier. Biome, `tsc --noEmit`, Vitest, Playwright for the frontend; `gofmt`, `go vet`, `go test` for Go. |
| Dependency updates | Renovate with the owner's agent-presets template (`.github/renovate.json5`): weekly, grouped, patch/minor automerged after CI, majors by hand. Typst bumps are manual because the Dockerfile pins checksums. |
| Deployment | One multi-stage Dockerfile, nonroot runtime, linux/amd64 and linux/arm64, published to GHCR. Persistent data volume, read-only root filesystem, TLS at the reverse proxy. Docker Compose is the documented way to run it. |

Keep the backend build cgo-free. Typst is an additional runtime binary; "one application container" does not mean literally one executable.

## Authentication contract

- Passwords use Argon2id. Sessions use random tokens, HttpOnly cookies, SameSite policy, Secure in HTTPS deployments, expiry and server-side revocation. Protect unsafe browser requests against CSRF and bound login attempts. Setup requires an operator-supplied secret or one-time setup token; disable setup after an admin exists.
- OIDC must work with Pocket ID and conforming providers. Validate issuer, signature, audience, expiry, state and nonce; use Authorization Code with PKCE. Stable external identity is `(issuer, subject)`, not email. Disable automatic email-based linking by default. Allow explicit operator-authorized identity linking with an audit event.
- Configure allowed/admin group claims and mapping. Provision an OIDC user only when allowed. Reevaluate group-derived roles on login; distinguish them from local admin membership. Local deactivation takes precedence over all login modes. Protect the last active administrator from accidental removal.
- Trusted-proxy header login is deferred (owner decision 2026-10-19); Pocket ID is used through OIDC directly. Do not merge accounts because display names/emails happen to match. Logout must end local access and document the OIDC provider session behavior.
- Agents use per-user API tokens (prefix `spesen_`, 256 random bits, SHA-256 hash at rest) as bearer tokens at `/mcp` only. They never authenticate the cookie-based web API, so a leaked token cannot change profile, password or claims. OAuth for agents, which hosted clients such as claude.ai need, is an extension.
- Configure password and OIDC modes independently via environment variables with file-based secret alternatives. Invalid combinations fail at startup; at least one login mode must remain usable. Test each mode and the combination.

## Application scope

Use one UI shell; administrative functions can appear in the same navigation/settings. The initial owner uses the complete interface. Keep authorization and per-user data isolation even when functions are visible.

An expense has an employer and payer and may have a trip. Enforce a single selection path: a travel expense enters a claim through its trip, a standalone outlay enters directly. Snapshot/locking/export behavior covers both. Company-paid travel costs are informational; the reimbursement method determines which lodging amount, if any, is payable. Avoid separate duplicate expense stores for travel and non-travel purchases.

## Data and concurrency

Keep ownership explicit and enforce it server-side, including list filters and nested resource references. A normal user's missing/foreign object lookup should not reveal another user's object. Admin operational views reveal system/account state, not receipt content.

Use optimistic concurrency for editable records. The claim preview returns a revision hash of inputs and results; submission is refused when it changed, so warnings are acknowledged for exactly what was shown ([ADR 0002](adr/0002-single-connection-sqlite-transactional-submission.md)). Couple financial mutations and audit events in the same transaction. Keep rate provenance and claim snapshots independent of later edits to master data. Serialize the final daily-allocation check with submission so two requests cannot spend the same daily entitlement.

Persist submission work and recover it after restart. Files and SQLite do not share a transaction: stage files, verify checksums, commit their publication with the snapshot/version, and recover or clean up unpublished staging files. [ADR 0002](adr/0002-single-connection-sqlite-transactional-submission.md) records how. Broad background-job infrastructure is optional; durable submission behavior is required.

Use portable SQL where practical. Postgres support, dual-engine code generation, event sourcing and a generic repository framework are outside Core.

## Receipt storage and PDF default

Preserve uploaded JPEG/PNG/PDF bytes and SHA-256 under generated storage keys, in the data directory or in an S3-compatible bucket ([ADR 0007](adr/0007-s3-storage-as-alternative-to-the-volume.md)). Both stores pass the same contract tests and never replace an object. A browser camera capture produces an uploaded image; the application makes no promise to preserve a device's separate full-resolution camera file. Make this distinction clear to users. Originals may contain EXIF/GPS and must receive the same access protection as financial records. Previews are rendered without metadata. Images embedded in the claim PDF lose EXIF, GPS, XMP and comments without re-encoding; only the EXIF orientation stays, because the PDF renderer needs it. The evidence ZIP and receipt PDFs embedded in the claim keep their metadata.

Uploads are detected by content and then rendered by Typst; a file Typst cannot read is rejected, and the rendered PNG (without EXIF) is the preview; further PDF pages are rendered when the receipt is opened. Generate modest JPEG/PNG previews and, when needed, JPEG export derivatives. Defaults should favor legibility; no universal byte-size or SSIM threshold is specified. The original remains authoritative. Automatic corner detection, perspective correction, shadow removal, AVIF/WebP encoders and disposal of originals are outside Core.

Core PDF (Inter font, OFL, bundled): one document with employer/user identity, a key-facts box (document number, version, document date, service period, payee, IBAN, total, and with advances the amount payable or repayable; repeated in the PDF metadata), travel/outlay subtotals, totals and advances, trip overview, standalone outlays, daily calculation details, mileage, expenses/VAT/FX, warnings, source references and receipt numbers, followed by every receipt page (images and PDF pages) labelled with its receipt number. A summary PDF renders the same template without receipt pages (Typst input `variant=summary`); it is stored per version next to the full PDF. The ZIP additionally carries both PDFs and all referenced originals. Use versioned English JSON/CSV filenames and fields, UTF-8, ISO dates, currency codes and unambiguous decimal amounts. Document the CSV dialect. Expose payer, actual gross and reimbursable EUR amount separately, and distinguish trip-linked from standalone expenses. Provide clear receipt-to-expense references and a manifest for every payload file except the manifest itself.

Use temporary directories, subprocess deadlines and fixed templates; pass user content as data. Export requires no network access. Typst 0.15 was verified to embed PDF pages (2026-10-19); they keep their text layer, so text extraction of the claim PDF also reads the receipts; PDF/A remains an extension. The full PDF defaults to PDF 1.7 and switches to PDF 2.0 only when an embedded receipt requires it (at PDF 2.0 Typst writes document metadata to XMP only, not the PDF Info dictionary); the summary PDF always stays PDF 1.7. Content consistency is required; byte-identical fresh PDF generation across tool versions is not. Downloading an existing version returns its stored bytes.

## Security and operation

Validate type by file content, cap upload bytes/pixels/PDF pages, reject malformed inputs and protect previews/subprocesses against resource exhaustion. Baseline limits: 25 MiB per file, 40 megapixels per image, 50 PDF pages, configurable downward. Reject unsupported/encrypted PDFs with a recoverable explanation. Use safe generated paths and reject path traversal. Treat uploaded PDFs as untrusted content when serving or previewing them.

Keep secrets, receipt bodies and passwords out of logs. Serve a strict browser security policy. Do not cache authenticated API/file responses in a service worker. Stop cross-user access even when an attacker guesses a storage key.

Provide documented environment configuration, startup validation and an example without real secrets. Run with a read-only root filesystem, writable data volume and bounded temporary storage. Health endpoints reveal no secrets. Multi-arch builds must include usable Typst binaries on both targets; prefer native/cross builds without QEMU where compatible.

For Core backup, stop/quiesce writes or use a documented consistent snapshot procedure covering both SQLite and referenced files. Restore into a clean location and verify a known submitted claim and its checksums. A copy of a live SQLite main file alone is not a complete backup.

CI must check generation drift, formatting/types, backend and relevant frontend tests, critical E2E flows, migrations, both target builds and container startup. Production security scans are still to be added.
