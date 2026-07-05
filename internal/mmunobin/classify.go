package mmunobin

import (
	"sort"
	"strings"

	mmapi "github.com/GoogleCloudPlatform/magic-modules/mmv1/api"
)

type reportBuilder struct {
	reasons map[string]struct{}
	sources map[string]struct{}
}

func classifyResource(
	product *mmapi.Product,
	resource *mmapi.Resource,
	key string,
) ExceptionReport {
	builder := reportBuilder{
		reasons: make(map[string]struct{}),
		sources: make(map[string]struct{}),
	}
	builder.addSource(resource.SourceYamlFile)

	if resource.Exclude {
		builder.addReason("resource.exclude")
	}
	if resource.ExcludeResource {
		builder.addReason("resource.exclude-resource")
	}
	if resource.CustomCode.CustomCreate != "" {
		builder.addReason("custom-code.custom-create")
		builder.addSource(resource.CustomCode.CustomCreate)
	}
	if resource.CustomCode.CustomUpdate != "" {
		builder.addReason("custom-code.custom-update")
		builder.addSource(resource.CustomCode.CustomUpdate)
	}
	if resource.CustomCode.CustomDelete != "" {
		builder.addReason("custom-code.custom-delete")
		builder.addSource(resource.CustomCode.CustomDelete)
	}
	if resource.CustomCode.ExtraSchemaEntry != "" {
		builder.addReason("custom-code.extra-schema-entry")
		builder.addSource(resource.CustomCode.ExtraSchemaEntry)
	}
	if resource.CustomCode.ValidateRawResourceConfigFuncs != "" {
		builder.addReason("custom-code.raw-resource-config-validation")
		builder.addSource(resource.CustomCode.ValidateRawResourceConfigFuncs)
	}

	for _, field := range resource.Parameters {
		builder.addFieldReasons(nil, field)
	}
	for _, field := range resource.Properties {
		builder.addFieldReasons(nil, field)
	}

	reasons := sortedKeys(builder.reasons)
	sources := sortedKeys(builder.sources)
	mode := ReportModeGenerated
	next := ""
	if len(reasons) > 0 {
		mode = ReportModeNeedsReview
		next = "investigator"
	}

	return ExceptionReport{
		Product:             product.ApiName,
		Resource:            resource.Name,
		Key:                 key,
		Mode:                mode,
		Reasons:             reasons,
		SourceFiles:         sources,
		RecommendedNextStep: next,
	}
}

func (b reportBuilder) addFieldReasons(parent []string, field *mmapi.Type) {
	path := appendPath(parent, KebabName(field.Name))
	fieldName := strings.Join(path, ".")
	if field.CustomFlatten != "" {
		b.addReason("field." + fieldName + ".custom-flatten")
		b.addSource(field.CustomFlatten)
	}
	if field.CustomExpand != "" {
		b.addReason("field." + fieldName + ".custom-expand")
		b.addSource(field.CustomExpand)
	}
	if field.DiffSuppressFunc != "" {
		b.addReason("field." + fieldName + ".diff-suppress-func")
	}

	for _, child := range field.Properties {
		b.addFieldReasons(path, child)
	}
	if field.ItemType != nil {
		for _, child := range field.ItemType.Properties {
			b.addFieldReasons(path, child)
		}
	}
	if field.ValueType != nil {
		for _, child := range field.ValueType.Properties {
			b.addFieldReasons(path, child)
		}
	}
}

func (b reportBuilder) addReason(reason string) {
	if reason != "" {
		b.reasons[reason] = struct{}{}
	}
}

func (b reportBuilder) addSource(source string) {
	if source != "" {
		b.sources[source] = struct{}{}
	}
}

func sortedKeys(values map[string]struct{}) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func appendPath(parent []string, name string) []string {
	path := make([]string, 0, len(parent)+1)
	path = append(path, parent...)
	path = append(path, name)
	return path
}
