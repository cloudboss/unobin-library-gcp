package mmunobin

import (
	"strings"
	"testing"

	mmapi "github.com/GoogleCloudPlatform/magic-modules/mmv1/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const compareSelfLinkOrResourceName = "tpgresource.CompareSelfLinkOrResourceName"

func TestClassifyReports(t *testing.T) {
	tests := []struct {
		name     string
		resource *mmapi.Resource
		wantJSON string
	}{
		{
			name:     "no custom code",
			resource: reportFixtureResource("NoCustom"),
			wantJSON: `{
  "product": "fixture",
  "resource": "NoCustom",
  "key": "no-custom",
  "mode": "generated",
  "reasons": [],
  "source_files": [
    "products/fixture/NoCustom.yaml"
  ]
}`,
		},
		{
			name: "common custom transforms",
			resource: reportFixtureResource("CommonTransforms", withProperties(
				&mmapi.Type{
					Name: "schema",
					Type: "String",
					CustomExpand: templatePath(
						"custom_expand",
						"json_value.tmpl",
					),
				},
				&mmapi.Type{
					Name: "schemaOutput",
					Type: "String",
					CustomFlatten: templatePath(
						"custom_flatten",
						"json_schema.tmpl",
					),
				},
			)),
			wantJSON: `{
  "product": "fixture",
  "resource": "CommonTransforms",
  "key": "common-transforms",
  "mode": "generated-with-common",
  "reasons": [
    "field.schema-output.custom-flatten",
    "field.schema.custom-expand"
  ],
  "source_files": [
    "products/fixture/CommonTransforms.yaml",
    "templates/terraform/custom_expand/json_value.tmpl",
    "templates/terraform/custom_flatten/json_schema.tmpl"
  ]
}`,
		},
		{
			name: "custom create",
			resource: reportFixtureResource(
				"CustomCreate",
				func(resource *mmapi.Resource) {
					resource.CustomCode.CustomCreate = templatePath(
						"custom_create",
						"example.go.tmpl",
					)
				},
			),
			wantJSON: `{
  "product": "fixture",
  "resource": "CustomCreate",
  "key": "custom-create",
  "mode": "needs-review",
  "reasons": [
    "custom-code.custom-create"
  ],
  "source_files": [
    "products/fixture/CustomCreate.yaml",
    "templates/terraform/custom_create/example.go.tmpl"
  ],
  "recommended_next_step": "investigator"
}`,
		},
		{
			name: "custom update",
			resource: reportFixtureResource(
				"CustomUpdate",
				func(resource *mmapi.Resource) {
					resource.CustomCode.CustomUpdate = templatePath(
						"custom_update",
						"example.go.tmpl",
					)
				},
			),
			wantJSON: `{
  "product": "fixture",
  "resource": "CustomUpdate",
  "key": "custom-update",
  "mode": "needs-review",
  "reasons": [
    "custom-code.custom-update"
  ],
  "source_files": [
    "products/fixture/CustomUpdate.yaml",
    "templates/terraform/custom_update/example.go.tmpl"
  ],
  "recommended_next_step": "investigator"
}`,
		},
		{
			name: "custom delete",
			resource: reportFixtureResource(
				"CustomDelete",
				func(resource *mmapi.Resource) {
					resource.CustomCode.CustomDelete = templatePath(
						"custom_delete",
						"example.go.tmpl",
					)
				},
			),
			wantJSON: `{
  "product": "fixture",
  "resource": "CustomDelete",
  "key": "custom-delete",
  "mode": "needs-review",
  "reasons": [
    "custom-code.custom-delete"
  ],
  "source_files": [
    "products/fixture/CustomDelete.yaml",
    "templates/terraform/custom_delete/example.go.tmpl"
  ],
  "recommended_next_step": "investigator"
}`,
		},
		{
			name: "extra schema entry",
			resource: reportFixtureResource(
				"ExtraSchema",
				func(resource *mmapi.Resource) {
					resource.CustomCode.ExtraSchemaEntry = templatePath(
						"extra_schema_entry",
						"example.go.tmpl",
					)
				},
			),
			wantJSON: `{
  "product": "fixture",
  "resource": "ExtraSchema",
  "key": "extra-schema",
  "mode": "needs-review",
  "reasons": [
    "custom-code.extra-schema-entry"
  ],
  "source_files": [
    "products/fixture/ExtraSchema.yaml",
    "templates/terraform/extra_schema_entry/example.go.tmpl"
  ],
  "recommended_next_step": "investigator"
}`,
		},
		{
			name: "diff suppress func",
			resource: reportFixtureResource("DiffSuppress", withProperties(
				&mmapi.Type{
					Name:             "network",
					Type:             "String",
					DiffSuppressFunc: compareSelfLinkOrResourceName,
				},
			)),
			wantJSON: `{
  "product": "fixture",
  "resource": "DiffSuppress",
  "key": "diff-suppress",
  "mode": "needs-review",
  "reasons": [
    "field.network.diff-suppress-func"
  ],
  "source_files": [
    "products/fixture/DiffSuppress.yaml"
  ],
  "recommended_next_step": "investigator"
}`,
		},
		{
			name: "name from self link",
			resource: reportFixtureResource("NameFromSelfLink", withProperties(
				&mmapi.Type{
					Name: "name",
					Type: "String",
					CustomFlatten: templatePath(
						"custom_flatten",
						"name_from_self_link.tmpl",
					),
				},
			)),
			wantJSON: `{
  "product": "fixture",
  "resource": "NameFromSelfLink",
  "key": "name-from-self-link",
  "mode": "generated-with-common",
  "reasons": [
    "field.name.custom-flatten"
  ],
  "source_files": [
    "products/fixture/NameFromSelfLink.yaml",
    "templates/terraform/custom_flatten/name_from_self_link.tmpl"
  ]
}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := classifyResource(
				reportFixtureProduct(),
				tt.resource,
				KebabName(tt.resource.Name),
			)
			assertReportJSON(t, tt.wantJSON, report)
		})
	}
}

func reportFixtureProduct() *mmapi.Product {
	return &mmapi.Product{ApiName: "fixture"}
}

func templatePath(parts ...string) string {
	return "templates/terraform/" + strings.Join(parts, "/")
}

func reportFixtureResource(
	name string,
	options ...func(resource *mmapi.Resource),
) *mmapi.Resource {
	resource := &mmapi.Resource{
		Name:           name,
		SourceYamlFile: "products/fixture/" + name + ".yaml",
	}
	for _, option := range options {
		option(resource)
	}
	return resource
}

func withProperties(properties ...*mmapi.Type) func(resource *mmapi.Resource) {
	return func(resource *mmapi.Resource) {
		resource.Properties = properties
	}
}

func assertReportJSON(t *testing.T, want string, report ExceptionReport) {
	t.Helper()
	got, err := MarshalReport(report)
	require.NoError(t, err)
	assert.Equal(t, want, string(got))
}
