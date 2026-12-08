# oss: Go library template

[![tests](https://github.com/bold-minds/oss/actions/workflows/test.yaml/badge.svg?branch=main)](https://github.com/bold-minds/oss/actions/workflows/test.yaml)
[![coverage](https://img.shields.io/endpoint?url=https://gist.githubusercontent.com/clairevnext/7116a04a1f1438d07e4662e8c70e510b/raw/coverage.json)](https://github.com/bold-minds/oss/actions/workflows/test.yaml)
[![codeql](https://github.com/bold-minds/oss/actions/workflows/codeql.yml/badge.svg?branch=main)](https://github.com/bold-minds/oss/actions/workflows/codeql.yml)
[![Go Version](https://img.shields.io/github/go-mod/go-version/bold-minds/oss)](go.mod)

This is a GitHub template repository. The bold-minds Go libraries are
created from it, and it is the source of the CI workflow, lint
configuration and Dependabot settings they share.

The Go code here, a single `Slug` function, is a stand-in. It gives the
tooling something real to test and shows the expected patterns; replace
it with your own package.

## What the template provides

| File | What it does |
|------|--------------|
| [`.github/workflows/test.yaml`](.github/workflows/test.yaml) | CI. **lint**: `gofmt -l`, `go vet`, `go mod tidy` check, golangci-lint. **test**: Linux, macOS and Windows, each on the Go version in `go.mod` and on the latest stable Go; race detector on Linux; every benchmark run once as a smoke test; a coverage floor; a coverage badge written to a gist. **vulncheck**: govulncheck. **ci-ok**: one check that passes only if all the others did, for branch protection. |
| [`.github/workflows/codeql.yml`](.github/workflows/codeql.yml) | CodeQL code scanning on pushes to `main`, pull requests, and weekly. |
| [`.golangci.yml`](.golangci.yml) | golangci-lint v2 configuration: the standard linters plus errorlint, godox, gosec, misspell, nolintlint and unconvert, with gofmt as a formatter. |
| [`.github/dependabot.yml`](.github/dependabot.yml) | Weekly grouped updates for Go modules and for the pinned GitHub Actions. |
| [`scripts/validate.sh`](scripts/validate.sh) | The CI checks that make sense on one machine, in one command. See [`scripts/README.md`](scripts/README.md). |
| [`scripts/github-oss-setup.sh`](scripts/github-oss-setup.sh) | Turns on the repository's security settings and branch protection through the GitHub API. |
| [`.github/oss_setup.md`](.github/oss_setup.md) | The repository settings checklist, including the ones the script cannot set. |
| `SECURITY.md`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `LICENSE`, issue and pull request templates | Community files, ready to use. |
| [`README.template.md`](README.template.md) | The README for the new library, with placeholders. |
| `oss.go`, `*_test.go` | The stand-in package: table-driven tests, a fuzz test, `Example` functions, a benchmark. 100% coverage, no dependencies. |

CI details worth knowing:

- Every action is pinned to a full commit SHA with its version in a
  comment. Dependabot updates both.
- The workflow token is read-only. The coverage badge is written with a
  separate `GIST_TOKEN` secret that can only write gists.
- The oldest Go version tested is read from `go.mod`, and
  `GOTOOLCHAIN=local` stops Go from quietly switching to a newer
  toolchain, so that leg really tests the version `go.mod` declares.
- A new push to a pull request cancels the run it replaces. Runs on
  `main` are never cancelled.

## Create a library from it

1. Create the repository from the template, with the **Use this
   template** button on GitHub or:

   ```bash
   gh repo create bold-minds/NAME --template bold-minds/oss --public --clone
   cd NAME
   ```

2. Set the module path:

   ```bash
   go mod edit -module github.com/bold-minds/NAME
   ```

3. Replace the stand-in package: rewrite `oss.go`, `oss_test.go`,
   `example_test.go` and `bench_test.go` for your code (or delete them
   and add your own), and change `package oss` / `package oss_test` to
   your package name.

4. Make the README:

   ```bash
   git mv -f README.template.md README.md
   ```

   Then replace every `[UPPER_CASE]` placeholder in it (`[REPO_NAME]`,
   `[DESCRIPTION]`, `[PACKAGE_NAME]`, `[FUNCTION]`, `[GIST_OWNER]`,
   `[COVERAGE_GIST_ID]`, ...) and delete the `<!-- -->` notes that
   explain them. This must print nothing when you are done:

   ```bash
   grep -nE '\[[A-Z_]+\]|<!--' README.md
   ```

5. Replace the remaining references to this repository: the advisory
   link in `SECURITY.md`, the fork command in `CONTRIBUTING.md`, and
   the import path in the test files. This must print nothing when you
   are done:

   ```bash
   git grep -n -w 'bold-minds/oss'
   ```

6. Empty `CHANGELOG.md` down to its header and an `## [Unreleased]`
   section.

7. Coverage badge (optional; the workflow skips the badge update until
   it is set up):
   1. Create a public gist with a file named `coverage.json` (any
      content). Its id is the last part of its URL.
   2. In `.github/workflows/test.yaml`, set `COVERAGE_GIST_ID` to that id.
   3. Add a repository secret `GIST_TOKEN` holding a token with only the
      `gist` scope: `gh secret set GIST_TOKEN`.
   4. Use the same id, and the gist owner's username, in the README badge.

8. Set `COVERAGE_FLOOR` in `.github/workflows/test.yaml` (default 80;
   `0` turns the check off) and `COVERAGE_THRESHOLD` in
   `scripts/validate.sh` to the same number.

9. Configure the repository on GitHub:

   ```bash
   ./scripts/github-oss-setup.sh
   ```

   then work through [`.github/oss_setup.md`](.github/oss_setup.md) for
   what the script cannot set.

10. Check everything locally, then push:

    ```bash
    ./scripts/validate.sh
    ```

### Keeping libraries in step

`test.yaml`, `codeql.yml`, `.golangci.yml` and `dependabot.yml` are meant
to be identical in every library except `COVERAGE_GIST_ID` and
`COVERAGE_FLOOR` in `test.yaml`. Change them here first, then copy them
into each library. Nothing syncs them automatically.

## What it deliberately does not do

- **No release automation.** Versions are git tags with a hand-written
  `CHANGELOG.md` entry; pkg.go.dev picks up tags on its own.
- **No benchmark timing in CI.** Shared runners are too noisy for the
  numbers to mean anything, so CI only checks that each benchmark runs.
  Measure on a quiet machine with `benchstat`.
- **No coverage service.** Coverage goes to a gist and shields.io draws
  the badge; no third-party account or upload token.
- **No dependency allow-list.** `go.mod` lists the dependencies,
  Dependabot updates them, and govulncheck checks them.
- **No task runner.** Plain `go` commands and `scripts/validate.sh`.
- **Libraries only.** No `cmd/` layout, Dockerfile or binary releases.

## Working on the template itself

```bash
go test -race ./...
./scripts/validate.sh
```

Changes are recorded in [CHANGELOG.md](CHANGELOG.md). Contributions:
[CONTRIBUTING.md](CONTRIBUTING.md). Security reports:
[SECURITY.md](SECURITY.md). License: MIT, see [LICENSE](LICENSE).
