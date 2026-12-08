# scripts

| Script | What it does |
|--------|--------------|
| `validate.sh` | Runs the repository's checks locally, in the order below. |
| `github-oss-setup.sh` | Turns on the GitHub security and repository settings, and optionally sets up the coverage badge. Run once per new repository. |
| `readmecheck/` | Checks that the Go programs in `README.md` compile against the module and print the output the README shows. Run by CI for every library and by `validate.sh`. Lives only in bold-minds/oss. |

## validate.sh

```bash
./scripts/validate.sh        # local mode
./scripts/validate.sh ci     # ci mode: stricter, see below
```

Needs Go (at least the version in `go.mod`), git, and bash. It runs
golangci-lint at the version CI pins; if that version is not installed,
it builds it with `go run` (slow the first time, cached after).

The lint config and the README check come from bold-minds/oss, as in
CI. In oss itself that is the repository; in a library,
`go mod download github.com/bold-minds/oss@main` fetches them into the
Go module cache (set `OSS_REF` to use another version).

### Steps

The script stops at the first failing step.

1. **Environment Check**: Go and git are installed, the installed Go is at
   least the `go` version in `go.mod`, the directory is a git repository,
   and the bold-minds/oss files are available.
2. **Linting**: `gofmt -l .` must list no files, then `golangci-lint run`
   with the shared `.golangci.yml` from bold-minds/oss (which includes
   `go vet`, staticcheck and gosec). A `.golangci.yml` in a library is
   not used.
3. **README Examples**: `readmecheck` on `README.md`; see below.
4. **Build Validation**: `go build ./...`, then `go mod tidy`. In ci mode,
   any change `go mod tidy` makes is a failure; in local mode it is kept.
5. **Unit Tests**: `go test -race ./...`, writing `coverage.out`.
6. **Integration Tests**: `go test -tags=integration` in `./test`,
   `./tests`, `./integration` or `./e2e`, if any of them has test files.
   Skipped with `SKIP_INTEGRATION=true`.
7. **Coverage Check**: total coverage from `coverage.out` must be at least
   `COVERAGE_THRESHOLD`. In ci mode it also writes `coverage.html`.
8. **Documentation**: `README.md` must exist (required in ci mode). Warns
   about `internal/*`, `pkg/*` or `cmd/*` directories without a README.
9. **Final Validation**: in ci mode, the working tree and index must have
   no uncommitted changes.

### Settings

| Variable | Default | Meaning |
|----------|---------|---------|
| `COVERAGE_THRESHOLD` | `80` | Minimum total coverage, in percent. Keep it equal to `coverage-floor` in `.github/workflows/test.yaml`. |
| `TEST_TIMEOUT` | `10m` | Timeout for `go test` and golangci-lint. |
| `INTEGRATION_TAG` | `integration` | Build tag for integration tests. |
| `SKIP_INTEGRATION` | `false` | `true` skips step 6. |
| `GOLANGCI_LINT_VERSION` | `v2.15.0` | golangci-lint version; matches `go-library.yml`. |
| `OSS_REF` | `main` | Version of bold-minds/oss that supplies the lint config and README check. |

Exit code 0 means every step passed; 1 means one failed.

### How it relates to CI

CI does not call this script. The shared workflow
(`.github/workflows/go-library.yml`) runs the same checks as separate
jobs, plus what a laptop cannot: the macOS/Windows and oldest-Go legs,
benchmarks, and govulncheck.

## readmecheck

```bash
go run ./scripts/readmecheck [-readme README.md] [-timeout 1m] [dir]
```

Run from a bold-minds/oss checkout; `dir` is the root of the module to
check (default `.`). CI runs it from the oss checkout against the
library. It builds the examples in a temporary module that requires the
library through a `replace` directive, so the library's `go.mod` is
never changed. Standard library only.

The rules:

- A **Go block** is a fenced code block whose info string starts with
  `go` or `golang`.
- A Go block whose package clause is `package main` is a **complete
  program**. It must compile against the module in `dir`. Compiler
  errors are reported at their README line.
- A complete program has **expected output** when the only things
  between it and the next fenced block are blank lines and one line
  that starts with `Output` and ends with `:`, for example `Output:` or
  ``Output, with `PORT` unset:``. That block (any info string except
  `go`, usually `text` or none) is what the program must print to
  stdout. Trailing spaces on each line, trailing blank lines and `\r`
  are ignored; everything else must match exactly. The program runs in
  `dir`, for at most `-timeout`, and must exit 0.
- Output that changes from run to run (random IDs, times) cannot be
  checked: introduce it with other words, such as `Example output:`,
  and only compilation is checked.
- Every other Go block is a **fragment** and is not checked; the
  summary line counts them. To have an example checked, make it a
  complete program, or put it in an `Example` function in
  `example_test.go`, where `go test` checks it.
- An `Output ...:` line not followed by a fenced block, and a code
  block that is never closed, are errors.

Exit code 0: every program passed (or there were none). 1: a program
failed. 2: the check could not run (no README, no `go.mod`, a broken
code block).

## github-oss-setup.sh

```bash
./scripts/github-oss-setup.sh               # the repo of the current clone
./scripts/github-oss-setup.sh owner/repo    # any repo you administer
GIST_TOKEN_FILE=~/gist-token.env ./scripts/github-oss-setup.sh   # also the coverage badge
```

Needs the GitHub CLI (`gh`), logged in with admin rights on the
repository. It makes the repository public, then turns on Dependabot
alerts and security updates, private vulnerability reporting, secret
scanning with push protection, issues and discussions, turns off the
wiki, deletes merged branches, and protects `main` (one approving
review, code-owner review, the `ci / ci-ok` check must pass, no force
pushes).

If the repository allows only selected actions, it adds the actions the
shared CI needs (`golangci/*`, `schneegans/dynamic-badges-action@*`) to
the allowed patterns, keeps the patterns already there, and turns on
GitHub-owned and verified actions. A repository that allows all actions
is left alone.

With `GIST_TOKEN_FILE` set to a file containing the line
`GIST_TOKEN=<token>` (a token with only the `gist` scope), it also
creates a public gist with a placeholder `coverage.json` under the
token's account, sets the repository secret `GIST_TOKEN`, and prints the
gist id, the `coverage-gist-id` line for `.github/workflows/test.yaml`
and the README badge line. Run again, it finds the gist it made before
instead of making another. The token is passed to `gh` only through the
environment and stdin; it is never printed, never a command-line
argument, and never written anywhere else.

Every step is safe to repeat. The settings it cannot change are listed
at the end of its output and in
[`.github/oss_setup.md`](../.github/oss_setup.md).
