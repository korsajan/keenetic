package keenetic

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"net/http"
	"net/url"
)

type authHeaders struct {
	Realm     string
	Challenge string
}

func (c *Client) Authenticate(ctx context.Context) error {
	authHeaders, err := c.requestChallenge(ctx)
	if err != nil {
		return fmt.Errorf("request challenge: %w", err)
	}

	if err := c.submitChallengeResponse(ctx, authHeaders); err != nil {
		return fmt.Errorf("submit challenge response: %w", err)
	}

	return nil
}

func (c *Client) requestChallenge(ctx context.Context) (authHeaders, error) {
	authURL := fmt.Sprintf("%s/auth", c.baseURL)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, authURL, nil)
	if err != nil {
		return authHeaders{}, fmt.Errorf("new http request: %w", err)
	}

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return authHeaders{}, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusOK {
		return authHeaders{}, nil
	}

	if resp.StatusCode != http.StatusUnauthorized {
		return authHeaders{}, c.readErrorResponse(resp)
	}

	return parseAuthHeaders(resp)
}

func (c *Client) submitChallengeResponse(ctx context.Context, headers authHeaders) error {
	authURL := fmt.Sprintf("%s/auth", c.baseURL)

	payload := Auth{
		Login:    c.auth.Login,
		Password: c.solveChallenge(headers.Challenge, headers.Realm),
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal auth payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, authURL, bytes.NewReader(jsonData))
	if err != nil {
		return fmt.Errorf("new http request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	authResponse, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("send auth request: %w", err)
	}
	defer func() { _ = authResponse.Body.Close() }()

	if authResponse.StatusCode != http.StatusOK {
		return c.readErrorResponse(authResponse)
	}
	return nil
}

func (c *Client) readErrorResponse(resp *http.Response) error {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &Error{
			StatusCode: resp.StatusCode,
			Message:    fmt.Sprintf("read response: %v", err),
		}
	}

	return &Error{
		StatusCode: resp.StatusCode,
		Message:    string(body),
	}
}

func (c *Client) solveChallenge(challenge, realm string) string {
	md5Input := fmt.Sprintf("%s:%s:%s", c.auth.Login, realm, c.auth.Password)
	md5Hash := hashAndEncode(md5.New(), md5Input)

	sha256Input := fmt.Sprintf("%s%s", challenge, md5Hash)
	return hashAndEncode(sha256.New(), sha256Input)
}

func (c *Client) Cookies() ([]*http.Cookie, error) {
	if c.client.Jar == nil {
		return nil, fmt.Errorf("cookie jar not initialized")
	}

	u, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base URL: %w", err)
	}

	return c.client.Jar.Cookies(u), nil
}

func hashAndEncode[H hash.Hash](h H, data string) string {
	_, _ = h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

func parseAuthHeaders(resp *http.Response) (authHeaders, error) {
	headers := authHeaders{
		Realm:     resp.Header.Get("X-NDM-Realm"),
		Challenge: resp.Header.Get("X-NDM-Challenge"),
	}
	if headers.Realm == "" {
		return headers, ErrMissRealm
	}
	if headers.Challenge == "" {
		return headers, ErrMissChallenge
	}
	return headers, nil
}
