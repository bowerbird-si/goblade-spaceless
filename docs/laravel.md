# Laravel for Go

Register the directive with the GoBlade package in a Laravel for Go app so routes can render spaceless blocks from the application's Blade views.

Use Laravel for Go v0.7.0 and GoBlade v0.10.0. If the application already configures Blade, add
`spacelessapp.BladeOption()` to that configuration:

```go
import (
	spacelessapp "github.com/bowerbird-si/goblade-spaceless/laravel"
	bladeapp "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
)

func packages() []framework.Package {
	return []framework.Package{
		bladeapp.Package(spacelessapp.BladeOption()),
	}
}
```

Set `framework.Options.Packages` to that list when constructing the app. You can also use
`spacelessapp.Package()` as the Blade package entry for a new app instead of `bladeapp.Package` (do
not register both, as each registers the Blade service). It accepts GoBlade's Laravel options, for
example `spacelessapp.Package(bladeapp.WithFS(views))`.

Put the template below in `resources/blade/page.blade.html`:

```blade
@spaceless
<main>
    <h1>{{ title }}</h1>
</main>
@endspaceless
```

Render it from a route with the request's context:

```go
func showPage(r *web.Request) *web.Response {
	return bladeapp.View(r.Context(), "page", map[string]any{
		"title": "Welcome",
	}).ToResponse()
}
```

Import `go.laravel.com/web` for the request and response types. The response body is
`<main><h1>Welcome</h1></main>` followed by a line feed.

## Check views before serving

GoBlade v0.10.0 discovers directive declarations in the Go package pattern passed to `--pkg` (which
accepts a single pattern, defaulting to `./...`). Point `--pkg` at the adapter package to check
`@spaceless` / `@endspaceless` syntax in templates that use untyped maps:

```shellscript
go run github.com/bowerbird-si/goblade/cmd/goblade@v0.10.0 check \
  --views resources/blade \
  --pkg github.com/bowerbird-si/goblade-spaceless/blade
```

Because `--pkg` selects a single pattern in GoBlade v0.10.0, pointing it at the adapter package does
not also load your application's view-model packages. Keep a render smoke test alongside
`goblade check` when checking views that combine `@spaceless` with application view models.

GoBlade reports a conflicting marker as `goblade.ErrSyntax` when you render. The Laravel framework
can create the app before the first view render. Use a view smoke test to catch such errors during
verification.
