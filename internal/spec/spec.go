// Package spec 定义 API 契约并校验响应体是否满足契约要求。
package spec

import (
	"encoding/json"
	"fmt"
)

// FieldSpec 描述契约中一个期望字段。
type FieldSpec struct {
	Name     string `json:"name"`
	Type     string `json:"type"`     // string|number|bool|object|array|any
	Required bool   `json:"required"`
}

// ContractSpec 是单个端点的契约。
type ContractSpec struct {
	Endpoint string      `json:"endpoint"`
	Method   string      `json:"method"`
	Status   int         `json:"status"`
	Fields   []FieldSpec `json:"fields"`
}

// Violation 是契约校验发现的问题。
type Violation struct {
	Field   string `json:"field"`
	Kind    string `json:"kind"` // missing|type_mismatch|status_mismatch
	Message string `json:"message"`
}

// ParseSpecJSON 从 JSON 字节解析契约。
func ParseSpecJSON(data []byte) (*ContractSpec, error) {
	var s ContractSpec
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("invalid spec json: %w", err)
	}
	if s.Endpoint == "" {
		return nil, fmt.Errorf("spec missing endpoint")
	}
	return &s, nil
}

// typeOf 返回 Go 值对应的 JSON 类型名。
func typeOf(v any) string {
	switch v.(type) {
	case float64, int, int64:
		return "number"
	case string:
		return "string"
	case map[string]any:
		return "object"
	case []any:
		return "array"
	case nil:
		return "null"
	default:
		return "unknown"
	}
}

// CheckResponse 校验一个已解析的响应体是否满足契约。
// status 为 HTTP 状态码；body 为 JSON 反序列化后的对象。
func (s *ContractSpec) CheckResponse(status int, body map[string]any) []Violation {
	var v []Violation
	if s.Status != 0 && status != s.Status {
		v = append(v, Violation{Field: "@status", Kind: "status_mismatch",
			Message: fmt.Sprintf("expected status %d, got %d", s.Status, status)})
	}
	for _, f := range s.Fields {
		val, ok := body[f.Name]
		if !ok {
			if f.Required {
				v = append(v, Violation{Field: f.Name, Kind: "missing",
					Message: fmt.Sprintf("required field %q missing", f.Name)})
			}
			continue
		}
		if f.Type != "" && f.Type != "any" {
			got := typeOf(val)
			if got != f.Type {
				v = append(v, Violation{Field: f.Name, Kind: "type_mismatch",
					Message: fmt.Sprintf("field %q expected type %s, got %s", f.Name, f.Type, got)})
			}
		}
	}
	return v
}
