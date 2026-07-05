package mmunobin

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFieldNameConversions(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		wantUB string
		wantGo string
	}{
		{
			name:   "camel case",
			input:  "displayName",
			wantUB: "display-name",
			wantGo: "DisplayName",
		},
		{
			name:   "ip prefix",
			input:  "ipCidrRange",
			wantUB: "ip-cidr-range",
			wantGo: "IPCidrRange",
		},
		{
			name:   "kms prefix",
			input:  "kmsKeyName",
			wantUB: "kms-key-name",
			wantGo: "KMSKeyName",
		},
		{
			name:   "ordinary suffix",
			input:  "sourceContents",
			wantUB: "source-contents",
			wantGo: "SourceContents",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.wantUB, KebabName(tt.input))
			assert.Equal(t, tt.wantGo, PascalName(tt.input))
		})
	}
}

func TestResourceKeyNames(t *testing.T) {
	assert.Equal(t, "anywhere-cache", KebabName("AnywhereCache"))
}

func TestProductAlias(t *testing.T) {
	assert.Equal(t, "gcp-storage", ProductAlias("storage"))
}
