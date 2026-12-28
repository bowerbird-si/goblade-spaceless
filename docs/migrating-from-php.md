# Migrating from PHP

Move hedronium/spaceless-blade templates to GoBlade by keeping the marker pair together and adapting arguments, bindings and section inheritance.

| PHP Blade | GoBlade |
| --- | --- |
| `@spaceless … @endspaceless` | Same marker pair in a `.blade.html` view |
| Composer discovers the service provider | Explicitly add [the Laravel for Go package option](laravel.md) |
| `preg_replace('/>\s+</', '><', $html)` | `spaceless.Spaceless(html)` |
| `@spaceless($ignored)` or `@endspaceless($ignored)` | Use plain `@spaceless` and `@endspaceless` |
| `@php($message = 'ready')` then `{{ $message }}` | `@let(message := 'ready')` then `{{ message }}` |

Both ports apply the same six-byte scan to the rendered body, including text that happens to look like markup.

## Pairing, control flow and scope

PHP pairs output buffers during execution. GoBlade requires balanced markers in the same view,
branch, loop and capture as part of parsing. An unclosed opener or stray closer returns
`goblade.ErrSyntax`. An include can render inside the block. Each included view must balance its
own markers. For example, move both markers outside a loop if one run should compact the full list.

With `@break` or `@continue` inside the block, GoBlade compacts the partial body and then transfers
control. PHP leaves an output buffer open. A variable newly declared inside the GoBlade block
ends with its child scope. Declare a binding before the block when later markup uses it.

## Directive spelling and arguments

Use lowercase markers. PHP treats `@Spaceless` as text, while GoBlade recognizes it as an opener.
Use `@@spaceless` to display a marker literally. A quoted marker inside an echo is also ordinary
text in GoBlade. PHP can compile a directive in that position and fail with a parse error.

GoBlade parses and evaluates opener arguments before rendering the body, even though the helper
ignores their values. Invalid expression syntax and division by zero can fail. A missing value
uses GoBlade's default missing-key handling or fails under strict missing-key handling. GoBlade
consumes balanced closer argument lists without evaluating them. An unclosed list fails the
template, while PHP can leave the parenthesis text in the output.

Both engines strip Blade comments before reading directives. This can join a directive split by
a comment, join two at-signs into an escape, or join a split CRLF. Where this leaves an unbalanced
pair, PHP can render with unbalanced output buffers and GoBlade reports a syntax error. Put comments
on their own lines if they change how a nearby marker is recognized.

## Section inheritance

GoBlade carries deferred section parents with an unchanged capture. Once the callback rewrites
a capture, GoBlade v0.10.0 supplies no API for remapping the deferred parent positions. A direct
`@parent` in a rewritten block can disappear from the result. Move `@parent` before or after
the block:

```blade
@section('content')
@parent
@spaceless
<div> <b>Child</b> </div>
@endspaceless
@endsection
```

A section opened and closed inside the block can keep its own parent handling.

## Registration order

PHP uses the latest handler registered under each name. GoBlade replaces earlier registrations of
the same opener. A distinct directive or condition colliding with either marker, or a second block
using the same closer, fails with `goblade.ErrSyntax` when rendered. Give each block distinct
markers and enable the directive once per engine.

See the [parity matrix](../parity.toml) for the exact PHP fixtures and Go tests.
