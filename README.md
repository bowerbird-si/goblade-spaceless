# goblade-spaceless

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/goblade-spaceless/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/goblade-spaceless/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/goblade-spaceless) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/goblade-spaceless/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20124%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`hedronium/spaceless-blade`](https://github.com/Hedronium/SpacelessBlade).
Render a GoBlade block, then remove runs of ASCII whitespace between `>` and `<`. For an HTML
string you already have, call `spaceless.Spaceless(html)` directly.

## Quick start

```shellscript
go get github.com/bowerbird-si/goblade-spaceless
```

```go
package spaceless_test

import (
	"fmt"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-spaceless/blade"
)

func Example() {
	engine := goblade.New(blade.Option())
	html, err := engine.RenderString("@spaceless\n<b>One</b> <i>{{ word }}</i>\n@endspaceless", map[string]any{"word": "<two>"})
	if err != nil {
		panic(err)
	}
	fmt.Print(html)
	// Output: <b>One</b><i>&lt;two&gt;</i>
}
```

## PHP parity

<!-- kit:parity -->
Follows [hedronium/spaceless-blade](https://github.com/Hedronium/SpacelessBlade) 3.0.0 (commit `bab2c0d5eaf7`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 25 | 8 | 17 | 0 | 124 | 2026-12-14 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/goblade-spaceless/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- GoBlade pairs both markers in the same view, branch, loop and capture. Missing or stray markers and pairs that cross those boundaries produce syntax errors. `@break` and `@continue` compact the partial body before transferring control.
- Directive names are case-insensitive. Quoted markers inside echoes are text. Comments are stripped before recognizing markers. If this leaves the block unbalanced, the template fails to compile.
- Opener arguments must parse and evaluate as GoBlade expressions. Balanced closer arguments are consumed. Unclosed argument lists fail to parse. Omit unused arguments when migrating.
- New bindings inside the block are local to it. Move a direct `@parent` outside the block because rewriting the capture can drop its deferred parent.
- Register the directive explicitly in Laravel for Go. A distinct directive sharing a marker causes a GoBlade syntax error on render. Re-registering the same opener replaces its previous registration.

See [Migrating from PHP](docs/migrating-from-php.md) for examples and the [parity matrix](parity.toml)
for the fixture references.

## Installation and configuration

Pass `blade.Option()` to a standalone GoBlade engine. In Laravel for Go, use
`spacelessapp.Package()` or add `spacelessapp.BladeOption()` to your existing Blade package.
See [Getting started](docs/getting-started.md) and [Laravel for Go](docs/laravel.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/goblade-spaceless` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

The Blade adapters use GoBlade v0.10.0.

<!-- kit:counts -->
16 tests · 124 PHP fixtures · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`oxblade-spaceless`](https://github.com/bowerbird-si/oxblade-spaceless): the Rust version of this package.
- [`goblade`](https://github.com/bowerbird-si/goblade) ([docs](https://oss.bowerbird.si/goblade/)): the Blade engine that renders the directives.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [hedronium/spaceless-blade](https://github.com/Hedronium/SpacelessBlade). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Version 0.1.0 is alpha. Maintenance is active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
