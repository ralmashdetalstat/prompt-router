package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCheckReportsRouteCount(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "routes.ini")
	if err := os.WriteFile(path, []byte(sampleRules), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if err := run([]string{"check", "--rules", path}, strings.NewReader(""), &stdout, &stderr); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(stdout.String(), "2 routes") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunCheckFailsOnBadRules(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "routes.ini")
	if err := os.WriteFile(path, []byte("[broken]\nprefix = x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if err := run([]string{"check", "--rules", path}, strings.NewReader(""), &stdout, &stderr); err == nil {
		t.Fatal("expected an error for a route without a handler")
	}
}
