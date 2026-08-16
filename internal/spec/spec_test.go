package spec

import (
	"encoding/json"
	"testing"
)

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}

func TestParseSpecJSON_OK(t *testing.T) {
	data := mustJSON(t, map[string]any{
		"endpoint": "/api/user",
		"status":   200,
		"fields": []any{
			map[string]any{"name": "id", "type": "number", "required": true},
		},
	})
	s, err := ParseSpecJSON(data)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if s.Endpoint != "/api/user" || len(s.Fields) != 1 {
		t.Fatalf("unexpected spec: %+v", s)
	}
}

func TestParseSpecJSON_InvalidJSON(t *testing.T) {
	if _, err := ParseSpecJSON([]byte("{not json")); err == nil {
		t.Fatalf("expected error for invalid json")
	}
}

func TestParseSpecJSON_MissingEndpoint(t *testing.T) {
	data := mustJSON(t, map[string]any{"status": 200})
	if _, err := ParseSpecJSON(data); err == nil {
		t.Fatalf("expected error for missing endpoint")
	}
}

func TestCheckResponse_MissingRequired(t *testing.T) {
	s := &ContractSpec{
		Status: 200,
		Fields: []FieldSpec{{Name: "id", Type: "number", Required: true}},
	}
	v := s.CheckResponse(200, map[string]any{})
	if len(v) != 1 || v[0].Kind != "missing" {
		t.Fatalf("expected missing violation, got %+v", v)
	}
}

func TestCheckResponse_TypeMismatch(t *testing.T) {
	s := &ContractSpec{
		Fields: []FieldSpec{{Name: "id", Type: "number", Required: true}},
	}
	v := s.CheckResponse(0, map[string]any{"id": "abc"})
	if len(v) != 1 || v[0].Kind != "type_mismatch" {
		t.Fatalf("expected type_mismatch, got %+v", v)
	}
}

func TestCheckResponse_StatusMismatch(t *testing.T) {
	s := &ContractSpec{Status: 200}
	v := s.CheckResponse(500, map[string]any{})
	if len(v) != 1 || v[0].Kind != "status_mismatch" {
		t.Fatalf("expected status_mismatch, got %+v", v)
	}
}

func TestCheckResponse_Pass(t *testing.T) {
	s := &ContractSpec{
		Status: 200,
		Fields: []FieldSpec{{Name: "id", Type: "number", Required: true}},
	}
	v := s.CheckResponse(200, map[string]any{"id": float64(1)})
	if len(v) != 0 {
		t.Fatalf("expected no violations, got %+v", v)
	}
}

func TestCheckResponse_NullFieldTypeMismatch(t *testing.T) {
	s := &ContractSpec{
		Fields: []FieldSpec{{Name: "name", Type: "string", Required: true}},
	}
	v := s.CheckResponse(0, map[string]any{"name": nil})
	if len(v) != 1 || v[0].Kind != "type_mismatch" {
		t.Fatalf("expected type_mismatch for JSON null, got %+v", v)
	}
}

func TestCheckResponse_BoolTypeOK(t *testing.T) {
	s := &ContractSpec{
		Fields: []FieldSpec{{Name: "ok", Type: "bool", Required: true}},
	}
	v := s.CheckResponse(0, map[string]any{"ok": true})
	if len(v) != 0 {
		t.Fatalf("expected no violations for bool, got %+v", v)
	}
}
