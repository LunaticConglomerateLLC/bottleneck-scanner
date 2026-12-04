# AGENT.md

## Project
- `bottleneck-scanner`: Go CLI that analyzes GitHub PR velocity/bottlenecks via `gh api graphql`.
- Module: `bottleneck` (`go.mod`); Go 1.25.x currently in `go.mod`.
- Main code: `main.go` (CLI, fetch, analysis, rendering), `team.go` (team YAML config).

## Development
- Build: `go build -o bottleneck .`
- Install: `go install .`
- Test: `go test ./...`
- Vet: `go vet ./...`
- Format: `gofmt -w` on touched Go files.

## CLI behavior (keep docs in sync)
- Single repo: `bottleneck [flags] <owner/repo>`
- Team: `bottleneck --team team.yml [flags]`
- `--version`: prints version/commit/date and exits.
- `--report`: `full|summary|table|json` for both single-repo and team modes.
- `--service-accounts`: `separate|exclude|label`.
- Single-repo service accounts: `--service-account <login>` (repeatable/comma-separated). Team service accounts come from team YAML `service_accounts`.
- JSON report shape is defined by `JSONReport`/`JSONRepoStats` in `types.go`; keep README/examples/tests aligned when changing it. Current JSON schema version is `1` (`schema_version`).

## Release model
- Versioning: SemVer via release-please (`release-type: go`), Conventional Commits.
- Release PR #3 (`chore(main): release 1.0.0`) is the current release vehicle; do not create competing release flows.
- Release workflow: `.github/workflows/release-please.yml` runs release-please on `main` and runs GoReleaser when a release is created.
- Distribution: GoReleaser publishes GitHub release artifacts and a Homebrew cask `bottleneck-scanner` in `LunaticConglomerateLLC/homebrew-tap` (`homebrew_casks`).
- Tap publishing requires secret `HOMEBREW_TAP_GITHUB_TOKEN` in this repo (fine-grained PAT, Contents: Read/Write scoped to `LunaticConglomerateLLC/homebrew-tap` only).
- Console binary is unsigned; README documents the macOS Gatekeeper/quarantine workaround.
- When changing behavior/release/install, update `README.md` and relevant docs in the same PR.

## PR roadmap / status
- PR1 done: repo health (#2 merged).
- PR2 done: single-repo CLI parity for `--report` and single-repo SA UX/docs/tests (#4 merged).
- PR3 done: `filterOutliers` non-mutating, rename `GRPCPullRequest`, edge-case tests (#5 merged).
- PR4 done: fetcher robustness/API coverage (retries, date window, open-limit, truncation warnings, fetcher interface) (#6 merged).
- PR5 done: split `main.go` monolith into focused files with no behavior change (#7 merged).
- PR6 done: configurable thresholds and JSON schema versioning (#8 merged).
- PR7a done: release/versioning foundation, reconcile with release PR #3, remove disabled release workflow, docs (#9 merged).
- PR7b done: Homebrew cask publishing (`homebrew_casks`) to `LunaticConglomerateLLC/homebrew-tap` (#10 merged).
- PR7c in progress: `--version` output + GoReleaser ldflags; README Homebrew install instructions.
