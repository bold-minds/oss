# [REPO_NAME]

[![Go Reference](https://pkg.go.dev/badge/github.com/bold-minds/[REPO_NAME].svg)](https://pkg.go.dev/github.com/bold-minds/[REPO_NAME])
[![tests](https://github.com/bold-minds/[REPO_NAME]/actions/workflows/test.yaml/badge.svg?branch=main)](https://github.com/bold-minds/[REPO_NAME]/actions/workflows/test.yaml)
[![coverage](https://img.shields.io/endpoint?url=https://gist.githubusercontent.com/[GIST_OWNER]/[COVERAGE_GIST_ID]/raw/coverage.json)](https://github.com/bold-minds/[REPO_NAME]/actions/workflows/test.yaml)
<!-- COVERAGE: replace the line above with the badge line that
GIST_TOKEN_FILE=... scripts/github-oss-setup.sh prints, or delete it if
the library has no coverage badge. -->
[![Go Version](https://img.shields.io/github/go-mod/go-version/bold-minds/[REPO_NAME])](go.mod)

[DESCRIPTION]
<!-- DESCRIPTION: one sentence on what the package does and for whom. -->


## Install

```bash
go get github.com/bold-minds/[REPO_NAME]
```

## Usage

```go
package main

import (
	"fmt"

	"github.com/bold-minds/[REPO_NAME]"
)

func main() {
	fmt.Println([PACKAGE_NAME].[FUNCTION]("input"))
}
```

Output:

```text
[OUTPUT]
```

<!-- OUTPUT: what the program prints, exactly. CI compiles every Go
block that starts with "package main" against this module, runs it, and
fails if the printed text differs from the block after "Output:". For
output that changes on every run, write "Example output:" instead; then
only compilation is checked. -->

More examples are on [pkg.go.dev](https://pkg.go.dev/github.com/bold-minds/[REPO_NAME]#pkg-examples);
they are the `Example` functions in `example_test.go` and run as tests.

## [MAIN_CONCEPT]

[MAIN_CONCEPT_TEXT]
<!-- MAIN_CONCEPT: what a reader needs to know to use the package well:
behavior, edge cases, the errors it returns. Delete the section if
Usage already says it all. -->

## Performance

[BENCHMARK_RESULTS]
<!-- BENCHMARK_RESULTS: measured numbers only, with the machine and Go
version. Delete the section if there are none. -->

```bash
go test -run='^$' -bench=. -benchmem ./...
```

## Development

```bash
go test -race ./...          # tests
./scripts/validate.sh        # everything CI checks that runs on one machine
```

See [CONTRIBUTING.md](CONTRIBUTING.md).

## Security

See [SECURITY.md](SECURITY.md) for how to report a vulnerability.

## License

MIT. See the LICENSE file.
