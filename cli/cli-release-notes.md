Mozaik CLI for macOS, Linux and Windows, each for amd64 and arm64.

0.3.0: the CLI is rewritten in Go and ships for Windows too. Commands and project files
are unchanged, except that hooks are removed: `mozaik test` and `mozaik run-script`
are gone, and a `hooks` entry in `mozaik.json` is ignored with a notice. Sign-ins stay under
`~/.config/mozaik` on macOS and Linux and use `%AppData%\mozaik` on Windows, readable
only by you.

New: `mozaik review` shows what activating a stored version would change, and
`mozaik activate` activates it after you type its version label (`--yes` in scripts). It
runs the tenant's durable release, runtime and publication steps bound to what was
reviewed, and resumes after an interruption.

New: `mozaik seed` creates the people, groups and relations a version's organization
seeds name and the tenant lacks, after showing them (`--dry-run`, `--yes`). Packages no
longer define users: the tenant owns its organization and the package only seeds it.

New: `mozaik dataset` lists the tenant's datasets, runs a SELECT or a named query with your
access (`sql`, `query`), and imports a CSV or JSON file into a table (`import`): in batches,
after showing what it replaces and asking, and recognising a rerun of the same file. A
large import is committed by the tenant in the background; the command waits for it.

New: `mozaik secret` lists the secrets the active version declares and whether each has a
value (`list`), and sets or removes a value (`set`, `unset`), for tenant owners and
administrators. A value is read from `--from-file`, from standard input, or typed twice
without being shown; never from the command line, and it is never shown back.

New: `mozaik validate` reads each app's bundle. A listed file that is missing, or an app without
the Mozaik app SDK, is an error; code the app sandbox will not run as written is a warning.
A call the app's permissions do not grant, such as a dataset query or a service key that is not
listed, is a warning too.

New: `mozaik dataset feed list|run|runs` runs the feeds that fill dataset tables from a
database or HTTP API of yours. `run --dry-run` shows the first rows without changing
anything. Tenant schedules run feeds with the action `platform.dataset.runFeed`.
`mozaik validate` reports a feed whose connection the package does not declare or that
is of the wrong kind, and a schedule that runs a feed the package does not declare.

New: a module selection can take its module from outside the package with `source`: a local
folder or a folder of a git repository (fetched with your own `git`). Every command copies it to
`modules/<key>` before it checks or sends the package, so the tenant receives an ordinary
package. `mozaik.sources.lock.json` pins each git source to a commit and content hash;
`mozaik sources update` resolves the refs again.

New: `mozaik sources assemble --out DIR` writes the package exactly as `validate` and `push`
send it, module sources copied in, to a new or empty folder, so other validators can check it.

New: `mozaik tenant login --username <email> --password-stdin` signs in without a browser, for
automation such as a deploy pipeline: the password is read from standard input and sent only to
the tenant's identity provider (its `mozaik-automation` client). The sign-in is the user's own,
with their tenant role, and is refreshed like a browser sign-in.

New: a configuration in `mozaik.json` can seed datasets (`"seed": {"datasets": {"gold": {"from":
"data/gold", "mode": "replace"}}}`), and `mozaik seed` loads them after the organization through
the tenant's dataset imports. A table whose file is already loaded is unchanged and nothing is
sent; mode `once` fills only an empty table. Nothing is stored locally: the tenant reports which
file each table last loaded. `--dry-run` and `--json` report each table, and `mozaik validate`
checks the folder, its manifest checksums and that the package declares the dataset.

New: a configuration can seed documents (`"seed": {"documents": {"library": {"from":
"data/library"}}}`): a folder of `documents.jsonl` and files, with type, metadata, text, dossiers,
access and source history. `mozaik seed` imports each set through the tenant's document imports,
after the datasets; a set whose content was imported is unchanged, and content the tenant holds is
never sent twice. `mozaik documents import FOLDER --system NAME` imports such a folder from
another system, keeping its ids. Document seeds in packages (`documentSeeds`) are gone.

Fixed: `mozaik validate`, `status`, `push`, `tenant login|logout` and `kit install` refuse an
argument they do not take instead of ignoring it. `mozaik validate some/other/package` used to
check the package of `mozaik.json` and report it as passed; choose another configuration with
`mozaik --config NAME validate`.

Download the executable for your OS and CPU, check it against SHA256SUMS, and place it
on your PATH as `mozaik` (`mozaik.exe` on Windows). The executables are statically linked
and unsigned. Each build is reproducible from its source revision.
