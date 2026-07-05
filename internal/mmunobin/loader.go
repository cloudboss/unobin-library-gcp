package mmunobin

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	mmapi "github.com/GoogleCloudPlatform/magic-modules/mmv1/api"
	mmgoogle "github.com/GoogleCloudPlatform/magic-modules/mmv1/google"
	mmloader "github.com/GoogleCloudPlatform/magic-modules/mmv1/loader"
)

type LoadOptions struct {
	MMRoot   string
	Version  string
	Products []string
}

func LoadProducts(options LoadOptions) ([]*mmapi.Product, error) {
	if options.MMRoot == "" {
		return nil, fmt.Errorf("mm root is required")
	}
	if len(options.Products) == 0 {
		return nil, fmt.Errorf("at least one product is required")
	}

	version := options.Version
	if version == "" {
		version = "ga"
	}

	sysfs, err := mmgoogle.NewOverlayFS("", options.MMRoot)
	if err != nil {
		return nil, fmt.Errorf("create Magic Modules filesystem: %w", err)
	}
	loader := mmloader.NewLoader(mmloader.Config{
		BaseDirectory: options.MMRoot,
		Version:       version,
		Sysfs:         sysfs,
	})

	products := make([]*mmapi.Product, 0, len(options.Products))
	for _, name := range options.Products {
		productPath := productPath(name)
		product, err := loader.LoadProduct(productPath)
		if err != nil {
			return nil, fmt.Errorf("load product %s: %w", name, err)
		}
		products = append(products, product)
	}
	return products, nil
}

func BuildIR(products []*mmapi.Product) ([]Product, error) {
	ir := make([]Product, 0, len(products))
	for _, product := range products {
		productIR, err := buildProductIR(product)
		if err != nil {
			return nil, err
		}
		ir = append(ir, productIR)
	}
	return ir, nil
}

func MarshalReports(products []Product) ([]byte, error) {
	reports := make([]ExceptionReport, 0)
	for _, product := range products {
		for _, resource := range product.Resources {
			reports = append(reports, resource.Report)
		}
	}
	sort.Slice(reports, func(i, j int) bool {
		if reports[i].Product != reports[j].Product {
			return reports[i].Product < reports[j].Product
		}
		if reports[i].Resource != reports[j].Resource {
			return reports[i].Resource < reports[j].Resource
		}
		return reports[i].Key < reports[j].Key
	})
	return json.MarshalIndent(reports, "", "  ")
}

func MarshalReport(report ExceptionReport) ([]byte, error) {
	return json.MarshalIndent(report, "", "  ")
}

func productPath(name string) string {
	clean := filepath.ToSlash(filepath.Clean(name))
	if strings.HasPrefix(clean, "products/") {
		return filepath.FromSlash(clean)
	}
	return filepath.Join("products", clean)
}

func buildProductIR(product *mmapi.Product) (Product, error) {
	serviceSlug := product.ApiName
	if serviceSlug == "" {
		serviceSlug = strings.ToLower(product.Name)
	}
	baseURL := ""
	if product.Version != nil {
		baseURL = product.Version.BaseUrl
	}

	resources := make([]Resource, 0, len(product.Objects))
	for _, resource := range product.Objects {
		resourceIR, err := buildResourceIR(product, resource)
		if err != nil {
			return Product{}, err
		}
		resources = append(resources, resourceIR)
	}

	return Product{
		Name:        product.Name,
		APIName:     product.ApiName,
		BaseURL:     baseURL,
		ServiceSlug: serviceSlug,
		Alias:       ProductAlias(serviceSlug),
		Resources:   resources,
	}, nil
}

func buildResourceIR(product *mmapi.Product, resource *mmapi.Resource) (Resource, error) {
	key := KebabName(resource.Name)
	goName := PascalName(resource.Name)
	fields, err := buildFields(resource, goName)
	if err != nil {
		return Resource{}, fmt.Errorf("build fields for %s: %w", resource.Name, err)
	}
	report := classifyResource(product, resource, key)
	report = addFieldReportReasons(report, fields)

	return Resource{
		Name:         resource.Name,
		Key:          key,
		GoName:       goName,
		OutputGoName: goName + "Output",
		URLs: URLs{
			Create: resource.CreateUri(),
			Read:   resource.SelfLinkUri(),
			Update: resource.UpdateUri(),
			Delete: resource.DeleteUri(),
		},
		Verbs: Verbs{
			Create: resource.CreateVerb,
			Read:   resource.ReadVerb,
			Update: resource.UpdateVerb,
			Delete: resource.DeleteVerb,
		},
		UpdateMask: resource.UpdateMask,
		Async:      buildAsync(resource.GetAsync()),
		Fields:     fields,
		Report:     report,
	}, nil
}

func buildAsync(async *mmapi.Async) *Async {
	if async == nil {
		return nil
	}

	result := &Async{
		Type:    async.Type,
		Actions: append([]string(nil), async.Actions...),
	}
	if async.Operation != nil {
		result.OperationBaseURL = async.Operation.BaseUrl
	}
	result.ResourceInsideResponse = async.Result.ResourceInsideResponse
	return result
}

