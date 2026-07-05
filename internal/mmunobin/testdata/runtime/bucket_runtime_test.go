package storage

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudboss/unobin/pkg/runtime"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cloudboss/unobin-library-gcp/config"
)

func TestGeneratedResourceCreateSendsExpectedBody(t *testing.T) {
	project := "unobin-it"
	bucketName := "stage-six-bucket"
	displayName := "Stage Six Bucket"

	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/b", r.URL.Path)
		assert.Equal(t, project, r.URL.Query().Get("project"))
		assert.Equal(t, bucketName, r.URL.Query().Get("name"))
		assert.Equal(t, "json", r.URL.Query().Get("alt"))

		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, map[string]any{"displayName": displayName}, body)

		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.NewEncoder(w).Encode(map[string]string{
			"selfLink": server.URL + "/b/" + bucketName + "?projection=full",
		}))
	}))
	defer server.Close()

	bucket := &Bucket{Project: project, Name: bucketName, DisplayName: &displayName}
	out, err := bucket.Create(context.Background(), endpointConfig(server))
	require.NoError(t, err)
	require.NotNil(t, out)
	assert.Equal(t, server.URL+"/b/"+bucketName+"?projection=full", out.SelfLink)
}

func TestGeneratedResourceReadMapsNotFound(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	bucket := &Bucket{Name: "missing-bucket"}
	out, err := bucket.Read(context.Background(), endpointConfig(server), nil)
	require.Error(t, err)
	assert.Nil(t, out)
	assert.True(t, errors.Is(err, runtime.ErrNotFound))
}

func TestGeneratedResourceUpdateUsesChangedFields(t *testing.T) {
	project := "unobin-it"
	bucketName := "stage-six-bucket"
	oldDisplayName := "Old Bucket"
	newDisplayName := "New Bucket"

	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPatch, r.Method)
		assert.Equal(t, "/b/"+bucketName, r.URL.Path)
		assert.Equal(t, "full", r.URL.Query().Get("projection"))
		assert.Equal(t, "displayName", r.URL.Query().Get("updateMask"))
		assert.Equal(t, "json", r.URL.Query().Get("alt"))

		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, map[string]any{"displayName": newDisplayName}, body)

		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.NewEncoder(w).Encode(map[string]string{
			"selfLink": server.URL + "/b/" + bucketName + "?projection=full",
		}))
	}))
	defer server.Close()

	bucket := &Bucket{Project: project, Name: bucketName, DisplayName: &newDisplayName}
	prior := runtime.Prior[Bucket, *BucketOutput]{
		Inputs: Bucket{
			Project:     project,
			Name:        bucketName,
			DisplayName: &oldDisplayName,
		},
		Outputs: &BucketOutput{
			SelfLink: server.URL + "/b/" + bucketName + "?projection=full",
		},
	}

	out, err := bucket.Update(context.Background(), endpointConfig(server), prior)
	require.NoError(t, err)
	require.NotNil(t, out)
	assert.Equal(t, server.URL+"/b/"+bucketName+"?projection=full", out.SelfLink)
}

func TestGeneratedResourceDeleteUsesPriorOutputOrIdentity(t *testing.T) {
	bucketName := "stage-six-bucket"
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		assert.Equal(t, http.MethodDelete, r.Method)
		assert.Equal(t, "/b/"+bucketName, r.URL.Path)
		assert.Equal(t, "full", r.URL.Query().Get("projection"))
		assert.Equal(t, "json", r.URL.Query().Get("alt"))
		http.NotFound(w, r)
	}))
	defer server.Close()

	bucket := &Bucket{Name: bucketName}
	err := bucket.Delete(context.Background(), endpointConfig(server), &BucketOutput{
		SelfLink: server.URL + "/b/" + bucketName + "?projection=full",
	})
	require.NoError(t, err)
	assert.True(t, called)
}

func TestGeneratedResourceReplaceFields(t *testing.T) {
	assert.Equal(t, []string{"project", "name"}, (&Bucket{}).ReplaceFields())
}

func endpointConfig(server *httptest.Server) *config.Configuration {
	endpoints := map[string]string{"storage": server.URL + "/"}
	return &config.Configuration{Endpoints: &endpoints}
}
