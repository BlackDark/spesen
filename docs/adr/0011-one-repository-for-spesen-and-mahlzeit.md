---
status: proposed
date: 2026-12-25
---
# One repository for Spesen and Mahlzeit, two apps

Mahlzeit moves into this repository. Both stay separate apps: each has its own binary, database, settings, image and domain code. They share Go packages for what is the same in both, starting with login and sessions.

Mahlzeit was copied from Spesen and adapted. Its ADR 0001 keeps the apps apart because a payroll benefit and a travel reimbursement are different domains, and allows shared packages once both are stable. The first part stays true. The second part is now worth doing:

- About 1,800 of Mahlzeit's 6,300 lines of Go server code are identical here (2026-12-25, without tests, blocks of three lines or more). In the web app it is about 1,600 of 6,600, partly shadcn components.
- The same change is made twice. Ending other sessions on a password change needed a pull request in each repository, and at least 33 dependency updates landed in both.

## Decision

- **Layout.** `apps/spesen` and `apps/mahlzeit` hold everything that belongs to one app: `cmd`, `internal`, `web`, `docker`, `docs`, `GLOSSARY.md`, `CHANGELOG.md`, `README.md`, `mise.toml` (app tasks only), plus app-specific files and directories (`data`, `fixtures`, `compose.yaml`, `.env.example`, `NOTICE` for Spesen; `deploy` for Mahlzeit). Tool versions (`[tools]`: Go, Node, pnpm, Typst) and a shared check task live in one root `mise.toml`, so `jdx/mise-action` finds them, both apps stay on the same toolchain, and root `internal/` gets tested locally. Shared Go packages live in `internal/` at the root. There is one `go.mod`, still `github.com/blackdark/spesen`. Go then forbids one app to import the other's `internal`, while both can import the shared packages.
- **Each app keeps its own version, changelog and releases.** release-please runs once per app. Each run has its own config (dropping `"include-component-in-tag": false` while keeping `changelog-sections`) and covers the whole repository except the other app:

  ```json
  {
    "release-type": "simple",
    "separate-pull-requests": true,
    "make-latest": false,
    "label": "autorelease: pending:spesen",
    "release-label": "autorelease: tagged:spesen",
    "packages": {
      ".": {
        "component": "spesen",
        "changelog-path": "apps/spesen/CHANGELOG.md",
        "exclude-paths": ["apps/mahlzeit", "docs", ".github"]
      }
    }
  }
  ```

  `"separate-pull-requests": true` is required: without it, release-please puts both runs on `release-please--branches--main`, so the second run overwrites the first app's open release pull request. With it, each app gets its own branch (`…--components--spesen` and `…--components--mahlzeit`). Distinct `label` and `release-label` values per app (`:spesen` / `:mahlzeit`) are also required: release-please aborts `createPullRequests()` whenever any merged pull request still carries its pending label, regardless of component, so sharing `autorelease: pending` lets one app block the other. `"make-latest": false` stops GitHub's `/releases/latest` from flipping between apps.

  A fix in shared code, or an update in `go.mod`, then opens a release pull request for both apps. A change in one app opens one for that app only. `exclude-paths` matches directories only, not files at the repository root, so edits to root files such as `README.md` or `AGENTS.md` use `chore:` (or `docs` is hidden in `changelog-sections`) when they should not trigger a release. The tags are `spesen-v1.2.3` and `mahlzeit-v1.2.3`.
- **Nothing changes for an installation.** Image names, `SPESEN_*` and `MAHLZEIT_*` variables, cookies and databases stay. Version numbers continue.
- **Migrations stay in each app.** `sessions`, `login_failures` and `api_tokens` are identical in both databases, so shared code can use them. `users` and `audit_log` differ; the app passes in what the shared code needs from them.
- **Not shared:** calculation, months, trips and claims, receipt rules, rates, PDF templates, glossaries, and the prompts for reading receipts.

## Before the move

1. All pull requests in both repositories are merged or closed, including those of Renovate and release-please.
2. Both repositories have released what is on `main`, and those versions run in production.
3. No new work starts in either repository until step 3 below is done. Renovate is paused in both.

## Move

Each step is its own pull request and leaves `main` green in CI. Releases stay paused across steps 1 and 2 and resume in step 3.

