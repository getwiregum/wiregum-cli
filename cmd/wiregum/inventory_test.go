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

func TestInventoryList(t *testing.T) {
	const body = `{"mode":"test","data":[{"publicId":"var_1","sku":"A & B","available":0,"stockOnHand":2,"stockReserved":2,"product":{"publicId":"prod_1"},"updatedAt":"2026-12-01T10:00:00Z"}],"nextCursor":"var_1"}`
	for _, jsonOutput := range []bool{false, true} {
		var calls atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			const uri = "/api/v1/inventory?after=abc&available_lte=0&limit=1&product=prod_1&sku=A+%26+B&updated_after=2026-12-01&updated_before=2026-12-02T00%3A00%3A00%2B01%3A00"
			if r.Method != "GET" || r.RequestURI != uri || r.Header.Get("Authorization") != "Bearer fixture-key" {
				t.Errorf("unexpected request %s", r.RequestURI)
			}
			fmt.Fprint(w, body)
		}))
		defer server.Close()
		t.Setenv("WIREGUM_BASE_URL", server.URL)
		t.Setenv("WIREGUM_MERCHANT_KEY", "fixture-key")
		args := []string{"inventory", "list", "--sku", "A & B", "--product", "prod_1", "--available-lte", "0", "--after", "abc", "--limit", "1",
			"--updated-after", "2026-12-01", "--updated-before", "2026-12-02T00:00:00+01:00"}
		if jsonOutput {
			args = append(args, "--json")
		}
		var out, errOut bytes.Buffer
		if code := run(args, &out, &errOut); code != 0 || errOut.Len() != 0 || calls.Load() != 1 {
			t.Fatalf("exit %d, requests %d, stderr %q", code, calls.Load(), errOut.String())
		}
		if jsonOutput {
			if out.String() != body+"\n" {
				t.Errorf("unexpected JSON %q", out.String())
			}
		} else if strings.Join(strings.Fields(out.String()), " ") != "Mode: test SKU AVAILABLE ON HAND RESERVED VARIANT ID PRODUCT ID A & B 0 2 2 var_1 prod_1 Next page: --after var_1" {
			t.Errorf("unexpected table %q", out.String())
		}
	}
}

func TestInventoryUsage(t *testing.T) {
	t.Setenv("WIREGUM_MERCHANT_KEY", "")
	for _, opts := range []string{"--status active", "--available-lte -1", "--available-lte 2147483648", "--available-lte 1.5", "--available-lte 1 --available-lte 2", "--product ../", "--updated-before 2026-02-29", "--updated-after 2026-12-01 --updated-before 2026-12-01T01:00:00+01:00"} {
		var out, errOut bytes.Buffer
		if code := run(strings.Fields("inventory list "+opts), &out, &errOut); code != 2 || out.Len() != 0 || !strings.Contains(errOut.String(), "wiregum inventory") {
			t.Errorf("expected usage error for %s", opts)
		}
	}
	var out, errOut bytes.Buffer
	if run([]string{"inventory", "list", "--help"}, &out, &errOut) != 0 || out.String() != inventoryHelp {
		t.Error("expected offline help")
	}
}

func TestInventoryEmptyAndIncomplete(t *testing.T) {
	var out bytes.Buffer
	if err := printInventory(&out, []byte(`{"mode":"live","data":[],"nextCursor":null}`), false); err != nil || out.String() != "Mode: live\nNo inventory found.\n" {
		t.Fatal("expected empty inventory")
	}
	out.Reset()
	missing := `{"mode":"test","data":[{"publicId":"v","product":{"publicId":"p"},"stockOnHand":3,"stockReserved":2}]}`
	if err := printInventory(&out, []byte(missing), true); err == nil || out.Len() != 0 {
		t.Fatal("accepted missing available quantity")
	}
}
