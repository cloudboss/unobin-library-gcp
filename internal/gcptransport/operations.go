package gcptransport

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/cloudboss/unobin-library-gcp/config"
)

type operationResponse struct {
	Done     bool             `json:"done"`
	Response *json.RawMessage `json:"response"`
	Error    *operationError  `json:"error"`
}

type operationError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (c *Client) WaitOperation(
	ctx context.Context,
	cfg *config.Configuration,
	path string,
	out any,
) error {
	for {
		var op operationResponse
		if err := c.DoJSON(ctx, cfg, http.MethodGet, path, nil, &op); err != nil {
			return err
		}
		if !op.Done {
			if err := sleepContext(ctx, c.PollDelay); err != nil {
				return err
			}
			continue
		}
		if op.Error != nil {
			return op.Error.err()
		}
		if out != nil && op.Response != nil {
			if err := json.Unmarshal(*op.Response, out); err != nil {
				return fmt.Errorf("decode GCP operation response: %w", err)
			}
		}
		return nil
	}
}

func (e operationError) err() error {
	if e.Message == "" {
		return fmt.Errorf("GCP operation failed with code %d", e.Code)
	}
	return fmt.Errorf("GCP operation failed with code %d: %s", e.Code, e.Message)
}
