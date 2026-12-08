# oss: Go library template

[![tests](https://github.com/bold-minds/oss/actions/workflows/test.yaml/badge.svg?branch=main)](https://github.com/bold-minds/oss/actions/workflows/test.yaml)
[![coverage](https://img.shields.io/endpoint?url=https://gist.githubusercontent.com/clairevnext/7116a04a1f1438d07e4662e8c70e510b/raw/coverage.json)](https://github.com/bold-minds/oss/actions/workflows/test.yaml)
[![codeql](https://github.com/bold-minds/oss/actions/workflows/codeql.yml/badge.svg?branch=main)](https://github.com/bold-minds/oss/actions/workflows/codeql.yml)
[![Go Version](https://img.shields.io/github/go-mod/go-version/bold-minds/oss)](go.mod)

This is a GitHub template repository. The bold-minds Go libraries are
created from it, and it holds the CI they all run: reusable workflows
that every library calls, the one lint configuration, and the check
that keeps README examples true.

The Go code here, a single `Slug` function, is a stand-in. It gives the
tooling something real to test and shows the expected patterns; replace
it with your own package.

```go
package main

import (
	"fmt"

	"github.com/bold-minds/oss"
)

func main() {
	slug, err := oss.Slug("Hello, World! 2026")
	fmt.Println(slug, err)

	_, err = oss.Slug("!!!")
	fmt.Println(err)
}
```

Output:

```text
hello-world-2026 <nil>
oss: input has no letters or digits
```

CI compiles and runs that program and fails if the output changes; see
[README examples](#readme-examples).

## What the template provides

| File | What it does |
|------|--------------|
| [`.github/workflows/go-library.yml`](.github/workflows/go-library.yml) | The shared CI, a reusable workflow. **lint**: `gofmt -l`, `go vet`, `go mod tidy` check, golangci-lint with the shared config, README examples. **test**: Linux, macOS and Windows, each on the Go version in `go.mod` and on the latest stable Go; race detector on Linux; every benchmark run once as a smoke test; a coverage floor; a coverage badge written to a gist. **vulncheck**: govulncheck. **ci-ok**: one check that passes only if all the others did, for branch protection. |
| [`.github/workflows/go-codeql.yml`](.github/workflows/go-codeql.yml) | CodeQL code scanning, a reusable workflow. |
| [`template/caller/`](template/caller) | The two workflow files every library has: `test.yaml` and `codeql.yml`, which call the two workflows above. |
| [`.github/workflows/test.yaml`](.github/workflows/test.yaml), [`codeql.yml`](.github/workflows/codeql.yml) | This repository's own callers: the files in `template/caller/`, pointed at this commit's copy of the shared workflows. |
| [`.golangci.yml`](.golangci.yml) | The golangci-lint v2 configuration CI uses for every library: the standard linters plus errorlint, godox, gosec, misspell, nolintlint and unconvert, with gofmt as a formatter. |
| [`scripts/readmecheck/`](scripts/readmecheck) | Compiles each complete Go program in a README against the module and checks its printed output. |
| [`.github/dependabot.yml`](.github/dependabot.yml) | Weekly grouped updates for Go modules and for the pinned GitHub Actions. |
| [`scripts/validate.sh`](scripts/validate.sh) | The CI checks that make sense on one machine, in one command. See [`scripts/README.md`](scripts/README.md). |
| [`scripts/github-oss-setup.sh`](scripts/github-oss-setup.sh) | Turns on the repository's security settings, branch protection and allowed actions through the GitHub API, and sets up the coverage badge. |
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

## How libraries use the shared CI

A library does not copy the CI. Its `.github/workflows/test.yaml` is
[`template/caller/test.yaml`](template/caller/test.yaml):

```yaml
jobs:
  ci:
    uses: bold-minds/oss/.github/workflows/go-library.yml@main
    with:
      coverage-gist-id: ''   # the library's gist, or '' for no badge
      coverage-floor: 80     # percent; 0 turns the check off
    secrets:
      GIST_TOKEN: ${{ secrets.GIST_TOKEN }}
```

and its `.github/workflows/codeql.yml` is
[`template/caller/codeql.yml`](template/caller/codeql.yml), unchanged.
Those two inputs are the only per-repo values. The files also set the
triggers and `permissions: contents: read` (plus
`security-events: write` for CodeQL); keep them as they are.

- **Required check.** GitHub names the checks of a called workflow
  `<calling job> / <job>`, so branch protection requires
  **`ci / ci-ok`**. `scripts/github-oss-setup.sh` sets that.
- **Lint config.** The lint job checks out bold-minds/oss at the same
  commit as `go-library.yml` and runs golangci-lint with
  `--config` pointing at this repository's `.golangci.yml`. That file
  always wins: a `.golangci.yml` in a library is ignored by CI (the job
  prints a notice) and can be deleted. `scripts/validate.sh` uses the
  shared file too.
- **Why `@main` and not a commit SHA.** The libraries and this
  repository belong to one organization with one maintainer, and the
  point is that one change here reaches every library on its next run,
  with no pull request per library. The cost: a bad change to `main`
  here breaks CI in every library at once, and a library's results can
  change without a commit in that library. Pull requests to this
  repository run the changed shared workflow on this repository first
  (its callers use the local copy), which catches most mistakes before
  they reach `main`. A library that needs to hold still can pin
  `@<sha>` or `@<tag>` instead; the lint job then uses the
  `.golangci.yml` and README check from that same commit.

### Changing CI for every library

Edit `go-library.yml`, `go-codeql.yml`, `.golangci.yml` or
`scripts/readmecheck` here, in a pull request. This repository's own CI
runs the changed version. Once it is merged to `main`, every library
uses it on its next run; nothing is copied. Only a change to the caller
files themselves (a new input, a new trigger) has to be made in each
library.

### README examples

The lint job runs `scripts/readmecheck` on the library's `README.md`:

- Every Go code block that starts with `package main` must compile
  against the library's own code.
- If the program is followed by a line starting with `Output` and
  ending with `:` (such as `Output:`) and then a fenced block, the
  program must print exactly that block.
- Go blocks that are not complete programs are not checked. Make the
  main example a complete program; put smaller ones in `Example`
  functions, which `go test` checks.

Output that differs on every run (random IDs, times) can be introduced
with other words, such as `Example output:`; then only compilation is
checked. The full rules are in [`scripts/README.md`](scripts/README.md#readmecheck).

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

4. Switch to the shared CI and remove what only this repository needs:

   ```bash
   cp template/caller/test.yaml template/caller/codeql.yml .github/workflows/
   git rm -r -q template scripts/readmecheck .golangci.yml .github/actionlint.yaml \
     .github/workflows/go-library.yml .github/workflows/go-codeql.yml
   ```

5. Make the README:

   ```bash
   git mv -f README.template.md README.md
   ```

   Then replace every `[UPPER_CASE]` placeholder in it (`[REPO_NAME]`,
   `[DESCRIPTION]`, `[PACKAGE_NAME]`, `[FUNCTION]`, ...) and delete the
   `<!-- -->` notes that explain them. The coverage badge line comes
   from step 9. This must print nothing when you are done:

   ```bash
   grep -nE '\[[A-Z_]+\]|<!--' README.md
   ```

6. Replace the remaining references to this repository: the advisory
   link in `SECURITY.md`, the fork command in `CONTRIBUTING.md`, and
   the import path in the test files. This must print nothing when you
   are done (`.github/` and `scripts/` refer to bold-minds/oss on
   purpose: the workflows call it and the scripts and settings checklist
   describe it):

   ```bash
   git grep -n -w 'bold-minds/oss' -- ':!.github' ':!scripts'
   ```

7. Empty `CHANGELOG.md` down to its header and an `## [Unreleased]`
   section.

8. Set `coverage-floor` in `.github/workflows/test.yaml` (default 80;
   `0` turns the check off) and `COVERAGE_THRESHOLD` in
   `scripts/validate.sh` to the same number.

9. Configure the repository on GitHub, including the coverage badge.
   `GIST_TOKEN_FILE` names a file holding one line,
   `GIST_TOKEN=<token>`, for a token with only the `gist` scope; keep
   it outside the repository. Leave `GIST_TOKEN_FILE` out to skip the
   badge.

   ```bash
   GIST_TOKEN_FILE=path/to/file ./scripts/github-oss-setup.sh
   ```

   It prints the `coverage-gist-id` value to put in
   `.github/workflows/test.yaml` and the badge line for `README.md`.
   Then work through [`.github/oss_setup.md`](.github/oss_setup.md) for
   what the script cannot set.

10. Check everything locally, then push:

    ```bash
    ./scripts/validate.sh
    ```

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
go run github.com/rhysd/actionlint/cmd/actionlint@latest
```

Changes are recorded in [CHANGELOG.md](CHANGELOG.md). Contributions:
[CONTRIBUTING.md](CONTRIBUTING.md). Security reports:
[SECURITY.md](SECURITY.md). License: MIT, see [LICENSE](LICENSE).
