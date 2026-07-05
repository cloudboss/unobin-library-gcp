package mmunobin

import (
	"path/filepath"
	"testing"

	mmapi "github.com/GoogleCloudPlatform/magic-modules/mmv1/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadFixtureProducts(t *testing.T) {
	products, err := LoadProducts(LoadOptions{
		MMRoot:   fixtureRoot(),
		Version:  "ga",
		Products: []string{"storage", "pubsub"},
	})
	require.NoError(t, err)
	require.Len(t, products, 2)

	storage := requireAPIProduct(t, products, "Storage")
	assert.Equal(t, "storage", storage.ApiName)
	require.NotNil(t, storage.Version)
	assert.Equal(t, "ga", storage.Version.Name)
	assert.Equal(t, "https://storage.googleapis.com/storage/v1/", storage.Version.BaseUrl)

	bucket := requireAPIResource(t, storage, "Bucket")
	assert.Equal(t, "Bucket", bucket.ApiName)
	assert.Equal(t, "POST", bucket.CreateVerb)
	assert.Equal(t, "GET", bucket.ReadVerb)
	assert.Equal(t, "PATCH", bucket.UpdateVerb)
	assert.Equal(t, "DELETE", bucket.DeleteVerb)
	assert.Equal(t, "b/{{name}}?projection=full", bucket.SelfLinkUri())

	pubsub := requireAPIProduct(t, products, "Pubsub")
	assert.Equal(t, "pubsub", pubsub.ApiName)
	require.NotNil(t, pubsub.Version)
	assert.Equal(t, "https://pubsub.googleapis.com/v1/", pubsub.Version.BaseUrl)

	topic := requireAPIResource(t, pubsub, "Topic")
	assert.Equal(t, "projects/{{project}}/topics/{{name}}", topic.SelfLinkUri())
	assert.Equal(t, "topics", topic.CollectionUrlKey)
	assert.Equal(t, "PUT", topic.CreateVerb)
	assert.Equal(t, "PATCH", topic.UpdateVerb)
}

func TestBuildIRForStorageBucket(t *testing.T) {
	loaded, err := LoadProducts(LoadOptions{
		MMRoot:   fixtureRoot(),
		Version:  "ga",
		Products: []string{"storage"},
	})
	require.NoError(t, err)

	products, err := BuildIR(loaded)
	require.NoError(t, err)
	require.Len(t, products, 1)

	storage := products[0]
	assert.Equal(t, "Storage", storage.Name)
	assert.Equal(t, "storage", storage.APIName)
	assert.Equal(t, "storage", storage.ServiceSlug)
	assert.Equal(t, "gcp-storage", storage.Alias)
	require.Len(t, storage.Resources, 1)

	bucket := storage.Resources[0]
	assert.Equal(t, "Bucket", bucket.Name)
	assert.Equal(t, "bucket", bucket.Key)
	assert.Equal(t, "Bucket", bucket.GoName)
	assert.Equal(t, "BucketOutput", bucket.OutputGoName)
	assert.Equal(t, URLs{
		Create: "b?project={{project}}&name={{name}}",
		Read:   "b/{{name}}?projection=full",
		Update: "b/{{name}}?projection=full",
		Delete: "b/{{name}}?projection=full",
	}, bucket.URLs)
	assert.Equal(t, Verbs{
		Create: "POST",
		Read:   "GET",
		Update: "PATCH",
		Delete: "DELETE",
	}, bucket.Verbs)
	assert.True(t, bucket.UpdateMask)
	assert.Nil(t, bucket.Async)
	assert.Equal(t, ReportModeNeedsReview, bucket.Report.Mode)
	assert.Equal(t, []string{"resource.exclude-resource"}, bucket.Report.Reasons)
}

func TestClassifyUnsupportedCustomCode(t *testing.T) {
	loaded, err := LoadProducts(LoadOptions{
		MMRoot:   fixtureRoot(),
		Version:  "ga",
		Products: []string{"vertexai"},
	})
	require.NoError(t, err)

	products, err := BuildIR(loaded)
	require.NoError(t, err)
	vertexai := requireIRProduct(t, products, "vertexai")
	index := requireIRResource(t, vertexai, "index")

	assert.Equal(t, ReportModeNeedsReview, index.Report.Mode)
	assert.Equal(t, []string{
		"custom-code.custom-update",
		"field.metadata.contents-delta-uri.custom-flatten",
		"field.metadata.is-complete-overwrite.custom-flatten",
	}, index.Report.Reasons)
	assert.Equal(t, []string{
		"products/vertexai/Index.yaml",
		"templates/terraform/custom_flatten/vertex_ai_index_ignore_contents_delta_uri.go.tmpl",
		"templates/terraform/custom_flatten/vertex_ai_index_ignore_is_complete_overwrite.go.tmpl",
		"templates/terraform/custom_update/vertex_ai_index.go.tmpl",
	}, index.Report.SourceFiles)
	assert.Equal(t, "investigator", index.Report.RecommendedNextStep)
}

func TestIRDeterministic(t *testing.T) {
	first := buildFixtureReports(t)
	second := buildFixtureReports(t)
	assert.Equal(t, first, second)
}

func fixtureRoot() string {
	return filepath.Join("testdata", "mmv1")
}

func buildFixtureReports(t *testing.T) []byte {
	t.Helper()
	loaded, err := LoadProducts(LoadOptions{
		MMRoot:   fixtureRoot(),
		Version:  "ga",
		Products: []string{"storage", "pubsub", "vertexai"},
	})
	require.NoError(t, err)
	products, err := BuildIR(loaded)
	require.NoError(t, err)
	reports, err := MarshalReports(products)
	require.NoError(t, err)
	return reports
}

func requireAPIProduct(t *testing.T, products []*mmapi.Product, name string) *mmapi.Product {
	t.Helper()
	for _, product := range products {
		if product.Name == name {
			return product
		}
	}
	require.Failf(t, "missing product", "name %q", name)
	return nil
}

func requireAPIResource(t *testing.T, product *mmapi.Product, name string) *mmapi.Resource {
	t.Helper()
	for _, resource := range product.Objects {
		if resource.Name == name {
			return resource
		}
	}
	require.Failf(t, "missing resource", "name %q", name)
	return nil
}

func requireIRProduct(t *testing.T, products []Product, serviceSlug string) Product {
	t.Helper()
	for _, product := range products {
		if product.ServiceSlug == serviceSlug {
			return product
		}
	}
	require.Failf(t, "missing product", "service slug %q", serviceSlug)
	return Product{}
}

func requireIRResource(t *testing.T, product Product, key string) Resource {
	t.Helper()
	for _, resource := range product.Resources {
		if resource.Key == key {
			return resource
		}
	}
	require.Failf(t, "missing resource", "key %q", key)
	return Resource{}
}
