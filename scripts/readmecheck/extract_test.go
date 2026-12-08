package main

import (
	"strings"
	"testing"
)

// md joins lines with "\n" so README fixtures stay readable.
func md(lines ...string) string {
	return strings.Join(lines, "\n") + "\n"
}

const prog = "package main\n\nfunc main() {}\n"

func TestExtract(t *testing.T) {
	tests := []struct {
		name      string
		readme    string
		want      []program
		fragments int
	}{
		{
			name:   "no code blocks",
			readme: md("# Title", "", "Text."),
		},
		{
			name:   "program without output",
			readme: md("# T", "```go", "package main", "", "func main() {}", "```"),
			want:   []program{{line: 3, code: prog}},
		},
		{
			name: "program with Output: and a text block",
			readme: md("```go", "package main", "", "func main() {}", "```", "",
				"Output:", "", "```text", "hello", "```"),
			want: []program{{line: 2, code: prog, hasOutput: true, outputLine: 9, output: "hello\n"}},
		},
		{
			name: "output block with no info string",
			readme: md("```go", "package main", "", "func main() {}", "```",
				"Output:", "```", "a", "b", "```"),
			want: []program{{line: 2, code: prog, hasOutput: true, outputLine: 7, output: "a\nb\n"}},
		},
		{
			name: "lead-in with a condition",
			readme: md("```go", "package main", "", "func main() {}", "```", "",
				"Output, with `PORT` unset:", "", "```", "8080", "```"),
			want: []program{{line: 2, code: prog, hasOutput: true, outputLine: 9, output: "8080\n"}},
		},
		{
			name: "other lead-in words leave the output unchecked",
			readme: md("```go", "package main", "", "func main() {}", "```", "",
				"Example output:", "", "```", "random", "```"),
			want: []program{{line: 2, code: prog}},
		},
		{
			name: "text block without a lead-in is not output",
			readme: md("```go", "package main", "", "func main() {}", "```", "",
				"```text", "x", "```"),
			want: []program{{line: 2, code: prog}},
		},
		{
			name:      "fragment is counted, not checked",
			readme:    md("```go", "x := 1", "```", "", "```go", "func f() {}", "```"),
			fragments: 2,
		},
		{
			name:      "package other than main is a fragment",
			readme:    md("```go", "package foo", "```"),
			fragments: 1,
		},
		{
			name:   "golang info string and extra attributes",
			readme: md("```golang title=\"x\"", "package main", "", "func main() {}", "```"),
			want:   []program{{line: 2, code: prog}},
		},
		{
			name:   "comment before the package clause",
			readme: md("```go", "// Command x does y.", "package main", "", "func main() {}", "```"),
			want:   []program{{line: 2, code: "// Command x does y.\n" + prog}},
		},
		{
			name:   "tilde fence",
			readme: md("~~~go", "package main", "", "func main() {}", "~~~"),
			want:   []program{{line: 2, code: prog}},
		},
		{
			name: "longer fence holds a shorter one",
			readme: md("````go", "package main", "", "func main() {}", "// ```", "````",
				"Output:", "````", "```", "````"),
			want: []program{{line: 2, code: prog + "// ```\n", hasOutput: true, outputLine: 8, output: "```\n"}},
		},
		{
			name: "indented block in a list item is dedented",
			readme: md("1. Run:", "", "   ```go", "   package main", "", "   func main() {}", "   ```",
				"", "   Output:", "", "   ```", "   ok", "   ```"),
			want: []program{{line: 4, code: prog, hasOutput: true, outputLine: 11, output: "ok\n"}},
		},
		{
			name:   "windows line endings",
			readme: "```go\r\npackage main\r\n\r\nfunc main() {}\r\n```\r\n",
			want:   []program{{line: 2, code: prog}},
		},
		{
			name:   "inline code with three backticks is not a fence",
			readme: md("```go` is not a fence", "```go", "package main", "", "func main() {}", "```"),
			want:   []program{{line: 3, code: prog}},
		},
		{
			name: "two programs, second with output",
			readme: md("```go", "package main", "", "func main() {}", "```",
				"```go", "package main", "", "func main() {}", "```", "Output:", "```", "x", "```"),
			want: []program{
				{line: 2, code: prog},
				{line: 7, code: prog, hasOutput: true, outputLine: 12, output: "x\n"},
			},
		},
		{
			name:   "empty output block",
			readme: md("```go", "package main", "", "func main() {}", "```", "Output:", "```", "```"),
			want:   []program{{line: 2, code: prog, hasOutput: true, outputLine: 7, output: ""}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := extract(tt.readme)
			if err != nil {
				t.Fatalf("extract: %v", err)
			}
			if got.fragments != tt.fragments {
				t.Errorf("fragments = %d, want %d", got.fragments, tt.fragments)
			}
			if len(got.programs) != len(tt.want) {
				t.Fatalf("got %d programs, want %d: %+v", len(got.programs), len(tt.want), got.programs)
			}
			for i := range tt.want {
				if got.programs[i] != tt.want[i] {
					t.Errorf("program %d:\n got %+v\nwant %+v", i, got.programs[i], tt.want[i])
				}
			}
		})
	}
}

