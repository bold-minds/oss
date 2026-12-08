// Package oss is the example package of the bold-minds Go library template.
//
// It holds one small, dependency-free function so that the template's
// tests, examples, benchmarks, linting and CI have real code to run
// against. Replace it with your own package when you create a repository
// from the template; see README.md for the steps.
package oss

import (
	"errors"
	"strings"
)

// ErrEmptySlug is returned by [Slug] when the input contains no ASCII
// letters or digits, so there is nothing to build a slug from.
var ErrEmptySlug = errors.New("oss: input has no letters or digits")

// Slug converts s into a URL-friendly slug.
//
// ASCII letters are lower-cased and ASCII digits are kept. Every run of
// other characters, including spaces, punctuation and non-ASCII runes,
// becomes a single hyphen. Leading and trailing hyphens are dropped.
//
// Slug returns [ErrEmptySlug] if the result would be empty.
func Slug(s string) (string, error) {
	var b strings.Builder
	b.Grow(len(s))

	pendingHyphen := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case 'a' <= c && c <= 'z', '0' <= c && c <= '9':
		case 'A' <= c && c <= 'Z':
			c += 'a' - 'A'
		default:
			pendingHyphen = b.Len() > 0
			continue
		}
		if pendingHyphen {
			b.WriteByte('-')
			pendingHyphen = false
		}
		b.WriteByte(c)
	}

	if b.Len() == 0 {
		return "", ErrEmptySlug
	}
	return b.String(), nil
}
