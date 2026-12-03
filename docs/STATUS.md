# Implementation status

State of 2026-10-19. "Pass" means an automated test
exercises the scenario; "partial" names what is missing; "unverified" means implemented but not
exercised by a test. Scope reductions decided by the owner are in
[DECISIONS.md](DECISIONS.md#owner-decisions-2026-10-19).

## Acceptance coverage

| ID | State | Evidence / gap |
| --- | --- | --- |
| F01 first flow | **pass** | `internal/app` `TestF01FirstWorkingFlow` (service level, real SQLite and Typst) and `web/e2e/f01.spec.ts` (browser): 182.80 → unlock → 192.80, v1 PDF bytes unchanged. |
| F02 foreign lodging | pass (calculation) | `TestSharedFixtures/F02` = 510.00; company-paid allowance rejected. Not driven through the UI ([#43](https://github.com/BlackDark/spesen/issues/43)). |
| F03 outlay-only | pass (calculation) | `TestSharedFixtures/F03` = 80.00; outlay-only claims work in the UI (no dummy trip) but have no dedicated E2E test ([#43](https://github.com/BlackDark/spesen/issues/43)). |
| A01–A14 | pass | `internal/calc/calc_test.go`; A12 includes JPY (exponent 0) and actual debit; A14 missing year blocks. |
| A15 three-month limit | partial | Per-day exclusion with reason works (C11 exclusion). The screening warning needs work-location identity, which is not modelled yet. See [#39](https://github.com/BlackDark/spesen/issues/39). |
| A16 foreign itineraries | partial | Multi-stop rate location and return-from-abroad rule tested. Special flight/ship/date-line schedules (C09) are not implemented; they currently use the ordinary location logic instead of blocking. See [#40](https://github.com/BlackDark/spesen/issues/40). |
| A17 password login | pass | `internal/api` `TestA17…`: single-use setup token, rate limit, deactivation ends sessions, last admin protected, logout. |
| A18 OIDC | **pass** | `internal/api` `TestA18OIDC` against a mock provider (discovery, JWKS, RS256, PKCE check): refusal outside allowed groups, provisioning, admin group re-evaluated per login, explicit linking, forged nonce and foreign state rejected with a redirect to the login page. |
| A19 trusted proxy | deferred | Owner decision 2026-10-19. See [#94](https://github.com/BlackDark/spesen/issues/94). |
| A20 ownership | pass | `TestA20Ownership`: lists, details, writes, nested references, receipt files, exports and audit for another user and an admin. |
| A21 receipts | partial | Content-type detection, Typst-based validation and previews, SHA-256 duplicates per user, permanent numbers, camera capture at 360 px (`mobile.spec.ts`). `TestA21UploadLimits`: multipage PDF accepted with page count; size, page and pixel limits, encrypted and broken PDFs, truncated images and unsupported formats rejected without leaving files. Duplicate warning UI has no automated test. See [#43](https://github.com/BlackDark/spesen/issues/43). |
| A22 claim selection and export | **pass** | Suggestions by end date / expense date, advances by date, warnings acknowledgement, ZIP manifest and evidence checked, server-side locks. `TestA22ExportMatchesPreview`: snapshot totals (the PDF source) equal the preview, and the CSV extracts add up to meals, mileage, trip expenses, outlays, travel and payout. |
| A23 failure and concurrency | **pass** | Submission runs in one write transaction (number, files, version, frozen days). `TestA23FailedExportKeepsDraft`: a failing Typst leaves a draft without number, version, export or staging files, and the retry gets the first number. `TestA23StartupRemovesUnpublishedExports`: crash leftovers are swept, published exports stay valid. `TestA23ConcurrentSubmissions`: racing submissions pay a shared day once, get distinct numbers, and the same claim cannot be submitted twice (stale revision or not-draft). |
| A24 unlock/resubmit/paid | pass | F01 tests: same number, version 2, v1 bytes unchanged, paid/undo, unlock blocked while paid. |
| A25 daily cap across claims | **pass** | `TestFrozenAllocation` (calculation) and `TestA25DailyCapAcrossClaims` (two same-day trips in two claims pay the day once, also after unlock and resubmission). |
| A26 de/en, mobile, a11y | partial | German E2E on desktop and 360 px without horizontal scroll; English catalog complete but not E2E-tested; theme switch and form preservation implemented, keyboard navigation not systematically tested. See [#43](https://github.com/BlackDark/spesen/issues/43). |
| A27 operations | partial | Fresh migration, backup → restore → `spesen verify` (incl. tamper detection) tested. Multi-arch image build and read-only container start run in CI only (no Docker daemon in the authoring sandbox). No upgrade fixture yet (single migration). See [#43](https://github.com/BlackDark/spesen/issues/43). |
| A28 rate tables | partial | Inherited CSVs seeded with schema/year/key/number validation (`internal/rates` tests); CLI import of further years. Admin draft overrides (P17) not implemented. See [#41](https://github.com/BlackDark/spesen/issues/41). |
| A29 foreign lodging | pass (calculation) | See F02. |
| A30 tools/software | pass | F01 combined claim; F03 calculation; a second claim cannot reuse an outlay. |

## Open work

Open Core items, missing tests and unverified rules and data are tracked in GitHub issues: [#39](https://github.com/BlackDark/spesen/issues/39) (A15),
[#40](https://github.com/BlackDark/spesen/issues/40) (A16), [#41](https://github.com/BlackDark/spesen/issues/41) (A28), [#42](https://github.com/BlackDark/spesen/issues/42) (C17, C20/P08), [#43](https://github.com/BlackDark/spesen/issues/43) (test gaps), [#44](https://github.com/BlackDark/spesen/issues/44) (receipt previews and EXIF) and [#45](https://github.com/BlackDark/spesen/issues/45)
(rate audit and production readiness). Employer management beyond one default employer is reduced by
decision.

Commands to reproduce: see the Development section of the [README](../README.md) and the checks in [AGENTS.md](../AGENTS.md).
