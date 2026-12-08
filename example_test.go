package oss_test

import (
	"errors"
	"fmt"

	"github.com/bold-minds/oss"
)

// Example functions appear in the package documentation on pkg.go.dev,
// and `go test` fails if the printed output stops matching the
// "Output:" comment.

func ExampleSlug() {
	slug, err := oss.Slug("Hello, World! 2026")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(slug)
	// Output: hello-world-2026
}

func ExampleSlug_empty() {
	_, err := oss.Slug("!!!")
	fmt.Println(errors.Is(err, oss.ErrEmptySlug))
	// Output: true
}
