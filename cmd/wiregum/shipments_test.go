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

func TestShipments(t *testing.T) {
	const body = `{"mode":"test","data":[{"id":"sh_1","orderId":"ord_1","status":"IN_TRANSIT","carrier":"DHL","trackingNumber":"001234","events":[{"status":"LABEL_CREATED"}]}],"nextCursor":"sh_1"}`
	cases := []struct {
		args, path, body string
		status           int
		want             string
		wantErr          string
	}{
		{"--order ord_1 --status in_transit --after abc --limit 1 --created-after 2026-12-01 --created-before 2026-12-02 --updated-after 2026-12-03 --updated-before 2026-12-04",
			"?after=abc&created_after=2026-12-01&created_before=2026-12-02&limit=1&order=ord_1&status=in_transit&updated_after=2026-12-03&updated_before=2026-12-04",
			body, 200, "Mode: test ID ORDER ID STATUS CARRIER TRACKING NUMBER sh_1 ord_1 IN_TRANSIT DHL 001234 Next page: --after sh_1", ""},
		{"--status IN_TRANSIT --json", "?status=IN_TRANSIT", body, 200, body + "\n", ""},
		{"", "", `{"mode":"live","data":[],"nextCursor":null}`, 200, "Mode: live No shipments found.", ""},
		{"--order ord_2", "?order=ord_2", `{"mode":"test","data":[{"id":"sh_2","orderId":"ord_2","status":"DRAFT","carrier":null,"trackingNumber":null}]}`, 200,
			"Mode: test ID ORDER ID STATUS CARRIER TRACKING NUMBER sh_2 ord_2 DRAFT - -", ""},
		{"--json", "", `{"error":{"message":"Requires shipments:read."}}`, 403, "", "Requires shipments:read."},
		{"--json", "", `{"mode":"test","data":[{"id":"sh_1","status":"DRAFT"}]}`, 200, "", "Invalid shipment response."},
	}
	for _, tc := range cases {
		t.Run(tc.args, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != "GET" || r.RequestURI != "/api/v1/shipments"+tc.path || r.Header.Get("Authorization") != "Bearer fixture-key" {
					t.Errorf("unexpected request %s", r.RequestURI)
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			t.Setenv("WIREGUM_BASE_URL", server.URL)
			t.Setenv("WIREGUM_MERCHANT_KEY", "fixture-key")
			var out, errOut bytes.Buffer
			code := run(strings.Fields("shipments list "+tc.args), &out, &errOut)
			if calls.Load() != 1 {
				t.Fatalf("expected one request, got %d", calls.Load())
			}
			if tc.wantErr != "" {
				if code != 1 || out.Len() != 0 || !strings.Contains(errOut.String(), tc.wantErr) {
					t.Fatalf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
				}
				return
			}
			got := out.String()
			if !strings.Contains(tc.args, "--json") {
				got = strings.Join(strings.Fields(got), " ")
			}
			if code != 0 || errOut.Len() != 0 || got != tc.want {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
			}
		})
	}
}

func TestShipmentsUsage(t *testing.T) {
	t.Setenv("WIREGUM_MERCHANT_KEY", "")
	for _, args := range []string{"get sh_1", "list --order ../", "list --status shipped", "list --sku X", "list --order a --order b", "list --limit 101", "list --updated-after 2026-12-02 --updated-before 2026-12-01"} {
		var out, errOut bytes.Buffer
		if code := run(strings.Fields("shipments "+args), &out, &errOut); code != 2 || out.Len() != 0 || !strings.Contains(errOut.String(), "wiregum shipments") {
			t.Errorf("expected usage error for %s", args)
		}
	}
	for _, args := range []string{"shipments", "shipments -h", "shipments list --help"} {
		var out, errOut bytes.Buffer
		if run(strings.Fields(args), &out, &errOut) != 0 || out.String() != shipmentsHelp || errOut.Len() != 0 {
			t.Errorf("expected offline help for %s", args)
		}
	}
}
