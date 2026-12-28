# Getting started

Install goblade-spaceless, register the block on a GoBlade engine, and render a template containing ordinary escaped echoes.

Use Go 1.27 or newer and GoBlade v0.10.0. In a Go module, run:

```shellscript
go get github.com/bowerbird-si/goblade-spaceless
```

Save this as `main.go` and run `go run .`:

```go
package main

import (
	"fmt"
	"log"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-spaceless/blade"
)

func main() {
	engine := goblade.New(blade.Option())
	html, err := engine.RenderString(
		"@spaceless\n<b>One</b> <i>{{ word }}</i>\n@endspaceless",
		map[string]any{"word": "<two>"},
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(html)
}
```

```html
<b>One</b><i>&lt;two&gt;</i>
```

Use the same option with `goblade.WithLoader` for named views. In Laravel for Go, pass
`spacelessapp.BladeOption()` to your existing `goblade/laravel.Package`. See [Laravel for Go](laravel.md)
for the imports and package configuration.

For already-rendered markup, import `github.com/bowerbird-si/goblade-spaceless` and call
`spaceless.Spaceless(html)`. The root package uses only the Go standard library.
See [The spaceless directive](spaceless.md) for the exact replacement and [Cookbook](cookbook.md) for
examples with loops and includes.
