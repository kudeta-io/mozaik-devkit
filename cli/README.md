# Mozaik CLI

`mozaik` creates configuration projects, checks packages and works with your tenant:
signing in, validation, status, storing new versions and activating them. A release is a single
executable for macOS, Linux or Windows that contains the devkit's skill, docs and examples and
the contract schemas of the commit it was built from. It needs nothing else installed: no
Python, Docker, Java, Node or cloud account.

## Install

Download the executable for your OS and CPU from the
[releases](https://github.com/kudeta-io/mozaik-devkit/releases). Assets are named
`mozaik-<version>-<darwin|linux|windows>-<arm64|amd64>` (`.exe` on Windows), with a
`SHA256SUMS` file and one provenance file each. Check the download against `SHA256SUMS`
(`shasum -a 256` on macOS, `sha256sum` on Linux, `Get-FileHash` in PowerShell):

```sh
chmod +x mozaik-0.3.0-darwin-arm64
mkdir -p "$HOME/.local/bin"
cp mozaik-0.3.0-darwin-arm64 "$HOME/.local/bin/mozaik"
mozaik --version
```

On Windows, rename the file to `mozaik.exe` and put it in a folder on your `Path`.
The binaries are statically linked and unsigned: macOS asks to confirm the first run
(right-click, Open), and Windows SmartScreen may ask the same.

## Create and check a configuration

```sh
mozaik init my-company --template minimal
cd my-company
mozaik validate
```

`init` creates a package, project settings, editor schemas and Make shortcuts, and
refuses a non-empty directory. Commit these; never commit `.local/` or credentials.

`mozaik validate` first checks locally: the package and module structure and every
definition against the contract schemas. It also reads each app's bundle: a listed file that is
missing, or an app without the Mozaik app SDK, is an error; code the app sandbox will not run as
written (`style="…"` attributes, inline scripts, `localStorage`, `_blank` links, network calls) is
a warning, because the tenant accepts it. With a tenant connected it then sends the
package to the tenant, whose validation is authoritative: module composition, processes,
cross-references and generated documents are checked only there. `--local` runs only the
local check.

## Module sources

A module selection in `package-manifest.json` may take the module from outside the package with
`source`: `{"path": "../../modules/crm"}` (relative to the package) or
`{"git": "https://github.com/acme/mozaik-modules", "ref": "v1.2.0", "dir": "modules/crm"}`.
Every command that reads the package (`validate`, also with `--local`, `status`, `push`,
`review`, `activate`, `seed`) first copies each source to `modules/<key>` of a temporary copy and
sends the selection as `path: modules/<key>`; the tenant never sees a source. Git runs as you
(your SSH keys and credential helpers) and fetched repositories are cached in your user cache
folder.

```sh
mozaik sources update              # fetch every git source's ref again, rewrite the lock
mozaik sources update --key crm    # only the selection with key crm
mozaik sources assemble --out ../assembled   # write the package as the tenant receives it
```

`sources assemble --out DIR [PACKAGE_DIR]` writes the files `validate` and `push` send (sources
copied to `modules/<key>`, no hidden, build or unselected module files, no lock, plus the
generated `checksums.sha256`) to `DIR`, which must be new or empty and outside the package. It
checks sources and uses and writes the lock as `validate` does; a package without sources is
written as sent. Use it to run another validator, such as the platform's Java package validator
in CI, on what the tenant receives. `PACKAGE_DIR` defaults to this project's package.

`mozaik.sources.lock.json`, next to `package-manifest.json`, records each git source's commit
and a sha256 of its files; it is written the first time a git source is used, and later commands
use the recorded commit. Commit it. A ref, repository or `dir` changed without
`sources update`, symbolic links, an absolute or `..` path, a module whose key or namespace
differs from its selection, two selections producing the same `modules/<key>`, and a
`modules/<key>` folder already in the package are refused with the selection's name. See
`docs/concepts/configuration-packages.md`.

## Tenant commands

```sh
mozaik tenant login --api-url https://api.example.com/api/v1   # then pick your tenant
mozaik status          # ACTIVE, STORED or CHANGED, with files changed since active
mozaik validate        # local check, then the tenant's validation
mozaik push            # store the checkout as a new inactive version
mozaik seed            # create the people and groups it seeds that the tenant lacks,
                       # and load the datasets and documents mozaik.json seeds
mozaik review          # what activating it would change, and whether anything blocks it
mozaik activate        # activate it, after you type its version label to confirm
mozaik dataset list    # each dataset table's rows and status
mozaik dataset sql "SELECT client, sum(amount) FROM gold.revenue GROUP BY client LIMIT 20"
mozaik dataset query gold revenue_by_month --param year=2026
mozaik dataset import gold revenue revenue.csv   # asks before replacing the table
mozaik secret list     # the declared secrets, and whether each has a value
mozaik secret set bi.crm-password --from-file crm.pw   # or typed, hidden; never an argument
mozaik secret unset bi.crm-password
mozaik secret set bi.crm-password --version <id>   # a pushed version that adds the secret, before activating
mozaik members anna   # members whose e-mail or name contains anna, with their user id
```

`tenant login` signs you in through your browser, then lists the tenants your account
belongs to. With one tenant it uses it; with several it asks which one, by number or key.
`--tenant <key>` (or the tenant id) picks one directly, also without a terminal, and
switches a project to another tenant. Signing in again keeps the project's tenant.

Automation, such as a deploy pipeline, signs in without a browser:

```sh
printf '%s\n' "$ADMIN_PASSWORD" | mozaik tenant login --api-url https://api.example.com/api/v1 \
  --tenant <key> --username admin@example.com --password-stdin
```

The password is read from standard input, never from an argument, and goes only to the
tenant's identity provider, through its public `mozaik-automation` client (the password
grant; the platform chart's `keycloak.automationClient`, off by default and enabled per environment; `--client-id` names
another). The sign-in is that user's, with the same tenant membership and role as in the
browser, and is kept and refreshed the same way. Use a dedicated account that is a member of
only the tenants it deploys, never a platform administrator. An account that needs an action
in the browser first (a temporary password, a second factor) is refused.

