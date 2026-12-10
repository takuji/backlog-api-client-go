// Package backlog provides a client for the Backlog API v2.
package backlog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Config configures a Client. Host accepts a hostname or an HTTP(S) origin.
type Config struct {
	Host        string
	APIKey      string
	AccessToken string
	UserAgent   string
	Timeout     time.Duration
	HTTPClient  *http.Client
}

// Client sends requests to one Backlog space and is safe for concurrent use.
type Client struct {
	origin     string
	apiKey     string
	token      string
	userAgent  string
	httpClient *http.Client
}

// NewClient creates a Backlog client. If both credentials are set, APIKey takes precedence.
func NewClient(config Config) (*Client, error) {
	host := config.Host
	if !strings.Contains(host, "://") {
		host = "https://" + host
	}
	origin, err := url.Parse(host)
	if err != nil || (origin.Scheme != "https" && origin.Scheme != "http") ||
		origin.Hostname() == "" || origin.User != nil ||
		(origin.Path != "" && origin.Path != "/") || origin.RawQuery != "" ||
		origin.ForceQuery || strings.Contains(host, "#") {
		return nil, errors.New("backlog: host must be an HTTP(S) origin or hostname")
	}
	for _, value := range []string{config.APIKey, config.AccessToken, config.UserAgent} {
		if strings.ContainsFunc(value, func(r rune) bool { return r < 32 || r == 127 }) {
			return nil, errors.New("backlog: credentials and user agent cannot contain control characters")
		}
	}
	client := &http.Client{}
	if config.HTTPClient != nil {
		*client = *config.HTTPClient
	}
	if config.Timeout != 0 {
		client.Timeout = config.Timeout
	}
	// The API key is a custom header, so net/http's default redirect policy
	// does not treat it as a credential.
	checkRedirect := client.CheckRedirect
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if checkRedirect != nil {
			if err := checkRedirect(req, via); err != nil {
				return err
			}
		} else if len(via) >= 10 {
			return errors.New("backlog: stopped after 10 redirects")
		}
		if req.URL.Scheme != origin.Scheme || !strings.EqualFold(req.URL.Host, origin.Host) {
			if req.Body != nil {
				return http.ErrUseLastResponse
			}
			req.Header.Del("Backlog-API-Key")
			req.Header.Del("Authorization")
		}
		return nil
	}
	return &Client{
		origin: origin.Scheme + "://" + origin.Host, apiKey: config.APIKey,
		token: config.AccessToken, userAgent: config.UserAgent, httpClient: client,
	}, nil
}

// WebAppBaseURL returns the space origin.
func (c *Client) WebAppBaseURL() string { return c.origin }

// RESTBaseURL returns the base URL for API v2 requests.
func (c *Client) RESTBaseURL() string { return c.origin + "/api/v2" }

// ErrorMessage is an entry in a Backlog API error response.
type ErrorMessage struct {
	Message   string `json:"message"`
	Code      int64  `json:"code"`
	ErrorInfo string `json:"errorInfo"`
	MoreInfo  string `json:"moreInfo"`
}

// APIError represents an unsuccessful HTTP response.
type APIError struct {
	StatusCode int
	Status     string
	URL        string
	Header     http.Header
	Errors     []ErrorMessage
	Body       []byte
}

func (e *APIError) Error() string {
	if len(e.Errors) > 0 {
		return fmt.Sprintf("backlog: %s: %s", e.Status, e.Errors[0].Message)
	}
	return "backlog: " + e.Status
}

// Do sends an API v2 request to an escaped path relative to RESTBaseURL.
// GET parameters go in the query string. Other methods send a form body.
// The caller must close the body of a successful response.
func (c *Client) Do(ctx context.Context, method, path string, params Params) (*http.Response, error) {
	parsed, err := url.Parse(path)
	if err != nil || parsed.IsAbs() || parsed.Host != "" || strings.HasPrefix(path, "/") ||
		strings.ContainsAny(path, "?#") {
		return nil, errors.New("backlog: expected a relative API path")
	}
	for segment := range strings.SplitSeq(path, "/") {
		decoded, err := url.PathUnescape(segment)
		if err != nil || decoded == "." || decoded == ".." {
			return nil, errors.New("backlog: invalid API path segment")
		}
	}
	return c.request(ctx, method, requestPath{value: path}, params, nil)
}

func (c *Client) request(ctx context.Context, method string, path requestPath, params any, upload *Upload) (*http.Response, error) {
	if path.err != nil {
		return nil, path.err
	}
	endpoint := c.RESTBaseURL() + "/" + path.value
	var body io.Reader
	var contentType string
	if upload != nil {
		body, contentType = upload.Body, upload.ContentType
	} else {
		form, err := encodeForm(params)
		if err != nil {
			return nil, err
		}
		if method == http.MethodGet {
			if query := form.Encode(); query != "" {
				endpoint += "?" + query
			}
		} else {
			body = strings.NewReader(form.Encode())
			contentType = "application/x-www-form-urlencoded"
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, err
	}
	switch {
	case c.apiKey != "":
		req.Header.Set("Backlog-API-Key", c.apiKey)
	case c.token != "":
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return resp, nil
	}
	defer resp.Body.Close()
	apiErr := &APIError{
		StatusCode: resp.StatusCode, Status: resp.Status, URL: responseURL(resp),
		Header: resp.Header.Clone(),
	}
	apiErr.Body, _ = io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var payload struct {
		Errors []ErrorMessage `json:"errors"`
	}
	if json.Unmarshal(apiErr.Body, &payload) == nil {
		apiErr.Errors = payload.Errors
	}
	return nil, apiErr
}

func responseURL(resp *http.Response) string {
	if resp.Request != nil && resp.Request.URL != nil {
		return resp.Request.URL.String()
	}
	return ""
}

func requestJSON[T any](ctx context.Context, c *Client, method string, path requestPath, params any) (T, error) {
	resp, err := c.request(ctx, method, path, params, nil)
	return decodeJSON[T](resp, err)
}

func decodeJSON[T any](resp *http.Response, err error) (T, error) {
	var result T
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNoContent || resp.ContentLength == 0 {
		return result, nil
	}
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return result, fmt.Errorf("backlog: decode response: %w", err)
	}
	return result, nil
}

func requestEmpty(ctx context.Context, c *Client, method string, path requestPath, params any) error {
	resp, err := c.request(ctx, method, path, params, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, err = io.Copy(io.Discard, resp.Body)
	return err
}
