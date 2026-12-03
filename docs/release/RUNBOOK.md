# ws-release runbook

`ws-release` is the workspace-spec release coordinator. MVP scope is
read-only analysis plus explicit local mutations; it never publishes to npm,
crates.io, or a remote registry, and `tag` creates local annotated tags unless
`--push` is passed.

Build/run from the workspace-spec root:

```sh
cd cmd/ws-release
GOWORK=off go run . doctor --root ../..
GOWORK=off go run . diff --from v0.3.0 --to HEAD
GOWORK=off go run . plan --from v0.3.0 --to HEAD --bindings v0.5.0
GOWORK=off go run . gate --root ../..
```

## Release flow

1. `doctor` verifies local tools and records external credential blockers.
2. `diff` classifies changes: contract paths are never auto-classified.
3. `plan` suggests the next bindings version. If a contract change cannot be
   classified, it fails closed and requires `--bump patch|minor|major`.
4. `regen` runs `npm run gen` on a clean worktree (`--allow-dirty` overrides).
5. Review `git diff`. If intended, update snapshots with
   `node scripts/check-bindings-golden.mjs --update` and review that diff too.
6. `gate` runs the local subset: clean worktree, Gate 0 golden check, migrated
   MANIFEST self-check. Full CI remains authoritative.
7. `tag` creates local annotated tags only. Push tags explicitly after CI is
   green and consumers have been updated.

## Propagation

```sh
# plan only (default)
GOWORK=off go run . propagate --spec v0.5.0 --bindings v0.6.0
# apply to known, unblocked consumers (bindings/gpui, sqltui-main, dbstudio)
GOWORK=off go run . propagate --spec v0.5.0 --bindings v0.6.0 --apply
```

`tabula` remains blocked on cnb.cool `GH_PAT`; `polydb` syncs its vendored
`contracts/spec` manually. The command reports both instead of pretending to
update them.

## MVP boundaries

- `propagate` emits a dependency-update plan; it does not rewrite consumer
  repositories.
- `polydb` is report-only: its vendored `contracts/spec` is synced manually.
- npm/crates.io publishing is out of scope.
- CNB credentials cannot be configured locally; see `CREDENTIALS.md`.
