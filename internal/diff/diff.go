// Package diff 对比两个 JSON 文档（已解析为 map）并列出差异。
package diff

import (
	"fmt"
	"reflect"
	"sort"
)

// Change 描述两个对象之间的一个差异。
type Change struct {
	Path string `json:"path"`
	Kind string `json:"kind"` // added|removed|changed|type_changed
	Old  string `json:"old,omitempty"`
	New  string `json:"new,omitempty"`
}

// Diff 对比两个已解析的 JSON 对象，返回按路径字典序排序的差异列表。
func Diff(base, cur map[string]any) []Change {
	keys := map[string]struct{}{}
	for k := range base {
		keys[k] = struct{}{}
	}
	for k := range cur {
		keys[k] = struct{}{}
	}
	sorted := make([]string, 0, len(keys))
	for k := range keys {
		sorted = append(sorted, k)
	}
	sort.Strings(sorted)

	var changes []Change
	for _, k := range sorted {
		bv, bok := base[k]
		cv, cok := cur[k]
		switch {
		case bok && !cok:
			changes = append(changes, Change{Path: k, Kind: "removed", Old: valStr(bv)})
		case !bok && cok:
			changes = append(changes, Change{Path: k, Kind: "added", New: valStr(cv)})
		default:
			if reflect.DeepEqual(bv, cv) {
				continue
			}
			if reflect.TypeOf(bv) != reflect.TypeOf(cv) {
				changes = append(changes, Change{Path: k, Kind: "type_changed", Old: valStr(bv), New: valStr(cv)})
			} else {
				changes = append(changes, Change{Path: k, Kind: "changed", Old: valStr(bv), New: valStr(cv)})
			}
		}
	}
	return changes
}

func valStr(v any) string {
	if v == nil {
		return "null"
	}
	return fmt.Sprintf("%v", v)
}
