package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestTableLayout(t *testing.T) {
	headers := []string{"ID", "STATUS", "TRACKING NUMBER"}
	rows := [][]string{{"one", "DELIVERED", "001234567890123456789"}, {"two", "FAILED", "-"}}
	var wide, narrow, plain bytes.Buffer
	display{width: 100, color: true}.table(&wide, headers, rows)
	display{width: 22}.table(&narrow, headers, rows)
	display{}.table(&plain, headers, rows)
	if !strings.Contains(wide.String(), "\x1b[32mDELIVERED\x1b[0m") || !strings.Contains(wide.String(), "\x1b[31mFAILED\x1b[0m") {
		t.Fatal("missing status colors")
	}
	if strings.Contains(narrow.String(), "\x1b") || !strings.Contains(narrow.String(), "TRACKING NUMBER\n001234567890123456789\n\n") {
		t.Fatal(narrow.String())
	}
	if strings.Contains(plain.String(), "\x1b") || strings.Count(plain.String(), "\n") != 3 {
		t.Fatal(plain.String())
	}
}

func TestModeLabels(t *testing.T) {
	for _, mode := range []string{"test", "live"} {
		var buf bytes.Buffer
		display{width: 80}.heading(&buf, "Orders", mode)
		if buf.String() != "Orders  "+strings.ToUpper(mode)+"\n\n" {
			t.Fatal(buf.String())
		}
	}
}

func TestHelpTopics(t *testing.T) {
	t.Setenv("WIREGUM_MERCHANT_KEY", "")
	for topic, text := range topics {
		for _, args := range [][]string{strings.Fields("help " + topic), strings.Fields(topic + " --help")} {
			var out, errOut bytes.Buffer
			if run(args, &out, &errOut) != 0 || out.String() != text || errOut.Len() != 0 {
				t.Errorf("unexpected help for %v", args)
			}
		}
	}
	if strings.Contains(ordersGetHelp, "--limit") || !strings.Contains(ordersListHelp, "--limit") {
		t.Error("list filters must be specific to list help")
	}
}

func TestTargetedUsageError(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"orders", "list", "--status"}, &out, &errOut)
	if code != 2 || out.Len() != 0 || errOut.String() != "Error: Provide a value for --status.\nRun 'wiregum orders list --help' for usage.\n" {
		t.Fatalf("exit %d, stderr %q", code, errOut.String())
	}
}

func TestNarrowPagination(t *testing.T) {
	var out bytes.Buffer
	display{width: 42}.next(&out, "ord_123456789012345678901")
	if out.String() != "\nNext page:\n--after ord_123456789012345678901\n" {
		t.Fatal(out.String())
	}
}
