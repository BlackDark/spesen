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
- **Each app keeps its own version, changelog and releases.** release-please runs once per app. Each run has its own config and covers the whole repository except the other app:

  ```json
  {
    "release-type": "simple",
    "packages": {
      ".": {
        "component": "spesen",
        "changelog-path": "apps/spesen/CHANGELOG.md",
        "exclude-paths": ["apps/mahlzeit", "docs", ".github"]
      }
    }
  }
  ```

  A fix in shared code, or an update in `go.mod`, then opens a release pull request for both apps. A change in one app opens one for that app only. The tags are `spesen-v1.2.3` and `mahlzeit-v1.2.3`.
- **Nothing changes for an installation.** Image names, `SPESEN_*` and `MAHLZEIT_*` variables, cookies and databases stay. Version numbers continue.
- **Migrations stay in each app.** `sessions`, `login_failures` and `api_tokens` are identical in both databases, so shared code can use them. `users` and `audit_log` differ; the app passes in what the shared code needs from them.
- **Not shared:** calculation, months, trips and claims, receipt rules, rates, PDF templates, glossaries, and the prompts for reading receipts.

## Before the move

1. All pull requests in both repositories are merged or closed, including those of Renovate and release-please.
2. Both repositories have released what is on `main`, and those versions run in production.
3. No new work starts in either repository until step 3 below is done. Renovate is paused in both.

## Move

Each step is its own pull request and leaves `main` releasable.

1. **Move Spesen to `apps/spesen`.** Only `git mv`, import paths, and the paths in CI, the Dockerfile, `.gitignore`, `.dockerignore` and release-please. The ignore rules name `web/` at the root, so without this step build output would show up as new files and get into the Docker build. The Docker build context stays the repository root.
2. **Import Mahlzeit to `apps/mahlzeit` with its history.**
   - `git filter-repo --to-subdirectory-filter apps/mahlzeit --tag-rename '':'mahlzeit-'`. Both repositories have tags such as `v0.12.0`, so the old Mahlzeit tags need the prefix.
   - Rewrite `#123` in the imported commit messages to `BlackDark/mahlzeit#123`. Otherwise GitHub links them to the wrong pull request here.
   - Merge with a merge commit. Squash or rebase would lose the history.
   - Then change the import paths, drop the second `go.mod`, and merge the two CI workflows. CI runs an app's jobs when its directory changes, and both apps' jobs when shared code, `go.mod` or a workflow changes.
3. **Release each app from this repository.**
   - The owner gives this repository the *Write* role under *Manage Actions access* in the settings of the `mahlzeit` package. Without it the workflow cannot push that image.
   - Add one release-please config and one manifest per app. Each manifest starts at the app's current version. The workflow runs the action twice, and a release builds only the image of its app.
   - `release.yml` takes the app as input and reads the version from the new tag format. Today it uses the repository name and expects `v1.2.3`.
   - Set `last-release-sha` in both configs to the merge commit of step 2, so that old commits stay out of the changelogs. Remove it from each config after that app's first release.
   - Commit the two configs as `fix: release both apps from this repository`. They lie at the root, so this commit counts for both apps and opens both release pull requests. With `ci` or `chore` there would be nothing to release, and new work waits for this step.
   - Tag the last old Spesen release also as `spesen-v…`, so that the compare link in the first changelog works. Mahlzeit's tags get their prefix in step 2.
   - The version link in both sidebars and the release badge in both READMEs use the new tags.
   - Check both release pull requests before merging them: right version, no old commits. After the releases, update both installations and log in.
4. **Close the old repository.** Transfer the open issues, which keeps comments and redirects the old links. Point its README here, then archive it. Do not delete it: old links and release notes need it.
5. **Update the documents.** A short root `AGENTS.md` for the shared rules and one per app for its domain, a root README that links both apps, and this ADR moved to `docs/adr` at the root. Mahlzeit's ADR 0001 gets a note that points here.

Until the first Mahlzeit release from here, the way back is easy: the old repository is unchanged and can release again. After it, both repositories could push the same image, so only one may release:

1. Turn off the Mahlzeit release here and let a running one finish. If the old repository is archived already, unarchive it.
2. Bring everything released from here since the move back to the old repository. Set its release-please manifest to the last version published from here, and tag that commit with the version. The next release there then gets a higher number and lists only newer changes.
3. Check that `latest` of the image is the version that should run.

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
- One issue list for both apps. Labels `spesen` and `mahlzeit` keep them apart, and commits use the app as scope, for example `fix(mahlzeit): …`.

## Considered options

- **Leave both repositories as they are.** No work now, and right if both apps change rarely from here on. Every shared fix stays double.
- **A library in a third repository.** Each shared fix needs a library release and an update in both apps, and it does not help with the web code.
- **One app with two modules.** One login and one installation, but it mixes two domains, two databases and two user models: Mahlzeit has one account, Spesen has several.
- **One version for both apps.** One release pull request, but an app would get new versions without a change of its own.
- **One release-please config with `apps/spesen` and `apps/mahlzeit` as packages.** The usual setup, but it assigns a commit only to the package whose directory it touches. A fix in shared code would release neither app.
- **A new repository name.** Possible later. GitHub redirects the old name, but the image name comes from `release.yml` and must not change with it.
