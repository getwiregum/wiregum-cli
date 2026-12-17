// Package merchant handles authenticated requests to the WireGum Merchant API.
package merchant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type Client struct {
	origin string
	key    string
	http   *http.Client
}

func FromEnv() (*Client, error) {
	key := strings.TrimSpace(os.Getenv("WIREGUM_MERCHANT_KEY"))
	if key == "" || strings.ContainsAny(key, " \t\r\n") {
		return nil, errors.New("set WIREGUM_MERCHANT_KEY to a Merchant API key")
	}
	origin, configured := os.LookupEnv("WIREGUM_BASE_URL")
	if !configured {
		origin = "https://wiregum.com"
	}
	origin = strings.TrimSuffix(origin, "/")
	if origin != "https://wiregum.com" && origin != "https://develop.wiregum.com" && !localOrigin(origin) {
		return nil, errors.New("WIREGUM_BASE_URL must be a WireGum HTTPS origin or a local HTTP origin")
	}
	return &Client{origin: origin, key: key, http: &http.Client{
		Timeout:       15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

func localOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "http" || origin != "http://"+u.Host {
		return false
	}
	switch u.Hostname() {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return false
}

type Response struct {
	Body   json.RawMessage
	Header http.Header
}

type APIError struct {
	Status     int
	Code       string
	Message    string
	RetryAfter int
}

func (e *APIError) Error() string {
	msg := fmt.Sprintf("HTTP %d: %s", e.Status, e.Message)
	if e.RetryAfter > 0 {
		msg += fmt.Sprintf(" Retry in %ds.", e.RetryAfter)
	}
	return msg
}

func (c *Client) get(ctx context.Context, path string, query url.Values) (*http.Response, error) {
	endpoint := url.URL{Path: "/api/v1/" + path, RawQuery: query.Encode()}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.origin+endpoint.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	req.Header.Set("Accept", "application/json")
	return c.http.Do(req)
}

func (c *Client) Get(ctx context.Context, path string, query url.Values) (*Response, error) {
	res, err := c.get(ctx, path, query)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, c.apiError(res)
	}
	const maxBody = 32 << 20
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxBody {
		return nil, errors.New("Merchant API response exceeds 32 MiB. Try a smaller page size.")
	}
	var envelope struct {
		Mode string
		Data json.RawMessage
	}
	if json.Unmarshal(body, &envelope) != nil ||
		(envelope.Mode != "test" && envelope.Mode != "live") ||
		len(envelope.Data) == 0 || (envelope.Data[0] != '{' && envelope.Data[0] != '[') {
		return nil, errors.New("invalid Merchant API response")
	}
	return &Response{Body: body, Header: res.Header}, nil
}

func (c *Client) apiError(res *http.Response) error {
	var body struct {
		Error struct{ Code, Message string }
	}
	e := &APIError{Status: res.StatusCode, Message: "Request failed."}
	if json.NewDecoder(io.LimitReader(res.Body, 8192)).Decode(&body) == nil && body.Error.Message != "" {
		e.Code = body.Error.Code
		msg := strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return -1
			}
			return r
		}, body.Error.Message)
		e.Message = strings.ReplaceAll(msg, c.key, "[redacted]")
	}
	if seconds, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && seconds > 0 {
		e.RetryAfter = seconds
	}
	return e
}
