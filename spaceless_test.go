package spaceless_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/bowerbird-si/goblade-spaceless"
)

func TestSpacelessBytes(t *testing.T) {
	for n := range 256 {
		input := "<a>" + string([]byte{byte(n)}) + "<b>"
		want := input
		switch n {
		case 9, 10, 11, 12, 13, 32:
			want = "<a><b>"
		}
		if got := spaceless.Spaceless(input); got != want {
			t.Errorf("byte %#02x: got %q, want %q", n, got, want)
		}
	}
}

func TestSpaceless(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"", ""},
		{"  \n", "  \n"},
		{"  <a> <b>  ", "  <a><b>  "},
		{"<a> \t\n\v\f\r<b>", "<a><b>"},
		{"<a> > <b> <c>", "<a> ><b><c>"},
		{"<a> <  <b>", "<a><  <b>"},
		{"<a> &nbsp; <b>\u00a0<c>\u2028<d>\u3000<e>", "<a> &nbsp; <b>\u00a0<c>\u2028<d>\u3000<e>"},
		{"5 > 3 and 2 < 4\n> \t", "5 > 3 and 2 < 4\n> \t"},
		{"<ul>\n" + strings.Repeat("<li>x</li>\n", 100_000) + "</ul>\n",
			"<ul>" + strings.Repeat("<li>x</li>", 100_000) + "</ul>\n"},
	} {
		if got := spaceless.Spaceless(tc.input); got != tc.want {
			t.Errorf("input %q: got %q, want %q", prefix(tc.input), prefix(got), prefix(tc.want))
		}
	}
}

func prefix(text string) string { return text[:min(len(text), 100)] }

// Go's regexp \s omits vertical tab. Spell out PHP PCRE's byte set.
var phpPattern = regexp.MustCompile(`>[\x09-\x0D\x20]+<`)

func FuzzSpaceless(f *testing.F) {
	for _, seed := range []string{"", "> >", "<a>\r\n\t\v<b>\u00a0<c> <d>", "\xff>\f<\xfe", "<a> > <b>"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		want := phpPattern.ReplaceAllString(input, "><")
		if got := spaceless.Spaceless(input); got != want {
			t.Fatalf("got %q, want %q", prefix(got), prefix(want))
		}
	})
}
