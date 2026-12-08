// Command readmecheck checks that the Go examples in a README work
// against the module the README documents.
//
// Every Go code block that is a complete program ("package main") must
// compile against the module in the repository. A program followed by
// a line starting with "Output" and ending with ":" and then a fenced
// block must also run and print exactly that block. Go blocks that are
// not complete programs are skipped. See scripts/README.md for the
// rules.
//
// Usage:
//
//	go run ./scripts/readmecheck [-readme README.md] [-timeout 1m] [dir]
//
// dir is the root of the module to check (default "."). The programs
// are built in a temporary module that requires the module in dir
// through a replace directive, so dir's go.mod is never changed.
//
// It uses only the standard library and the go command on PATH. The
// exit status is 0 when every program passes, 1 when one fails, and 2
// when the check could not run.
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is main without the process exit, so tests can call it.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("readmecheck", flag.ContinueOnError)
	fs.SetOutput(stderr)
	readmeName := fs.String("readme", "README.md", "README file, relative to dir")
	timeout := fs.Duration("timeout", time.Minute, "how long each program with an output block may run")
	fs.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "usage: readmecheck [-readme README.md] [-timeout 1m] [dir]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 1 {
		fs.Usage()
		return 2
	}
	dir := "."
	if fs.NArg() == 1 {
		dir = fs.Arg(0)
	}

	c := checker{dir: dir, readme: *readmeName, timeout: *timeout, out: stdout}
	failed, err := c.check(context.Background())
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "readmecheck: %v\n", err)
		return 2
	}
	if failed > 0 {
		return 1
	}
	return 0
}

type checker struct {
	dir     string
	readme  string
	timeout time.Duration
	out     io.Writer
}

func (c checker) printf(format string, args ...any) {
	_, _ = fmt.Fprintf(c.out, format, args...)
}

// check runs every program in the README and returns how many failed.
func (c checker) check(ctx context.Context) (int, error) {
	root, err := filepath.Abs(c.dir)
	if err != nil {
		return 0, err
	}
	readme, err := os.ReadFile(filepath.Join(root, c.readme))
	if err != nil {
		return 0, err
	}
	ex, err := extract(string(readme))
	if err != nil {
		return 0, fmt.Errorf("%s: %w", c.readme, err)
	}
	if len(ex.programs) == 0 {
		c.printf("%s: no complete programs; %d Go fragment(s) not checked\n", c.readme, ex.fragments)
		return 0, nil
	}

	modPath, goVersion, err := readGoMod(filepath.Join(root, "go.mod"))
	if err != nil {
		return 0, err
	}

	tmp, err := os.MkdirTemp("", "readmecheck-")
	if err != nil {
		return 0, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	if err = c.writeModule(tmp, root, modPath, goVersion, ex.programs); err != nil {
		return 0, err
	}
	// -e: keep going past examples that do not compile; the build
	// below reports them one by one.
	var out string
	if out, err = goCmd(ctx, tmp, "mod", "tidy", "-e"); err != nil {
		return 0, fmt.Errorf("go mod tidy in the temporary module: %w\n%s", err, out)
	}

	failed, withOutput := 0, 0
	for i, p := range ex.programs {
		if p.hasOutput {
			withOutput++
		}
		if !c.checkProgram(ctx, tmp, root, i, p) {
			failed++
		}
	}
	c.printf("%s: %d program(s) checked, %d with output; %d Go fragment(s) not checked; %d failed\n",
		c.readme, len(ex.programs), withOutput, ex.fragments, failed)
	return failed, nil
}

// writeModule writes the temporary module: a go.mod that points at the
// module under test, the module's go.sum, and one directory per program.
func (c checker) writeModule(tmp, root, modPath, goVersion string, programs []program) error {
	var gomod strings.Builder
	gomod.WriteString("module readmecheck.example\n\n")
	if goVersion != "" {
		fmt.Fprintf(&gomod, "go %s\n\n", goVersion)
	}
	fmt.Fprintf(&gomod, "require %s v0.0.0\n\n", modPath)
	fmt.Fprintf(&gomod, "replace %s => %s\n", modPath, strconv.Quote(filepath.ToSlash(root)))
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte(gomod.String()), 0o600); err != nil {
		return err
	}

	sum, err := os.ReadFile(filepath.Join(root, "go.sum"))
	switch {
	case err == nil:
		if err = os.WriteFile(filepath.Join(tmp, "go.sum"), sum, 0o600); err != nil { //nolint:gosec // G703: tmp comes from os.MkdirTemp, not from input
			return err
		}
	case !errors.Is(err, os.ErrNotExist):
		return err
	}

	for i, p := range programs {
		d := filepath.Join(tmp, exampleDir(i))
		if err = os.Mkdir(d, 0o750); err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(d, "main.go"), []byte(p.code), 0o600); err != nil {
			return err
		}
	}
	return nil
}

