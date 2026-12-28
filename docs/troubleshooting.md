# Troubleshooting

Find the GoBlade registration, template syntax or render budget behind an unexpected spaceless result and adjust the view or its engine options.

| Symptom | Cause and fix |
| --- | --- |
| The markers appear literally in the page | Register `blade.Option()` on the standalone engine, or the [Laravel option](laravel.md) in the app. Inside `@verbatim` or after a doubled `@`, literal markers are expected. |
| `expected @endspaceless` or `unexpected closing or branch marker` | Balance the pair in the same branch, loop, view and capture. Look for an adjacent Blade comment that joined the marker to other text. |
| `duplicate directive marker` | Look for a distinct block, inline directive, region or condition using either marker. Give that registration a different name. |
| An argument triggers a syntax or evaluation error | Remove the unused argument list. GoBlade evaluates opener arguments and requires balanced parentheses on both markers. |
| An inherited section is missing | Move `@parent` outside the block. Rewritten captures can lose deferred section parents in GoBlade v0.10.0. |
| A local binding is missing after the block | Declare it before the opener so the outer scope can read it. |
| Spaces disappear between inline tags or in scripts | Tighten the block to exclude whitespace-sensitive markup, or use `&nbsp;` where a no-break space is intended. |
| Whitespace survives at the edges | The scan requires `>` on one side and `<` on the other. Inspect the literal whitespace around those edges in the template. |
| A large block returns `goblade.ErrLimit` | The capture and every rewrite share the output budget. Wrap a smaller region or adjust `MaxOutputBytes` and `MaxWork` for the view. |

Run the [static view check](laravel.md#check-views-before-serving) for syntax diagnostics. Use render
tests for registration conflicts, output limits, and any whitespace the browser must preserve.
