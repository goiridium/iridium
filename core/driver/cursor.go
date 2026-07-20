package driver

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/network/request"
)

const cursorVersion = 1

// CursorSort is one term in the driver's effective total order. The primary
// key must be the final term when it is not already selected explicitly.
type CursorSort struct {
	Column    string                 `json:"column"`
	Direction enum.SortIconDirection `json:"direction"`
}

// CursorValue preserves the JSON representation of a typed sort value so each
// driver can decode it back into the model field's concrete type.
type CursorValue struct {
	Column string          `json:"column"`
	Value  json.RawMessage `json:"value"`
}

type cursorPayload struct {
	Version int           `json:"version"`
	Scope   string        `json:"scope"`
	Values  []CursorValue `json:"values"`
}

// CursorScope binds a cursor to the current query and effective sort. It keeps
// a cursor from being reused after search, filters, or ordering change.
func CursorScope(tableRequest request.TableRequest, sorts []CursorSort) string {
	type scopeFilter struct {
		Name     string   `json:"name"`
		Values   []string `json:"values"`
		Multiple bool     `json:"multiple"`
	}
	type scopeState struct {
		Search  string        `json:"search"`
		Filters []scopeFilter `json:"filters"`
		Sorts   []CursorSort  `json:"sorts"`
	}

	filters := make([]scopeFilter, 0, len(tableRequest.Filters))
	for _, filter := range tableRequest.Filters {
		values := append([]string(nil), filter.Values...)
		filters = append(filters, scopeFilter{Name: filter.Name, Values: values, Multiple: filter.Multiple})
	}
	sort.Slice(filters, func(i, j int) bool { return filters[i].Name < filters[j].Name })

	encoded, _ := json.Marshal(scopeState{Search: tableRequest.Search, Filters: filters, Sorts: sorts})
	hash := sha256.Sum256(encoded)
	return hex.EncodeToString(hash[:])
}

func EncodeCursor(scope string, values []CursorValue) (string, error) {
	encoded, err := json.Marshal(cursorPayload{Version: cursorVersion, Scope: scope, Values: values})
	if err != nil {
		return "", fmt.Errorf("encode table cursor: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(encoded), nil
}

func DecodeCursor(token, scope string, sorts []CursorSort) ([]CursorValue, error) {
	if token == "" {
		return nil, nil
	}
	if len(token) > request.MaxCursorLength {
		return nil, fmt.Errorf("table cursor exceeds %d bytes", request.MaxCursorLength)
	}

	encoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return nil, fmt.Errorf("decode table cursor: %w", err)
	}
	var payload cursorPayload
	if err := json.Unmarshal(encoded, &payload); err != nil {
		return nil, fmt.Errorf("decode table cursor: %w", err)
	}
	if payload.Version != cursorVersion {
		return nil, fmt.Errorf("unsupported table cursor version %d", payload.Version)
	}
	if payload.Scope != scope {
		return nil, fmt.Errorf("table cursor does not match the current search, filters, and sort")
	}
	if len(payload.Values) != len(sorts) {
		return nil, fmt.Errorf("table cursor contains %d sort values, expected %d", len(payload.Values), len(sorts))
	}
	for i, value := range payload.Values {
		if value.Column != sorts[i].Column {
			return nil, fmt.Errorf("table cursor sort %d is %q, expected %q", i, value.Column, sorts[i].Column)
		}
	}
	return payload.Values, nil
}