// checkProgram builds one program and, if the README gives its output,
// runs it and compares. It prints what went wrong and reports success.
func (c checker) checkProgram(ctx context.Context, tmp, root string, i int, p program) bool {
	where := fmt.Sprintf("%s:%d", c.readme, p.line)
	bin := filepath.Join(tmp, "bin", exampleDir(i))
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}

	if out, err := goCmd(ctx, tmp, "build", "-o", bin, "./"+exampleDir(i)); err != nil {
		c.printf("FAIL %s: does not compile:\n%s\n", where, indent(mapLines(out, exampleDir(i), c.readme, p.line)))
		return false
	}
	if !p.hasOutput {
		c.printf("ok   %s: compiles\n", where)
		return true
	}

	runCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	cmd := exec.CommandContext(runCtx, bin)
	cmd.Dir = root
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		c.printf("FAIL %s: compiles, but running it failed: %v\n%s\n", where, err, indent(stderr.String()))
		return false
	}

	got, want := normalize(stdout.String()), normalize(p.output)
	if got != want {
		c.printf("FAIL %s: output differs from the block at line %d, first at output line %d.\n  want:\n%s\n  got:\n%s\n",
			where, p.outputLine, firstDiff(got, want), indent(want), indent(got))
		return false
	}
	c.printf("ok   %s: compiles, output matches\n", where)
	return true
}

func exampleDir(i int) string {
	return fmt.Sprintf("ex%02d", i+1)
}

// goCmd runs the go command in dir. GOWORK=off keeps a go.work file in
// a parent directory from changing what is built.
func goCmd(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// readGoMod returns the module path and go version from a go.mod file.
func readGoMod(path string) (modPath, goVersion string, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", "", err
	}
	modPath, goVersion = parseGoMod(string(data))
	if modPath == "" {
		return "", "", fmt.Errorf("%s: no module line", path)
	}
	return modPath, goVersion, nil
}

func parseGoMod(data string) (modPath, goVersion string) {
	for _, line := range strings.Split(data, "\n") {
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		switch fields[0] {
		case "module":
			modPath = strings.Trim(fields[1], `"`)
		case "go":
			goVersion = fields[1]
		}
	}
	return modPath, goVersion
}

// mapLines rewrites "exNN/main.go:LINE" positions in compiler output to
// the matching README line and drops the "# package" header lines.
func mapLines(out, dir, readme string, firstLine int) string {
	re := regexp.MustCompile(`(?:\.[/\\])?` + regexp.QuoteMeta(dir) + `[/\\]main\.go:(\d+)`)
	var kept []string
	for _, l := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if strings.HasPrefix(l, "# ") {
			continue
		}
		kept = append(kept, re.ReplaceAllStringFunc(l, func(m string) string {
			n, err := strconv.Atoi(re.FindStringSubmatch(m)[1])
			if err != nil {
				return m
			}
			return fmt.Sprintf("%s:%d", readme, firstLine+n-1)
		}))
	}
	return strings.Join(kept, "\n")
}

func indent(s string) string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return "    (nothing)"
	}
	return "    " + strings.ReplaceAll(s, "\n", "\n    ")
}
