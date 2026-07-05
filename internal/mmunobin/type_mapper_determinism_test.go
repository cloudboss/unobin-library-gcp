package mmunobin

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStructDeclarationsDeterministic(t *testing.T) {
	first := renderIndexStructDeclarations(t)
	second := renderIndexStructDeclarations(t)

	assert.Equal(t, first, second)

	want := "type Index struct {\n" +
		"\tRegion      *string       `ub:\"region\"`\n" +
		"\tDisplayName string        `ub:\"display-name\"`\n" +
		"\tMetadata    IndexMetadata `ub:\"metadata\"`\n" +
		"}\n\n" +
		"type IndexMetadata struct {\n" +
		"\tContentsDeltaURI    *string             `ub:\"contents-delta-uri\"`\n" +
		"\tIsCompleteOverwrite bool                `ub:\"is-complete-overwrite\"`\n" +
		"\tConfig              IndexMetadataConfig `ub:\"config\"`\n" +
		"}\n\n" +
		"type IndexMetadataConfig struct {\n" +
		"\tDimensions int64 `ub:\"dimensions\"`\n" +
		"}\n"
	assert.Equal(t, want, string(first))
}

func renderIndexStructDeclarations(t *testing.T) []byte {
	t.Helper()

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
	declarations := BuildStructDeclarations(index)
	rendered, err := RenderStructDeclarations(declarations)
	require.NoError(t, err)
	return rendered
}