func TestExtractErrors(t *testing.T) {
	tests := []struct {
		name    string
		readme  string
		wantErr string
	}{
		{
			name:    "unclosed fence",
			readme:  md("text", "```go", "package main"),
			wantErr: "line 2: code block is never closed",
		},
		{
			name:    "lead-in with nothing after it",
			readme:  md("```go", "package main", "", "func main() {}", "```", "Output:"),
			wantErr: `line 6: "Output:" must be followed by a fenced block`,
		},
		{
			name:    "lead-in followed by text",
			readme:  md("```go", "package main", "", "func main() {}", "```", "Output:", "hello"),
			wantErr: `line 6: "Output:" must be followed by a fenced block`,
		},
		{
			name: "lead-in followed by another Go block",
			readme: md("```go", "package main", "", "func main() {}", "```", "Output:",
				"```go", "package main", "```"),
			wantErr: `line 6: "Output:" must be followed by a fenced block`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := extract(tt.readme)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestIsOutputLeadIn(t *testing.T) {
	tests := []struct {
		line string
		want bool
	}{
		{"Output:", true},
		{"  Output:  ", true},
		{"Output, with PORT unset:", true},
		{"Output on Linux:", true},
		{"Output", false},
		{"Outputs:", false},
		{"Example output:", false},
		{"output:", false},
		{"Output: hello", false},
	}
	for _, tt := range tests {
		if got := isOutputLeadIn(tt.line); got != tt.want {
			t.Errorf("isOutputLeadIn(%q) = %v, want %v", tt.line, got, tt.want)
		}
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"unchanged", "a\nb", "a\nb"},
		{"trailing newlines dropped", "a\nb\n\n\n", "a\nb"},
		{"CRLF", "a\r\nb\r\n", "a\nb"},
		{"trailing spaces and tabs", "a  \nb\t\n", "a\nb"},
		{"leading spaces kept", "  a\n\tb", "  a\n\tb"},
		{"blank lines inside kept", "a\n\nb", "a\n\nb"},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalize(tt.in); got != tt.want {
				t.Errorf("normalize(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestFirstDiff(t *testing.T) {
	tests := []struct {
		got, want string
		line      int
	}{
		{"a\nb\nc", "a\nx\nc", 2},
		{"a", "b", 1},
		{"a\nb", "a", 2},
		{"a", "a\nb", 2},
	}
	for _, tt := range tests {
		if n := firstDiff(tt.got, tt.want); n != tt.line {
			t.Errorf("firstDiff(%q, %q) = %d, want %d", tt.got, tt.want, n, tt.line)
		}
	}
}

func TestParseGoMod(t *testing.T) {
	tests := []struct {
		name, in, mod, goVer string
	}{
		{"plain", "module example.com/x\n\ngo 1.24\n", "example.com/x", "1.24"},
		{"quoted and commented", "// c\nmodule \"example.com/y\" // here\ngo 1.22.3\ntoolchain go1.23.0\n", "example.com/y", "1.22.3"},
		{"no go line", "module example.com/z\n", "example.com/z", ""},
		{"nothing", "", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mod, goVer := parseGoMod(tt.in)
			if mod != tt.mod || goVer != tt.goVer {
				t.Errorf("parseGoMod = (%q, %q), want (%q, %q)", mod, goVer, tt.mod, tt.goVer)
			}
		})
	}
}

func TestMapLines(t *testing.T) {
	out := "# readmecheck.example/ex02\n" +
		"ex02/main.go:7:2: undefined: lib.Nope\n" +
		".\\ex02\\main.go:9:5: other\n" +
		"ex12/main.go:3:1: not this example\n"
	want := "README.md:16:2: undefined: lib.Nope\n" +
		"README.md:18:5: other\n" +
		"ex12/main.go:3:1: not this example"
	if got := mapLines(out, "ex02", "README.md", 10); got != want {
		t.Errorf("mapLines:\n got %q\nwant %q", got, want)
	}
}
