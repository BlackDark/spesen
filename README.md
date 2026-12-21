<div align="center">

# Spesen

**Self-hosted app for German business travel expenses (Reisekostenabrechnung) and out-of-pocket outlays.**<br>
Record trips, receipts and purchases on your phone, compute meal, lodging and mileage allowances, and export one clean PDF to your employer.

[![CI](https://github.com/BlackDark/spesen/actions/workflows/ci.yml/badge.svg)](https://github.com/BlackDark/spesen/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/BlackDark/spesen)](https://github.com/BlackDark/spesen/releases/latest)
[![License](https://img.shields.io/github/license/BlackDark/spesen)](LICENSE)

[Operations](docs/OPERATIONS.md) · [Features](docs/features.md) · [Calculation rules](docs/CALCULATION_RULES.md) · [Changelog](CHANGELOG.md)

<p>
<img src="docs/assets/hero.webp" alt="Spesen trip detail showing German travel expense allowances, lodging and receipt attachments" width="700">
<img src="docs/assets/mobile.webp" alt="Spesen mobile view on a phone screen" width="190">
</p>

</div>

## Why

Spreadsheets and paper forms get German per-diem rules wrong (8-hour threshold, arrival days, provided breakfasts, foreign rates) and lose receipts. Spesen applies the rules from official rate tables and keeps every receipt with the claim.

- **Exact allowances**: German meal allowances with meal deductions, foreign rates 2024–2027 (2027 provisional), lodging and mileage — every line cites its rule ID and rate source.
- **Receipts that stay original**: photo or PDF upload, visual check, permanent receipt numbers, SHA-256 checksums and duplicate detection.
- **One readable PDF + ZIP**: summary, per-day calculation and all receipt pages in one PDF, a PDF without receipt pages for DATEV and other accounting software, plus a ZIP with originals, CSV and JSON for payroll.
- **Corrections without losing history**: submitted claims are frozen; unlocking with a reason creates a new version while the old PDF stays byte-identical.

## Install

```bash
mkdir spesen && cd spesen
curl -O https://raw.githubusercontent.com/BlackDark/spesen/main/compose.yaml
mkdir secrets && openssl rand -hex 24 > secrets/setup_token
# edit SPESEN_BASE_URL in compose.yaml, then:
docker compose up -d
```

Open the URL, enter the setup token and create your account. Configuration, Pocket ID, backup/restore and rate import: [docs/OPERATIONS.md](docs/OPERATIONS.md).

## Features

### Travel and outlays

- **Domestic and foreign trips**: departure/return times, stops abroad, provided meals, lodging per night and private-car mileage.
- **Company-paid costs**: document company-paid items with zero payout; hotel breakfasts suggested as provided meals.
- **Standalone outlays**: include tools, software and other purchases in the same claim as travel.
- **Flexible claims**: quarterly, monthly or custom periods with advances, blockers, warnings and payment tracking.

### Receipts and integrations

- **Inbox and WebDAV**: phone camera capture, multipage PDFs, self-issued receipts (Eigenbeleg) and optional Nextcloud/NAS folder polling.
- **Optional AI reading**: Claude, Gemini or any OpenAI-compatible API pre-fills new expenses for you to confirm.
- **MCP agent access**: personal API tokens let Claude or another agent read trips, receipts and claims and upload receipts.
- **Self-hosted and mobile-first**: single container (amd64/arm64), SQLite, password or Pocket ID login, German and English UI from 360 px.

All features: [docs/features.md](docs/features.md).

## More

- [Operations and configuration](docs/OPERATIONS.md)
- [Calculation rules](docs/CALCULATION_RULES.md) with legal sources
- [Contributing](CONTRIBUTING.md): dev setup and `mise run check`. Issues and PRs are welcome.

---

<p align="center">
<a href="https://github.com/BlackDark/spesen/issues/new">Report a bug</a> · License: <a href="LICENSE">AGPL-3.0-only</a><br>
<sub>Not tax advice. Rates are provided as data with their sources; the employer decides on payroll tax treatment.</sub>
</p>
