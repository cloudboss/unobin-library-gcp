package config

import (
	"encoding/json"

	"github.com/cloudboss/unobin/pkg/defaults"
	"github.com/cloudboss/unobin/pkg/sdk/cfg"
)

type Configuration struct {
	Project                   *string              `ub:"project"`
	BillingProject            *string              `ub:"billing-project"`
	Region                    *string              `ub:"region"`
	Zone                      *string              `ub:"zone"`
	Credentials               *Credentials         `ub:"credentials"`
	CredentialsFile           *string              `ub:"credentials-file"`
	ExternalCredentials       *ExternalCredentials `ub:"external-credentials"`
	AccessToken               *string              `ub:"access-token,sensitive"`
	ImpersonateServiceAccount *string              `ub:"impersonate-service-account"`
	ImpersonateDelegates      *[]string            `ub:"impersonate-service-account-delegates"`
	Scopes                    *[]string            `ub:"scopes"`
	Endpoints                 *map[string]string   `ub:"endpoints"`
	UserProjectOverride       *bool                `ub:"user-project-override"`
	RequestReason             *string              `ub:"request-reason"`
	RequestTimeout            *string              `ub:"request-timeout"`
}

type Credentials struct {
	Type                    string  `ub:"type"`
	ProjectID               *string `ub:"project-id"`
	PrivateKeyID            *string `ub:"private-key-id"`
	PrivateKey              *string `ub:"private-key,sensitive"`
	ClientEmail             *string `ub:"client-email"`
	ClientID                *string `ub:"client-id"`
	ClientSecret            *string `ub:"client-secret,sensitive"`
	RefreshToken            *string `ub:"refresh-token,sensitive"`
	AuthURI                 *string `ub:"auth-uri"`
	TokenURI                *string `ub:"token-uri"`
	AuthProviderX509CertURL *string `ub:"auth-provider-x509-cert-url"`
	ClientX509CertURL       *string `ub:"client-x509-cert-url"`
	UniverseDomain          *string `ub:"universe-domain"`
	QuotaProjectID          *string `ub:"quota-project-id"`
}

type ExternalCredentials struct {
	Audience            string `ub:"audience" json:"audience"`
	ServiceAccountEmail string `ub:"service-account-email" json:"service_account_email"`
	IdentityToken       string `ub:"identity-token,sensitive" json:"identity_token"`
}

type ExplicitAuthKind string

const (
	ExplicitAuthSDKDefault          ExplicitAuthKind = "sdk-default"
	ExplicitAuthExternalCredentials ExplicitAuthKind = "external-credentials"
	ExplicitAuthAccessToken         ExplicitAuthKind = "access-token"
	ExplicitAuthCredentials         ExplicitAuthKind = "credentials"
	ExplicitAuthCredentialsFile     ExplicitAuthKind = "credentials-file"
)

type ExplicitAuth struct {
	Kind                ExplicitAuthKind
	Credentials         *Credentials
	CredentialsFile     string
	ExternalCredentials *ExternalCredentials
	AccessToken         string
}

func (c Credentials) JSON() ([]byte, error) {
	values := make(map[string]any)
	if c.Type != "" {
		values["type"] = c.Type
	}
	addJSONValue(values, "project_id", c.ProjectID)
	addJSONValue(values, "private_key_id", c.PrivateKeyID)
	addJSONValue(values, "private_key", c.PrivateKey)
	addJSONValue(values, "client_email", c.ClientEmail)
	addJSONValue(values, "client_id", c.ClientID)
	addJSONValue(values, "client_secret", c.ClientSecret)
	addJSONValue(values, "refresh_token", c.RefreshToken)
	addJSONValue(values, "auth_uri", c.AuthURI)
	addJSONValue(values, "token_uri", c.TokenURI)
	addJSONValue(
		values,
		"auth_provider_x509_cert_url",
		c.AuthProviderX509CertURL,
	)
	addJSONValue(values, "client_x509_cert_url", c.ClientX509CertURL)
	addJSONValue(values, "universe_domain", c.UniverseDomain)
	addJSONValue(values, "quota_project_id", c.QuotaProjectID)
	return json.Marshal(values)
}

func addJSONValue(values map[string]any, key string, value *string) {
	if value != nil {
		values[key] = *value
	}
}

func (c *Configuration) ExplicitAuth() ExplicitAuth {
	if c == nil {
		return ExplicitAuth{Kind: ExplicitAuthSDKDefault}
	}
	if c.ExternalCredentials != nil {
		return ExplicitAuth{
			Kind:                ExplicitAuthExternalCredentials,
			ExternalCredentials: c.ExternalCredentials,
		}
	}
	if c.AccessToken != nil && *c.AccessToken != "" {
		return ExplicitAuth{
			Kind:        ExplicitAuthAccessToken,
			AccessToken: *c.AccessToken,
		}
	}
	if c.Credentials != nil {
		return ExplicitAuth{
			Kind:        ExplicitAuthCredentials,
			Credentials: c.Credentials,
		}
	}
	if c.CredentialsFile != nil && *c.CredentialsFile != "" {
		return ExplicitAuth{
			Kind:            ExplicitAuthCredentialsFile,
			CredentialsFile: *c.CredentialsFile,
		}
	}
	return ExplicitAuth{Kind: ExplicitAuthSDKDefault}
}

func (c Configuration) Defaults() []defaults.Default {
	return []defaults.Default{
		defaults.NullableValue(c.Scopes, []string{
			"https://www.googleapis.com/auth/cloud-platform",
			"https://www.googleapis.com/auth/userinfo.email",
		}),
		defaults.NullableValue(c.RequestTimeout, "120s"),
	}
}

func LibraryConfiguration() *cfg.ConfigurationType[*Configuration] {
	return &cfg.ConfigurationType[*Configuration]{
		Description: "GCP library configuration.",
		New: func() *Configuration {
			return &Configuration{}
		},
	}
}
