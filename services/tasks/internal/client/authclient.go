package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrUnavailable  = errors.New("authorization service unavailable")
)

type verifyResponse struct {
	Valid   bool   `json:"valid"`
	Subject string `json:"subject"`
}

type Client struct {
	baseURL string
	timeout time.Duration
	client  *http.Client
}

func New(baseURL string, timeout time.Duration, httpClient *http.Client) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		timeout: timeout,
		client:  httpClient,
	}
}

func (c *Client) Verify(ctx context.Context, authorizationHeader, requestID string) error {
	reqCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, c.baseURL+"/v1/auth/verify", nil)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}

	if authorizationHeader != "" {
		req.Header.Set("Authorization", authorizationHeader)
	}
	if requestID != "" {
		req.Header.Set("X-Request-ID", requestID)
	}

	res, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer res.Body.Close()

	switch res.StatusCode {
	case http.StatusOK:
		var payload verifyResponse
		if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
			return fmt.Errorf("%w: invalid verify response", ErrUnavailable)
		}
		if !payload.Valid {
			return ErrUnauthorized
		}
		return nil
	case http.StatusUnauthorized:
		return ErrUnauthorized
	case http.StatusForbidden:
		return ErrForbidden
	default:
		_, _ = io.Copy(io.Discard, res.Body)
		return fmt.Errorf("%w: status %d", ErrUnavailable, res.StatusCode)
	}
}
