package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestUsage(t *testing.T) {
	const snapshot = `{"minute":{"limit":30,"remaining":29,"resetAfterSeconds":45},"day":{"limit":10000,"remaining":9999,"resetAfterSeconds":3661},"waitSeconds":0}`
	for _, tc := range []struct {
		name               string
		status             int
		minute, day, retry string
		json               bool
		want, wantErr      string
	}{
		{"table", 200, "29", "9999", "", false, "Project quota (test and live keys combined) WINDOW REMAINING LIMIT RESETS IN 1 minute 29 30 45s 24 hours 9999 10000 1h1m1s", ""},
		{"json", 200, "29", "9999", "", true, snapshot, ""},
		{"restricted scope", 403, "29", "9999", "", true, snapshot, ""},
		{"last request", 200, "0", "9999", "", false, "Wait 45s before the next request.", ""},
		{"both exhausted", 429, "0", "0", "3661", true, `"waitSeconds":3661`, ""},
		{"retry after", 429, "0", "9999", "50", true, `"waitSeconds":50`, ""},
		{"missing", 403, "", "9999", "", true, "", "X-RateLimit-Minute-Remaining"},
		{"invalid", 200, "x", "9999", "", true, "", "X-RateLimit-Minute-Remaining"},
		{"inconsistent", 200, "31", "9999", "", true, "", "invalid Minute"},
		{"bad key", 401, "29", "9999", "", true, "", "HTTP 401"},
		{"server error", 500, "29", "9999", "", true, "", "HTTP 500"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != "GET" || r.RequestURI != "/api/v1/workspace" || r.Header.Get("Authorization") != "Bearer fixture-key" {
					t.Error("unexpected request")
				}
				h := w.Header()
				h.Set("X-RateLimit-Minute-Limit", "30")
				if tc.minute != "" {
					h.Set("X-RateLimit-Minute-Remaining", tc.minute)
				}
				h.Set("X-RateLimit-Minute-Reset", "45")
				h.Set("X-RateLimit-Day-Limit", "10000")
				h.Set("X-RateLimit-Day-Remaining", tc.day)
				h.Set("X-RateLimit-Day-Reset", "3661")
				if tc.retry != "" {
					h.Set("Retry-After", tc.retry)
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, `{"data":{"name":"private workspace"},"mode":"test"}`)
			}))
			defer server.Close()
			t.Setenv("WIREGUM_BASE_URL", server.URL)
			t.Setenv("WIREGUM_MERCHANT_KEY", "fixture-key")
			args := []string{"usage"}
			if tc.json {
				args = append(args, "--json")
			}
			var out, errOut bytes.Buffer
			code := run(args, &out, &errOut)
			if calls.Load() != 1 {
				t.Fatalf("expected one request, got %d", calls.Load())
			}
			if tc.wantErr != "" {
				if code != 1 || out.Len() != 0 || !strings.Contains(errOut.String(), tc.wantErr) {
					t.Fatalf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
				}
				return
			}
			got := strings.Join(strings.Fields(out.String()), " ")
			if code != 0 || errOut.Len() != 0 || !strings.Contains(got, tc.want) || strings.Contains(got, "private workspace") {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
			}
			if tc.want == snapshot && out.String() != snapshot+"\n" {
				t.Errorf("unexpected JSON output %q", out.String())
			}
		})
	}
}

func TestUsageOffline(t *testing.T) {
	t.Setenv("WIREGUM_MERCHANT_KEY", "")
	for _, tc := range []struct {
		args     string
		code     int
		out, err string
	}{
		{"usage --help", 0, usageHelp, ""},
		{"usage --json --json", 2, "", "wiregum usage --help"},
		{"usage --json", 2, "", "WIREGUM_MERCHANT_KEY"},
	} {
		var out, errOut bytes.Buffer
		code := run(strings.Fields(tc.args), &out, &errOut)
		if code != tc.code || out.String() != tc.out || !strings.Contains(errOut.String(), tc.err) {
			t.Errorf("unexpected result for %q", tc.args)
		}
	}
}
