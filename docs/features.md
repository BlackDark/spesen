# Features

## Trips and allowances

- **German and foreign per-diem rates**: domestic meal allowances including meal deductions (8-hour threshold, arrival/departure days), official foreign rates for 2024–2027 (2027 provisional) from CSV datasets, and three-month limit handling.
- **Lodging and mileage**: actual hotel costs vs. allowances, hotel breakfast suggested as provided meal, and private-car mileage journeys.
- **Company-paid costs**: document company-paid expenses with zero reimbursement payout so trips remain complete.
- **Standalone outlays**: reimburse tools, software and other out-of-pocket purchases in the same claim as travel.

## Receipts and AI reading

- **Receipt inbox**: mobile camera capture, multipage PDFs and self-issued receipts (Eigenbeleg), with permanent receipt numbers, SHA-256 checksums and duplicate detection.
- **WebDAV folder import**: optional polling of a Nextcloud or NAS folder (e.g. from a scanner app) with connection tests and an import log.
- **LLM receipt reading**: optional extraction with Claude, Gemini or any OpenAI-compatible API (including local models) that pre-fills expenses for you to confirm.

## Claims, exports and audit trail

- **Flexible claim periods**: quarterly, monthly or custom claims with advances, blockers, warnings and payment tracking.
- **One readable PDF + ZIP**: summary, per-day calculation with rule IDs and rate sources, and all receipt pages in one PDF, a second PDF without receipt pages for accounting software such as DATEV, plus a ZIP with originals, CSV and JSON for the employer.
- **Immutable versions**: submitted claims are frozen; unlocking with a reason creates a new version while the previous PDF stays byte-identical.

## Operations and integrations

- **MCP agent access**: optional personal API tokens let Claude or another agent read trips, receipts and claims and upload receipts.
- **Phone and desktop**: German and English UI, dark theme by default (light and system selectable), usable from 360 px wide.
- **Self-hosted**: single container (amd64/arm64) with SQLite, local or S3 object storage, password or Pocket ID (OIDC) login, per-user isolation and audit trail. See [docs/OPERATIONS.md](OPERATIONS.md).