You sign in in the browser with your own account; the commands act with your tenant role.
The sign-in uses the public `mozaik-authoring` client on `http://127.0.0.1:39178/callback`;
tokens are kept, refreshed, under `~/.config/mozaik/tenants` (`%AppData%\mozaik\tenants`
on Windows; `MOZAIK_CONFIG_HOME` overrides both) readable only by you, never in the
project. `push` adds a new version of the active configuration (or
`--from <id>`) and never activates; identical content reports the version already stored.
The tenant keeps one content per version label. A package without `metadata.version`
gets a label named after its content (`sha-…`), so changed content is always a new version;
one with `metadata.version` needs it raised (1.0.0, then 1.0.1, ...) before each push of
changed content.
`seed` creates the units, people and relations a version's organization seeds name and
the tenant lacks; it shows them and asks first (`--dry-run` only shows, `--yes` in scripts)
and never changes or removes what the tenant has, which owns its organization. A seeded
person whose email matches a member becomes that member; seeds never grant
administrator roles. `seed` then loads the datasets and imports the document sets the configuration's `seed` names
(see [Seed data](#seed-data)). `review` and `activate` take a version id, or else act on the version holding this
checkout's package. `activate` reviews again, asks you to confirm in the terminal
(`--yes` in scripts), and runs the tenant's durable steps (release preparation, runtime
preparation, publication) bound to the reviewed revision, package hash and active
version: if any of them changed since the review, the tenant refuses. A step the tenant
blocks is reported with its codes; after fixing the cause, or after an interruption, run
`activate` again and it resumes where it stopped. A version that was active before is
restored: the tenant publishes the release it kept for it, without preparing it again (the
result says `"restored": true`). Activating changes the live tenant, and
activating the previous version again is not guaranteed to undo every effect.
For a server with its own certificate authority set `MOZAIK_CA_FILE`.

## Coding agents (Claude Code)

```sh
mozaik tenant login --api-url https://api.example.com/api/v1
mozaik kit install
claude
```

`kit install` writes the skills to `.claude/skills`, the reference kit to
`.mozaik-authoring/<digest>` and a managed block to `CLAUDE.md`, preserving the rest of
that file. Once the project has a tenant (from `tenant login`) it adds that tenant's authoring MCP server to
`.mcp.json` without touching other servers; in Claude Code run `/mcp` and authenticate
with your own account. No token is written to the project. A skill you edited is never
overwritten; reconcile it first. Re-run after installing a newer CLI.

## Multiple configurations

```sh
mozaik --config support init . --add --name my-company
mozaik --config support validate
```

Each entry in `mozaik.json` selects its own package and optionally its tenant:

```json
{
  "schemaVersion": 1,
  "defaultConfiguration": "support",
  "configurations": {
    "support": {
      "package": "configurations/support",
      "tenant": { "apiUrl": "https://api.example.com/api/v1", "id": "<tenant-id>" }
    }
  }
}
```

Hooks (`seed`, `test` and `run-script`) were removed in 0.3.0: a `hooks` entry in
`mozaik.json` is ignored with a notice. Seed a tenant through the platform APIs.

## Seed data

A configuration can name rows to load into the tenant's datasets, for a demo or a test tenant:

```json
"configurations": {
  "support": {
    "package": "configurations/support",
    "seed": {
      "datasets": {
        "gold": { "from": "data/gold", "mode": "replace" }
      }
    }
  }
}
```

The rows are not part of the package: `push` does not send them, and changing them makes no new
version. `mozaik seed` loads them after the organization, through the tenant's dataset imports
(a REPLACE import per table, in batches, committed whole or not at all). It never starts a
workflow or calls an AI model.

- The key is the dataset's name (as `mozaik dataset list` shows it) or its definition key. The
  package must declare the dataset and every table, and the tenant's active version must hold it.
- `from` is the folder of the dataset's files, relative to the project folder (it may lie
  outside it, never absolute). With a `manifest.json`, its `tables` give each table's `sha256`
  (and `file`, `<table>.csv` by default) and every file must match; without one, each
  `<table>.csv` is a table. Files are CSV with a header row; an empty cell is null.
