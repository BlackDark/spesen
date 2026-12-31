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

- **Layout.** `apps/spesen` and `apps/mahlzeit` hold everything that belongs to one app: `cmd`, `internal`, `web`, `docker`, `docs`, `GLOSSARY.md`, `mise.toml` (app tasks only). Tool versions (`[tools]`: Go, Node, pnpm, Typst) stay in one root `mise.toml` so `jdx/mise-action` finds them and both apps stay on the same toolchain. Shared Go packages live in `internal/` at the root. There is one `go.mod`, still `github.com/blackdark/spesen`. Go then forbids one app to import the other's `internal`, while both can import the shared packages.
- **Each app keeps its own version, changelog and releases.** release-please runs once per app. Each run has its own config and covers the whole repository except the other app:

  ```json
  {
    "release-type": "simple",
    "separate-pull-requests": true,
    "make-latest": false,
    "packages": {
      ".": {
        "component": "spesen",
        "changelog-path": "apps/spesen/CHANGELOG.md",
        "exclude-paths": ["apps/mahlzeit", "docs", ".github"]
      }
    }
  }
  ```

  `"separate-pull-requests": true` is required: without it, release-please puts both runs on the same `release-please--branches--main` branch, so the second run overwrites the first app's open release pull request. With it, each app gets its own branch (`…--components--spesen` and `…--components--mahlzeit`) and its own release check. `"make-latest": false` stops GitHub's `/releases/latest` from flipping between apps.

  A fix in shared code, or an update in `go.mod`, then opens a release pull request for both apps. A change in one app opens one for that app only. `exclude-paths` matches directories only, not files at the repository root, so edits to root files such as `README.md` or `AGENTS.md` use `chore:` (or `docs` is hidden in `changelog-sections`) when they should not trigger a release. The tags are `spesen-v1.2.3` and `mahlzeit-v1.2.3`.
- **Nothing changes for an installation.** Image names, `SPESEN_*` and `MAHLZEIT_*` variables, cookies and databases stay. Version numbers continue.
- **Migrations stay in each app.** `sessions`, `login_failures` and `api_tokens` are identical in both databases, so shared code can use them. `users` and `audit_log` differ; the app passes in what the shared code needs from them.
- **Not shared:** calculation, months, trips and claims, receipt rules, rates, PDF templates, glossaries, and the prompts for reading receipts.

## Before the move

1. All pull requests in both repositories are merged or closed, including those of Renovate and release-please.
2. Both repositories have released what is on `main`, and those versions run in production.
3. No new work starts in either repository until step 3 below is done. Renovate is paused in both.

## Move

Each step is its own pull request and leaves `main` releasable.

1. **Move Spesen to `apps/spesen`.** Only `git mv`, import paths, and the paths in CI, the Dockerfile, `compose.yaml`, `.gitignore`, `.dockerignore` and release-please. Update the raw `compose.yaml` install URL in Spesen's README. Keep `[tools]` in the root `mise.toml` and move app tasks into `apps/spesen/mise.toml`. The ignore rules name `web/` at the root, so without updating them build output would show up as new files and get into the Docker build. The Docker build context stays the repository root, and the Go build stage copies `apps/spesen/` (and `internal/` once shared packages exist) instead of `COPY . .`, so changes in the other app do not bust its cache.
2. **Import Mahlzeit to `apps/mahlzeit` with its history.**
   - `git filter-repo --to-subdirectory-filter apps/mahlzeit --tag-rename '':'mahlzeit-'`. Both repositories have tags such as `v0.12.0`, so the old Mahlzeit tags need the prefix.
   - Rewrite bare `#123` in the imported commit messages to `BlackDark/mahlzeit#123`, skipping already-qualified `owner/repo#123` references and hex values. Otherwise GitHub links them to the wrong pull request here.
   - GitHub cannot open a pull request between unrelated histories, so merge locally onto a branch off `main` with `git merge --allow-unrelated-histories`, push the branch, and merge the pull request with a merge commit. Squash or rebase would lose the history and break the imported tags.
   - Push the rewritten `mahlzeit-*` tags to `origin` after the merge (merging a pull request does not push tags), so release-please finds the baseline tag in step 3.
   - Then change the import paths, drop the second `go.mod`, move Mahlzeit's tasks to `apps/mahlzeit/mise.toml` (inheriting root `[tools]`), copy only `apps/mahlzeit/` (and later `internal/`) in its Dockerfile, and merge the two CI workflows. CI runs an app's jobs when its directory changes, and both apps' jobs when shared code, `go.mod`, root `mise.toml` or a workflow changes.
3. **Release each app from this repository.**
   - In the settings of the `mahlzeit` GHCR package, unlink it from `BlackDark/mahlzeit` and connect it to `BlackDark/spesen` (and grant this repository *Write* under *Manage Actions access* if needed). `release.yml` labels images with `org.opencontainers.image.source` pointing to this repository, so keeping the old repository link risks a push failure or mismatched metadata.
   - Add one release-please config (with `"separate-pull-requests": true` and `"make-latest": false`) and one manifest per app. Each manifest starts at the app's current version. The workflow runs the action twice, and a release builds only the image of its app.
   - `release.yml` takes the app as input, reads the version from the new tag format, and passes the app to `ci.yml` so releasing one app does not run the other's browser tests and multi-arch Docker build. Today it uses the repository name and expects `v1.2.3`.
   - Set `last-release-sha` in both configs to the merge commit of step 2, so that old commits stay out of the changelogs. Remove it from each config after that app's first release in a `chore:` commit.
   - Commit the two configs as `fix: release both apps from this repository`. They lie at the root, so this commit counts for both apps and opens both release pull requests. With `ci` or `chore` there would be nothing to release, and new work waits for this step.
   - Tag the last old Spesen release also as `spesen-v…`, so that the compare link in the first changelog works. Mahlzeit's tags were prefixed and pushed in step 2.
   - The version link in both sidebars uses the new tags, and the release badge in both READMEs filters by tag prefix (`?filter=spesen-v*` / `?filter=mahlzeit-v*`) instead of pointing at `/releases/latest`.
   - Check both release pull requests before merging them: right version, no old commits. After the releases, update both installations and log in.
4. **Close the old repository.** Transfer the open issues, which keeps comments and redirects the old links. Point its README here, then archive it. Do not delete it: old links and release notes need it.
5. **Update the documents.** A short root `AGENTS.md` for the shared rules and one per app for its domain, a root README that links both apps, and this ADR moved to `docs/adr` at the root. Mahlzeit's ADR 0001 gets a note that points here. Commit root file edits as `chore:` if they should not trigger a release.

Until the first Mahlzeit release from here, the way back is easy: the old repository is unchanged and can release again. After it, both repositories could push the same image, so only one may release:

1. Disable both automatic and manual (`workflow_dispatch`) Mahlzeit releases here and let any running job finish. If the old repository is archived already, unarchive it, and move the `mahlzeit` GHCR package link back to it.
2. Compare GitHub releases and tags here against the images actually present in GHCR, in case release-please tagged a release whose image job failed. Bring everything released from here since the move back to the old repository. Set its release-please manifest to the last published version and tag that commit with the version, so the next release there gets a higher number and lists only newer changes.
3. Check that `latest` of the image matches the version that should run.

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
