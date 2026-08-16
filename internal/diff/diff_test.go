package diff

import "testing"

func TestDiff_AddedField(t *testing.T) {
	base := map[string]any{}
	cur := map[string]any{"a": float64(1)}
	ch := Diff(base, cur)
	if len(ch) != 1 || ch[0].Kind != "added" || ch[0].Path != "a" {
		t.Fatalf("expected added a, got %+v", ch)
	}
}

func TestDiff_RemovedField(t *testing.T) {
	base := map[string]any{"a": float64(1)}
	cur := map[string]any{}
	ch := Diff(base, cur)
	if len(ch) != 1 || ch[0].Kind != "removed" {
		t.Fatalf("expected removed a, got %+v", ch)
	}
}

func TestDiff_ChangedValue(t *testing.T) {
	base := map[string]any{"a": float64(1)}
	cur := map[string]any{"a": float64(2)}
	ch := Diff(base, cur)
	if len(ch) != 1 || ch[0].Kind != "changed" || ch[0].Old != "1" || ch[0].New != "2" {
		t.Fatalf("expected changed 1->2, got %+v", ch)
	}
}

func TestDiff_TypeChanged(t *testing.T) {
	base := map[string]any{"a": float64(1)}
	cur := map[string]any{"a": "1"}
	ch := Diff(base, cur)
	if len(ch) != 1 || ch[0].Kind != "type_changed" {
		t.Fatalf("expected type_changed, got %+v", ch)
	}
}

func TestDiff_NoChange(t *testing.T) {
	base := map[string]any{"a": float64(1)}
	cur := map[string]any{"a": float64(1)}
	if ch := Diff(base, cur); len(ch) != 0 {
		t.Fatalf("expected no changes, got %+v", ch)
	}
}

func TestDiff_ResultsIndependent(t *testing.T) {
	first := Diff(map[string]any{}, map[string]any{"a": float64(1)})
	if len(first) != 1 || first[0].Kind != "added" || first[0].Path != "a" {
		t.Fatalf("first: %+v", first)
	}
	_ = Diff(map[string]any{"b": float64(2)}, map[string]any{})
	if len(first) != 1 || first[0].Kind != "added" || first[0].Path != "a" {
		t.Fatalf("first result mutated after second Diff: %+v", first)
	}
}
