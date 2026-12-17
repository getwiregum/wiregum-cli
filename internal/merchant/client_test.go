package merchant

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	t.Setenv("WIREGUM_BASE_URL", server.URL+"/")
	t.Setenv("WIREGUM_MERCHANT_KEY", "fixture-key")
	client, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestConfiguration(t *testing.T) {
	t.Setenv("WIREGUM_MERCHANT_KEY", "")
	if _, err := FromEnv(); err == nil {
		t.Fatal("accepted missing key")
	}
	t.Setenv("WIREGUM_MERCHANT_KEY", "fixture-key")
	for _, origin := range []string{"https://wiregum.com", "https://develop.wiregum.com", "http://localhost:3000", "http://[::1]:3000"} {
		t.Setenv("WIREGUM_BASE_URL", origin)
		if _, err := FromEnv(); err != nil {
			t.Errorf("%s: %v", origin, err)
		}
	}
	for _, origin := range []string{"http://wiregum.com", "https://wiregum.com.example.com", "http://localhost@evil.example", "http://localhost/path", "http://localhost?x=1", "https://wiregum.com/api/v1"} {
		t.Setenv("WIREGUM_BASE_URL", origin)
		if _, err := FromEnv(); err == nil {
			t.Errorf("accepted %q", origin)
		}
	}
}

func TestGet(t *testing.T) {
	const body = `{"mode":"test","data":[],"nextCursor":"abc"}`
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/api/v1/inventory" || r.URL.Query().Get("sku") != "A & B" {
			t.Error("unexpected request")
		}
		if r.Header.Get("Authorization") != "Bearer fixture-key" || r.Header.Get("Accept") != "application/json" {
			t.Error("unexpected headers")
		}
		w.Header().Set("X-RateLimit-Day-Remaining", "55")
		fmt.Fprint(w, body)
	})
	res, err := client.Get(context.Background(), "inventory", url.Values{"sku": {"A & B"}})
	if err != nil {
		t.Fatal(err)
	}
	if string(res.Body) != body || res.Header.Get("X-RateLimit-Day-Remaining") != "55" {
		t.Fatal("lost response data or quota headers")
	}
}

func TestErrors(t *testing.T) {
	for _, tc := range []struct {
		status     int
		body, want string
	}{
		{401, `{"error":{"code":"unauthorized","message":"Invalid fixture-key"}}`, "Invalid [redacted]"},
		{403, `{"error":{"message":"Requires workspace:read."}}`, "Requires workspace:read."},
		{429, `{"error":{"message":"Too many requests."}}`, "Retry in 42s."},
		{302, "", "Request failed."},
		{502, "<html>Bad gateway</html>", "Request failed."},
		{200, `{"mode":"test","data":null}`, "invalid Merchant API response"},
		{200, "not JSON", "invalid Merchant API response"},
	} {
		t.Run(fmt.Sprint(tc.status), func(t *testing.T) {
			var calls atomic.Int32
			client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if tc.status == 429 {
					w.Header().Set("Retry-After", "42")
				}
				if tc.status == 302 {
					w.Header().Set("Location", "/redirect")
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			})
			_, err := client.Get(context.Background(), "workspace", nil)
			if err == nil || !strings.Contains(err.Error(), tc.want) || calls.Load() != 1 {
				t.Fatalf("got %v after %d requests", err, calls.Load())
			}
			var apiErr *APIError
			if tc.status != 200 && (!errors.As(err, &apiErr) || apiErr.Status != tc.status) {
				t.Errorf("unexpected API error %v", err)
			}
		})
	}
}
