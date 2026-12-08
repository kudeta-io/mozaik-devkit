# Mozaik devkit

The skill, documentation and example packages for writing Mozaik tenant configuration packages
with a coding agent such as Claude Code, then validating and activating them in your
tenant.

Mozaik is a product of kudeta.io.

This repository is generated from the Mozaik platform sources; changes are made there
and exported here. Its contract schemas are a copy of Mozaik contracts
0.1.0+d6356eb313d3 (digest `34c48070140f`).

## Install in Claude Code

```
/plugin marketplace add kudeta-io/mozaik-devkit
/plugin install mozaik@mozaik-devkit
```

The `mozaik` skill is the entry point. It indexes the documentation in `docs/` and reads
the pages a task needs. Start with [docs/index.md](docs/index.md).

## The mozaik CLI

Download the executable for your OS and CPU from this repository's releases (macOS, Linux
and Windows, each for amd64 and arm64), check it against `SHA256SUMS`, and put it on your
`PATH` as `mozaik` (`mozaik.exe` on Windows). `mozaik init`, `mozaik validate` and
`mozaik kit install` work offline; see [cli/README.md](cli/README.md).

To build it yourself you need Go; `go.mod` pins the toolchain and every module, and Go
fetches that toolchain when yours is older. `go run ./cli/release` builds all six
executables into `.local/cli-dist` with `SHA256SUMS` and one provenance file each, and
`go run ./cli/release --host` builds only yours. The builds are reproducible: the same
commit gives the same bytes on any machine.

## Connect to your tenant

Package files are edited locally. Validating on the server, storing a version and
activating it go through your tenant, signed in as yourself; no tenant API key is
involved.

The plugin above installs the skill and the documentation only. To let Claude act on
your tenant (validate, store and activate packages), add the tenant's authoring MCP server
in one of these ways:

- In your tenant, open Administration: the **Connect Claude** panel shows the exact
  command for your tenant. Copy it and run it in your project.
- With the Mozaik CLI: `mozaik tenant login --api-url https://api.<your domain>/api/v1`
  chooses the tenant after you sign in, then `mozaik kit install` adds its MCP server to
  `.mcp.json`. `mozaik validate` (a local check, then the tenant's validation) and
  `mozaik push` work from the same login.
- By hand: name the tenant by its key, as in its address.

  ```
  claude mcp add-json mozaik '{"type":"http","url":"https://api.<your domain>/api/v1/admin/authoring/mcp","headers":{"X-Tenant-Id":"<tenant key>"},"oauth":{"clientId":"mozaik-authoring","callbackPort":39177}}'
  ```

Then open `/mcp` in Claude Code and sign in with your Mozaik account. Only tenant owners
and administrators can connect.

[docs/how-to/admin-cycle.md](docs/how-to/admin-cycle.md) describes the whole cycle, and
[docs/how-to/authoring-environments.md](docs/how-to/authoring-environments.md) what each
environment can do.

## Contents

- `skills/mozaik/`: the agent skill, the entry point.
- `docs/`: the authoring documentation: `index.md`, one page per concept in `concepts/` and
  the procedures in `how-to/`.
- `examples/`: complete example packages.
- `contracts/`: the package, module and definition JSON schemas the examples are
  checked against, and the Mozaik app SDK (`runtime/sdk/mozaik-app-sdk.js`) every app copies.
- `evaluations/`: review scenarios the guidance is expected to cover.

## Check

`go test ./...` checks every example against `contracts/`, the skills' links and the CLI.
A server validation stays authoritative: these schemas do not prove that your tenant's
platform version supports a feature.

## Licence

Copyright 2026 kudeta.io. Apache-2.0: see [LICENSE](LICENSE) and [NOTICE](NOTICE).
