package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun_NoCommand(t *testing.T) {
	err := run([]string{}, nil, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil {
		t.Fatalf("expected error for missing command")
	}
}

func TestRun_UnknownCommand(t *testing.T) {
	err := run([]string{"bogus"}, nil, &bytes.Buffer{}, &bytes.Buffer{})
	if err == nil {
		t.Fatalf("expected error for unknown command")
	}
}

func TestRun_Check_Pass(t *testing.T) {
	dir := t.TempDir()
	specPath := filepath.Join(dir, "spec.json")
	respPath := filepath.Join(dir, "resp.json")
	os.WriteFile(specPath, []byte(`{"endpoint":"/u","status":200,"fields":[{"name":"id","type":"number","required":true}]}`), 0o644)
	os.WriteFile(respPath, []byte(`{"id":1}`), 0o644)

	var out, errOut bytes.Buffer
	if err := run([]string{"check", "--spec", specPath, "--response", respPath}, nil, &out, &errOut); err != nil {
		t.Fatalf("unexpected error: %v (stderr=%s)", err, errOut.String())
	}
	if !strings.Contains(out.String(), "PASS") {
		t.Fatalf("expected PASS, got %q", out.String())
	}
}

func TestRun_Check_FailMissingFile(t *testing.T) {
	var out, errOut bytes.Buffer
	err := run([]string{"check", "--spec", "nope.json", "--response", "nope2.json"}, nil, &out, &errOut)
	if err == nil {
		t.Fatalf("expected error for missing file")
	}
}

func TestRun_Check_InvalidStatus(t *testing.T) {
	dir := t.TempDir()
	specPath := filepath.Join(dir, "spec.json")
	respPath := filepath.Join(dir, "resp.json")
	os.WriteFile(specPath, []byte(`{"endpoint":"/u","status":200,"fields":[]}`), 0o644)
	os.WriteFile(respPath, []byte(`{}`), 0o644)

	var out, errOut bytes.Buffer
	err := run([]string{"check", "--spec", specPath, "--response", respPath, "--status", "nope"}, nil, &out, &errOut)
	if err == nil {
		t.Fatalf("expected error for invalid --status")
	}
}

func TestRun_Diff_Changes(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.json")
	cur := filepath.Join(dir, "cur.json")
	os.WriteFile(base, []byte(`{"a":1}`), 0o644)
	os.WriteFile(cur, []byte(`{"a":2,"b":3}`), 0o644)

	var out, errOut bytes.Buffer
	if err := run([]string{"diff", "--base", base, "--cur", cur}, nil, &out, &errOut); err != nil {
		t.Fatalf("unexpected error: %v (stderr=%s)", err, errOut.String())
	}
	if !strings.Contains(out.String(), "FAIL") {
		t.Fatalf("expected FAIL, got %q", out.String())
	}
}
