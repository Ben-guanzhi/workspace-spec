# OpenAPI / AsyncAPI ownership

`openapi/` is the authoritative HTTP/WS contract surface for the independent
Web product:

- **Owner:** `polydb-web` (L4).
- **Scope:** HTTP/WS surface of the Web product only.
- **Kernel surface:** MUST NOT duplicate kernel contracts; it consumes the
  generated Go binding from `gen/go` and the MCP facade from `mcp-facade`.
- **Migration status:** the former `polydb/spec/` shim has been deleted. Do not
  recreate a second contract root; changes land here first and generated
  bindings / vendored copies follow in the same reviewed change.

## Versioning rule

OpenAPI/AsyncAPI follow the workspace-spec semver policy:

- **major**: remove/rename paths, operations, fields, response codes, or change
  a field/parameter from optional to required; incompatible status/error
  semantics.
- **minor**: add optional fields, optional parameters, operations, response
  examples, or new endpoints that old consumers can ignore.
- **patch**: description, example, formatting, generator/tooling fixes, or
  metadata where the wire shape is unchanged.

The same policy is enforced by `cmd/ws-release plan`; unclassified changes fail
closed until a human passes `--bump`.
