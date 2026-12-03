# Credentials matrix — names and status only

Never paste secret values into this repository, CI logs, issue text, or shell
history. Each entry records where the credential is used, the least privilege
required, and whether setup can be performed locally.

| Credential / capability | Used by | Minimum privilege | Setup location | Local setup possible |
| --- | --- | --- | --- | --- |
| `WS_SPEC_CHECKOUT_TOKEN` | bindings GitHub Actions rust job clones private `workspace-spec` | fine-grained PAT, `workspace-spec` Contents: Read | GitHub → bindings → Settings → Secrets | No (GitHub UI) |
| `GH_PAT` | `sqlgpui/.cnb/scripts/prepare-siblings.sh` clones private GitHub repos | fine-grained PAT, read `workspace-spec` and `bindings` | cnb.cool project secrets | No (CNB UI) |
| GitHub push credential | maintainers push commits/tags | Contents: Write on the specific repo | Git Credential Manager / CI OIDC where supported | Only with an authorized local helper |
| npm publish token | future `@workspace/spec-bindings` release | scoped package publish | npm organization settings | No; package remains `private: true` until the org exists |
| crates.io token | future Rust crate publication, if decided | publish token | crates.io account settings | No; current consumers use git/path deps |

## Non-negotiable rules

- Authentication failure is fail-closed. A missing credential makes the
  dependent CI job red; it must not become a silent fallback to a stale copy.
- `prepare-siblings.sh` never stores or echoes `GH_PAT`; the Authorization
  header is constructed transiently.
- CI must not print secrets, Authorization headers, or resolved token values.
- Secret rotation is recorded here as a date only, not as a value.
- Local green does not substitute for versioned-dependency CI green when the
  local checkout uses sibling path dependencies or `go.work`.

## Current external blockers

1. cnb.cool `GH_PAT` is not configured, so tabula cannot safely switch back to
   git+tag dependencies. `prepare-siblings.sh` remains the explicit fallback.
2. npm organization and token are absent, so TS bindings stay local/private.
3. Publishing to crates.io is not part of the MVP release flow.
