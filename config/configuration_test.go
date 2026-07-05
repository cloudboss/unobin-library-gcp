package config

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigurationUsesTypedCredentials(t *testing.T) {
	_, found := reflect.TypeFor[Configuration]().FieldByName("CredentialsJSON")
	assert.False(t, found)

	field, found := reflect.TypeFor[Configuration]().FieldByName("Credentials")
	require.True(t, found)
	assert.Equal(t, "*config.Credentials", field.Type.String())
	assert.Equal(t, `ub:"credentials"`, string(field.Tag))
}

func TestCredentialsJSON(t *testing.T) {
	projectID := "unobin-test"
	privateKey := "private-key"
	clientEmail := "svc@unobin-test.iam.gserviceaccount.com"
	credentials := Credentials{
		Type:        "service_account",
		ProjectID:   &projectID,
		PrivateKey:  &privateKey,
		ClientEmail: &clientEmail,
	}

	data, err := credentials.JSON()
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"type":"service_account",
		"project_id":"unobin-test",
		"private_key":"private-key",
		"client_email":"svc@unobin-test.iam.gserviceaccount.com"
	}`, string(data))

	var decoded map[string]any
	require.NoError(t, json.Unmarshal(data, &decoded))
	assert.NotContains(t, decoded, "client_id")
}

func TestExplicitAuthPrecedence(t *testing.T) {
	accessToken := "config-access-token"
	credentialType := "service_account"
	credentialsFile := "credentials.json"
	external := &ExternalCredentials{
		Audience:            "audience",
		ServiceAccountEmail: "svc@unobin-test.iam.gserviceaccount.com",
		IdentityToken:       "identity-token",
	}
	credentials := &Credentials{Type: credentialType}

	tests := []struct {
		name string
		cfg  Configuration
		want ExplicitAuthKind
	}{
		{
			name: "external credentials first",
			cfg: Configuration{
				ExternalCredentials: external,
				AccessToken:         &accessToken,
				Credentials:         credentials,
				CredentialsFile:     &credentialsFile,
			},
			want: ExplicitAuthExternalCredentials,
		},
		{
			name: "access token before credentials",
			cfg: Configuration{
				AccessToken:     &accessToken,
				Credentials:     credentials,
				CredentialsFile: &credentialsFile,
			},
			want: ExplicitAuthAccessToken,
		},
		{
			name: "credentials before credentials file",
			cfg: Configuration{
				Credentials:     credentials,
				CredentialsFile: &credentialsFile,
			},
			want: ExplicitAuthCredentials,
		},
		{
			name: "credentials file before SDK default",
			cfg:  Configuration{CredentialsFile: &credentialsFile},
			want: ExplicitAuthCredentialsFile,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth := tt.cfg.ExplicitAuth()
			assert.Equal(t, tt.want, auth.Kind)
		})
	}
}

func TestExplicitAuthLeavesEnvironmentToSDKWhenUnset(t *testing.T) {
	t.Setenv("GOOGLE_CREDENTIALS", `{"type":"service_account"}`)
	t.Setenv("GOOGLE_OAUTH_ACCESS_TOKEN", "env-token")

	auth := (&Configuration{}).ExplicitAuth()
	assert.Equal(t, ExplicitAuthSDKDefault, auth.Kind)
}
