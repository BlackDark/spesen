# Product specification

## Goal and scope

Build a self-hosted application for an employee or managing director to record business travel and other personally funded business purchases and request reimbursement from an employer. The initial user is an employed managing director of their own company; German travel-expense rules apply to the travel part. Foreign destinations are supported; other tax jurisdictions and self-employment calculations are outside scope.

The Core must support the complete journey: sign in, configure an employer, record travel, company-paid travel costs and personal outlays with or without a trip, attach receipts, inspect calculations, submit a claim, download its export and record payment. Priorities are correct calculations, preserved evidence, fast mobile entry and simple operation; ease of use and a well-structured, readable PDF are the owner's main quality goals. Domestic multi-day, foreign, one-day and private-car mileage trips are all needed. Mobile camera capture and desktop upload are equally important.

**Core** means required. **Extension** means deliberately deferred. The architecture document fixes the technology choices.

## Core requirements

| ID | Requirement |
| --- | --- |
| P01 | Support multiple users with strict ownership checks on every object, linked object, file download and export. Admins manage users and rate tables but cannot read other users' travel data. |
| P02 | Provide protected first-admin setup, password login, OIDC login (Pocket ID), logout, persistent secure sessions, admin-created accounts and account deactivation. No public registration. Deactivation invalidates access, including existing sessions. A password change ends the user's other sessions. Authentication modes can be combined; startup requires at least one enabled mode. The password login stays as an emergency route when the identity provider is unavailable. Trusted-proxy header login is deferred ([#94](https://github.com/BlackDark/spesen/issues/94)). See the architecture's authentication contract. |
| P03 | Let each user maintain one employer profile with name/address, and an optional employee number in their profile. The data model keeps an employer table so further employers need no migration ([ADR 0004](adr/0004-multi-user-model-single-user-ui.md)). Historical claims retain their employer details. |
| P04 | Record trip purpose, employer, start/end with IANA zones, stops and optional project/notes. End must follow start. Explain that times represent absence, not working hours. The user determines whether this is qualifying business travel. |
| P05 | Derive travel days and show day type, applicable country/city, allowance, meal deductions, lodging and an understandable calculation breakdown. Users can correct a rate location with a recorded reason. |
| P06 | Capture travel expenses in all five travel cost types, with date, supplier, description, payer (user/employer), original currency/gross amount, VAT portions and reimbursable amount in EUR. Each travel expense and mileage journey belongs to one trip. Company-paid costs remain visible with zero payout. |
| P07 | Record private-vehicle mileage, vehicle class and explicit total driven distance. Support actual transport expenses separately and warn about possible duplicate fuel/mileage reimbursement. |
| P08 | Record provided breakfast/lunch/dinner, meal contributions and lodging per night. Suggest provided meals from reimbursed hotel breakfast or hospitality; show and allow correction of the suggestion. A lodging invoice marked "breakfast included" sets a provided breakfast on the following day once. Keep its origin and correction in the audit trail. |
| P09 | Support EUR and foreign-currency expenses using a user-entered rate or the actual EUR debit; automatic ECB lookup is deferred ([#95](https://github.com/BlackDark/spesen/issues/95)). Preserve the selected conversion when a claim is submitted. |
| P10 | Support receipts from camera/file input on mobile and upload on desktop. Core formats: JPEG, PNG and PDF, including multipage PDFs. Preserve original bytes. Show previews, require visual confirmation, and detect exact duplicates within the user's records by SHA-256. |
| P11 | Provide a receipt inbox and many-to-many receipt/expense assignment. A shared receipt must not silently duplicate an expense amount. Accept an Eigenbeleg with date, amount, payee, purpose, issuer and missing-receipt reason. |
| P12 | Record business hospitality with occasion, place, date, participants including at least one external participant, and the user's confirmation. Reimburse the recorded gross cost; accounting tax-deductibility calculations are deferred. |
| P13 | Create a claim for one employer and an inclusive custom date range, with month/quarter shortcuts. Suggest unclaimed trips by local end date and unclaimed standalone outlays by expense date in the period; allow deselection. Support claims containing either group or both, without inventing a dummy trip. Include only that employer's unassigned advances dated no later than period end. |
| P14 | Before submission show blockers, warnings, totals, advance deductions and a draft preview. Require acknowledgement of the current warnings. Freeze inputs, rates, results, evidence links and user/employer details on successful submission. |
| P15 | Enforce Draft → Submitted → Paid. Submitted trips and all their calculation inputs and evidence assignments are locked. Only the owner can unlock a Submitted claim with a reason; older snapshots and exports remain accessible. Undo Paid with a reason before unlocking. |
| P16 | Produce a readable PDF summary and a ZIP containing that PDF, a versioned JSON snapshot, expenses/travel-days/mileage CSVs (including standalone outlays and payer/reimbursable fields), original evidence and a SHA-256 manifest. All formats must agree with the snapshot. The PDF embeds every receipt page ([ADR 0005](adr/0005-export-pdf-with-all-receipt-pages-and-zip.md)); PDF/A is an extension. Its first page and its metadata name the claim's key facts (document number, version, document date, service period, payee, IBAN, total, and with advances the amount payable or repayable; without advances the total is the amount payable) under the labels document-reading tools such as DATEV search for, so they take these values and not those of an appended receipt. A second PDF, the same without receipt pages, is the document to hand to such tools; both PDFs are downloadable and in the ZIP. |
| P17 | Support annual rate data for 2024–2027, with source references and admin overrides (revision and reason). The foreign-rate CSVs and the domestic rates for 2024–2027 are seeded, also into an existing database that lacks a year. The foreign rates for 2027 are provisional: calculated from the federal travel rates until the BMF letter is published, and shown with a warning ([data/README.md](../data/README.md)); another foreign year is imported through a validated CLI command, not an admin UI. Use the included inherited CSVs as the initial foreign-rate datasets; missing or invalid required rates block submission. A fresh full source audit is not a Core implementation gate. Overrides cover meal and lodging rates and affect draft calculations only. |
| P18 | Keep an append-only application audit trail for financial/evidence changes, rate changes and claim transitions, including actor, time and reason where required. Record the event in the transaction committing the change. |
| P19 | Provide German and English UI and claim summaries, responsive forms usable at 360 px, keyboard-accessible controls, explicit save/error feedback and a choice of light/dark/system theme (dark by default; the claim PDF stays light for printing). Preserve entered form values on recoverable errors. |
| P20 | Run as one application container on linux/amd64 and linux/arm64, with SQLite and persistent files on the volume or, optionally, in an S3-compatible bucket. Supply configuration validation, health checks, backup/restore instructions and a verified restore procedure. |
| P21 | Record standalone outlays for one employer with no trip: date, supplier, purpose, tools/equipment, software/services or other category, personally paid amount, currency/FX, VAT portions and evidence. Claim/export them alongside travel or independently. Depreciation, asset accounting and recurring subscription management are outside scope. |
| P22 | Per lodging night, choose actual personally paid cost, eligible allowance or no reimbursement. Record company-paid/provided lodging separately from privately paid lodging. Employer-paid hotel costs yield zero personal lodging payout; retain provided-meal information. Actual cost and allowance for the same night are mutually exclusive. Each night of a multi-day trip needs an explicit arrangement; an unset night is a blocker. A two-date trip with "no overnight stay" is one-day travel (C05). |

## Integrity and submission

- A trip belongs to one user, one of their employers and at most one claim, including draft claims. A standalone outlay has the same ownership/employer constraints and can be assigned to at most one claim. Trip-linked expenses enter through their trip only; never select them again as standalone outlays. Lock standalone outlays and their evidence assignments on submission, and unlock them with the same correction flow as trips. An advance is assigned to at most one claim for its employer. Verify ownership of every supplied foreign key.
- A confirmed receipt's evidence bytes are immutable. Corrections create new evidence or metadata versions. Confirmed evidence can be voided when unused by a locked trip; it stays retained with its number and reason.
- Receipt numbers (`B-<year>-<0001>`) are unique per user and confirmation year; claim numbers (`A-<year>-<001>`) per user, employer and year of first submission. Allocate sequentially on confirmation/first successful submission. Retain voided numbers and reuse a claim's number when resubmitting. An unexplained numbering gap is an error; a failed attempt must not consume a number.
- Claim versions increase on resubmission. Never overwrite an older snapshot/export. Mark an old version as superseded only when a replacement submission succeeds.
- Submission temporarily freezes affected data while generating files. Concurrent edits fail with an actionable conflict. Publish a Submitted version only when every required artifact exists and verifies; failure leaves an editable Draft and no published partial export. Retries and restarts must not double-assign trips/advances or publish duplicate versions.
- Payment is mutable claim metadata recorded in the audit trail, with payment date and optional note. It does not rewrite an earlier PDF. Claims that have ever been submitted cannot be deleted.
- A later trip or meal edit can affect a day already claimed elsewhere. Preserve old snapshots and block further submission if the daily entitlement is overallocated; require correction through the affected claims.
- Keep confirmed evidence, submitted versions and audit records indefinitely ([ADR 0003](adr/0003-keep-original-receipt-files.md)). There is no automatic deletion. This covers the legal minimum of eight years for accounting vouchers ([§ 147 AO](https://www.gesetze-im-internet.de/ao_1977/__147.html)). A deletion policy is deferred ([#45](https://github.com/BlackDark/spesen/issues/45)).

## Entry and payout model

Use one application interface with clear navigation for Trips, Standalone outlays, Receipts and Claims; a separate admin application or role-specific dashboard is unnecessary. Show available functions in the same shell while enforcing privileged operations and data ownership on the server.

Record actual payments and reimbursement separately. A company-paid hotel or transport invoice documents the trip but adds zero to the employee payout. A personally paid hotel can use actual-cost reimbursement or an eligible allowance; choosing the allowance leaves the actual invoice as context, not another payable line. Keep evidence and meal flags independent of the payer. Partial/mixed payment of one charge is outside Core; the user can split it into separately documented portions.

Show one combined claim with distinct sections: Travel reimbursement, Standalone outlays, Advances and Payout. Quarterly and custom periods are required. “Submit” finalizes the reimbursement document; “Paid” records a transfer made outside the app. Initiating a bank payment, tax return filing and accounting for tools/software are outside scope. Preserve and report VAT data and evidence flags; automatic input-tax eligibility and hospitality deductibility are deferred. Reimbursement and employer tax accounting are distinct.

## Validation

Block submission for invalid trip chronology, invalid ownership, inconsistent monetary totals, unavailable rates, absent FX conversion, unconfirmed linked receipts, incomplete hospitality data, invalid lodging double claims or a conflicting locked daily allowance. Missing receipts are warnings when no evidence has been linked; the user can supply an Eigenbeleg or acknowledge the gap. A linked receipt awaiting confirmation is a blocker.

Warn about duplicate evidence, potentially ineligible invoice recipient, repeated attendance at a work location, provided meals without an allowance, unusually expensive meals, fuel plus private mileage and expenses outside the travel period. Acknowledgements are tied to the current input revision and stored in the submitted snapshot. Warnings do not certify tax eligibility.

Badges that flag an item explain the reason on hover. The opened trip, expense, outlay or claim lists its blockers and warnings as text, so the reason is also available by keyboard and touch. Lists that cover several items name the affected one.

## Settings

Settings are divided into profile (with the employer), security (with agent tokens and the audit trail), integrations and imports. Each section has its own address. Integrations shows every user whether receipt reading and the import of a folder into their account are set up, with the provider and model or the folder's state. Both are configured on the server, not in the interface.

An admin can test the connection to each configured service. The test of receipt reading sends a short text to the model and no receipt; the test of the folder checks the receiving account and lists the folder, and imports and moves nothing. The admin sees the duration and, on failure, a technical reason without the address, credentials or the service's answer. A test ends after 30 seconds.

## Receipt reading

An operator can connect an LLM provider that reads uploaded receipts ([ADR 0008](adr/0008-llm-suggests-receipt-values.md)). It is off by default and no Core function depends on it. Each new upload is read once; the user can start the reading of an older receipt and repeat a failed one. Found values fill the fields of a new expense that the user has not entered, with a request to check them and a list of uncertain fields. Reading never saves an expense, confirms a receipt or changes an original. Users see which provider and model receive their receipts. Logs name the receipt ID, provider and outcome, never receipt content.

## Folder import

An operator can name one WebDAV folder whose receipt files are imported into the inbox of one account. It is off by default. Imported files pass the same checks as uploads and wait for the user's confirmation. Each file is moved to a subfolder for processed or failed files, never deleted. Only that account's user sees the folder's state and the rejected files. The folder and its credentials are part of the server configuration, so the database holds no passwords of other services. Folders for several users are an extension ([#149](https://github.com/BlackDark/spesen/issues/149)).

## Import log

Each user sees what happened to their incoming files and receipt readings: imported, already in the inbox, rejected with the reason, read, or not read with the reason, plus the model and duration of a reading. It names files and receipts but no values found on them. Entries are deleted after 90 days; the audit trail, which is kept, records every stored receipt independently.

## Agent access (MCP)

A user can let an AI agent work with their data over the Model Context Protocol ([ADR 0009](adr/0009-mcp-for-agents.md)). Under *Settings → Security* they create named API tokens, see when each was created and last used, and delete them. A token's secret is shown once; the server stores only its hash. A token works only at `/mcp`, not for the web API, and for nothing beyond its user's own records; it stops working at once when it is deleted or the user is deactivated. Creating and deleting a token are recorded in the audit trail.

The agent can read the overview, trips, outlays, receipts with their values read and their page images, and claims with their current preview. It can upload a receipt into the inbox, where the same checks and the reading apply as for an upload in the browser. It cannot confirm or void receipts, change expenses, or create, submit or unlock claims; those stay with the user in the web app.

## Extensions and out of scope

Extensions are tracked as GitHub issues: mail import, built only on request ([#93](https://github.com/BlackDark/spesen/issues/93)), deferred owner decisions ([#94](https://github.com/BlackDark/spesen/issues/94), [#95](https://github.com/BlackDark/spesen/issues/95)) and the remaining backlog ([#96](https://github.com/BlackDark/spesen/issues/96)). They are not part of Core acceptance; each must preserve ownership, immutable evidence and snapshot behavior.

Other tax regimes, payroll calculations, approval workflows, private-trip cost allocation, company-car logs and horizontal scaling are outside this baseline.