- `mode` is `replace` (the default) or `once`. `replace` loads a table again when its file
  changed, or when another import replaced what the seed loaded; `once` loads only into an
  empty table and never overwrites the tenant's rows.

Nothing is stored on the machine that seeds. Each import begins with an idempotency key made from
the dataset, the table and the file's SHA-256, and the tenant reports, for each table, the key of
the import that last committed: when it is the file's, the table is unchanged and nothing is
sent. An interrupted import is resumed by the next run.

`mozaik seed --dry-run` prints the plan, one line per table: `+` load, `~` replace, `=`
unchanged, `-` skipped (mode `once`, the table is not empty). `--json` adds `datasets` to the
organization result, each with its tables' `action` (`load`, `replace`, `unchanged`, `skip`),
the file's `rows`, the table's `tenantRows` and, once applied, the `import` that loaded it.
`mozaik validate --local` checks the seed: the folder exists, its files match their manifest and
the package declares the dataset and its tables; an error names the field in `mozaik.json`.

### Seed documents

`seed` also takes `documents`, folders of documents to create through the tenant's document
imports, with their type, metadata, text, dossiers, access and source history:

```json
"seed": {
  "documents": {
    "library": { "from": "data/library", "mode": "replace", "stages": "fill-gaps" }
  }
}
```

The folder holds `documents.jsonl` (one document per line) and the files it names, and
optionally `dossiers.json`. `mode` is `replace` (import the set again when it changed; the tenant
updates the documents that changed) or `once`; `stages` says which ingestion stages run for
documents that do not say. A set whose content was imported is unchanged and nothing is sent.
`mozaik documents import FOLDER --system NAME` imports such a folder from another system, keeping
its ids. The format, the stages and the API are in
[Seeding and importing documents](../docs/how-to/document-imports.md).

## Build a release

From a devkit checkout with Go (`go.mod` pins the toolchain and every module):

```sh
go test ./...
go run ./cli/release            # all six executables into .local/cli-dist
go run ./cli/release --host     # only this machine's
go run ./cli/release --version 1.4.0-main.42 --output DIR   # named after and reporting that version
```

One machine builds every OS and CPU, and builds are reproducible: the same commit gives
the same bytes anywhere, so a release can be checked by rebuilding it. Releases use
committed sources unless `--allow-dirty` is given. `go run ./cli/release --publish
.local/cli-dist` verifies every executable against its provenance and `SHA256SUMS` and
creates the `cli-v<version>` prerelease with `gh`; never replace an existing version's.
