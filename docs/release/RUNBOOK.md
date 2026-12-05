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

## Release train channels and audit log

`train` coordinates the product-line release groups and runs the gate checks.
It stays dry-run by default (no tag/push is performed); pass `--apply` only
after reviewing the plan and gate report.

Use `--channel` to declare the release channel. The channel is recorded in the
JSON output (`channel`, `summary.channel`) and in the audit log:

| Channel | Compatibility policy |
| --- | --- |
| `stable` (default) | Compatibility promise; may be tagged/promoted to consumers. |
| `beta` | Preview channel; limited compatibility guarantee. |
| `nightly` | **No** compatibility promise; nightly builds only. |

Omitting `--channel` keeps the legacy behavior, which is equivalent to
`stable`. Invalid values are rejected with a `channel` error.

Every `train` run appends one JSON line to the audit log, whether dry-run or
not, so rehearsals are traceable. The default path is
`reports/release-audit.jsonl` under the workspace-spec root; override it with
`--audit-out FILE`. Each entry records `who` (from `USER`/`USERNAME`, falling
back to `unknown`), `when` (RFC3339), `channel`/`policy`, `dryRun`, and the
`gateResults` check names/states/durations.

```sh
# dry-run rehearsal for the nightly channel
GOWORK=off go run . train --root ../.. --channel nightly --json
# custom audit log location
GOWORK=off go run . train --root ../.. --channel beta --audit-out ./my-audit.jsonl
```

## MVP boundaries

- `propagate` emits a dependency-update plan; it does not rewrite consumer
  repositories.
- `polydb` is report-only: its vendored `contracts/spec` is synced manually.
- npm/crates.io publishing is out of scope.
- CNB credentials cannot be configured locally; see `CREDENTIALS.md`.
