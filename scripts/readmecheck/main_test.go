package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// writeLibrary creates a one-function module in a temporary directory
// with the given README and returns the directory.
func writeLibrary(t *testing.T, readme string) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":    "module example.com/lib\n\ngo 1.24\n",
		"lib.go":    "package lib\n\n// Hello returns a greeting.\nfunc Hello(name string) string { return \"hello, \" + name }\n",
		"README.md": readme,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const helloProgram = "```go\npackage main\n\nimport (\n\t\"fmt\"\n\n\t\"example.com/lib\"\n)\n\nfunc main() {\n\tfmt.Println(lib.Hello(\"gopher\"))\n}\n```\n"

func needGo(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("builds programs with the go command; skipped with -short")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go command not on PATH")
	}
}

func TestRun(t *testing.T) {
	needGo(t)
	tests := []struct {
		name     string
		readme   string
		wantCode int
		wantOut  []string
	}{
		{
			name:     "output matches",
			readme:   "# lib\n\n" + helloProgram + "\nOutput:\n\n```text\nhello, gopher\n```\n",
			wantCode: 0,
			wantOut:  []string{"ok   README.md:4: compiles, output matches", "1 program(s) checked, 1 with output", "0 failed"},
		},
		{
			name:     "compiles, no output block",
			readme:   helloProgram + "\n```go\nlib.Hello(\"x\")\n```\n",
			wantCode: 0,
			wantOut:  []string{"ok   README.md:2: compiles", "1 Go fragment(s) not checked"},
		},
		{
			name:     "output differs",
			readme:   helloProgram + "Output:\n```\nhello, world\n```\n",
			wantCode: 1,
			wantOut:  []string{"FAIL README.md:2: output differs from the block at line 15, first at output line 1", "hello, world", "hello, gopher", "1 failed"},
		},
		{
			name:     "function that does not exist",
			readme:   "```go\npackage main\n\nimport \"example.com/lib\"\n\nfunc main() {\n\tlib.Goodbye()\n}\n```\n",
			wantCode: 1,
			wantOut:  []string{"FAIL README.md:2: does not compile", "README.md:7:", "Goodbye"},
		},
		{
			name:     "program exits non-zero",
			readme:   "```go\npackage main\n\nimport \"os\"\n\nfunc main() {\n\tos.Stderr.WriteString(\"boom\\n\")\n\tos.Exit(3)\n}\n```\nOutput:\n```\n```\n",
			wantCode: 1,
			wantOut:  []string{"FAIL README.md:2: compiles, but running it failed", "boom"},
		},
		{
			name:     "no programs",
			readme:   "# lib\n\n```go\nlib.Hello(\"x\")\n```\n",
			wantCode: 0,
			wantOut:  []string{"README.md: no complete programs; 1 Go fragment(s) not checked"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := writeLibrary(t, tt.readme)
			var stdout, stderr bytes.Buffer
			code := run([]string{dir}, &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code %d, want %d\nstdout:\n%s\nstderr:\n%s", code, tt.wantCode, stdout.String(), stderr.String())
			}
			for _, want := range tt.wantOut {
				if !strings.Contains(stdout.String(), want) {
					t.Errorf("stdout does not contain %q:\n%s", want, stdout.String())
				}
			}
		})
	}
}

func TestRunSetupErrors(t *testing.T) {
	tests := []struct {
		name    string
		args    func(dir string) []string
		readme  string
		wantErr string
	}{
		{
			name:    "too many arguments",
			args:    func(dir string) []string { return []string{dir, dir} },
			wantErr: "usage: readmecheck",
		},
		{
			name:    "unknown flag",
			args:    func(string) []string { return []string{"-nope"} },
			wantErr: "flag provided but not defined",
		},
		{
			name:    "missing README",
			args:    func(dir string) []string { return []string{"-readme", "MISSING.md", dir} },
			wantErr: "MISSING.md",
		},
		{
			name:    "unclosed fence",
			args:    func(dir string) []string { return []string{dir} },
			readme:  "```go\npackage main\n",
			wantErr: "README.md: line 1: code block is never closed",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := writeLibrary(t, tt.readme)
			var stdout, stderr bytes.Buffer
			if code := run(tt.args(dir), &stdout, &stderr); code != 2 {
				t.Errorf("exit code %d, want 2", code)
			}
			if !strings.Contains(stderr.String(), tt.wantErr) {
				t.Errorf("stderr does not contain %q:\n%s", tt.wantErr, stderr.String())
			}
		})
	}
}

func TestRunMissingGoMod(t *testing.T) {
	dir := writeLibrary(t, helloProgram)
	if err := os.Remove(filepath.Join(dir, "go.mod")); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{dir}, &stdout, &stderr); code != 2 {
		t.Errorf("exit code %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "go.mod") {
		t.Errorf("stderr does not name go.mod:\n%s", stderr.String())
	}
}

func TestReadGoModNoModuleLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "go.mod")
	if err := os.WriteFile(path, []byte("go 1.24\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := readGoMod(path); err == nil || !strings.Contains(err.Error(), "no module line") {
		t.Errorf("err = %v, want \"no module line\"", err)
	}
}
