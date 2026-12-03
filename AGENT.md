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
- `--report`: `full|summary|table|json` for both single-repo and team modes.
- `--service-accounts`: `separate|exclude|label`.
- Single-repo service accounts: `--service-account <login>` (repeatable/comma-separated). Team service accounts come from team YAML `service_accounts`.
- JSON report shape is defined by `JSONReport`/`JSONRepoStats` in `types.go`; keep README/examples/tests aligned when changing it. Current JSON schema version is `1` (`schema_version`).

## Release model
- Versioning: SemVer via release-please (`release-type: go`), Conventional Commits.
- Open release PR #3 is the current 1.0.0 release vehicle; do not create competing release flows.
- Planned distribution: Homebrew cask `bottleneck-scanner` in org tap via GoReleaser `homebrew_casks`; PAT secret for tap publishing; console binary (no notarization expected).
- When changing behavior/release/install, update `README.md` and relevant docs in the same PR.

## PR roadmap / status
- PR1 done: repo health (#2 merged).
- PR2 done: single-repo CLI parity for `--report` and single-repo SA UX/docs/tests (#4 merged).
- PR3 done: `filterOutliers` non-mutating, rename `GRPCPullRequest`, edge-case tests (#5 merged).
- PR4 done: fetcher robustness/API coverage (retries, date window, open-limit, truncation warnings, fetcher interface) (#6 merged).
- PR5 done: split `main.go` monolith into focused files with no behavior change (#7 merged).
- PR6 in progress: configurable thresholds and JSON schema versioning.
- PR7+: release/homebrew packaging and versioning foundation.
