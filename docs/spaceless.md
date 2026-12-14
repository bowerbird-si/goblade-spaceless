# The spaceless directive

Render a bounded block and remove runs of six ASCII whitespace bytes between a greater-than sign and a less-than sign.

```blade
@spaceless
<nav>
  <a href="/">Home</a>
  <a href="/about">About</a>
</nav>
@endspaceless
```

```html
<nav><a href="/">Home</a><a href="/about">About</a></nav>
```

The scan implements PHP's `preg_replace('/>\s+</', '><', $html)` from left to right. A match
requires one or more spaces, tabs, line feeds, vertical tabs, form feeds or carriage returns between
`>` and `<`. Leading and trailing text, a literal `&nbsp;`, Unicode spaces, and invalid UTF-8 bytes
in a Go string are preserved unless the ASCII whitespace rule matches adjacent bytes.

The scan operates on text. It can change spacing between inline elements, inside `<pre>`,
`<textarea>`, script strings, and anywhere else the byte pattern occurs. Use a smaller block around
the markup you want to compact. GoBlade still applies its usual escaping to echoes. The scan does
not sanitize HTML.

## Rendering and scope

The block can surround loops, includes, components and nested spaceless blocks. Keep both markers
in the same view and on the same side of each branch, loop and capture boundary. A binding newly
declared with `@let(name := expression)` inside a block belongs to the block's child scope.
With `@break` or `@continue`, GoBlade compacts the partial body before continuing control flow.

GoBlade drops one immediate line ending after each marker. Spaces between a marker and its line
ending preserve that line ending. The scan preserves whitespace at the edges of the captured text.
Read [Migrating from PHP](migrating-from-php.md) for marker arguments, touching comments and section inheritance.

## Limits

GoBlade's `MaxOutputBytes` applies to the captured body and to any rewritten output. For example,
capturing `<b> </b>` costs eight bytes and emitting `<b></b>` costs seven more. An unchanged body
forwards its existing output credit. Nested blocks share the same render budget and charge for each
rewrite. The scan charges one unit of GoBlade work per input byte.

When a render fails with `goblade.ErrLimit`, reduce the scope of the block or adjust the engine's
budget for the trusted view. Check the error with `errors.Is(err, goblade.ErrLimit)`.
