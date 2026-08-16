package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestSummary_TextPass(t *testing.T) {
	s := &Summary{Kind: "contract", Passed: true, Total: 2}
	var buf bytes.Buffer
	s.RenderText(&buf)
	if !strings.Contains(buf.String(), "PASS") {
		t.Fatalf("expected PASS, got %q", buf.String())
	}
}

func TestSummary_TextFail(t *testing.T) {
	s := &Summary{Kind: "diff", Passed: false, Total: 3, Issues: 1}
	var buf bytes.Buffer
	s.RenderText(&buf)
	if !strings.Contains(buf.String(), "FAIL") || !strings.Contains(buf.String(), "1 issues") {
		t.Fatalf("expected FAIL with 1 issues, got %q", buf.String())
	}
}

func TestSummary_JSON(t *testing.T) {
	s := &Summary{Kind: "contract", Passed: true, Total: 1}
	var buf bytes.Buffer
	if err := s.RenderJSON(&buf); err != nil {
		t.Fatalf("json error: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if out["kind"] != "contract" || out["passed"] != true {
		t.Fatalf("unexpected json: %+v", out)
	}
}

func TestSummary_JSONFailedKeepsPassed(t *testing.T) {
	s := &Summary{Kind: "diff", Passed: false, Total: 2, Issues: 1}
	var buf bytes.Buffer
	if err := s.RenderJSON(&buf); err != nil {
		t.Fatalf("json error: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	p, ok := out["passed"]
	if !ok || p != false {
		t.Fatalf("expected passed=false in json, got %+v", out)
	}
}
