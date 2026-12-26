# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

> **For maintainers:** The GitHub Release body is generated
> automatically by GoReleaser from commit messages grouped by
> Conventional Commits type, plus a static install footer.
> The `[Unreleased]` section in this file is the canonical
> human-written summary and is linked from the release body.

## [Unreleased]

### Added
- `catnet --version` (or `-v`) prints the version information, the same output as `catnet version` ([#105](https://github.com/catnet-io/catnet/issues/105)).
- Release candidates can be installed with Homebrew and Scoop, as the separate package `catnet-beta`. It moves to the final version when that comes out. `catnet` still receives only final versions.
- `scan --skip-discovery` tests the ports of every target without checking first whether it is up.
- Continuous integration runs the tests on Windows and macOS.
- After a release, the published packages are downloaded and run on Linux, Windows and macOS, on x86_64 and arm64.

### Changed
- Invalid ports, thread counts and timeouts now fail with exit code 1 instead of being accepted or silently replaced ([#103](https://github.com/catnet-io/catnet/issues/103)).
- CI: jobs run with the minimum token permissions, tools are pinned to exact versions, and unformatted code or a drop below the minimum test coverage fails the build.
- Releases: a tag is refused when it is not SemVer, is not on `main`, or has no changelog section. Release candidates are marked as pre-releases.
- The website and user documentation moved to [catnet-io.github.io](https://catnet-io.github.io/).

### Removed
- The GitHub Pages site in `docs/`. `docs/architecture.md` stays.

### Fixed
- Color codes no longer appear as text in the classic Windows console, and the `NO_COLOR` variable turns colors off.
- Unused addresses are no longer listed as alive when a router or a virtual network answers ARP for all of them.
- Hosts that ignore ping, such as Windows by default, are found through TCP connections and, on Linux and Windows, the neighbour table. Scans also work when the `ping` program is missing.
- IPv6 targets fail with a clear error instead of being reported as dead, and XML exports include open ports.
- `catnet export` writes the converted data to stdout instead of stderr, so redirects and pipes work ([#100](https://github.com/catnet-io/catnet/issues/100)).
- `scan --output` also works with the default format, and an invalid path fails before the scan starts ([#101](https://github.com/catnet-io/catnet/issues/101)).
- An interrupted or timed-out scan with `--format json` writes the hosts found so far and sets `"incomplete": true` ([#102](https://github.com/catnet-io/catnet/issues/102)).
- Fixed CSP inline JavaScript security vulnerability on GitHub Pages landing page (`docs/`) by extracting inline scripts into `docs/assets/js/main.js` and removing `'unsafe-inline'` from the `script-src` directive in `docs/_includes/head-custom.html`.
- Refactored `docs/assets/js/main.js` to eliminate `innerHTML`, `execCommand`, `var` declarations, and `console.error` to resolve Codacy static code analysis security and quality violations.

## [0.6.0] - 2026-07-25

### Added
- Support for `'auto'` target subnet detection in `scan` command (#82).
- Added Rule 11 in `AGENTS.md` requiring explicit human user review and approval for any landing page (`docs/`) modifications.

### Changed
- Improved GitHub Pages landing page (`docs/`): added discreet code copy buttons (`.copy-btn`) with inline visual feedback, replaced confusing source zip/tarball download CTAs with "Latest Release" link, and relocated status badges (Release, CI, License) below the tagline hero banner.
- Updated project landing page (`docs/index.md`) with official Homebrew (`catnet-io/tap/catnet`) and Scoop (`catnet-io/scoop-bucket`) package manager installation options in the 30-second quick install section.

### Fixed
- Fixed GitHub Pages navigation link in `docs/_config.yml` to use site baseurl `/catnet/` path instead of root domain path (`/`).
- Clarified `--output` flag description and added `catnet export` subcommand flag reference table in `docs/index.md`.
- Resolved Codacy/staticcheck SA1012 context annotations and race conditions in integration tests.

## [0.5.1] - 2026-07-24

### Fixed
- Fixed Mojibake character encoding (`â€”`) in human output handler (`internal/cli/output/human.go`) for missing fields by using proper UTF-8 em-dash sequence.
- Fixed missing target validation error message output for `scan` and `export` commands when arguments are omitted.
- Added missing `govulncheck.yml` workflow (`Govulncheck / govulncheck`) pinned to full length commit SHA (`032d45514ae346b1db93c04b0c90b841c370344f`), and refactored `pr-rules-enforcer.yml` commit iteration to fulfill required status checks on branch protection.
- Fixed GoReleaser v2 deprecations (`archives.ids` and `homebrew_casks`) in `.goreleaser.yml` and improved installation documentation with OS/arch auto-detection and SHA-256 checksum verification.
- Updated Content Security Policy (CSP) meta tag in `docs/_includes/head-custom.html` to support Google Analytics scripts, styles, and telemetry.
- Refactored export path handling in `internal/cli/export.go` to use `filepath.Clean` for path normalization.
- Fixed version output string and documentation to display `engine` instead of obsolete `catnet-core` label in `catnet version`.

### Changed
- Bumped GitHub Actions `actions/setup-go` to v7 and `actions/checkout` to v7 across CI workflows.

### Added
- Added Homebrew (`catnet-io/homebrew-tap`) and Scoop (`catnet-io/scoop-bucket`) package manager release distribution configurations in GoReleaser and updated installation documentation.
- Added hard rules in `AGENTS.md` requiring CI status check alignment, GoReleaser schema checks, commit SHA pinning, and mandatory `develop` branch targeting for PRs.
- Added hard rule in `AGENTS.md` prohibiting unauthorized dependency downgrades.


## [0.4.0] - 2026-07-18

### Added
- Scaffolding and setup of GitHub Pages landing page using the Jekyll Cayman theme.
- GoReleaser template customization with a release footer and statically-linked binary matrix.
- Linter integration (`golangci-lint`) in GitHub Actions workflows.
- Integration tests coverage for export commands error handling.
- Local development helper script `dev-replace.sh` to manage engine module replacement.

### Changed
- Updated `engine` dependency to `v0.5.1` (bringing async dispatcher, performance improvements, and unified worker paths).
- Updated minimum Go version requirement to `1.26.5`.
- Updated repository and ecosystem references to `catnet-io` organization.

### Fixed
- Fixed Cobra flag check in `export` subcommand to handle error on marking format required.
- Resolved deprecation warning for `engine.StartScan` by adding inline `nolint:staticcheck` annotations.
- Handled potential file write and signal errors in integration tests to resolve code review findings.
- Cleaned up unused JSON output helper function.

## [0.2.0] - 2026-06-23

### Changed
- `export --format` flag is now local to the export subcommand and required. It no longer inherits the root `--format` value. Existing scripts that relied on `catnet --format csv export input.json` must be updated to `catnet export input.json --format csv`. (Resolves analysis finding C8.)
- Updated catnet-core dependency from development pseudo-version to stable v0.2.0.
- All repository comments, documentation strings, and user-facing messages standardized to English. No functional changes.

### Fixed
- Integration tests no longer share Cobra flag state between cases. `TestMain` now resets `rootCmd` before each test. (Resolves analysis finding C6.)
- `os.Stdout` pipe is now always restored via `defer` in integration tests, preventing file descriptor leaks on early test failure. (Resolves analysis finding C7.)
- `TestScanCancelledByContext` rewritten as a subprocess test. Signal is sent only to the child process, eliminating risk of terminating the test runner. (Resolves analysis finding C10.)

### Added
- Unit tests for `output/human.go` and `output/json.go` using an injected `io.Writer`. Coverage now includes TTY detection fallback and color flag propagation. (Resolves analysis finding C9.)

## [0.1.0] - 2026-06-06

### Added
- Initial scaffolding of the CLI repository (`github.com/catnet-io/catnet`).
- Cobra CLI structure with `root`, `scan`, `export`, and `version` subcommands.
- Graceful cancellation handling via `context` and `os/signal` (Exit Code 130).
- Human-readable output formatting with progress bars and terminal color support.
- JSON output formatting for CI/CD and scriptability.
- Feature to re-export previous JSON scans into CSV, XML, and JSON.
- GitHub Actions CI pipelines for cross-compilation (Windows, macOS, Linux).
- GoReleaser configuration for automated binary publishing.
- Integration tests simulating End-to-End behavior via `127.0.0.1` loopback.

[unreleased]: https://github.com/catnet-io/catnet/compare/v0.6.0...HEAD
[0.6.0]: https://github.com/catnet-io/catnet/compare/v0.5.1...v0.6.0
[0.5.1]: https://github.com/catnet-io/catnet/compare/v0.4.0...v0.5.1
[0.4.0]: https://github.com/catnet-io/catnet/compare/v0.2.0...v0.4.0
[0.2.0]: https://github.com/catnet-io/catnet/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/catnet-io/catnet/compare/2721a3346032d02831f4f0594ad6332a57c4f145...v0.1.0
