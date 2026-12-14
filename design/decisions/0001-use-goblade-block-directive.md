# Use GoBlade's block directive

PHP pairs output buffers at runtime. GoBlade v0.8.0 provides a paired directive with scoped body
capture, render limits and loop transfer support.

Use `WithBlockDirective` in the Blade adapter and reuse the option in Laravel for Go. Keep the
replacement in a standard-library package so callers can compact a string on its own. Forward
unchanged captures for their existing budget credit and charge the scan against GoBlade's work
budget. Return rewritten output through GoBlade so its normal output accounting applies.

The parser enforces pairing. The callback receives rendered text and a capture it can forward
unchanged. GoBlade exposes no way to carry deferred section parent positions into a rewritten
capture. The migration guide documents moving a direct `@parent` outside the block, and replay tests
pin the output on both sides.
