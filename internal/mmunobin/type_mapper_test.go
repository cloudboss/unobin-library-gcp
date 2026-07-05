package mmunobin

import (
	"testing"

	mmapi "github.com/GoogleCloudPlatform/magic-modules/mmv1/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMapType(t *testing.T) {
	tests := []struct {
		name        string
		field       *mmapi.Type
		wantGoType  string
		wantReasons []string
		wantCons    []Constraint
	}{
		{
			name:       "string",
			field:      &mmapi.Type{Name: "name", Type: "String"},
			wantGoType: "string",
		},
		{
			name:       "boolean",
			field:      &mmapi.Type{Name: "enabled", Type: "Boolean"},
			wantGoType: "bool",
		},
		{
			name:       "integer",
			field:      &mmapi.Type{Name: "count", Type: "Integer"},
			wantGoType: "int64",
		},
		{
			name:       "double",
			field:      &mmapi.Type{Name: "ratio", Type: "Double"},
			wantGoType: "float64",
		},
		{
			name:        "time",
			field:       &mmapi.Type{Name: "createTime", Type: "Time"},
			wantGoType:  "string",
			wantReasons: []string{"time-string"},
		},
		{
			name: "array string",
			field: &mmapi.Type{
				Name:     "names",
				Type:     "Array",
				ItemType: &mmapi.Type{Type: "String"},
			},
			wantGoType: "[]string",
		},
		{
			name: "array nested object",
			field: &mmapi.Type{
				Name: "bindings",
				Type: "Array",
				ItemType: &mmapi.Type{
					Type: "NestedObject",
					Properties: []*mmapi.Type{
						{Name: "role", Type: "String", Required: true},
					},
				},
			},
			wantGoType: "[]ExampleBinding",
		},
		{
			name: "map string",
			field: &mmapi.Type{
				Name:      "metadata",
				Type:      "Map",
				ValueType: &mmapi.Type{Type: "String"},
			},
			wantGoType: "map[string]string",
		},
		{
			name:        "resource ref",
			field:       &mmapi.Type{Name: "network", Type: "ResourceRef"},
			wantGoType:  "string",
			wantReasons: []string{"resource-ref-string"},
		},
		{
			name:       "enum",
			field:      &mmapi.Type{Name: "mode", Type: "Enum", EnumValues: []string{"AUTO", "MANUAL"}},
			wantGoType: "string",
			wantCons: []Constraint{
				{Kind: "one-of", Values: []string{"AUTO", "MANUAL"}},
			},
		},
		{
			name:       "key value labels",
			field:      &mmapi.Type{Name: "labels", Type: "KeyValueLabels"},
			wantGoType: "map[string]string",
		},
		{
			name:       "key value pairs",
			field:      &mmapi.Type{Name: "pairs", Type: "KeyValuePairs"},
			wantGoType: "map[string]string",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mapping, err := MapType(tt.field, TypeContext{
				ResourceGoName: "Example",
				ParentGoName:   "Example",
			})
			require.NoError(t, err)
			assert.Equal(t, tt.wantGoType, mapping.Type.GoType)
			assert.Equal(t, tt.wantReasons, mapping.ExceptionReasons)
			assert.Equal(t, tt.wantCons, mapping.Constraints)
		})
	}
}

func TestMapTypeUnknownReturnsClassificationError(t *testing.T) {
	_, err := MapType(&mmapi.Type{Name: "future", Type: "FutureType"}, TypeContext{
		ResourceGoName: "Example",
		ParentGoName:   "Example",
	})
	require.Error(t, err)

	var typeErr TypeMappingError
	require.ErrorAs(t, err, &typeErr)
	assert.Equal(t, "type.future-type.unsupported", typeErr.Reason)
}

func TestBuildFieldFacts(t *testing.T) {
	resource := &mmapi.Resource{
		Name: "Example",
		Properties: []*mmapi.Type{
			{Name: "name", Type: "String", Required: true},
			{Name: "enabled", Type: "Boolean"},
			{Name: "mode", Type: "String", DefaultValue: "AUTO"},
			{
				Name:     "names",
				Type:     "Array",
				ItemType: &mmapi.Type{Type: "String"},
			},
			{Name: "secret", Type: "String", Sensitive: true},
			{Name: "etag", Type: "String", DefaultFromApi: true},
			{Name: "selfLink", Type: "String", Output: true},
		},
	}
	fields, err := buildFields(resource, "Example")
	require.NoError(t, err)

	assertFieldFacts(t, fields, "name", "string", false, true, false, "`ub:\"name\"`")
	assertFieldFacts(t, fields, "enabled", "*bool", true, true, false, "`ub:\"enabled\"`")
	assertFieldFacts(t, fields, "mode", "string", false, true, false, "`ub:\"mode\"`")
	assertFieldFacts(t, fields, "names", "*[]string", true, true, false, "`ub:\"names\"`")
	assertFieldFacts(t, fields, "secret", "*string", true, true, false, "`ub:\"secret,sensitive\"`")
	assertFieldFacts(t, fields, "etag", "*string", true, true, true, "`ub:\"etag\"`")
	assertFieldFacts(t, fields, "self-link", "string", false, false, true, "`ub:\"self-link\"`")
}

func TestNestedImmutableMarksTopLevelReplace(t *testing.T) {
	resource := &mmapi.Resource{
		Name: "Example",
		Properties: []*mmapi.Type{
			{
				Name:     "settings",
				Type:     "NestedObject",
				Required: true,
				Properties: []*mmapi.Type{
					{Name: "version", Type: "String", Immutable: true},
				},
			},
		},
	}
	fields, err := buildFields(resource, "Example")
	require.NoError(t, err)

	assert.True(t, requireField(t, fields, "settings").Replace)
}

func TestResourceImmutableMarksTopLevelInputsReplace(t *testing.T) {
	resource := &mmapi.Resource{
		Name:      "Example",
		Immutable: true,
		Properties: []*mmapi.Type{
			{Name: "name", Type: "String", Required: true},
			{Name: "selfLink", Type: "String", Output: true},
		},
	}
	fields, err := buildFields(resource, "Example")
	require.NoError(t, err)

	assert.True(t, requireField(t, fields, "name").Replace)
	assert.False(t, requireField(t, fields, "self-link").Replace)
}

func assertFieldFacts(
	t *testing.T,
	fields []Field,
	ubName string,
	goType string,
	pointer bool,
	input bool,
	outputValue bool,
	tag string,
) {
	t.Helper()
	field := requireField(t, fields, ubName)
	assert.Equal(t, goType, field.GoType)
	assert.Equal(t, pointer, field.Pointer)
	assert.Equal(t, input, field.Input)
	assert.Equal(t, outputValue, field.OutputValue)
	assert.Equal(t, tag, field.UBTag)
}

func requireField(t *testing.T, fields []Field, ubName string) Field {
	t.Helper()
	for _, field := range fields {
		if field.UBName == ubName {
			return field
		}
	}
	require.Failf(t, "missing field", "ub name %q", ubName)
	return Field{}
}
