package spaceless_test

import "github.com/bowerbird-si/goblade"

type conformanceDifference struct {
	php        phpResult
	html       string
	kind       error
	message    string
	strictKind error
}

// Pin both sides of each documented difference so an upstream change can
// never silently turn a mismatch into an expected result.
var differences = map[string]conformanceDifference{
	"names-are-case-sensitive": {
		php:  phpResult{HTML: new("@Spaceless\n<div> </div>\n@EndSpaceless\n"), Buffers: new(0)},
		html: "<div></div>\n",
	},
	"unclosed-at-end": {
		php:     phpResult{HTML: new("<div> </div>\n"), Buffers: new(1), Leaked: new("A\n")},
		kind:    goblade.ErrSyntax,
		message: "expected @endspaceless",
	},
	"unclosed-with-text-after": {
		php:     phpResult{HTML: new("<div> </div>\nB\n"), Buffers: new(1), Leaked: new("A\n")},
		kind:    goblade.ErrSyntax,
		message: "expected @endspaceless",
	},
	"nested-unclosed-inner": {
		php:     phpResult{HTML: new("<div></div>\n"), Buffers: new(1)},
		kind:    goblade.ErrSyntax,
		message: "expected @endspaceless",
	},
	"unopened-with-text-around": {
		php:     phpResult{HTML: new("A\nB\n"), Buffers: new(-1)},
		kind:    goblade.ErrSyntax,
		message: "unexpected closing or branch marker @endspaceless",
	},
	"unopened-alone": {
		php:     phpResult{HTML: new(""), Buffers: new(-1)},
		kind:    goblade.ErrSyntax,
		message: "unexpected closing or branch marker @endspaceless",
	},
	"opened-and-closed-in-separate-branches": {
		php:     phpResult{HTML: new("A    <b>x</b><i>y</i>    Z"), Buffers: new(0)},
		kind:    goblade.ErrSyntax,
		message: "expected @endspaceless",
	},
	"closed-in-the-else-branch": {
		php:     phpResult{HTML: new(""), Buffers: new(1), Leaked: new(" ")},
		kind:    goblade.ErrSyntax,
		message: "expected @endspaceless",
	},
	"opened-and-closed-in-included-views": {
		php:     phpResult{HTML: new("<div></div>\n"), Buffers: new(0)},
		kind:    goblade.ErrSyntax,
		message: "expected @endspaceless",
	},
	"break-inside": {
		php:  phpResult{HTML: new("<b>x</b> <i>y</i>  after"), Buffers: new(1), Leaked: new(" before ")},
		html: "before  <b>x</b><i>y</i>  after",
	},
	"continue-inside": {
		php:  phpResult{HTML: new("<b>2</b> <i>y</i>  after"), Buffers: new(2), Leaked: new("  <b>1</b> <i>y</i>  ")},
		html: "<b>1</b><i>y</i>   <b>2</b><i>y</i>  after",
	},
	"opener-argument-the-parser-rejects": {
		php:     phpResult{HTML: new("<div></div>\n"), Buffers: new(0)},
		kind:    goblade.ErrSyntax,
		message: "expected expression",
	},
	"opener-argument-php-variable": {
		php:     phpResult{HTML: new("<div></div>\n"), Buffers: new(0)},
		kind:    goblade.ErrSyntax,
		message: "PHP variable syntax is not supported",
	},
	"opener-argument-divides-by-zero": {
		php:     phpResult{HTML: new("A <b>x</b><i>y</i> Z"), Buffers: new(0)},
		kind:    goblade.ErrType,
		message: "division by zero",
	},
	"opener-argument-missing-variable": {
		php:        phpResult{HTML: new("A <b>x</b><i>y</i> Z"), Buffers: new(0)},
		html:       "A <b>x</b><i>y</i> Z",
		strictKind: goblade.ErrMissingKey,
	},
	"crosses-a-push": {
		php:     phpResult{HTML: new("A  [ <b>x</b>  <i>y</i><u>u</u>  <b>z</b> ] Z"), Buffers: new(0)},
		kind:    goblade.ErrSyntax,
		message: "expected @endpush",
	},
	"crosses-a-section": {
		php:     phpResult{HTML: new("[ <div></div> ]"), Buffers: new(0)},
		kind:    goblade.ErrSyntax,
		message: "expected @endsection or @stop or @show or @append or @overwrite",
	},
	"opened-in-a-loop-closed-after": {
		php:     phpResult{HTML: new("A    <b>x</b><i>y</i>  Z"), Buffers: new(0)},
		kind:    goblade.ErrSyntax,
		message: "expected @endspaceless",
	},
	"opened-in-each-branch-closed-after": {
		php:     phpResult{HTML: new("A    <b>x</b><i>y</i>  Z"), Buffers: new(0)},
		kind:    goblade.ErrSyntax,
		message: "expected @endspaceless",
	},
	"binding-made-inside-the-block": {
		php:  phpResult{HTML: new("<b>x</b>  [new]"), Buffers: new(0)},
		html: "<b>x</b>  []",
	},
	"directive-text-inside-an-echo": {
		php:  phpResult{Error: new("ParseError")},
		html: "<div>@endspaceless </div>\n",
	},
	"closer-registered-again": {
		php:     phpResult{HTML: new("[replacement]<p> </p>\n"), Buffers: new(0)},
		kind:    goblade.ErrSyntax,
		message: "reserved or duplicate directive marker: spaceless",
	},
	"opener-unclosed-parenthesis": {
		php:     phpResult{HTML: new("( <p></p> "), Buffers: new(0)},
		kind:    goblade.ErrSyntax,
		message: "unclosed directive arguments",
	},
	"comment-joining-an-escape-block": {
		php:     phpResult{HTML: new("@spaceless<p></p>"), Buffers: new(-1)},
		kind:    goblade.ErrSyntax,
		message: "unexpected closing or branch marker @endspaceless",
	},
	"multiline-comment-before-the-opener": {
		php:     phpResult{HTML: new("a@spaceless<p></p>"), Buffers: new(-1)},
		kind:    goblade.ErrSyntax,
		message: "unexpected closing or branch marker @endspaceless",
	},
	"comment-between-the-directives": {
		php:     phpResult{HTML: new("@endspaceless"), Buffers: new(1)},
		kind:    goblade.ErrSyntax,
		message: "expected @endspaceless",
	},
	"closer-after-a-comment": {
		php:     phpResult{HTML: new("<p> </p>b@endspaceless"), Buffers: new(1)},
		kind:    goblade.ErrSyntax,
		message: "expected @endspaceless",
	},
	"opener-after-a-comment": {
		php:     phpResult{HTML: new("a@spaceless<p></p>"), Buffers: new(-1)},
		kind:    goblade.ErrSyntax,
		message: "unexpected closing or branch marker @endspaceless",
	},
	"closer-unclosed-parenthesis": {
		php:     phpResult{HTML: new("<p></p>\n(\n"), Buffers: new(0)},
		kind:    goblade.ErrSyntax,
		message: "unclosed directive arguments",
	},
	"other-block-shares-the-closer": {
		php:     phpResult{HTML: new("<p></p>"), Buffers: new(0)},
		kind:    goblade.ErrSyntax,
		message: "reserved or duplicate directive marker: spaceless",
	},
	"spaceless-shares-the-other-closer": {
		php:     phpResult{HTML: new("[other]<p> </p>"), Buffers: new(0)},
		kind:    goblade.ErrSyntax,
		message: "reserved or duplicate directive marker: spaceless",
	},
	"parent-inside-the-block": {
		php:  phpResult{HTML: new("A  <b>x</b> <u>BASE</u> <i>y</i>  Z\n"), Buffers: new(0)},
		html: "A  <b>x</b><i>y</i>  Z\n",
	},
}
