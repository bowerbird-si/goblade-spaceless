package spaceless_test

import (
	"bytes"
	"errors"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-spaceless/blade"
)

func TestBladeRender(t *testing.T) {
	engine := goblade.New(blade.Option())
	for _, tc := range []struct{ name, template, want string }{
		{"scope", "@let(msg := 'outer')@spaceless @let(msg := 'inner')<b>{{ msg }}</b> <i> </i>@endspaceless [{{ msg }}]", "<b>inner</b><i></i> [outer]"},
		{"nested", "A @spaceless<div> @spaceless <b> </b> <i> </i>@endspaceless </div>@endspaceless Z", "A <div><b></b><i></i></div> Z"},
		{"transfer", "@foreach(i in [1, 2, 3])@spaceless<b>{{ i }}</b> <i> </i>@continue(i == 1)@break(i == 2)<u>bad</u>@endspaceless @endforeach Z", "<b>1</b><i></i><b>2</b><i></i> Z"},
		{"ignored-closer-arguments", "@spaceless<b> </b>@endspaceless(1 / 0)", "<b></b>"},
		{"outside", "<b> </b>@spaceless<b> </b>@endspaceless<i> </i>", "<b> </b><b></b><i> </i>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := engine.RenderString(tc.template, nil)
			if err != nil || got != tc.want {
				t.Fatalf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestBladeArguments(t *testing.T) {
	plain := goblade.New(blade.Option())
	got, err := plain.RenderString("@spaceless(missing)<b> </b>@endspaceless", nil)
	if err != nil || got != "<b></b>" {
		t.Fatalf("with default missing-key handling got %q, %v", got, err)
	}
	got, err = plain.RenderString("@spaceless(missing)<b> </b>@endspaceless", nil, goblade.StrictMissingKeys(true))
	if got != "" || !errors.Is(err, goblade.ErrMissingKey) {
		t.Fatalf("with strict missing-key handling got %q, %v; want ErrMissingKey", got, err)
	}
}

func TestBladeUnchangedCapturePreservesParent(t *testing.T) {
	engine := goblade.New(blade.Option(), goblade.WithLoader(goblade.MemoryLoader(map[string]string{
		"page":   "@extends('layout')@section('s')@spaceless<b>x</b>@parent<i>y</i>@endspaceless @endsection",
		"layout": "@section('s')<u>BASE</u>@show",
	})))
	got, err := engine.Render("page", nil)
	if err != nil || strings.TrimSpace(got) != "<b>x</b><u>BASE</u><i>y</i>" {
		t.Fatalf("got %q, %v; want an inherited parent between tags", got, err)
	}
}

func TestBladeRegistration(t *testing.T) {
	inline := func(*goblade.DirectiveContext) (goblade.HTML, error) {
		return goblade.TrustedHTML("other"), nil
	}
	block := func(_ *goblade.DirectiveContext, body goblade.HTML) (goblade.HTML, error) {
		return body, nil
	}
	for _, tc := range []struct {
		name string
		opt  goblade.Option
	}{
		{"inline closer", goblade.WithDirectiveFunc("endspaceless", inline)},
		{"closer used by a region", goblade.WithRegion("other", "endspaceless", false)},
		{"opener used as a closer", goblade.WithBlockDirective("other", "spaceless", block)},
		{"conditional marker", goblade.WithCondition("spaceless", func(*goblade.DirectiveContext) (bool, error) { return true, nil })},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, opts := range [][]goblade.Option{{blade.Option(), tc.opt}, {tc.opt, blade.Option()}} {
				e := goblade.New(opts...)
				got, err := e.RenderString("plain", nil)
				if got != "" || !errors.Is(err, goblade.ErrSyntax) || !strings.Contains(err.Error(), "duplicate directive marker") {
					t.Fatalf("got %q, %v; want a registration conflict", got, err)
				}
			}
		})
	}
	for _, previous := range []goblade.Option{
		blade.Option(),
		goblade.WithDirectiveFunc("spaceless", inline),
		goblade.WithBlockDirective("spaceless", "previousend", block),
		goblade.WithRegion("spaceless", "previousend", false),
	} {
		got, err := goblade.New(previous, blade.Option()).RenderString("@spaceless<b> </b>@endspaceless", nil)
		if got != "<b></b>" || err != nil {
			t.Fatalf("replacing opener: got %q, %v", got, err)
		}
	}
}

func TestBladeConcurrent(t *testing.T) {
	engine := goblade.New(blade.Option(), goblade.WithLoader(goblade.MemoryLoader(map[string]string{
		"page": "@spaceless<div> <b>{{ n }}</b> </div>@endspaceless",
	})))
	for n := range 32 {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			got, err := engine.Render("page", map[string]any{"n": n})
			want := fmt.Sprintf("<div><b>%d</b></div>", n)
			if err != nil || got != want {
				t.Fatalf("got %q, %v; want %q", got, err, want)
			}
		})
	}
}

