package gcptransport

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/cloudboss/unobin/pkg/runtime"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cloudboss/unobin-library-gcp/config"
)

func TestRequestAddsJSONAltAndUserProjectHeader(t *testing.T) {
	billingProject := "billing-project"
	useBillingProject := true
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "json", r.URL.Query().Get("alt"))
		assert.Equal(t, billingProject, r.Header.Get("X-Goog-User-Project"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	client := NewClient("storage", server.URL+"/", server.Client())
	cfg := &config.Configuration{
		BillingProject:      &billingProject,
		UserProjectOverride: &useBillingProject,
	}
	var got struct {
		OK bool `json:"ok"`
	}

	err := client.DoJSON(context.Background(), cfg, http.MethodGet, "b/example", nil, &got)
	require.NoError(t, err)
	assert.True(t, got.OK)
}

func TestRequestAccessTokenHonorsExplicitAuthPrecedence(t *testing.T) {
	accessToken := "access-token"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Empty(t, r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	client := NewClient("storage", server.URL+"/", server.Client())
	cfg := &config.Configuration{
		ExternalCredentials: &config.ExternalCredentials{
			Audience:            "audience",
			ServiceAccountEmail: "svc@unobin-test.iam.gserviceaccount.com",
			IdentityToken:       "identity-token",
		},
		AccessToken: &accessToken,
	}
	var got struct {
		OK bool `json:"ok"`
	}

	err := client.DoJSON(context.Background(), cfg, http.MethodGet, "b/example", nil, &got)
	require.NoError(t, err)
	assert.True(t, got.OK)
}

func TestRequestUsesExplicitAccessToken(t *testing.T) {
	accessToken := "access-token"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer "+accessToken, r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	client := NewClient("storage", server.URL+"/", server.Client())
	cfg := &config.Configuration{AccessToken: &accessToken}
	var got struct {
		OK bool `json:"ok"`
	}

	err := client.DoJSON(context.Background(), cfg, http.MethodGet, "b/example", nil, &got)
	require.NoError(t, err)
	assert.True(t, got.OK)
}

func TestRequestMaps404ToNotFound(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	client := NewClient("storage", server.URL+"/", server.Client())
	err := client.DoJSON(
		context.Background(),
		&config.Configuration{},
		http.MethodGet,
		"b/missing",
		nil,
		nil,
	)
	require.Error(t, err)
	assert.True(t, errors.Is(err, runtime.ErrNotFound))
}

func TestRetryPredicateRetriesThenSucceeds(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) == 1 {
			http.Error(w, "retry", http.StatusTooManyRequests)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	client := NewClient("storage", server.URL+"/", server.Client())
	var got struct {
		OK bool `json:"ok"`
	}
	err := client.DoJSON(
		context.Background(),
		&config.Configuration{},
		http.MethodGet,
		"b/retry",
		nil,
		&got,
	)
	require.NoError(t, err)
	assert.True(t, got.OK)
	assert.Equal(t, int32(2), requests.Load())
}
