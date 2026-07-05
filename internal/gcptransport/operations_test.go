package gcptransport

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cloudboss/unobin-library-gcp/config"
)

func TestOperationWaitPollsUntilDone(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if requests.Add(1) == 1 {
			_, _ = w.Write([]byte(`{"done":false}`))
			return
		}
		_, _ = w.Write([]byte(`{"done":true,"response":{"name":"logs"}}`))
	}))
	defer server.Close()

	client := NewClient("storage", server.URL+"/", server.Client())
	var got struct {
		Name string `json:"name"`
	}
	err := client.WaitOperation(
		context.Background(),
		&config.Configuration{},
		"operations/create-bucket",
		&got,
	)
	require.NoError(t, err)
	assert.Equal(t, "logs", got.Name)
	assert.Equal(t, int32(2), requests.Load())
}

func TestOperationWaitReturnsErrorPayload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"done":true,"error":{"code":7,"message":"denied"}}`))
	}))
	defer server.Close()

	client := NewClient("storage", server.URL+"/", server.Client())
	err := client.WaitOperation(
		context.Background(),
		&config.Configuration{},
		"operations/failing",
		nil,
	)
	require.Error(t, err)
	assert.ErrorContains(t, err, "denied")
	assert.ErrorContains(t, err, "7")
}
