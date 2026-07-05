package mmunobin

import (
	"fmt"
	"go/format"
	"strings"

	mmapi "github.com/GoogleCloudPlatform/magic-modules/mmv1/api"
)

type TypeContext struct {
	ResourceGoName string
	ParentGoName   string
	CurrentGoName  string
}

type TypeMapping struct {
	Type             Type
	Constraints      []Constraint
	ExceptionReasons []string
}

type TypeMappingError struct {
	Field  string
	Kind   string
	Reason string
}

func (e TypeMappingError) Error() string {
	if e.Field == "" {
		return fmt.Sprintf("unsupported Magic Modules type %q", e.Kind)
	}
	return fmt.Sprintf("unsupported Magic Modules type %q for field %q", e.Kind, e.Field)
}

func MapType(field *mmapi.Type, context TypeContext) (TypeMapping, error) {
	if field == nil {
		return TypeMapping{}, fmt.Errorf("field is required")
	}
	if context.ResourceGoName == "" {
		context.ResourceGoName = "Resource"
	}
	if context.ParentGoName == "" {
		context.ParentGoName = context.ResourceGoName
	}
	path := []string{KebabName(field.Name)}
	return mapType(field, context, FieldKindProperty, path)
}

func mapType(
	field *mmapi.Type,
	context TypeContext,
	kind FieldKind,
	path []string,
) (TypeMapping, error) {
	switch field.Type {
	case "String":
		return primitiveType(field.Type, "string"), nil
	case "Boolean":
		return primitiveType(field.Type, "bool"), nil
	case "Integer":
		return primitiveType(field.Type, "int64"), nil
	case "Double":
		return primitiveType(field.Type, "float64"), nil
	case "Time":
		return TypeMapping{
			Type:             Type{Kind: field.Type, GoType: "string"},
			ExceptionReasons: []string{"time-string"},
		}, nil
	case "ResourceRef":
		return TypeMapping{
			Type:             Type{Kind: field.Type, GoType: "string"},
			ExceptionReasons: []string{"resource-ref-string"},
		}, nil
	case "Enum":
		return TypeMapping{
			Type: Type{Kind: field.Type, GoType: "string"},
			Constraints: []Constraint{
				{Kind: "one-of", Values: append([]string(nil), field.EnumValues...)},
			},
		}, nil
	case "Fingerprint":
		return primitiveType(field.Type, "string"), nil
	case "KeyValueLabels", "KeyValuePairs", "KeyValueTerraformLabels",
		"KeyValueEffectiveLabels", "KeyValueAnnotations":
		return TypeMapping{Type: Type{Kind: field.Type, GoType: "map[string]string"}}, nil
	case "Array":
		return mapArrayType(field, context, kind, path)
	case "Map":
		return mapMapType(field, context, kind, path)
	case "NestedObject":
		return mapNestedObjectType(field, context, kind, path)
	default:
		return TypeMapping{}, TypeMappingError{
			Field:  strings.Join(path, "."),
			Kind:   field.Type,
			Reason: "type." + KebabName(field.Type) + ".unsupported",
		}
	}
}

func primitiveType(kind string, goType string) TypeMapping {
	return TypeMapping{Type: Type{Kind: kind, GoType: goType}}
}

func mapArrayType(
	field *mmapi.Type,
	context TypeContext,
	kind FieldKind,
	path []string,
) (TypeMapping, error) {
	if field.ItemType == nil {
		return TypeMapping{}, fmt.Errorf("array field %q is missing item type", strings.Join(path, "."))
	}

	item := *field.ItemType
	if item.Name == "" {
		item.Name = field.Name
	}
	itemContext := context
	if item.Type == "NestedObject" {
		itemContext.CurrentGoName = context.ParentGoName + SingularPascalName(field.Name)
	}

	itemMapping, err := mapType(&item, itemContext, kind, path)
	if err != nil {
		return TypeMapping{}, err
	}
	return TypeMapping{
		Type: Type{
			Kind:    field.Type,
			GoType:  "[]" + itemMapping.Type.GoType,
			Element: &itemMapping.Type,
		},
		Constraints:      itemMapping.Constraints,
		ExceptionReasons: itemMapping.ExceptionReasons,
	}, nil
}

