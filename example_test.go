package spaceless_test

import (
	"fmt"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-spaceless"
	"github.com/bowerbird-si/goblade-spaceless/blade"
)

func ExampleSpaceless() {
	fmt.Println(spaceless.Spaceless("<ul>\n  <li>One</li>\n</ul>"))
	// Output: <ul><li>One</li></ul>
}

func Example() {
	engine := goblade.New(blade.Option())
	html, err := engine.RenderString("@spaceless\n<b>One</b> <i>{{ word }}</i>\n@endspaceless", map[string]any{"word": "<two>"})
	if err != nil {
		panic(err)
	}
	fmt.Print(html)
	// Output: <b>One</b><i>&lt;two&gt;</i>
}
