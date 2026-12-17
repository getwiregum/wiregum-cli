package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func authFixture(t *testing.T) string {
	t.Helper()
	keyring.MockInit()
	t.Cleanup(keyring.MockRestore)
	t.Setenv("WIREGUM_MERCHANT_KEY", "")
	if err := os.Unsetenv("WIREGUM_MERCHANT_KEY"); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.RequestURI != "/api/v1/workspace" {
			t.Error("unexpected request")
		}
		switch r.Header.Get("Authorization") {
		case "Bearer wg_mk_test_saved":
			fmt.Fprint(w, `{"mode":"test","data":{"id":"org_1","name":"Demo","slug":"demo","enabledLocales":["en"]}}`)
		case "Bearer wg_mk_live_scoped":
			w.WriteHeader(403)
			fmt.Fprint(w, `{"error":{"code":"forbidden","message":"Requires workspace:read."}}`)
		case "Bearer wg_mk_test_denied":
			w.WriteHeader(403)
			fmt.Fprint(w, `{"error":{"code":"forbidden","message":"Access denied."}}`)
		default:
			w.WriteHeader(401)
			fmt.Fprint(w, `{"error":{"code":"unauthorized","message":"Invalid wg_mk_test_invalid"}}`)
		}
	}))
	t.Cleanup(server.Close)
	t.Setenv("WIREGUM_BASE_URL", server.URL)
	return server.URL
}

func checkAuth(t *testing.T, args, input string, want int) (string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := auth(strings.Fields(args), strings.NewReader(input), &out, &errOut)
	if strings.Contains(out.String()+errOut.String(), "wg_mk_") {
		t.Fatal("key leaked in output")
	}
	if code != want || (code != 0 && out.Len() != 0) {
		t.Fatalf("%s: exit %d, stdout %q, stderr %q", args, code, out.String(), errOut.String())
	}
	return out.String(), errOut.String()
}

func TestLoginLifecycle(t *testing.T) {
	origin := authFixture(t)
	checkAuth(t, "whoami --json", "", 2)
	checkAuth(t, "login --stdin", "wg_mk_test_saved\n", 0)
	checkAuth(t, "login --stdin", "wg_mk_test_invalid", 1)
	checkAuth(t, "login --stdin", "wg_mk_test_denied", 1)
	out, _ := checkAuth(t, "whoami --json", "", 0)
	var id struct {
		Source, Origin, Mode string
		Workspace            struct{ ID string }
	}
	if json.Unmarshal([]byte(out), &id) != nil || id.Source != "keyring" || id.Origin != origin || id.Mode != "test" || id.Workspace.ID != "org_1" {
		t.Fatalf("unexpected identity %s", out)
	}
	var stdout, stderr bytes.Buffer
	if run([]string{"workspace"}, &stdout, &stderr) != 0 || !strings.Contains(stdout.String(), "Demo") {
		t.Fatalf("workspace: %s", stderr.String())
	}
	t.Setenv("WIREGUM_BASE_URL", "http://localhost:3000")
	checkAuth(t, "whoami", "", 2)
	checkAuth(t, "logout", "", 0)
	t.Setenv("WIREGUM_BASE_URL", origin+"/")
	checkAuth(t, "whoami", "", 0)
	checkAuth(t, "logout", "", 0)
	checkAuth(t, "logout", "", 0)
	checkAuth(t, "whoami", "", 2)
}

func TestEnvironmentAndRestrictedScope(t *testing.T) {
	authFixture(t)
	checkAuth(t, "login --stdin", "wg_mk_live_scoped", 0)
	out, _ := checkAuth(t, "whoami --json", "", 0)
	if !strings.Contains(out, `"workspace":null`) || !strings.Contains(out, `"mode":"live"`) {
		t.Fatal(out)
	}
	t.Setenv("WIREGUM_MERCHANT_KEY", "wg_mk_test_invalid")
	checkAuth(t, "whoami", "", 1)
	t.Setenv("WIREGUM_MERCHANT_KEY", "wg_mk_test_saved")
	out, _ = checkAuth(t, "whoami", "", 0)
	if !strings.Contains(out, "environment") || !strings.Contains(out, "Demo") {
		t.Fatal(out)
	}
	_, warning := checkAuth(t, "logout", "", 0)
	if !strings.Contains(warning, "WIREGUM_MERCHANT_KEY") {
		t.Error("missing environment warning")
	}
	checkAuth(t, "whoami", "", 0)
}

func TestKeyringUnavailable(t *testing.T) {
	authFixture(t)
	keyring.MockInitWithError(errors.New("wg_mk_test_secret"))
	checkAuth(t, "login --stdin", "wg_mk_test_saved", 1)
	checkAuth(t, "logout", "", 1)
	t.Setenv("WIREGUM_MERCHANT_KEY", "wg_mk_test_saved")
	checkAuth(t, "whoami", "", 0)
}

func TestAuthUsage(t *testing.T) {
	authFixture(t)
	for _, cmd := range []string{"login", "logout", "whoami"} {
		checkAuth(t, cmd+" --help", "", 0)
		checkAuth(t, cmd+" wg_mk_test_secret", "", 2)
	}
	checkAuth(t, "login", "wg_mk_test_saved", 2)
	checkAuth(t, "login --stdin", "", 2)
	checkAuth(t, "login --stdin", "two\nkeys", 2)
}
