package laravel_test

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/goblade"
	spacelessapp "github.com/bowerbird-si/goblade-spaceless/laravel"
	bladeapp "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func TestLaravelPackage(t *testing.T) {
	views := fstest.MapFS{
		"page.blade.html": {Data: []byte("@spaceless\n<b>x</b> <i>{{ word }}</i>\n@endspaceless")},
	}
	for _, tc := range []struct {
		name string
		pkg  framework.Package
		want string
	}{
		{"package", spacelessapp.Package(bladeapp.WithFS(views)), "<b>x</b><i>&lt;y&gt;</i>\n"},
		{"existing Blade package", bladeapp.Package(bladeapp.WithFS(views), spacelessapp.BladeOption()), "<b>x</b><i>&lt;y&gt;</i>\n"},
		{"without registration", bladeapp.Package(bladeapp.WithFS(views)), "@spaceless\n<b>x</b> <i>&lt;y&gt;</i>\n@endspaceless"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := newApp(t, tc.pkg)
			rec := httptest.NewRecorder()
			var capture web.Captured
			app.ServeHTTP(rec, web.Capture(httptest.NewRequest(http.MethodGet, "https://example.test/", nil), &capture))
			if rec.Code != http.StatusOK || rec.Body.String() != tc.want {
				t.Fatalf("got status %d and %q, want %q (cause: %v)", rec.Code, rec.Body.String(), tc.want, capture.Cause)
			}
		})
	}
}

func TestLaravelConflict(t *testing.T) {
	closer := goblade.WithDirectiveFunc("endspaceless", func(*goblade.DirectiveContext) (goblade.HTML, error) {
		return goblade.TrustedHTML("other"), nil
	})
	app := newApp(t, spacelessapp.Package(bladeapp.WithExtensions(closer)))
	engine, err := bladeapp.Environment(app.Context(t.Context()))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := engine.RenderString("plain", nil); got != "" || !errors.Is(err, goblade.ErrSyntax) {
		t.Fatalf("got %q, %v; want ErrSyntax from GoBlade registration", got, err)
	}
}

func newApp(t *testing.T, pkg framework.Package) *framework.App {
	t.Helper()
	app, err := framework.New(framework.Options{
		Env: config.NewEnv(map[string]string{
			"APP_BASE_PATH":  t.TempDir(),
			"APP_URL":        "https://example.test",
			"SESSION_DRIVER": "memory",
		}),
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		Packages: []framework.Package{pkg},
		Middleware: func(m *framework.Middleware, _ *config.Config) {
			m.Remove(middleware.EncryptCookies{})
		},
		Routes: framework.Routes{Web: func(rt *routing.Router, _ *config.Config) {
			rt.Get("/", func(r *web.Request) *web.Response {
				return bladeapp.View(r.Context(), "page", map[string]any{"word": "<y>"}).ToResponse()
			})
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	})
	return app
}
