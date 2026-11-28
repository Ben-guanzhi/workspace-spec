# OpenAPI / AsyncAPI ownership

`polydb/spec/openapi.yaml` and `polydb/spec/asyncapi.yaml` are migrated here as
product-owned contracts:

- **Owner:** `polydb-web` (L4 Web 线)
- **Scope:** HTTP/WS surface of the independent Web product only.
- **Kernel surface:** MUST NOT duplicate kernel contracts; it consumes the
  generated Go binding from `gen/go` and the MCP facade from `mcp-facade`.

Migration policy: `polydb/spec/` remains a shim pointing here for two release
cycles, then is deleted. Until then, this directory is authoritative: any change
to `polydb/spec/*.yaml` must be mirrored here in the same PR.
