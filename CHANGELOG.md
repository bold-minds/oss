# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed
- CI is now one workflow meant to be copied unchanged into every
  bold-minds Go library, with two per-repo values (`COVERAGE_GIST_ID`,
  `COVERAGE_FLOOR`). Jobs: lint (gofmt, go vet, go mod tidy,
  golangci-lint v2.15.0), test (Linux, macOS, Windows on the `go.mod`
  version and stable Go; race detector on Linux; benchmark smoke run;
  coverage floor and gist badge), govulncheck, and `ci-ok` as the single
  required check. Actions are pinned to commit SHAs.
- CodeQL runs on pushes to `main`, pull requests and weekly. It was
  manual-only and had never run.
- `.golangci.yml` rewritten for the v2 schema with no per-repo values:
  standard linters plus errorlint, godox, gosec, misspell, nolintlint,
  unconvert, and gofmt as a formatter. The depguard allow-list and the
  blanket test-file exclusions are gone.
- The example package is a dependency-free `Slug` function with table
  tests, a fuzz test, `Example` functions and a benchmark. `go.mod` has
  no requirements.
- `README.md` describes the template and how to use it; the placeholder
  README for new libraries is `README.template.md`.
- `scripts/github-oss-setup.sh` takes the repository from its argument
  or the git remote instead of a hard-coded name, requires the `ci-ok`
  check, and turns on private vulnerability reporting.
- `scripts/validate.sh` runs gofmt and the golangci-lint version CI pins,
  reads the minimum Go version from `go.mod`, and works with macOS grep.
- `.github/oss_setup.md` is now the repository security settings
  checklist; `scripts/README.md` lists the steps `validate.sh` runs.
- Dependabot groups GitHub Actions updates; invalid assignee and label
  settings removed.

### Removed
- The `bold-minds/id` dependency and the ULID example code.
- The hard-coded `Version` constant, which had drifted from the tags.
- The `examples/` program; `Example` functions replace it.
- `.windsurf/`, `.vscode/settings.json` and `.golangci.reference.v2.yml`,
  which every library created from the template inherited.

### Fixed
- gofmt now reports no files.

## [1.0.1] - 2026-12-08

### Changed
- CI targets Go 1.26 and checks `go.sum` only when the file exists, so
  libraries without dependencies pass.
- Badges are served by shields.io directly; the self-hosted badge JSON
  files and the job that committed them are gone.
- Security policy, contributing guide, `.gitignore`, Dependabot and
  golangci-lint configuration made the same across the bold-minds
  libraries.
- Dependencies: actions/checkout v7, actions/setup-go v7,
  github/codeql-action v4.37.4, testify v1.12.0.

### Added
- `.windsurf/rules` editor-agent rule files (removed again in the next
  release).

### Fixed
- `scripts/github-oss-setup.sh` default repository name.
- Badge job queried another repository's alerts.

## [1.0.0] - 2025-08-09

### Added
- Go library template for bold-minds projects.
- Example package using `bold-minds/id` for ULID generation, validation,
  timestamp extraction and comparison.
- Tests with stretchr/testify (91.7% coverage) and benchmarks.
- `scripts/validate.sh` (lint, build, tests, coverage) and
  `scripts/github-oss-setup.sh` (repository security settings).
- CI workflow with generated status badges, CodeQL workflow,
  golangci-lint configuration.
- README with placeholders for new libraries.

[Unreleased]: https://github.com/bold-minds/oss/compare/v1.0.1...HEAD
[1.0.1]: https://github.com/bold-minds/oss/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/bold-minds/oss/releases/tag/v1.0.0
