package spaceless_test

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCheck(t *testing.T) {
	dir := t.TempDir()
	for name, template := range map[string]string{
		"valid":       "@spaceless('ok')\n<b> </b> @spaceless<i> </i>@endspaceless\n@endspaceless",
		"unclosed":    "@spaceless\n<b> </b>",
		"unopened":    "@endspaceless\n",
		"crossbranch": "@if(true) @spaceless @else @endspaceless @endif",
		"argument":    "@spaceless(1 +)<b> </b>@endspaceless",
		"arithmetic":  "@spaceless(1 / 0)<b> </b>@endspaceless",
	} {
		if err := os.WriteFile(filepath.Join(dir, name+".blade.html"), []byte(template), 0600); err != nil {
			t.Fatal(err)
		}
	}
	// The v0.8.0 checker scans selected Go packages for directive registrations.
	// Include the adapter package so it can see the WithBlockDirective call.
	cmd := exec.CommandContext(t.Context(), "go", "tool", "goblade", "check", "--views", dir, "--pkg", "github.com/bowerbird-si/goblade-spaceless/blade", "--format", "json")
	raw, err := cmd.Output()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("checker exit = %v, output %s", err, raw)
	}
	var result struct {
		Failed      bool
		Diagnostics []struct {
			View, Outcome, Message string
		}
	}
	if err := json.Unmarshal(raw, &result); err != nil || !result.Failed {
		t.Fatalf("check result %s: %v", raw, err)
	}
	want := map[string][]string{
		"unclosed":    {"expected @endspaceless"},
		"unopened":    {"unexpected closing or branch marker @endspaceless"},
		"crossbranch": {"expected @endspaceless", "unexpected closing or branch marker @endspaceless"},
		"argument":    {"expected expression"},
		"arithmetic":  {"division by zero"},
	}
	for _, d := range result.Diagnostics {
		if d.Outcome != "invalid" {
			continue
		}
		messages := want[d.View]
		for i, message := range messages {
			if message == d.Message {
				want[d.View] = append(messages[:i], messages[i+1:]...)
				break
			}
		}
		if len(want[d.View]) == len(messages) {
			t.Errorf("unexpected diagnostic for %q: %s", d.View, d.Message)
		}
	}
	for view, messages := range want {
		if len(messages) > 0 {
			t.Errorf("missing diagnostics for %s: %v", view, messages)
		}
	}
}
