package spaceless_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-spaceless/blade"
)

type conformanceCase struct {
	ID       string
	Template string
	Rust     *string
	Views    map[string]struct {
		PHP  string
		Rust *string
	}
	Data         map[string]any
	HTMLData     []string `json:"html_data"`
	CloserAgain  bool     `json:"php_registers_closer_again"`
	SharedCloser string   `json:"php_shared_closer"`
}

// GoBlade uses := to declare a view-local binding. Keep the fixture files
// identical to their owner and rewrite only the @let declaration at replay time.
var goLetBindings = map[string]struct{ old, replacement string }{
	"variable-named-component":      {"@let(component = 'c')", "@let(component := 'c')"},
	"binding-made-inside-the-block": {"@let(msg = 'new')", "@let(msg := 'new')"},
}

type phpResult struct {
	ID      string
	HTML    *string
	Buffers *int
	Leaked  *string
	Error   *string
}

func readCases[T any](t *testing.T, path string) []T {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var file struct{ Cases []T }
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	return file.Cases
}

func renderCase(t *testing.T, tc conformanceCase, renderOpts ...goblade.RenderOption) (string, error) {
	t.Helper()
	views := map[string]string{"main": source(tc.Template, tc.Rust)}
	if binding, ok := goLetBindings[tc.ID]; ok {
		if strings.Count(views["main"], binding.old) != 1 {
			t.Fatalf("expected one %q declaration in %s, got %q", binding.old, tc.ID, views["main"])
		}
		views["main"] = strings.Replace(views["main"], binding.old, binding.replacement, 1)
	}
	for name, view := range tc.Views {
		views[name] = source(view.PHP, view.Rust)
	}
	var data map[string]any
	if tc.Data != nil {
		data = make(map[string]any, len(tc.Data))
		for k, v := range tc.Data {
			data[k] = v
		}
	}
	for _, key := range tc.HTMLData {
		data[key] = goblade.TrustedHTML(data[key].(string))
	}

	options := []goblade.Option{goblade.WithLoader(goblade.MemoryLoader(views)), blade.Option()}
	if tc.CloserAgain {
		options = append(options, goblade.WithDirectiveFunc("endspaceless", func(*goblade.DirectiveContext) (goblade.HTML, error) {
			return goblade.TrustedHTML("other"), nil
		}))
	}
	if tc.SharedCloser != "" {
		other := goblade.WithBlockDirective("other", "endspaceless", func(_ *goblade.DirectiveContext, body goblade.HTML) (goblade.HTML, error) {
			return goblade.TrustedHTML("[" + body.String() + "]"), nil
		})
		if tc.SharedCloser == "spaceless-registered-last" {
			options = append([]goblade.Option{other}, options...)
		} else {
			options = append(options, other)
		}
	}
	return goblade.New(options...).Render("main", data, renderOpts...)
}

func source(php string, rust *string) string {
	if rust != nil {
		return *rust
	}
	return php
}

func TestConformance(t *testing.T) {
	seen := map[string]bool{}
	for _, group := range []string{"block", "whitespace", "rendered", "directives", "differences"} {
		t.Run(group, func(t *testing.T) {
			file := group + ".json"
			cases := readCases[conformanceCase](t, filepath.Join("testdata", "cases", file))
			php := readCases[phpResult](t, filepath.Join("testdata", "conformance", file))
			if len(cases) != len(php) {
				t.Fatalf("found %d inputs and %d results", len(cases), len(php))
			}
			for i, tc := range cases {
				t.Run(tc.ID, func(t *testing.T) {
					result := php[i]
					if tc.ID == "" || seen[tc.ID] || result.ID != tc.ID {
						t.Fatalf("duplicate, empty, or mismatched case ID %q vs %q", tc.ID, result.ID)
					}
					seen[tc.ID] = true
					got, err := renderCase(t, tc)
					if difference, ok := differences[tc.ID]; ok {
						wantPHP := difference.php
						wantPHP.ID = tc.ID
						if !reflect.DeepEqual(result, wantPHP) {
							gotJSON, _ := json.Marshal(result)
							wantJSON, _ := json.Marshal(wantPHP)
							t.Errorf("PHP result changed: got %s, want %s", gotJSON, wantJSON)
						}
						if difference.kind != nil {
							var detail *goblade.Error
							if got != "" || !errors.Is(err, difference.kind) || !errors.As(err, &detail) || detail.Message != difference.message {
								t.Fatalf("GoBlade got %q, %v; want %v with message %q", got, err, difference.kind, difference.message)
							}
							return
						}
						if got != difference.html || err != nil {
							t.Fatalf("GoBlade got %q, %v; want %q", got, err, difference.html)
						}
						if difference.strictKind != nil {
							strictGot, strictErr := renderCase(t, tc, goblade.StrictMissingKeys(true))
							if strictGot != "" || !errors.Is(strictErr, difference.strictKind) {
								t.Fatalf("GoBlade strict mode got %q, %v; want empty output and %v", strictGot, strictErr, difference.strictKind)
							}
						}
						return
					}
					if result.HTML == nil || result.Buffers == nil || *result.Buffers != 0 || result.Leaked != nil || result.Error != nil {
						t.Fatalf("expected a balanced PHP render for %s", result.ID)
					}
					if err != nil || got != *result.HTML {
						t.Fatalf("GoBlade got %q, %v; want PHP output %q", got, err, *result.HTML)
					}
				})
			}
		})
	}
	for id := range differences {
		if !seen[id] {
			t.Errorf("difference %q has no fixture", id)
		}
	}
	if len(seen) != 124 {
		t.Fatalf("replayed %d cases, want 124", len(seen))
	}
}
