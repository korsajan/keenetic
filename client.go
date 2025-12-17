package keenetic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
)

func NewClient(baseURL string, auth Auth) *Client {
	jar, _ := cookiejar.New(&cookiejar.Options{})
	return &Client{baseURL: baseURL, client: &http.Client{Jar: jar}, auth: auth}
}

func (c *Client) Get(ctx context.Context, path string, result any) error {
	return c.Do(ctx, http.MethodGet, path, nil, result)
}

func (c *Client) Post(ctx context.Context, path string, body any) error {
	return c.Do(ctx, http.MethodPost, path, body, nil)
}

func (c *Client) PostWithResponse(ctx context.Context, path string, body, result any) error {
	return c.Do(ctx, http.MethodPost, path, body, result)
}

func (c *Client) Do(ctx context.Context, method, path string, body, result any) error {
	url := c.baseURL + path
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return fmt.Errorf("new request: %w", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return c.readErrorResponse(resp)
	}

	if err := c.checkJSONError(respBody); err != nil {
		return err
	}

	if result != nil {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

func (c *Client) checkJSONError(body []byte) error {
	var errResp struct {
		Status []Status `json:"status"`
	}

	if err := json.Unmarshal(body, &errResp); err != nil {
		return nil
	}
	if len(errResp.Status) > 0 {
		for _, s := range errResp.Status {
			if s.Status == "error" {
				return &Error{
					StatusCode: http.StatusOK,
					Statuses:   errResp.Status,
				}
			}
		}
	}
	return nil
}
