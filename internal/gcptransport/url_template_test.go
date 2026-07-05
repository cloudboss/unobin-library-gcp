package gcptransport

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cloudboss/unobin-library-gcp/config"
)

func TestURLTemplateExpandsInputsAndConfig(t *testing.T) {
	project := "unobin-test"
	region := "us-central1"
	cfg := &config.Configuration{
		Project: &project,
		Region:  &region,
	}

	path, err := ExpandURLTemplate(
		"projects/{{project}}/locations/{{region}}/buckets/{{name}}",
		map[string]any{"name": "logs"},
		cfg,
	)
	require.NoError(t, err)
	assert.Equal(t, "projects/unobin-test/locations/us-central1/buckets/logs", path)
}

func TestURLTemplateReportsMissingValue(t *testing.T) {
	_, err := ExpandURLTemplate(
		"projects/{{project}}/buckets/{{name}}",
		map[string]any{"name": "logs"},
		&config.Configuration{},
	)
	require.Error(t, err)
	assert.ErrorContains(t, err, "project")
}
