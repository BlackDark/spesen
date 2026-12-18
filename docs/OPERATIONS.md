# Operations

Spesen runs as one container (server binary plus the Typst CLI) with one persistent volume. TLS
terminates at your reverse proxy. The image runs as `nonroot` and works with a read-only root
filesystem and a tmpfs on `/tmp` (see [`compose.yaml`](../compose.yaml)).

## Configuration

All settings are environment variables. Secrets can also be read from a file: append `_FILE` to
the variable name. Invalid combinations stop the server at startup with a list of all problems.

| Variable | Default | Meaning |
| --- | --- | --- |
| `SPESEN_BASE_URL` | `http://localhost:8080` | Public URL. `https://` enables Secure cookies and is required for the OIDC redirect. |
| `SPESEN_DATA_DIR` | `/data` | SQLite database (`spesen.db`), originals (`files/`), exports (`exports/`). With S3 storage only the database and temporary files. |
| `SPESEN_LISTEN` | `:8080` | Listen address. |
| `SPESEN_SETUP_TOKEN` | – | Token for creating the first administrator. Without it, a random token is written to `$SPESEN_DATA_DIR/setup-token` while no administrator exists. Setup is disabled once an administrator (local or OIDC) exists, and is never offered with `SPESEN_PASSWORD_LOGIN=false`. |
| `SPESEN_PASSWORD_LOGIN` | `true` | Password login. Keep it as an emergency route even with OIDC. |
| `SPESEN_OIDC_ISSUER` | – | Enables OIDC, e.g. `https://id.example.com` (Pocket ID). |
| `SPESEN_OIDC_CLIENT_ID` / `_CLIENT_SECRET` | – | Client credentials. |
| `SPESEN_OIDC_LABEL` | `Pocket ID` | Button text on the login page. |
| `SPESEN_OIDC_SCOPES` | `openid,profile,email,groups` | Requested scopes. |
| `SPESEN_OIDC_GROUPS_CLAIM` | `groups` | Claim holding the user's groups. |
| `SPESEN_OIDC_ALLOWED_GROUPS` | – | Unknown identities in one of these groups get an account automatically. Empty: no automatic accounts, link identities in the settings instead. |
| `SPESEN_OIDC_ADMIN_GROUPS` | – | Members get admin rights; re-evaluated on every OIDC login. |
| `SPESEN_S3_ENDPOINT` | – | Stores originals and exports in a bucket, e.g. `https://s3.eu-central-1.amazonaws.com` (see [S3 storage](#s3-storage)). Setting any `SPESEN_S3_*` variable requires all of them. |
| `SPESEN_S3_REGION` / `_BUCKET` | – | Region name expected by the provider and name of an existing bucket. |
| `SPESEN_S3_ACCESS_KEY_ID` / `_SECRET_ACCESS_KEY` | – | Credentials. |
| `SPESEN_EXTRACT_PROVIDER` | – | Turns on [receipt reading](#receipt-reading): `claude`, `gemini` or `openai` (any OpenAI-compatible API). Setting any other `SPESEN_EXTRACT_*` variable requires it. |
| `SPESEN_EXTRACT_API_KEY` | – | API key. Required for `claude` and `gemini`. |
| `SPESEN_EXTRACT_MODEL` | `claude-opus-5-5` / `gemini-flash-latest` | Model name. Required for `openai`. |
| `SPESEN_EXTRACT_BASE_URL` | the provider's API | Other endpoint, e.g. `https://openrouter.ai/api/v1` or `http://ollama:11434/v1`. |
| `SPESEN_WEBDAV_URL` | – | Turns on the [folder import](#folder-import-webdav): WebDAV URL of the watched folder, without credentials. Setting any other `SPESEN_WEBDAV_*` variable requires it. |
| `SPESEN_WEBDAV_USERNAME` / `_PASSWORD` | – | WebDAV credentials; use an app password. |
| `SPESEN_WEBDAV_ACCOUNT` | – | Spesen account that receives the receipts: its username or, for an account without one, its OIDC subject (`sub` claim). Required. |
| `SPESEN_WEBDAV_INTERVAL` | `5m` | Time between two checks (at least `10s`). |
| `SPESEN_TYPST` | `typst` | Typst binary (the image sets `/usr/local/bin/typst`). |
| `SPESEN_MAX_UPLOAD_MB` | `25` | Upload limit per file (1–25). |
| `SPESEN_MAX_MEGAPIXELS` | `40` | Image size limit (1–40). |
| `SPESEN_MAX_PDF_PAGES` | `50` | PDF page limit (1–50). |
| `SPESEN_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error`. Logs never contain passwords, tokens or receipt contents. |

## First start

1. Start the container with `SPESEN_SETUP_TOKEN` (or read `/data/setup-token`).
2. Open the URL, enter the token and create your account. You land on the settings page:
   enter your employer and your details (they appear on every claim).
3. Optional: link Pocket ID under *Settings → Security* (see below).

OIDC only (`SPESEN_PASSWORD_LOGIN=false`): there is no setup page. Set
`SPESEN_OIDC_ADMIN_GROUPS` and log in with a member of that group; the group grants the admin role
on every login.

## Pocket ID

1. In Pocket ID create an OIDC client "Spesen" with callback URL
   `https://<your-host>/auth/oidc/callback`. Pocket ID clients use PKCE; Spesen always sends it.
2. Set `SPESEN_OIDC_ISSUER`, `SPESEN_OIDC_CLIENT_ID` and `SPESEN_OIDC_CLIENT_SECRET(_FILE)`.
3. Log in with your password once and click *Link* under *Settings → Security*. From then on the
   *Log in with Pocket ID* button signs you in. The identity is bound to issuer and subject,
   never to the email address.
4. For additional users either create accounts as admin and let them link, or set
   `SPESEN_OIDC_ALLOWED_GROUPS` to provision members of a group automatically.

Logout ends the Spesen session only; the Pocket ID session stays active, so the next click on
*Log in with Pocket ID* signs in again without a password prompt.

## S3 storage

Originals and exports can live in an S3-compatible bucket instead of the volume
([ADR 0007](adr/0007-s3-storage-as-alternative-to-the-volume.md)). The database stays on the
volume.

- Choose a provider region in the EU/EEA. Receipts contain personal data; any other location needs
  its own data protection review.
- Keep the bucket private, use it for this installation only and turn on versioning. The
  credentials need to list the bucket and to read, write and delete its objects.
- The provider must support conditional writes (`If-None-Match` on `PutObject`).
- Use an `https://` endpoint unless the store runs in the same private network.

To move an existing installation, stop it, copy `files/` and `exports/` to the root of the bucket
with the same names, set the variables and verify before starting:

```bash
docker compose down
rclone copy <volume>/files s3:<bucket>/files
rclone copy <volume>/exports s3:<bucket>/exports
docker compose run --rm spesen verify
docker compose up -d
```

Going back works the same way in the other direction. Delete the old copy only after `verify`
succeeded.

## Receipt reading

With a provider configured, every newly uploaded receipt of every user is sent to it. The values it finds are offered in new expenses and count only once the user saves them. Except with a local model, receipts leave your server: check the provider's terms first, since free tiers may use the data for training. Photos are sent as a re-encoded JPEG without GPS and other metadata, PDFs unchanged. Users see the provider and model on the receipts page and under *Settings → Integrations*.

| Provider | Settings |
| --- | --- |
| Claude | `SPESEN_EXTRACT_PROVIDER=claude`, `SPESEN_EXTRACT_API_KEY` |
| Gemini | `SPESEN_EXTRACT_PROVIDER=gemini`, `SPESEN_EXTRACT_API_KEY` |
| OpenRouter | `SPESEN_EXTRACT_PROVIDER=openai`, `SPESEN_EXTRACT_BASE_URL=https://openrouter.ai/api/v1`, `SPESEN_EXTRACT_API_KEY`, `SPESEN_EXTRACT_MODEL` |
| Ollama | `SPESEN_EXTRACT_PROVIDER=openai`, `SPESEN_EXTRACT_BASE_URL=http://<host>:11434/v1`, `SPESEN_EXTRACT_MODEL` (a vision model) |

*Settings → Integrations → Test connection* (admins only) sends a short text to the model and shows whether it answers. That confirms address, key and model name, not that the model can read images or PDFs; the provider may charge for it.

The model must read images, and PDFs for PDF receipts. Rate limits and temporary errors are retried. If Claude declines a receipt, the API may answer with a fallback model. The log has one line per reading with the receipt ID, model, duration and error. Receipts uploaded before reading was turned on can be read one by one from the receipt dialog.

## Import log

*Settings → Imports* shows each user what happened to their uploads, folder files and receipt readings in the last 90 days, including the reason for a rejected file or failed reading. Admins see only their own entries. Uploads above the request limit of 26 MB are refused before they reach the log.

## Agent access (MCP)

Spesen serves the Model Context Protocol at `/mcp` (streamable HTTP without sessions, revisions 2025-03-26 to 2026-07-28, answering with JSON; 2024-11-05 clients cannot connect). Each user creates a token under *Settings → Security* and gives the agent the address and the token as a bearer token, for example in Claude Code, with the token pasted at the prompt so it stays out of the shell history:

```sh
printf 'Token: '; read -rs TOKEN; echo
claude mcp add --transport http spesen https://spesen.example.com/mcp --header "Authorization: Bearer $TOKEN"; unset TOKEN
```

No configuration is needed. The reverse proxy must pass the `Authorization` header and allow request bodies up to 36 MB, because a receipt is sent base64-encoded. Tokens do not expire; delete one that is no longer needed. Unexpected tool failures are logged with the tool name; expected errors such as an unknown ID or a rejected file only go back to the agent. Logs never contain tokens or receipt contents.

## Folder import (WebDAV)

Spesen can watch a folder in Nextcloud, ownCloud or on a NAS, for example the target folder of a scanner app. JPEG, PNG and PDF files in it go to the receipt inbox of one account and are then moved to the subfolder `Verarbeitet`, with a time stamp in front of the name. Files that are no valid receipt or exceed the upload limit go to `Fehlgeschlagen`; drop a corrected file into the watched folder again. Other files and subfolders stay untouched.

A file younger than a minute is left for the next check, so an upload in progress is not read. If the server reports no date, the file waits until a later check finds it unchanged. A file the account already has is moved without a second receipt.

The account's user sees the folder, the last check, errors and rejected files on the receipts page and under *Settings → Integrations*. Problems that concern no user, such as an unknown `SPESEN_WEBDAV_ACCOUNT`, are only in the log.

Admins can run *Test connection* under *Settings → Integrations*. It checks the receiving account and lists the folder, without importing or moving files.

- Nextcloud: `SPESEN_WEBDAV_URL=https://<host>/remote.php/dav/files/<user>/<folder>`, with an app password.
- Bitrix24: `SPESEN_WEBDAV_URL=https://<portal>.bitrix24.de/company/personal/user/<id>/disk/path/<folder>`, with an application password if two-factor login is on.

## Backup and restore

A copy of the live SQLite file alone is not a backup. Use the built-in command; it writes a
consistent database snapshot (`VACUUM INTO`) and then copies the originals and exports. It is safe
while the server runs.

```bash
docker compose exec spesen spesen backup /data/backup-$(date +%F)
# copy /data/backup-YYYY-MM-DD to your backup storage, then remove it from the volume
```

With S3 storage the command writes only the database. Copy the bucket afterwards, in this order, so
that every object the database refers to is included:

```bash
docker compose exec spesen spesen backup /data/backup-$(date +%F)
rclone copy s3:<bucket> <backup storage>/bucket
```

To restore, copy the objects into an empty bucket, put `spesen.db` on the volume and run `verify`.
Bucket versioning protects against deletion, but it is not a backup of its own.

Restore into a clean location and verify every checksum before switching over:

```bash
docker compose down
# empty volume or new directory, then copy the backup's contents to its root:
#   spesen.db, files/, exports/
docker compose run --rm spesen verify
docker compose run --rm spesen revoke-tokens && docker compose up -d
```

`spesen verify` recomputes the SHA-256 of every receipt original and every exported PDF/ZIP and
compares it with the database; it exits non-zero on any mismatch. The procedure is exercised by
`TestF01FirstWorkingFlow` (backup, restore into a new directory, verify, detect a tampered file).

`spesen revoke-tokens` deletes every agent token (API token) and every login session of every user.
A snapshot holds both as they were then, including tokens revoked and sessions ended since, so run
it before the server accepts requests again, and start the server only once it succeeded (retry it
otherwise); everyone then signs in again and creates new tokens in Settings → Security. Run it
likewise after going back to a version before agent access and up again: older versions keep a
deactivated user's tokens.

## Further rate years

Each start adds bundled rates for years the database does not have yet: domestic and
foreign 2024–2027. The foreign rates for 2027 are provisional until the BMF letter is published;
trips that use them show a warning. Stored and imported rates stay unchanged. The official
sources are listed in [data/README.md](../data/README.md). Import a new official foreign year
from a CSV in the format of `data/foreign-rates-2026.csv`:

```bash
docker compose exec spesen spesen import-rates 2027 /data/foreign-rates-2027.csv "BMF-Schreiben Reisekosten 2027"
docker compose restart spesen
```

The import validates header, year, country mapping, unique keys and amounts and names the failing
row. It creates a new revision; submitted claims keep the rates frozen in their snapshot.
Administrators can override a single meal or lodging rate with a reason under "Verwaltung"; a later
import of that year replaces the override. Mileage rates cannot be overridden there.
Domestic rates for a new year are added in `internal/rates` and arrive with the next release.

## Releases

Releases are automated via [release-please](https://github.com/googleapis/release-please):
every Conventional Commit push to `main` updates (or opens) a release pull request with the
next version and changelog. Merging that PR tags `vX.Y.Z`, creates the GitHub release, and
triggers the image build, pushing to `ghcr.io/blackdark/spesen` with the
tags `X.Y.Z`, `X.Y` and `latest`.

To build and push an already-tagged version manually (e.g. a hotfix tag created by hand), run
*Actions → Release → Run workflow* with that tag.

## Health

`GET /healthz` returns `ok` when the database is reachable (no secrets). The image's
`HEALTHCHECK` runs `spesen healthcheck`.
