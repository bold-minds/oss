package oss_test

import (
	"strings"
	"testing"

	"github.com/bold-minds/oss"
)

// Run locally with:
//
//	go test -run='^$' -bench=. -benchmem ./...
//
// CI runs each benchmark once (-benchtime=1x) to check that it still
// compiles and does not panic; timings from shared runners are noise.

func BenchmarkSlug(b *testing.B) {
	cases := []struct {
		name string
		in   string
	}{
		{name: "short", in: "Hello, World!"},
		{name: "long", in: strings.Repeat("The Quick Brown Fox -- jumps over 42 lazy dogs. ", 20)},
	}

	for _, bc := range cases {
		b.Run(bc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := oss.Slug(bc.in); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