func buildFields(resource *mmapi.Resource, resourceGoName string) ([]Field, error) {
	fields := make([]Field, 0, len(resource.Parameters)+len(resource.Properties))
	for _, parameter := range resource.Parameters {
		field, err := buildField(FieldKindParameter, nil, resourceGoName, parameter)
		if err != nil {
			return nil, err
		}
		appendFlattenedField(&fields, field)
	}
	for _, property := range resource.Properties {
		field, err := buildField(FieldKindProperty, nil, resourceGoName, property)
		if err != nil {
			return nil, err
		}
		appendFlattenedField(&fields, field)
	}
	return applyReplaceRules(fields, resource.Immutable), nil
}

func buildField(
	kind FieldKind,
	parent []string,
	parentGoName string,
	field *mmapi.Type,
) (Field, error) {
	ubName := KebabName(field.Name)
	path := appendPath(parent, ubName)
	mapping, err := mapType(field, TypeContext{ParentGoName: parentGoName}, kind, path)
	if err != nil {
		return Field{}, err
	}
	pointer := inputPointer(field)
	goType := mapping.Type.GoType
	if pointer {
		goType = "*" + goType
	}
	reasons := append(fieldExceptionReasons(path, field), mapping.ExceptionReasons...)

	return Field{
		Path:             path,
		APIName:          fieldAPIName(field),
		UBName:           ubName,
		GoName:           PascalName(field.Name),
		Kind:             kind,
		Required:         field.Required,
		Optional:         !field.Required && !field.Output,
		Input:            !field.Output,
		Output:           field.Output,
		OutputValue:      field.Output || field.DefaultFromApi,
		DefaultFromAPI:   field.DefaultFromApi,
		DefaultValue:     field.DefaultValue,
		Sensitive:        field.Sensitive,
		Replace:          field.Immutable,
		Pointer:          pointer,
		GoType:           goType,
		UBTag:            UBTag(ubName, field.Sensitive),
		Type:             mapping.Type,
		Constraints:      mapping.Constraints,
		ExceptionReasons: reasons,
	}, nil
}

func appendFlattenedField(fields *[]Field, field Field) {
	*fields = append(*fields, field)
	for _, child := range field.Type.Fields {
		appendFlattenedField(fields, child)
	}
	if field.Type.Element != nil {
		for _, child := range field.Type.Element.Fields {
			appendFlattenedField(fields, child)
		}
	}
	if field.Type.Value != nil {
		for _, child := range field.Type.Value.Fields {
			appendFlattenedField(fields, child)
		}
	}
}

func fieldAPIName(field *mmapi.Type) string {
	if field.ApiName != "" {
		return field.ApiName
	}
	return field.Name
}

func inputPointer(field *mmapi.Type) bool {
	if field.Required || field.Output || field.DefaultValue != nil {
		return false
	}
	return true
}

func UBTag(name string, sensitive bool) string {
	value := name
	if sensitive {
		value += ",sensitive"
	}
	return "`ub:\"" + value + "\"`"
}

func applyReplaceRules(fields []Field, resourceImmutable bool) []Field {
	topLevelReplace := make(map[string]struct{})
	for _, field := range fields {
		if len(field.Path) <= 1 || !field.Replace {
			continue
		}
		topLevelReplace[field.Path[0]] = struct{}{}
	}

	for i := range fields {
		if len(fields[i].Path) != 1 || !fields[i].Input {
			continue
		}
		if resourceImmutable {
			fields[i].Replace = true
			continue
		}
		if _, ok := topLevelReplace[fields[i].Path[0]]; ok {
			fields[i].Replace = true
		}
	}
	return fields
}

func addFieldReportReasons(report ExceptionReport, fields []Field) ExceptionReport {
	reasons := make(map[string]struct{}, len(report.Reasons))
	for _, reason := range report.Reasons {
		reasons[reason] = struct{}{}
	}
	for _, field := range fields {
		for _, reason := range field.ExceptionReasons {
			if typeMapperReportReason(reason) {
				reasons[reason] = struct{}{}
			}
		}
	}
	report.Reasons = sortedKeys(reasons)
	return report
}

func typeMapperReportReason(reason string) bool {
	switch reason {
	case "resource-ref-string", "time-string":
		return true
	default:
		return false
	}
}

func fieldExceptionReasons(path []string, field *mmapi.Type) []string {
	fieldName := strings.Join(path, ".")
	reasons := make([]string, 0, 3)
	if field.CustomFlatten != "" {
		reasons = append(reasons, "field."+fieldName+".custom-flatten")
	}
	if field.CustomExpand != "" {
		reasons = append(reasons, "field."+fieldName+".custom-expand")
	}
	if field.DiffSuppressFunc != "" {
		reasons = append(reasons, "field."+fieldName+".diff-suppress-func")
	}
	return reasons
}
