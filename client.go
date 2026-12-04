package avassasdk

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Config holds the configuration for creating a new Client.
type Config struct {
	BaseURL     string
	Token       string
	Profile     string
	ProfilePath string
	Timeout     time.Duration
	// UserAgent is sent with every request. Defaults to DefaultUserAgent.
	UserAgent string
}

// DefaultUserAgent is used when Config.UserAgent is empty.
const DefaultUserAgent = "avassa-go-sdk"

// RequestOptions controls optional behaviour per request.
type RequestOptions struct {
	AllowNotFound bool
	IfMatch       string
}

// Result is returned by Do.
type Result struct {
	StatusCode int
	ETag       string
	Body       []byte
	NotFound   bool
}

// RequestExecutor is the interface implemented by Client and any test doubles.
type RequestExecutor interface {
	Do(ctx context.Context, method, path string, payload []byte, opts RequestOptions) (*Result, error)
}

// RequestError wraps transport-level errors (connection refused, timeout, etc.).
type RequestError struct {
	Cause error
}

func (e *RequestError) Error() string {
	return fmt.Sprintf("request error: %v", e.Cause)
}

func (e *RequestError) Unwrap() error { return e.Cause }

// APIError represents a non-2xx HTTP response from the Avassa API.
type APIError struct {
	StatusCode int
	Message    string
	Method     string
	Endpoint   string
}

func (e *APIError) Error() string {
	if e.Method != "" && e.Endpoint != "" {
		if e.Message != "" {
			return fmt.Sprintf("API error %d on %s %s: %s", e.StatusCode, e.Method, e.Endpoint, e.Message)
		}
		return fmt.Sprintf("API error %d on %s %s", e.StatusCode, e.Method, e.Endpoint)
	}
	if e.Message != "" {
		return fmt.Sprintf("API error %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("API error %d", e.StatusCode)
}

// Client is the HTTP client for the Avassa API.
type Client struct {
	baseURL    string
	token      string
	userAgent  string
	httpClient *http.Client
}

// NewClient constructs a Client from the provided Config.
func NewClient(cfg Config) (*Client, error) {
	baseURL, token, err := ResolveCredentials(cfg.Profile, cfg.ProfilePath, cfg.BaseURL, cfg.Token)
	if err != nil {
		return nil, err
	}

	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	userAgent := cfg.UserAgent
	if userAgent == "" {
		userAgent = DefaultUserAgent
	}

	return &Client{
		baseURL:   strings.TrimRight(baseURL, "/"),
		token:     token,
		userAgent: userAgent,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}, nil
}

// Do executes an HTTP request against the Avassa API.
func (c *Client) Do(ctx context.Context, method, path string, payload []byte, opts RequestOptions) (*Result, error) {
	url := c.baseURL + path

	var bodyReader io.Reader
	if len(payload) > 0 {
		bodyReader = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, &RequestError{Cause: err}
	}

	req.Header.Set("User-Agent", c.userAgent)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if len(payload) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	if opts.IfMatch != "" {
		req.Header.Set("If-Match", opts.IfMatch)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, &RequestError{Cause: err}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &RequestError{Cause: err}
	}

	if resp.StatusCode == http.StatusNotFound && opts.AllowNotFound {
		return &Result{
			StatusCode: resp.StatusCode,
			ETag:       resp.Header.Get("ETag"),
			Body:       body,
			NotFound:   true,
		}, nil
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := extractErrorMessage(body)
		return nil, &APIError{StatusCode: resp.StatusCode, Message: msg, Method: method, Endpoint: path}
	}

	return &Result{
		StatusCode: resp.StatusCode,
		ETag:       resp.Header.Get("ETag"),
		Body:       body,
	}, nil
}

func extractErrorMessage(body []byte) string {
	if len(body) == 0 {
		return ""
	}
	var v struct {
		Message string `json:"message"`
		Error   string `json:"error"`
		Errors  []struct {
			Message string `json:"error-message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body, &v); err == nil {
		if v.Message != "" {
			return v.Message
		}
		if v.Error != "" {
			return v.Error
		}
		if len(v.Errors) > 0 {
			msgs := make([]string, 0, len(v.Errors))
			for _, e := range v.Errors {
				if e.Message != "" {
					msgs = append(msgs, e.Message)
				}
			}
			if len(msgs) > 0 {
				return strings.Join(msgs, "; ")
			}
		}
	}
	return string(body)
}