1. **Move Spesen to `apps/spesen`.**
   - `git mv` Spesen's directories and files (`cmd`, `internal`, `web`, `docker`, `docs`, `data`, `fixtures`, `GLOSSARY.md`, `CHANGELOG.md`, `README.md`, `compose.yaml`, `.env.example`, `NOTICE`) into `apps/spesen/`. Keep `fixtures` inside `apps/spesen/` so `internal/calc/fixtures_test.go` keeps its relative path. Update the raw `compose.yaml` install URL and relative `LICENSE`/`CONTRIBUTING.md` links in Spesen's README.
   - Keep `[tools]` in the root `mise.toml` and move app tasks into `apps/spesen/mise.toml`.
   - Update import paths, CI paths, and `.gitignore`/`.dockerignore` (which currently anchor `web/`, `bin/` and `data-dev/` at the root, so without updating them build and test output would show up as untracked files and enter the Docker build).
   - Keep the Docker build context at the repository root, and change the Dockerfile's Go stage from `COPY . .` to explicit `COPY apps/spesen/` (and `internal/` once shared packages exist), so changes in the other app do not bust its cache.
   - Pause `.github/workflows/release-please.yml` until step 3 by replacing its `push` trigger with `workflow_dispatch` (leaving `on:` empty fails `actionlint`), so step 1 and the step 2 history import cannot open a stray release pull request on `release-please--branches--main` or walk Mahlzeit's imported commits.
2. **Import Mahlzeit to `apps/mahlzeit` with its history.**
   - `git filter-repo --to-subdirectory-filter apps/mahlzeit --tag-rename '':'mahlzeit-'`. Both repositories have tags such as `v0.12.0`, so the old Mahlzeit tags need the prefix.
   - Rewrite bare `#123` in the imported commit messages to `BlackDark/mahlzeit#123`, skipping already-qualified `owner/repo#123` references and hex values. Otherwise GitHub links them to the wrong pull request here.
   - GitHub cannot open a pull request between unrelated histories, so merge locally onto a branch off `main` with `git merge --allow-unrelated-histories`.
   - In a cleanup commit on that branch (not via `filter-repo`, so tagged release commits stay intact), delete Mahlzeit's duplicate repository-level files under `apps/mahlzeit/` (`.github/`, `.gitignore`, `.dockerignore`, `go.mod`, `go.sum`, `release-please-config.json`, `.release-please-manifest.json`, `LICENSE`, `CONTRIBUTING.md`, `SECURITY.md`).
   - Still on that branch, change Mahlzeit's import paths, move its tasks to `apps/mahlzeit/mise.toml` (inheriting root `[tools]`), update its Dockerfile to copy `apps/mahlzeit/` instead of `COPY . .`, fix relative `LICENSE`/`CONTRIBUTING.md` links in its README, and merge the two CI workflows.
   - In the merged `ci.yml`: run an app's jobs when its directory changes, and both apps' jobs when shared code, `go.mod`, root `mise.toml` or a workflow changes. Scope Go tests per app (`./apps/spesen/...` with `versitygw`, `./apps/mahlzeit/...` without it, plus `./internal/...` once shared packages exist), scope Docker Buildx GHA caches (`scope=spesen` / `scope=mahlzeit` in both `ci.yml` and `release.yml`), scope `pnpm` cache keys per app, and use distinct Playwright artifact names (`playwright-report-spesen` / `playwright-report-mahlzeit`).
   - Push the branch and merge the pull request with a merge commit. Squash or rebase would lose the history and break the imported tags.
   - After the merge, push the rewritten `mahlzeit-*` tags to `origin` (merging a pull request does not push tags), so release-please finds the baseline tag in step 3.
3. **Release each app from this repository.**
   - In the settings of the `mahlzeit` GHCR package, unlink it from `BlackDark/mahlzeit`, connect it to `BlackDark/spesen`, and explicitly enable *Inherit access from repository* (or add `BlackDark/spesen` with *Write* under *Manage Actions access* and remove `BlackDark/mahlzeit`). Connecting an already-published package does not inherit repository permissions automatically, and `release.yml` sets `org.opencontainers.image.source` to this repository.
   - Tag the last old Spesen release also as `spesen-v…` and push that tag before merging step 3, so release-please finds the baseline tag on its first run and the compare link in the first changelog works. Mahlzeit's tags were prefixed and pushed in step 2.
   - Replace the root `release-please-config.json` and `.release-please-manifest.json` with one config (with `"separate-pull-requests": true`, `"make-latest": false`, and app-specific `label`/`release-label`) and one manifest per app, each starting at the app's current version. Re-enable `.github/workflows/release-please.yml` (`push` on `main`) to run the action twice so each release builds only its app's image.
   - `release.yml` takes the app as input, reads the version from the new tag format, and passes the app to `ci.yml` so releasing one app does not run the other's browser tests and multi-arch Docker build. Today it uses the repository name and expects `v1.2.3`.
   - Set `last-release-sha` in both configs to the step 2 pull request merge commit on `main` (not the local merge commit), so old commits stay out of the changelogs. Remove it from each config after that app's first release in a `chore:` commit.
   - Commit the two configs as `fix: release both apps from this repository`. They lie at the root, so this commit counts for both apps and opens both release pull requests. With `ci` or `chore` there would be nothing to release, and new work waits for this step.
   - Update both sidebars' `version.ts` (and their unit and Playwright tests) for the new tags, and repoint Mahlzeit's `version.ts` and README links (CI, release, issues) from `BlackDark/mahlzeit` to `BlackDark/spesen`. Both README release badges filter by tag prefix (`?filter=spesen-v*` / `?filter=mahlzeit-v*`) and link to filtered release lists (`/releases?q=spesen-v` / `/releases?q=mahlzeit-v`) instead of `/releases/latest`.
   - Check both release pull requests before merging them: right version, no old commits. After the releases, update both installations, log in, and unpause Renovate in this repository.
