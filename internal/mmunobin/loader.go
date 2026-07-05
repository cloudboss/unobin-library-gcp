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
		ir = append(ir, buildProductIR(product))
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

func productPath(name string) string {
	clean := filepath.ToSlash(filepath.Clean(name))
	if strings.HasPrefix(clean, "products/") {
		return filepath.FromSlash(clean)
	}
	return filepath.Join("products", clean)
}

func buildProductIR(product *mmapi.Product) Product {
	serviceSlug := product.ApiName
	if serviceSlug == "" {
		serviceSlug = strings.ToLower(product.Name)
	}

	resources := make([]Resource, 0, len(product.Objects))
	for _, resource := range product.Objects {
		resources = append(resources, buildResourceIR(product, resource))
	}

	return Product{
		Name:        product.Name,
		APIName:     product.ApiName,
		ServiceSlug: serviceSlug,
		Alias:       "gcp-" + serviceSlug,
		Resources:   resources,
	}
}

func buildResourceIR(product *mmapi.Product, resource *mmapi.Resource) Resource {
	key := KebabName(resource.Name)
	goName := PascalName(resource.Name)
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
		Async:  buildAsync(resource.GetAsync()),
		Fields: buildFields(resource),
		Report: classifyResource(product, resource, key),
	}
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

func buildFields(resource *mmapi.Resource) []Field {
	fields := make([]Field, 0, len(resource.Parameters)+len(resource.Properties))
	for _, parameter := range resource.Parameters {
		appendField(&fields, FieldKindParameter, nil, parameter)
	}
	for _, property := range resource.Properties {
		appendField(&fields, FieldKindProperty, nil, property)
	}
	return fields
}

func appendField(fields *[]Field, kind FieldKind, parent []string, field *mmapi.Type) {
	ubName := KebabName(field.Name)
	path := appendPath(parent, ubName)
	*fields = append(*fields, Field{
		Path:             path,
		APIName:          field.ApiName,
		UBName:           ubName,
		GoName:           PascalName(field.Name),
		Kind:             kind,
		Required:         field.Required,
		Optional:         !field.Required && !field.Output,
		Output:           field.Output,
		DefaultFromAPI:   field.DefaultFromApi,
		DefaultValue:     field.DefaultValue,
		Sensitive:        field.Sensitive,
		Replace:          field.Immutable,
		Type:             Type{Kind: field.Type},
		ExceptionReasons: fieldExceptionReasons(path, field),
	})

	for _, child := range field.Properties {
		appendField(fields, kind, path, child)
	}
	if field.ItemType != nil {
		for _, child := range field.ItemType.Properties {
			appendField(fields, kind, path, child)
		}
	}
	if field.ValueType != nil {
		for _, child := range field.ValueType.Properties {
			appendField(fields, kind, path, child)
		}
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
