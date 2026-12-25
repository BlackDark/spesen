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

- **Layout.** `apps/spesen` and `apps/mahlzeit` hold everything that belongs to one app: `cmd`, `internal`, `web`, `docker`, `docs`, `GLOSSARY.md`, `mise.toml`. Shared Go packages live in `internal/` at the root. There is one `go.mod`, still `github.com/blackdark/spesen`. Go then forbids one app to import the other's `internal`, while both can import the shared packages.
- **One version for both apps.** release-please assigns a commit to a package by path and documents no way to count a shared directory for two packages, so with separate versions a fix in shared code could release neither app. One release builds both images. The cost: an app sometimes gets a new version without a change of its own.
- **Nothing changes for an installation.** Image names, `SPESEN_*` and `MAHLZEIT_*` variables, cookies and databases stay. Only the version number jumps once.
- **Migrations stay in each app.** `sessions`, `login_failures` and `api_tokens` are identical in both databases, so shared code can use them. `users` and `audit_log` differ; the app passes in what the shared code needs from them.
- **Not shared:** calculation, months, trips and claims, receipt rules, rates, PDF templates, glossaries, and the prompts for reading receipts.

## Before the move

1. All pull requests in both repositories are merged or closed, including those of Renovate and release-please.
2. Both repositories have released what is on `main`, and those versions run in production.
3. No new work starts in either repository until step 3 below is done. Renovate is paused in both.

## Move

Each step is its own pull request and leaves `main` releasable.

1. **Move Spesen to `apps/spesen`.** Only `git mv`, import paths, and the paths in CI, the Dockerfile and release-please. The Docker build context stays the repository root.
2. **Import Mahlzeit to `apps/mahlzeit` with its history.**
   - `git filter-repo --to-subdirectory-filter apps/mahlzeit --tag-rename '':'mahlzeit-'`. Both repositories have tags such as `v0.12.0`, so the old Mahlzeit tags need the prefix.
   - Rewrite `#123` in the imported commit messages to `BlackDark/mahlzeit#123`. Otherwise GitHub links them to the wrong pull request here.
   - Merge with a merge commit. Squash or rebase would lose the history.
   - Then change the import paths, drop the second `go.mod`, and merge the two CI workflows. CI runs an app's jobs when its directory changes, and both apps' jobs when shared code, `go.mod` or a workflow changes.
3. **Release both apps together.**
   - The owner gives this repository the *Write* role under *Manage Actions access* in the settings of the `mahlzeit` package. Without it the workflow cannot push that image.
   - `release.yml` takes the image names from a list. Today it uses the repository name.
   - The first shared version is one minor above the higher of the two current versions.
   - Set `last-release-sha` to the merge commit of step 2, so that Mahlzeit's old commits stay out of the changelog. Remove it after that release.
   - Mahlzeit's version link in the sidebar points to this repository.
   - Check the release pull request before merging it: right version, no old commits. After the release, update both installations and log in.
4. **Close the old repository.** Transfer the open issues, which keeps comments and redirects the old links. Point its README here, then archive it. Do not delete it: old links and release notes need it.
5. **Update the documents.** A short root `AGENTS.md` for the shared rules and one per app for its domain, a root README that links both apps, and this ADR moved to `docs/adr` at the root. Mahlzeit's ADR 0001 gets a note that points here.

Until step 4, the way back is easy: the old repository is unchanged and can release again.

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
- One issue list for both apps. Labels `spesen` and `mahlzeit` keep them apart, and commits use the app as scope, for example `fix(mahlzeit): …`.

## Considered options

- **Leave both repositories as they are.** No work now, and right if both apps change rarely from here on. Every shared fix stays double.
- **A library in a third repository.** Each shared fix needs a library release and an update in both apps, and it does not help with the web code.
- **One app with two modules.** One login and one installation, but it mixes two domains, two databases and two user models: Mahlzeit has one account, Spesen has several.
- **Separate versions per app.** Cleaner changelogs, but see above: a shared fix could go unreleased.
- **A new repository name.** Possible later. GitHub redirects the old name, but the image name comes from `release.yml` and must not change with it.