4. **Close the old repository.** Close Mahlzeit's Renovate Dependency Dashboard issue (`#2`, since this repository already has one), transfer the remaining open issues here (keeping comments and redirects) and label them `mahlzeit`. Point its README here, then archive it. Do not delete it: old links and release notes need it.
5. **Update the documents.** A short root `AGENTS.md` for the shared rules and one per app for its domain, a root README that links both apps, and this ADR moved to `docs/adr` at the root. Mahlzeit's ADR 0001 gets a note that points here. Commit root file edits as `chore:` if they should not trigger a release.

Until the first Mahlzeit release from here, the way back is straightforward: the old repository is unchanged, though if step 3 already changed GHCR package settings, move the `mahlzeit` package link and access back to `BlackDark/mahlzeit` and unpause Renovate there. After the first release, both repositories could push the same image, so only one may release:

1. Disable both automatic and manual (`workflow_dispatch`) Mahlzeit releases here and let any running job finish. If the old repository is archived already, unarchive it, and move the `mahlzeit` GHCR package link and repository/Actions access back to it.
2. Compare GitHub releases and tags here against the images actually present in GHCR, in case release-please tagged a release whose image job failed. Bring everything released from here since the move back to the old repository (inlining any shared root `internal/` packages Mahlzeit imports and restoring `version.ts` to `BlackDark/mahlzeit` and `v…` tags). Set its release-please manifest to the last published version and tag that commit `v<version>`, so the next release there gets a higher number and lists only newer changes.
3. Check that `latest` of the image matches the version that should run, then unpause Renovate in the old repository.

## Share code

One package per pull request, no change in behaviour, both apps' tests green. In this order:

| Package | From | Contents |
|---|---|---|
| `internal/auth` | `internal/app/users.go`, `apitokens.go`, `oidc.go` | sessions, password login and its limit, API tokens, Pocket ID |
| `internal/httpapi` | `internal/api/api.go`, `oidc.go`, `routes_auth.go` | server setup, error format, cookies, login routes |
| `internal/mcp` | `internal/mcpserver/server.go` | MCP transport and token check; the tools stay in the apps |
| `internal/webdav` | `internal/folderimport/dav.go` | WebDAV client |
| `internal/typst`, `internal/sqlite`, `internal/backup` | `internal/export/typst.go`, `internal/db/db.go`, `internal/app/backup.go` | calling Typst, opening the database, backups |

Look again after `internal/auth`. If a shared package needs switches such as "is this Mahlzeit?", that part belongs back in the apps. The receipt readers (`internal/extract`) are similar but have drifted further; decide on them last.

The web apps follow only if the Go part has paid off: a pnpm workspace with the API client helpers, theme, login page, token settings and the shadcn components both use.

## Consequences

- A fix in shared code is one pull request, tested against both apps.
- A mistake in shared login code reaches both apps. Their existing login, Pocket ID and token tests stay in both.
- CI for shared changes takes longer, because both apps are checked.
- A commit counts for every app whose files it touches. A pull request should therefore change one app, or shared code, but not both apps for unrelated reasons.
- Every user-visible change in shared code opens two release pull requests.
- One `go.mod` includes app-specific dependencies (`minio-go/v7` for Spesen, `go-imap/v2` and `go-message` for Mahlzeit). Because Renovate commits Go module updates as `fix(deps):`, bumping one of them runs CI and opens release pull requests for both apps.
- One issue list for both apps. Labels `spesen` and `mahlzeit` keep them apart, and commits use the app as scope, for example `fix(mahlzeit): …`.

## Considered options

- **Leave both repositories as they are.** No work now, and right if both apps change rarely from here on. Every shared fix stays double.
- **A library in a third repository.** Each shared fix needs a library release and an update in both apps, and it does not help with the web code.
- **One app with two modules.** One login and one installation, but it mixes two domains, two databases and two user models: Mahlzeit has one account, Spesen has several.
- **One version for both apps.** One release pull request, but an app would get new versions without a change of its own.
- **One release-please config with `apps/spesen` and `apps/mahlzeit` as packages.** The usual setup, but it assigns a commit only to the package whose directory it touches. A fix in shared code would release neither app.
- **A new repository name.** Possible later. GitHub redirects the old name, but the image name comes from `release.yml` and must not change with it.