func TestBladeOutputBudget(t *testing.T) {
	for _, tc := range []struct {
		name, template, want string
		charge               int
	}{
		{"unchanged", "@spaceless<b>x</b>@endspaceless", "<b>x</b>", 8},
		{"rewrite", "@spaceless<b> </b>@endspaceless", "<b></b>", 8 + 7},
		{"nested", "@spaceless<a> @spaceless<b> </b>@endspaceless </a>@endspaceless", "<a><b></b></a>", 8 + 7 + 4 + 5 + 14},
	} {
		t.Run(tc.name, func(t *testing.T) {
			newEngine := func(limit int) *goblade.Engine {
				return goblade.New(blade.Option(), goblade.MaxOutputBytes(limit), goblade.WithLoader(goblade.MemoryLoader(map[string]string{"page": tc.template})))
			}
			got, err := newEngine(tc.charge).Render("page", nil)
			if err != nil || got != tc.want {
				t.Fatalf("at limit %d got %q, %v; want %q", tc.charge, got, err, tc.want)
			}
			var dst bytes.Buffer
			err = newEngine(tc.charge-1).RenderTo(&dst, "page", nil)
			if !errors.Is(err, goblade.ErrLimit) || dst.Len() != 0 {
				t.Fatalf("below limit got %q, %v; want ErrLimit and no output", dst.String(), err)
			}
		})
	}
}

func TestBladeLimits(t *testing.T) {
	for _, tc := range []struct {
		name, template string
		opt            goblade.Option
	}{
		{"render depth", "@spaceless @spaceless <b> </b>@endspaceless @endspaceless", goblade.MaxDepth(2)},
		{"iterations", "@spaceless @foreach(x in [1, 2])<b>{{ x }}</b>@endforeach @endspaceless", goblade.MaxIterations(1)},
		{"work", "@spaceless" + strings.Repeat("<b> </b>", 128) + "@endspaceless", goblade.MaxWork(100)},
		{"large capture", "@spaceless" + strings.Repeat("<b> </b>", 1024) + "@endspaceless", goblade.MaxOutputBytes(4000)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := goblade.New(blade.Option(), tc.opt).RenderString(tc.template, nil)
			if got != "" || !errors.Is(err, goblade.ErrLimit) {
				t.Fatalf("got %q, %v; want ErrLimit and no output", prefix(got), err)
			}
		})
	}
}

func TestBladeChargesScanWork(t *testing.T) {
	body := strings.Repeat("<b>x</b>", 128)
	template := "@spaceless" + body + "@endspaceless"
	forward := goblade.WithBlockDirective("spaceless", "endspaceless", func(_ *goblade.DirectiveContext, body goblade.HTML) (goblade.HTML, error) {
		return body, nil
	})
	const ceiling = 100_000
	minWork := func(option goblade.Option) int {
		t.Helper()
		return 1 + sort.Search(ceiling, func(i int) bool {
			got, err := goblade.New(option, goblade.MaxWork(i+1)).RenderString(template, nil)
			if err == nil && got == body {
				return true
			}
			if !errors.Is(err, goblade.ErrLimit) {
				t.Fatalf("got %q, %v; want the body or a work limit error", prefix(got), err)
			}
			return false
		})
	}
	baseline, scan := minWork(forward), minWork(blade.Option())
	if scan > ceiling || scan-baseline != len(body) {
		t.Fatalf("work thresholds %d and %d; want a difference of %d", baseline, scan, len(body))
	}
}

func FuzzBladeSpaceless(f *testing.F) {
	for _, seed := range []string{"<b> </b> <i>x</i>", "", "@endspaceless", "@spaceless{{-- --}}@endspaceless", ">\v\t<"} {
		f.Add(seed)
	}
	engine := goblade.New(blade.Option(), goblade.MaxSourceBytes(16<<10), goblade.MaxOutputBytes(32<<10))
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 8<<10 {
			t.Skip()
		}
		const template = "@spaceless<a> {!! body !!} </a>@endspaceless"
		want := phpPattern.ReplaceAllString("<a> "+input+" </a>", "><")
		got, err := engine.RenderString(template, map[string]any{"body": goblade.TrustedHTML(input)})
		if got != want || err != nil {
			t.Fatalf("got %q, %v; want %q", prefix(got), err, prefix(want))
		}
	})
}
