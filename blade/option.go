// Package blade installs @spaceless and @endspaceless on GoBlade.
package blade

import (
	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-spaceless"
)

// Option registers the block directive, equivalent to SpacelessBladeProvider::boot
// in PHP. Pass it to goblade.New, for example goblade.New(blade.Option()).
// GoBlade reports conflicting directive markers when compiling or rendering.
func Option() goblade.Option {
	return goblade.WithBlockDirective("spaceless", "endspaceless", render)
}

func render(ctx *goblade.DirectiveContext, body goblade.HTML) (goblade.HTML, error) {
	source := body.String()
	if err := ctx.ChargeWork(len(source)); err != nil {
		return goblade.HTML{}, err
	}
	result := spaceless.Spaceless(source)
	if len(result) == len(source) {
		// Forward the capture's output credit and any deferred section parents.
		return body, nil
	}
	return goblade.TrustedHTML(result), nil
}
