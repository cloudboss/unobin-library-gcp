package mmunobin

import (
	"sort"
	"strings"

	mmapi "github.com/GoogleCloudPlatform/magic-modules/mmv1/api"
)

type reportReasonClass int

const (
	reportReasonAdvisory reportReasonClass = iota
	reportReasonCommon
	reportReasonBlocking
)

type reportBuilder struct {
	reasons map[string]reportReasonClass
	sources map[string]struct{}
}

var commonFieldTransforms = map[string]struct{}{
	"custom_expand/json_value.tmpl":                     {},
	"custom_expand/resourceref_with_validation.go.tmpl": {},
	"custom_flatten/id_from_name.tmpl":                  {},
	"custom_flatten/json_schema.tmpl":                   {},
	"custom_flatten/name_from_self_link.tmpl":           {},
}

func classifyResource(
	product *mmapi.Product,
	resource *mmapi.Resource,
	key string,
) ExceptionReport {
	builder := reportBuilder{
		reasons: make(map[string]reportReasonClass),
		sources: make(map[string]struct{}),
	}
	builder.addSource(resource.SourceYamlFile)

	builder.addResourceReasons(resource)
	for _, field := range resource.Parameters {
		builder.addFieldReasons(nil, field)
	}
	for _, field := range resource.Properties {
		builder.addFieldReasons(nil, field)
	}

	mode := ReportModeGenerated
	next := ""
	switch {
	case builder.hasReasonClass(reportReasonBlocking):
		mode = ReportModeNeedsReview
		next = "investigator"
	case builder.hasReasonClass(reportReasonCommon):
		mode = ReportModeGeneratedWithCommon
	}

	return ExceptionReport{
		Product:             product.ApiName,
		Resource:            resource.Name,
		Key:                 key,
		Mode:                mode,
		Reasons:             sortedReasonKeys(builder.reasons),
		SourceFiles:         sortedKeys(builder.sources),
		RecommendedNextStep: next,
	}
}

func (b reportBuilder) addResourceReasons(resource *mmapi.Resource) {
	if resource.Exclude {
		b.addReason("resource.exclude", reportReasonBlocking)
	}
	if resource.ExcludeResource {
		b.addReason("resource.exclude-resource", reportReasonBlocking)
	}
	if resource.IamPolicy != nil {
		b.addReason("resource.iam-policy", reportReasonBlocking)
	}
	if resource.Datasource != nil {
		b.addReason("resource.datasource", reportReasonBlocking)
	}
	if resource.CustomCode.CustomCreate != "" {
		b.addCustomCodeReason(
			"custom-code.custom-create",
			resource.CustomCode.CustomCreate,
			reportReasonBlocking,
		)
	}
	if resource.CustomCode.CustomUpdate != "" {
		b.addCustomCodeReason(
			"custom-code.custom-update",
			resource.CustomCode.CustomUpdate,
			reportReasonBlocking,
		)
	}
	if resource.CustomCode.CustomDelete != "" {
		b.addCustomCodeReason(
			"custom-code.custom-delete",
			resource.CustomCode.CustomDelete,
			reportReasonBlocking,
		)
	}
	if resource.CustomCode.CustomImport != "" {
		b.addCustomCodeReason(
			"custom-code.custom-import",
			resource.CustomCode.CustomImport,
			reportReasonAdvisory,
		)
	}
	if resource.CustomCode.ExtraSchemaEntry != "" {
		b.addCustomCodeReason(
			"custom-code.extra-schema-entry",
			resource.CustomCode.ExtraSchemaEntry,
			reportReasonBlocking,
		)
	}
	if resource.CustomCode.ValidateRawResourceConfigFuncs != "" {
		b.addCustomCodeReason(
			"custom-code.raw-resource-config-validation",
			resource.CustomCode.ValidateRawResourceConfigFuncs,
			reportReasonBlocking,
		)
	}
}

func (b reportBuilder) addFieldReasons(parent []string, field *mmapi.Type) {
	path := appendPath(parent, KebabName(field.Name))
	fieldName := strings.Join(path, ".")
	if field.CustomFlatten != "" {
		b.addReason(
			"field."+fieldName+".custom-flatten",
			fieldTransformReasonClass(field.CustomFlatten),
		)
		b.addSource(field.CustomFlatten)
	}
	if field.CustomExpand != "" {
		b.addReason(
			"field."+fieldName+".custom-expand",
			fieldTransformReasonClass(field.CustomExpand),
		)
		b.addSource(field.CustomExpand)
	}
	if field.DiffSuppressFunc != "" {
		b.addReason("field."+fieldName+".diff-suppress-func", reportReasonBlocking)
	}
	if field.StateFunc != "" {
		b.addReason("field."+fieldName+".state-func", reportReasonBlocking)
	}
	if field.UpdateUrl != "" {
		b.addReason("field."+fieldName+".update-url", reportReasonBlocking)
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

func (b reportBuilder) addCustomCodeReason(
	reason string,
	source string,
	class reportReasonClass,
) {
	b.addReason(reason, class)
	b.addSource(source)
}

func (b reportBuilder) addReason(reason string, class reportReasonClass) {
	if reason == "" {
		return
	}
	existing, ok := b.reasons[reason]
	if !ok || existing < class {
		b.reasons[reason] = class
	}
}

func (b reportBuilder) addSource(source string) {
	if source != "" {
		b.sources[source] = struct{}{}
	}
}

func (b reportBuilder) hasReasonClass(class reportReasonClass) bool {
	for _, reasonClass := range b.reasons {
		if reasonClass == class {
			return true
		}
	}
	return false
}

func fieldTransformReasonClass(source string) reportReasonClass {
	shortSource := strings.TrimPrefix(source, "templates/terraform/")
	if _, ok := commonFieldTransforms[shortSource]; ok {
		return reportReasonCommon
	}
	return reportReasonBlocking
}

func sortedReasonKeys(values map[string]reportReasonClass) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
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
