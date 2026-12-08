package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"strings"
)

// program is a complete Go program (a code block whose package clause
// is "package main") found in a README, with the output the README says
// it prints, if any.
type program struct {
	// line is the README line number of the program's first line of
	// code, so compiler errors can be mapped back to the README.
	line int
	code string

	hasOutput bool
	// outputLine is the README line number of the output block's
	// opening fence.
	outputLine int
	output     string
}

// examples is everything extract found in a README.
type examples struct {
	programs []program
	// fragments counts Go code blocks that are not complete programs.
	// They are not checked.
	fragments int
}

// fence is a fenced code block.
type fence struct {
	info      string // first word of the info string, lower-cased
	startLine int    // line number of the opening fence
	bodyLine  int    // line number of the first line inside the block
	body      string
}

// item is one top-level piece of a README: either a fenced code block
// or a single line of other text.
type item struct {
	block *fence
	text  string
	line  int
}

// extract finds the Go code blocks in a README and pairs each complete
// program with the output block that follows it.
//
// The rules, also documented in scripts/README.md:
//
//   - A Go block is a fenced block whose info string starts with "go"
//     or "golang".
//   - A Go block is a complete program if its package clause is
//     "package main". Other Go blocks are fragments and are skipped.
//   - A program's expected output is the next fenced block (any info
//     string except go) when the only things between the two are blank
//     lines and one line that starts with "Output" and ends with ":",
//     such as "Output:" or "Output, with PORT unset:".
func extract(readme string) (examples, error) {
	items, err := split(readme)
	if err != nil {
		return examples{}, err
	}

	var ex examples
	for i := 0; i < len(items); i++ {
		b := items[i].block
		if b == nil || !isGo(b.info) {
			continue
		}
		if !isProgram(b.body) {
			ex.fragments++
			continue
		}
		p := program{line: b.bodyLine, code: b.body}

		j := skipBlank(items, i+1)
		if j < len(items) && items[j].block == nil && isOutputLeadIn(items[j].text) {
			k := skipBlank(items, j+1)
			if k >= len(items) || items[k].block == nil || isGo(items[k].block.info) {
				return examples{}, fmt.Errorf("line %d: %q must be followed by a fenced block holding the output", items[j].line, strings.TrimSpace(items[j].text))
			}
			p.hasOutput = true
			p.outputLine = items[k].block.startLine
			p.output = items[k].block.body
			i = k
		}
		ex.programs = append(ex.programs, p)
	}
	return ex, nil
}

// split breaks a README into fenced blocks and lines of other text.
func split(readme string) ([]item, error) {
	lines := strings.Split(strings.ReplaceAll(readme, "\r\n", "\n"), "\n")

	var items []item
	for i := 0; i < len(lines); i++ {
		indent, char, n, info, ok := openFence(lines[i])
		if !ok {
			items = append(items, item{text: lines[i], line: i + 1})
			continue
		}

		b := &fence{info: info, startLine: i + 1, bodyLine: i + 2}
		var body []string
		closed := false
		for i++; i < len(lines); i++ {
			if isCloseFence(lines[i], char, n) {
				closed = true
				break
			}
			body = append(body, dedent(lines[i], indent))
		}
		if !closed {
			return nil, fmt.Errorf("line %d: code block is never closed", b.startLine)
		}
		b.body = strings.Join(body, "\n")
		if len(body) > 0 {
			b.body += "\n"
		}
		items = append(items, item{block: b, line: b.startLine})
	}
	return items, nil
}

// openFence reports whether line opens a fenced code block: optional
// indentation, then at least three backticks or tildes, then an info
// string. Any indentation is accepted so that blocks nested in list
// items are found too.
func openFence(line string) (indent int, char byte, n int, info string, ok bool) {
	rest := strings.TrimLeft(line, " ")
	indent = len(line) - len(rest)
	if len(rest) < 3 || (rest[0] != '`' && rest[0] != '~') {
		return 0, 0, 0, "", false
	}
	char = rest[0]
	for n < len(rest) && rest[n] == char {
		n++
	}
	if n < 3 {
		return 0, 0, 0, "", false
	}
	infoString := strings.TrimSpace(rest[n:])
	if char == '`' && strings.Contains(infoString, "`") {
		return 0, 0, 0, "", false // inline code, not a fence
	}
	if fields := strings.Fields(infoString); len(fields) > 0 {
		info = strings.ToLower(fields[0])
	}
	return indent, char, n, info, true
}

// isCloseFence reports whether line closes a block opened with n
// copies of char.
func isCloseFence(line string, char byte, n int) bool {
	rest := strings.TrimSpace(line)
	if len(rest) < n {
		return false
	}
	for i := 0; i < len(rest); i++ {
		if rest[i] != char {
			return false
		}
	}
	return true
}

// dedent removes up to indent leading spaces, the indentation of the
// opening fence.
func dedent(line string, indent int) string {
	i := 0
	for i < indent && i < len(line) && line[i] == ' ' {
		i++
	}
	return line[i:]
}

func isGo(info string) bool {
	return info == "go" || info == "golang"
}

// isProgram reports whether code parses as a Go file whose package
// clause is "package main".
func isProgram(code string) bool {
	f, err := parser.ParseFile(token.NewFileSet(), "", code, parser.PackageClauseOnly)
	return err == nil && f.Name.Name == "main"
}

// isOutputLeadIn reports whether a line introduces a program's output:
// it starts with the word "Output" and ends with a colon.
func isOutputLeadIn(line string) bool {
	t := strings.TrimSpace(line)
	if !strings.HasPrefix(t, "Output") || !strings.HasSuffix(t, ":") {
		return false
	}
	next := t[len("Output")]
	return next == ':' || next == ' ' || next == ','
}

func skipBlank(items []item, i int) int {
	for i < len(items) && items[i].block == nil && strings.TrimSpace(items[i].text) == "" {
		i++
	}
	return i
}

// normalize prepares program output for comparison: Windows line
// endings become "\n", trailing spaces and tabs are removed from every
// line, and trailing blank lines are dropped.
func normalize(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// firstDiff returns the 1-based number of the first line where got and
// want differ, after normalize.
func firstDiff(got, want string) int {
	g := strings.Split(got, "\n")
	w := strings.Split(want, "\n")
	for i := 0; i < len(g) && i < len(w); i++ {
		if g[i] != w[i] {
			return i + 1
		}
	}
	return min(len(g), len(w)) + 1
}