func mapMapType(
	field *mmapi.Type,
	context TypeContext,
	kind FieldKind,
	path []string,
) (TypeMapping, error) {
	if field.ValueType == nil {
		return TypeMapping{}, fmt.Errorf("map field %q is missing value type", strings.Join(path, "."))
	}

	value := *field.ValueType
	if value.Name == "" {
		value.Name = field.Name
	}
	valueMapping, err := mapType(&value, context, kind, path)
	if err != nil {
		return TypeMapping{}, err
	}
	return TypeMapping{
		Type: Type{
			Kind:   field.Type,
			GoType: "map[string]" + valueMapping.Type.GoType,
			Value:  &valueMapping.Type,
		},
		Constraints:      valueMapping.Constraints,
		ExceptionReasons: valueMapping.ExceptionReasons,
	}, nil
}

func mapNestedObjectType(
	field *mmapi.Type,
	context TypeContext,
	kind FieldKind,
	path []string,
) (TypeMapping, error) {
	goType := context.CurrentGoName
	if goType == "" {
		goType = context.ParentGoName + PascalName(field.Name)
	}

	childContext := TypeContext{
		ResourceGoName: context.ResourceGoName,
		ParentGoName:   goType,
	}
	children := make([]Field, 0, len(field.Properties))
	for _, child := range field.Properties {
		mapped, err := buildField(kind, path, childContext.ParentGoName, child)
		if err != nil {
			return TypeMapping{}, err
		}
		children = append(children, mapped)
	}

	return TypeMapping{
		Type: Type{
			Kind:   field.Type,
			GoType: goType,
			Fields: children,
		},
	}, nil
}

type StructDeclaration struct {
	Name   string
	Fields []StructField
}

type StructField struct {
	Name string
	Type string
	Tag  string
}

func BuildStructDeclarations(resource Resource) []StructDeclaration {
	seen := make(map[string]struct{})
	declarations := []StructDeclaration{
		{
			Name:   resource.GoName,
			Fields: structFields(resource.Fields, true),
		},
	}
	for _, field := range resource.Fields {
		if len(field.Path) != 1 {
			continue
		}
		appendNestedDeclarations(&declarations, seen, field.Type)
	}
	return declarations
}

func RenderStructDeclarations(declarations []StructDeclaration) ([]byte, error) {
	var builder strings.Builder
	for i, declaration := range declarations {
		if i > 0 {
			builder.WriteString("\n")
		}
		fmt.Fprintf(&builder, "type %s struct {\n", declaration.Name)
		for _, field := range declaration.Fields {
			fmt.Fprintf(&builder, "\t%s %s %s\n", field.Name, field.Type, field.Tag)
		}
		builder.WriteString("}\n")
	}

	const prefix = "package generated\n\n"
	formatted, err := format.Source([]byte(prefix + builder.String()))
	if err != nil {
		return nil, fmt.Errorf("format struct declarations: %w", err)
	}
	text := string(formatted)
	if !strings.HasPrefix(text, prefix) {
		return nil, fmt.Errorf("formatted source is missing package prefix")
	}
	return []byte(strings.TrimPrefix(text, prefix)), nil
}

func structFields(fields []Field, topLevelOnly bool) []StructField {
	result := make([]StructField, 0, len(fields))
	for _, field := range fields {
		if topLevelOnly && len(field.Path) != 1 {
			continue
		}
		if !field.Input {
			continue
		}
		result = append(result, StructField{
			Name: field.GoName,
			Type: field.GoType,
			Tag:  field.UBTag,
		})
	}
	return result
}

func appendNestedDeclarations(
	declarations *[]StructDeclaration,
	seen map[string]struct{},
	fieldType Type,
) {
	switch fieldType.Kind {
	case "NestedObject":
		if _, ok := seen[fieldType.GoType]; ok {
			return
		}
		seen[fieldType.GoType] = struct{}{}
		*declarations = append(*declarations, StructDeclaration{
			Name:   fieldType.GoType,
			Fields: structFields(fieldType.Fields, false),
		})
		for _, field := range fieldType.Fields {
			appendNestedDeclarations(declarations, seen, field.Type)
		}
	case "Array":
		if fieldType.Element != nil {
			appendNestedDeclarations(declarations, seen, *fieldType.Element)
		}
	case "Map":
		if fieldType.Value != nil {
			appendNestedDeclarations(declarations, seen, *fieldType.Value)
		}
	}
}
