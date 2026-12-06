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
- v1.0.0 released via release-please (PR #3 merged); keep using release-please for future releases (no competing release flows).
- Release workflow: `.github/workflows/release-please.yml` runs release-please on `main` and runs GoReleaser when a release is created.
- Distribution: GoReleaser publishes GitHub release artifacts and a Homebrew cask `bottleneck-scanner` in `LunaticConglomerateLLC/homebrew-tap` (`homebrew_casks`).
- Tap publishing requires secret `HOMEBREW_TAP_GITHUB_TOKEN` in this repo (fine-grained PAT, Contents: Read/Write scoped to `LunaticConglomerateLLC/homebrew-tap` only).
- macOS release binaries are codesigned+notarized via GoReleaser `notarize.macos` (quill, cross-platform). Release secrets: `MACOS_SIGN_P12` (base64 Developer ID Application .p12), `MACOS_SIGN_PASSWORD`, `MACOS_NOTARY_KEY` (base64 App Store Connect API key .p8), `MACOS_NOTARY_KEY_ID`, `MACOS_NOTARY_ISSUER_ID`. Notarization is gated by `isEnvSet "MACOS_SIGN_P12"` so non-release/snapshot builds work without secrets.
- README keeps a Gatekeeper/quarantine workaround note for older unsigned installs.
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
- PR7c done: `--version` output + GoReleaser ldflags; README Homebrew install instructions (#11 merged).
- PR8 in progress: macOS codesign+notarization (`notarize.macos`/quill) wired in GoReleaser/release workflow; secrets required for release notarization.
