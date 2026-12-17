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

func TestWorkspace(t *testing.T) {
	const body = `{"mode":"test","data":{"id":"org_1","name":"Demo\nShop","slug":"demo-shop","currency":"eur","defaultLocale":"it","enabledLocales":["it","en"]},"extra":true}`
	for _, tc := range []struct {
		name      string
		args      []string
		status    int
		response  string
		wantError string
	}{
		{"readable", nil, 200, body, ""},
		{"json", []string{"--json"}, 200, body, ""},
		{"scope", []string{"--json"}, 403, `{"error":{"code":"forbidden","message":"Requires workspace:read."}}`, "Requires workspace:read."},
		{"invalid", nil, 200, `{"mode":"live","data":[]}`, "Invalid workspace response."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if r.Method != "GET" || r.RequestURI != "/api/v1/workspace" || r.Header.Get("Authorization") != "Bearer fixture-key" {
					t.Error("unexpected workspace request")
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.response)
			}))
			defer server.Close()
			t.Setenv("WIREGUM_BASE_URL", server.URL)
			t.Setenv("WIREGUM_MERCHANT_KEY", "fixture-key")
			var out, errOut bytes.Buffer
			code := run(append([]string{"workspace"}, tc.args...), &out, &errOut)
			if requests.Load() != 1 {
				t.Fatalf("expected one request, got %d", requests.Load())
			}
			if tc.wantError != "" {
				if code != 1 || out.Len() != 0 || !strings.Contains(errOut.String(), tc.wantError) {
					t.Fatalf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
				}
				return
			}
			if code != 0 || errOut.Len() != 0 {
				t.Fatalf("exit %d, stderr %q", code, errOut.String())
			}
			if tc.name == "json" {
				if out.String() != body+"\n" {
					t.Fatalf("unexpected JSON output %q", out.String())
				}
				return
			}
			for _, value := range []string{"Demo Shop", "test", "org_1", "demo-shop", "EUR", "Default locale   it", "it, en"} {
				if !strings.Contains(out.String(), value) {
					t.Errorf("missing %q in %q", value, out.String())
				}
			}
		})
	}
}

func TestWorkspaceOffline(t *testing.T) {
	t.Setenv("WIREGUM_MERCHANT_KEY", "")
	for _, flag := range []string{"-h", "--help", "--unknown", "--json"} {
		var out, errOut bytes.Buffer
		code := run([]string{"workspace", flag}, &out, &errOut)
		switch flag {
		case "-h", "--help":
			if code != 0 || out.String() != workspaceHelp || errOut.Len() != 0 {
				t.Error("expected offline help")
			}
		case "--unknown":
			if code != 2 || out.Len() != 0 || !strings.Contains(errOut.String(), "wiregum workspace --help") {
				t.Error("expected usage error")
			}
		case "--json":
			if code != 2 || out.Len() != 0 || !strings.Contains(errOut.String(), "WIREGUM_MERCHANT_KEY") {
				t.Error("expected configuration error")
			}
		}
	}
}
