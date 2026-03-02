---
code: IDX-21
id: null
databaseId: null
number: null
url: null
title: "ci: align workflow and tool checks with Typical Go"
issueType: null
labels: []
assignees:
  - kamilsk
milestone: null
parent: null
issueFields: {}
state: OPEN
stateReason: null
duplicateOf: null
createdAt: null
updatedAt: null
lastEditedAt: null
closedAt: null
---

# ci: align workflow and tool checks with Typical Go

## Motivation

Indexit was created from `go-tool` at `efe80d1`. Use `go-tool v1.2.2` as the reference for aligning its build and release infrastructure.

## Acceptance criteria

- [x] External GitHub Actions use full commit SHAs with their release tags in comments. Every pin resolves to the version already used by indexit.
- [x] Changes to inputs of the tool version check trigger it in pull requests and on main. The Go compile check and benchmark targets work without `uuidgen`.
- [x] Workflow lint, tool pin validation, release helper tests and the Go compile check pass locally.
- [x] Run the GoReleaser version from go-tool v1.2.2 in CI, delivery and cache warmup. A local snapshot contains the four existing platform archives with the CLI, license and agent skill, and its checksums verify.
- [x] Match the template Dependabot schedule, grouping and cooldown, including version updates for tools. A tools-only PR runs CI with the golangci-lint version in tools/go.mod without a second pin.
- [x] The repository settings schema validates with the current CUE version and the CUE upgrade proposed in #172. Existing key and value constraints still apply.
- [ ] Run Hugs readiness checks in CI for the Formula, changelog, installer, skill and Go module. Validate the working copy and catalog ownership without publishing.
- [ ] Release stable tags through the reusable `cd.hub.yml` with one publisher per channel. Every publisher receives the same five links tied to the signed tag, and a missing link stops publication. A failed channel can be retried without rebuilding an immutable GitHub release. RC and snapshot builds leave the catalogs alone.
- [ ] Reconcile local tool targets and release workflows with the template in subsequent changes. Validate release snapshots and publication channels while preserving the CLI, archive layout and Homebrew service contract.
