package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleRules = `default = fallback

[code]
prefix = code:
handler = code-handler
priority = 20

[sum]
prefix = sum:
handler = summary-handler
priority = 5
`

func parse(t *testing.T, text string) *RuleSet {
	t.Helper()
	set, err := ParseRules(strings.NewReader(text))
	if err != nil {
		t.Fatalf("ParseRules: %v", err)
	}
	return set
}

func TestParseRulesReadsSections(t *testing.T) {
	set := parse(t, sampleRules)
	if len(set.Routes) != 2 {
		t.Fatalf("got %d routes, want 2", len(set.Routes))
	}
	if set.Default != "fallback" {
		t.Fatalf("default = %q, want fallback", set.Default)
	}
	if set.Routes[0].Name != "code" {
		t.Fatalf("first route = %q, want code", set.Routes[0].Name)
	}
}

func TestParseRulesRejectsUnknownKey(t *testing.T) {
	_, err := ParseRules(strings.NewReader("[a]\nprefix = x\ncolour = blue\n"))
	if err == nil {
		t.Fatal("expected an error for an unknown key")
	}
}

func TestMatchUsesPrefix(t *testing.T) {
	set := parse(t, sampleRules)
	route, ok := set.Match("code: reverse a list")
	if !ok || route.Handler != "code-handler" {
		t.Fatalf("matched %v %q", ok, route.Handler)
	}
	route, ok = set.Match("plain prompt")
	if ok || route.Handler != "fallback" {
		t.Fatalf("fallback = %v %q", ok, route.Handler)
	}
}

func TestRouterCountsHandlers(t *testing.T) {
	router := NewRouter(parse(t, sampleRules))
	router.Route("code: one")
	router.Route("code: two")
	router.Route("hello")
	stats := router.Stats()
	want := []string{"code-handler 2", "fallback 1"}
	if len(stats) != len(want) {
		t.Fatalf("stats = %v", stats)
	}
	for i := range want {
		if stats[i] != want[i] {
			t.Fatalf("stats[%d] = %q, want %q", i, stats[i], want[i])
		}
	}
}

func TestRunServeRoutesStdin(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "routes.ini")
	if err := os.WriteFile(path, []byte(sampleRules), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	err := run([]string{"serve", "--rules", path, "--stats"}, strings.NewReader("code: a\nhi\n"), &stdout, &stderr)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if got, want := stdout.String(), "code-handler\nfallback\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
	if !strings.Contains(stderr.String(), "code-handler 1") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
