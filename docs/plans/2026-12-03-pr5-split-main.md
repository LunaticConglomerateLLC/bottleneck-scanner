# PR5 Split main.go Implementation Plan

> For the executing agent: use godmode:inline-execution.

**Goal:** Split monolithic `main.go` into focused same-package Go files without behavior changes.
**Design:** Roadmap PR5 (AGENT.md). No product behavior change.
**Architecture:** Keep package `main`; move declarations by responsibility into new files; preserve function bodies and tests.
**Stack:** Go 1.25.x, stdlib, `gopkg.in/yaml.v3`.

## Global Constraints
- Separate PR, conventional commit.
- Maintain `AGENT.md`; update README/docs only if needed by behavior/install/release changes (structure-only here, so unlikely).
- Do not include godmode skills in PR body.
- Keep behavior identical; existing tests must pass.

## Review Focus
- Package/import cycles or missing imports after split.
- Accidental name/signature changes breaking tests.
- Lost functions/constants during copy/move.
- `go vet ./...` and `go test ./...` must pass.

## File Map
| File | Action | Responsibility |
|---|---|---|
| `main.go` | Modify | CLI entry (`main`), team orchestration entrypoint |
| `types.go` | Create | Shared types/constants/flag types |
| `fetch.go` | Create | GitHub GraphQL fetch, options, retries |
| `report.go` | Create | Report rendering, JSON/table/summary/full, member/SA sections |
| `analysis.go` | Create | Analysis/stats/histogram/forecast/filterOutliers and calc helpers |
| `util.go` | Create | Small shared helpers (`toSet`, `annotateServiceAccounts`, `humanizeDuration*`, `parseDateFlag`, `limitString`) |
| `AGENT.md` | Modify | Mark PR4 done, PR5 in progress |

## Tasks
### Task 1: Baseline and plan
- [x] Baseline `go test ./...` green in worktree.
- [x] Save plan.

### Task 2: Split files
- [ ] Create `types.go` with type/const declarations and required imports.
- [ ] Create `fetch.go` with fetch-related declarations.
- [ ] Create `report.go` with report/render declarations.
- [ ] Create `analysis.go` with analysis/stats/calc declarations.
- [ ] Create `util.go` with shared helpers.
- [ ] Reduce `main.go` to CLI/orchestration only; keep package/imports correct.
- [ ] Run `gofmt -w` on touched Go files.

### Task 3: Verify
- [ ] Run `go vet ./...` - expect clean exit.
- [ ] Run `go test ./...` - expect all packages pass.

### Task 4: Docs and commit
- [ ] Update `AGENT.md` status.
- [ ] Commit with conventional message.
