// Package laravel installs @spaceless and @endspaceless on Laravel for Go's Blade engine.
package laravel

import (
	"slices"

	"github.com/bowerbird-si/goblade-spaceless/blade"
	bladeapp "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
)

// BladeOption attaches the PHP provider's directive pair to an existing Blade
// installation, for example bladeapp.Package(spacelessapp.BladeOption()).
func BladeOption() bladeapp.Option {
	return bladeapp.WithExtensions(blade.Option())
}

// Package installs Blade with the PHP provider's directive pair. Use
// spacelessapp.Package(bladeapp.WithFS(views)) in the app's package list.
func Package(opts ...bladeapp.Option) framework.Package {
	return bladeapp.Package(append(slices.Clone(opts), BladeOption())...)
}
