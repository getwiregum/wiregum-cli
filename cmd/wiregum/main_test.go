package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHelpAndVersion(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "Usage"},
		{[]string{"help"}, "Usage"},
		{[]string{"--help"}, "Usage"},
		{[]string{"-h"}, "Usage"},
		{[]string{"version"}, "wiregum " + version},
		{[]string{"--version"}, "wiregum " + version},
		{[]string{"-v"}, "wiregum " + version},
	} {
		t.Run("wiregum "+strings.Join(tc.args, " "), func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := run(tc.args, &out, &errOut)
			if code != 0 || !strings.Contains(out.String(), tc.want) || errOut.Len() != 0 {
				t.Fatalf("exit %d, stdout %q, stderr %q", code, out.String(), errOut.String())
			}
		})
	}
}

func TestInvalidUsage(t *testing.T) {
	for _, args := range [][]string{{"unknown"}, {"version", "extra"}} {
		var out, errOut bytes.Buffer
		code := run(args, &out, &errOut)
		if code != 2 || out.Len() != 0 || !strings.Contains(errOut.String(), "wiregum --help") {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, out.String(), errOut.String())
		}
	}
}
