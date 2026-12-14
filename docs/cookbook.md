# Cookbook

Compact a rendered list across iterations, include a partial without changing its other callers, or apply the same replacement to HTML from Go code.

## Compact a whole list

Configure a GoBlade engine with `blade.Option()` as in [Getting started](getting-started.md).
Render the following with `map[string]any{"labels": []string{"One", "Two"}}`:

```blade
@spaceless
<ul>
    @foreach (label in labels)
        <li>{{ label }}</li>
    @endforeach
</ul>
@endspaceless
```

```html
<ul><li>One</li><li>Two</li></ul>
```

One block around the loop collapses whitespace between tags from different iterations. A block
inside the loop compacts each iteration separately.

## Compact an included partial at one call site

Put this in `resources/blade/card.blade.html`:

```blade
<article>
    <h2>{{ title }}</h2>
</article>
```

Keep intentional whitespace elsewhere in the calling view:

```blade
<h1>News</h1>
@spaceless
<section>
    @include('card')
</section>
@endspaceless
<pre>1 >   < 2</pre>
```

The include renders with its caller's data. The block compacts the rendered section and the card
inside it. Other views that include `card` directly keep its original whitespace.

## Compact HTML already in memory

Use this helper when a renderer already returned an HTML string:

```go
package main

import (
	"fmt"

	"github.com/bowerbird-si/goblade-spaceless"
)

func main() {
	html := "<ul>\n  <li>One</li>\n</ul>"
	fmt.Println(spaceless.Spaceless(html))
}
```

```html
<ul><li>One</li></ul>
```

Pass a segment of the document when the surrounding content needs to keep its whitespace.
