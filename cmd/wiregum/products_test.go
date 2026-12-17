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

func TestProducts(t *testing.T) {
	const item = `{"publicId":"prod_1","slug":"cotton-shirt","status":"active","variants":[{"publicId":"var_1","sku":"A & B","title":"Blue"}],"extra":true}`
	const detail = `{"mode":"test","data":` + item + `}`
	const list = `{"mode":"live","data":[` + item + `],"nextCursor":"prod_1"}`
	for _, tc := range []struct {
		name      string
		args      []string
		uri, body string
		want      []string
	}{
		{"filtered", []string{"list", "--limit", "1", "--after", "abc", "--sku", "A & B", "--status", "active"}, "products?after=abc&limit=1&sku=A+%26+B&status=active", list, []string{"Mode: live", "prod_1", "cotton-shirt", "active", "Next page: --after prod_1"}},
		{"empty", []string{"list"}, "products", `{"mode":"test","data":[],"nextCursor":null}`, []string{"No products found."}},
		{"variants", []string{"get", "prod_1"}, "products/prod_1", detail, []string{"Mode: test", "cotton-shirt", "var_1", "A & B", "Blue"}},
		{"list JSON", []string{"list", "--json", "--status", "draft"}, "products?status=draft", list, nil},
		{"detail JSON", []string{"get", "prod_1", "--json"}, "products/prod_1", detail, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if r.Method != "GET" || r.RequestURI != "/api/v1/"+tc.uri || r.Header.Get("Authorization") != "Bearer fixture-key" {
					t.Errorf("unexpected request %s", r.RequestURI)
				}
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			t.Setenv("WIREGUM_BASE_URL", server.URL)
			t.Setenv("WIREGUM_MERCHANT_KEY", "fixture-key")
			var out, errOut bytes.Buffer
			code := run(append([]string{"products"}, tc.args...), &out, &errOut)
			if code != 0 || requests.Load() != 1 || errOut.Len() != 0 {
				t.Fatalf("exit %d, requests %d, stderr %q", code, requests.Load(), errOut.String())
			}
			if tc.want == nil && out.String() != tc.body+"\n" {
				t.Errorf("unexpected JSON %q", out.String())
			}
			for _, value := range tc.want {
				if !strings.Contains(out.String(), value) {
					t.Errorf("missing %q in %q", value, out.String())
				}
			}
		})
	}
}

func TestProductsUsage(t *testing.T) {
	t.Setenv("WIREGUM_MERCHANT_KEY", "")
	for _, args := range []string{"list --limit 0", "list --limit 101", "list --after ../", "list --status all", "list --sku", "list --json --json", "list --sku --json", "list --limit 1 --limit 2", "get", "get ../", "get --json", "get abc --sku x"} {
		var out, errOut bytes.Buffer
		code := run(strings.Fields("products "+args), &out, &errOut)
		if code != 2 || out.Len() != 0 || !strings.Contains(errOut.String(), "wiregum products") {
			t.Errorf("unexpected usage result for %q", args)
		}
	}
	var out, errOut bytes.Buffer
	if run([]string{"products", "list", "--help"}, &out, &errOut) != 0 || out.String() != productsListHelp {
		t.Error("expected offline help")
	}
}

func TestProductErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/products" {
			fmt.Fprint(w, `{"mode":"test","data":{}}`)
			return
		}
		w.WriteHeader(404)
		fmt.Fprint(w, `{"error":{"code":"not_found","message":"Resource not found."}}`)
	}))
	defer server.Close()
	t.Setenv("WIREGUM_BASE_URL", server.URL)
	t.Setenv("WIREGUM_MERCHANT_KEY", "fixture-key")
	for _, args := range []string{"products list --json", "products get missing --json"} {
		var out, errOut bytes.Buffer
		if run(strings.Fields(args), &out, &errOut) != 1 || out.Len() != 0 || errOut.Len() == 0 {
			t.Errorf("unexpected error output for %q", args)
		}
	}
}
