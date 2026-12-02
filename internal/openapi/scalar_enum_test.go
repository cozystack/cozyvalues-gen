package openapi

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestScalarEnumSchema(t *testing.T) {
	for _, tc := range []struct {
		baseType   string
		schemaType string
		first      string
		second     string
		enum       string
	}{
		{"int", "integer", "1", "3", `[1,3]`},
		{"int32", "integer", "1", "3", `[1,3]`},
		{"int64", "integer", "1", "3", `[1,3]`},
		{"float32", "number", "1.5", "3.5", `[1.5,3.5]`},
		{"float64", "number", "1.5", "3.5", `[1.5,3.5]`},
		{"bool", "boolean", "true", "false", `[true,false]`},
		{"string", "string", "1", "3", `["1","3"]`},
	} {
		t.Run(tc.baseType, func(t *testing.T) {
			raw := schemaBytesFor(t, fmt.Sprintf(`
## @enum {%s} Choice
## @value %s
## @value %s

## @typedef {struct} Settings
## @field {Choice} option

## @param {Choice} option
option: %s

## @param {Settings} settings
settings:
  option: %s
`, tc.baseType, tc.first, tc.second, tc.first, tc.second))
			var schema struct {
				Properties map[string]struct {
					Type       string
					Enum       json.RawMessage
					Properties map[string]struct {
						Type string
						Enum json.RawMessage
					}
				}
			}
			require.NoError(t, json.Unmarshal([]byte(raw), &schema))
			param := schema.Properties["option"]
			require.Equal(t, tc.schemaType, param.Type)
			require.JSONEq(t, tc.enum, string(param.Enum))
			field := schema.Properties["settings"].Properties["option"]
			require.Equal(t, tc.schemaType, field.Type)
			require.JSONEq(t, tc.enum, string(field.Enum))
		})
	}
}
