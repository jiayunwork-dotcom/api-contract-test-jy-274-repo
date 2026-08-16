// Package report 汇总契约校验或差异比对的结果并渲染文本 / JSON。
package report

import (
	"encoding/json"
	"fmt"
	"io"
)

// Summary 汇总一次检查的结果。
type Summary struct {
	Kind    string `json:"kind"` // contract|diff
	Passed  bool   `json:"passed"`
	Total   int    `json:"total"`
	Issues  int    `json:"issues"`
	Detail  any    `json:"detail,omitempty"`
}

// RenderText 输出可读文本（单行结论）。
func (s *Summary) RenderText(w io.Writer) {
	if s.Passed {
		fmt.Fprintf(w, "PASS: %s (%d checked, 0 issues)\n", s.Kind, s.Total)
	} else {
		fmt.Fprintf(w, "FAIL: %s (%d checked, %d issues)\n", s.Kind, s.Total, s.Issues)
	}
}

// RenderJSON 输出 JSON。
func (s *Summary) RenderJSON(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(s)
}
