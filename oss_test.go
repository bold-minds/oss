package oss_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/bold-minds/oss"
)

func TestSlug(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		in      string
		want    string
		wantErr error
	}{
		{name: "lowercase word", in: "hello", want: "hello"},
		{name: "uppercase is lowered", in: "Hello World", want: "hello-world"},
		{name: "digits are kept", in: "Go 1.24", want: "go-1-24"},
		{name: "runs collapse to one hyphen", in: "a  --  b", want: "a-b"},
		{name: "edges are trimmed", in: "  -- Hello! --  ", want: "hello"},
		{name: "non-ASCII is a separator", in: "café crème", want: "caf-cr-me"},
		{name: "already a slug", in: "already-a-slug", want: "already-a-slug"},
		{name: "empty input", in: "", wantErr: oss.ErrEmptySlug},
		{name: "only separators", in: " !?-_ ", wantErr: oss.ErrEmptySlug},
		{name: "only non-ASCII", in: "日本語", wantErr: oss.ErrEmptySlug},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := oss.Slug(tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Slug(%q) error = %v, want %v", tt.in, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Slug(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// FuzzSlug checks properties that must hold for any input. `go test` runs
// the seed corpus below; `go test -fuzz=FuzzSlug` explores further.
func FuzzSlug(f *testing.F) {
	for _, seed := range []string{"", "Hello World", "a--b", " -x- ", "café", "123"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, in string) {
		got, err := oss.Slug(in)
		if err != nil {
			if !errors.Is(err, oss.ErrEmptySlug) || got != "" {
				t.Fatalf("Slug(%q) = %q, %v; want \"\", ErrEmptySlug", in, got, err)
			}
			return
		}

		if got == "" {
			t.Fatalf("Slug(%q) returned an empty slug with no error", in)
		}
		if strings.HasPrefix(got, "-") || strings.HasSuffix(got, "-") || strings.Contains(got, "--") {
			t.Fatalf("Slug(%q) = %q has a leading, trailing or doubled hyphen", in, got)
		}
		for _, r := range got {
			if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
				t.Fatalf("Slug(%q) = %q contains %q", in, got, r)
			}
		}

		again, err := oss.Slug(got)
		if err != nil || again != got {
			t.Fatalf("Slug is not idempotent: Slug(%q) = %q, %v", got, again, err)
		}
	})
}
