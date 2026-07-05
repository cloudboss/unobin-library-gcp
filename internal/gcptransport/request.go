package gcptransport

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/cloudboss/unobin/pkg/runtime"

	"github.com/cloudboss/unobin-library-gcp/config"
)

type Client struct {
	Service     string
	BaseURL     string
	HTTPClient  *http.Client
	MaxAttempts int
	RetryDelay  time.Duration
	PollDelay   time.Duration
}

func NewClient(service string, baseURL string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{
		Service:     service,
		BaseURL:     baseURL,
		HTTPClient:  httpClient,
		MaxAttempts: 3,
	}
}

func (c *Client) DoJSON(
	ctx context.Context,
	cfg *config.Configuration,
	method string,
	path string,
	body any,
	out any,
) error {
	bodyBytes, err := jsonBody(body)
	if err != nil {
		return err
	}

	attempts := max(c.MaxAttempts, 1)
	for attempt := 1; ; attempt++ {
		resp, err := c.doOnce(ctx, cfg, method, path, bodyBytes)
		if err != nil {
			return err
		}
		if retryableStatus(resp.StatusCode) && attempt < attempts {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			if err := sleepContext(ctx, c.RetryDelay); err != nil {
				return err
			}
			continue
		}
		return decodeResponse(method, path, resp, out)
	}
}

func (c *Client) doOnce(
	ctx context.Context,
	cfg *config.Configuration,
	method string,
	path string,
	body []byte,
) (*http.Response, error) {
	requestURL, err := c.requestURL(cfg, path)
	if err != nil {
		return nil, err
	}

	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, requestURL, reader)
	if err != nil {
		return nil, fmt.Errorf("create GCP request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	addConfigHeaders(req, cfg)

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("send GCP request: %w", err)
	}
	return resp, nil
}

func (c *Client) requestURL(cfg *config.Configuration, path string) (string, error) {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return withAltJSON(path)
	}

	base := c.baseURL(cfg)
	if base == "" {
		return "", fmt.Errorf("base URL is required")
	}
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	return withAltJSON(base + strings.TrimLeft(path, "/"))
}

func (c *Client) baseURL(cfg *config.Configuration) string {
	if cfg != nil && cfg.Endpoints != nil {
		if endpoint := (*cfg.Endpoints)[c.Service]; endpoint != "" {
			return endpoint
		}
	}
	return c.BaseURL
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return http.DefaultClient
}

func withAltJSON(rawURL string) (string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("parse GCP request URL: %w", err)
	}
	query := parsed.Query()
	if query.Get("alt") == "" {
		query.Set("alt", "json")
	}
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

func addConfigHeaders(req *http.Request, cfg *config.Configuration) {
	if cfg == nil {
		return
	}
	if auth := cfg.ExplicitAuth(); auth.Kind == config.ExplicitAuthAccessToken {
		req.Header.Set("Authorization", "Bearer "+auth.AccessToken)
	}
	if cfg.RequestReason != nil && *cfg.RequestReason != "" {
		req.Header.Set("X-Goog-Request-Reason", *cfg.RequestReason)
	}
	if cfg.BillingProject == nil || *cfg.BillingProject == "" {
		return
	}
	if cfg.UserProjectOverride != nil && *cfg.UserProjectOverride {
		req.Header.Set("X-Goog-User-Project", *cfg.BillingProject)
	}
}

func jsonBody(body any) ([]byte, error) {
	if body == nil {
		return nil, nil
	}
	data, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encode GCP request body: %w", err)
	}
	return data, nil
}

func decodeResponse(method string, path string, resp *http.Response, out any) error {
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		_, _ = io.Copy(io.Discard, resp.Body)
		return fmt.Errorf("GCP %s %s: %w", method, path, runtime.ErrNotFound)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("GCP %s %s failed: %s: %s", method, path, resp.Status, body)
	}
	if out == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decode GCP response: %w", err)
	}
	return nil
}

func retryableStatus(status int) bool {
	switch status {
	case http.StatusTooManyRequests,
		http.StatusInternalServerError,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

func sleepContext(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return nil
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
