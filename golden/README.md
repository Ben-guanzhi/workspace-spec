# Generator golden snapshots (Gate 0)

`bindings/<protoDigest>/` pins the generated Go/Rust/TS files for the exact proto
**content** under `proto/`. The digest is SHA-256 over sorted
`relativePath + NUL + LF-normalized content`, truncated to 16 hex characters.
It deliberately does not use `git HEAD`: a generator-only change must update the
same snapshot directory, not create an endless chain of commit-named copies.

Covered outputs: the three aggregate type files, their `go.mod` / `Cargo.toml` /
`package.json` / `tsconfig.json`, and all three `GENERATED.manifest.json` files.
The MCP catalog generator adds its own files to the same allowlist when it lands.

## Check

```sh
node scripts/check-bindings-golden.mjs
```

The check regenerates bindings with a fixed TS package version, normalizes the
commit stamp and manifest `generatedAt`, requires exactly one trailing LF, and
compares every covered file. Any missing, extra, or changed output fails.

## Update (human review required)

```sh
node scripts/check-bindings-golden.mjs --update
git diff -- golden gen
```

Update only after the diff has been reviewed as the intended proto/generator
change. A golden-only PR must not contain unrelated generator or proto edits.
Never update snapshots merely to silence a platform/toolchain difference.

Old proto-digest directories may be retained for one release to aid debugging;
delete them in a separate, explicit cleanup change. Do not delete them in a
normal feature PR.
