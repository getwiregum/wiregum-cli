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

func TestOrders(t *testing.T) {
	const record = `{"id":"ord_1","number":"WG-42","status":"PAID","currency":"eur","createdAt":"2026-12-01T10:00:00Z",
 "subtotalAmount":1200,"discountAmount":200,"shippingAmount":250,"taxAmount":0,"totalAmount":1250,"refundedAmount":5,
 "lineItems":[{"sku":"A","name":"Blue shirt","quantity":2,"totalAmount":1200}],"extra":true}`
	const detail = `{"mode":"test","data":` + record + `}`
	const list = `{"mode":"live","data":[` + record + `],"nextCursor":"ord_1"}`
	cases := []struct {
		args, path, body string
		status           int
		want             string
	}{
		{"list --status paid --limit 2 --after abc --created-after 2026-12-01 --updated-after 2026-12-03 --created-before 2026-12-02 --updated-before 2026-12-04T10:00:00+01:00",
			"orders?after=abc&created_after=2026-12-01&created_before=2026-12-02&limit=2&status=paid&updated_after=2026-12-03&updated_before=2026-12-04T10%3A00%3A00%2B01%3A00", list, 200,
			"Mode: live ID NUMBER STATUS TOTAL CREATED ord_1 WG-42 PAID EUR 12.50 2026-12-01T10:00:00Z Next page: --after ord_1"},
		{"list", "orders", `{"mode":"test","data":[],"nextCursor":null}`, 200, "Mode: test No orders found."},
		{"get ord_1", "orders/ord_1", detail, 200, "Mode: test Number WG-42 ID ord_1 Status PAID Created 2026-12-01T10:00:00Z SKU ITEM QTY TOTAL A Blue shirt 2 EUR 12.00 Subtotal EUR 12.00 Discount EUR 2.00 Shipping EUR 2.50 Tax EUR 0.00 Total EUR 12.50 Refunded EUR 0.05"},
		{"list --json --status PENDING_PAYMENT", "orders?status=PENDING_PAYMENT", list, 200, ""},
		{"get ord_1 --json", "orders/ord_1", detail, 200, ""},
		{"get missing --json", "orders/missing", `{"error":{"message":"Resource not found."}}`, 404, "Resource not found."},
		{"list --json", "orders", `{"error":{"message":"Requires orders:read."}}`, 403, "Requires orders:read."},
		{"get abc --json", "orders/abc", list, 200, "Invalid order response."},
		{"list --json", "orders", detail, 200, "Invalid order list response."},
	}
	for _, tc := range cases {
		t.Run(tc.args, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != "GET" || r.RequestURI != "/api/v1/"+tc.path || r.Header.Get("Authorization") != "Bearer fixture-key" {
					t.Errorf("unexpected request %s", r.RequestURI)
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			t.Setenv("WIREGUM_BASE_URL", server.URL)
			t.Setenv("WIREGUM_MERCHANT_KEY", "fixture-key")
			var out, errOut bytes.Buffer
			code := run(strings.Fields("orders "+tc.args), &out, &errOut)
			if calls.Load() != 1 {
				t.Fatalf("expected one request, got %d", calls.Load())
			}
			if tc.status != 200 || strings.HasPrefix(tc.want, "Invalid") {
				if code != 1 || out.Len() != 0 || !strings.Contains(errOut.String(), tc.want) {
					t.Fatalf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
				}
				return
			}
			if code != 0 || errOut.Len() != 0 {
				t.Fatalf("exit %d, stderr %q", code, errOut.String())
			}
			if tc.want == "" {
				if out.String() != tc.body+"\n" {
					t.Errorf("unexpected JSON %q", out.String())
				}
			} else if strings.Join(strings.Fields(out.String()), " ") != tc.want {
				t.Errorf("unexpected output %q", out.String())
			}
		})
	}
}

func TestOrdersUsage(t *testing.T) {
	t.Setenv("WIREGUM_MERCHANT_KEY", "")
	for _, args := range []string{"list --status active", "list --sku X", "list --created-after 2026-02-29", "list --created-before 2026-12-01 --created-after 2026-12-02", "list --updated-after 2026-12-01 --updated-before 2026-12-01", "get", "get ../", "get --json", "get abc --status paid"} {
		var out, errOut bytes.Buffer
		if code := run(strings.Fields("orders "+args), &out, &errOut); code != 2 || out.Len() != 0 || !strings.Contains(errOut.String(), "wiregum orders") {
			t.Errorf("expected usage error for %s", args)
		}
	}
	var out, errOut bytes.Buffer
	if run([]string{"orders", "get", "--help"}, &out, &errOut) != 0 || out.String() != ordersGetHelp {
		t.Error("expected offline help")
	}
}

func TestOrderCurrency(t *testing.T) {
	amount := int64(1250)
	for currency, want := range map[string]string{"jpy": "JPY 1250", "KRW": "KRW 1250", "usd": "USD 12.50"} {
		o := order{Currency: currency}
		if got := o.money(&amount); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
