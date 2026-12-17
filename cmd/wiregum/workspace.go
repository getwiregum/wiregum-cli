package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/getwiregum/wiregum-cli/internal/merchant"
)

const workspaceHelp = `Usage: wiregum workspace [--json]

Show the project and mode for WIREGUM_MERCHANT_KEY (requires workspace:read).
Use --json to print the full API response.
`

func workspace(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprint(stdout, workspaceHelp)
		return 0
	}
	asJSON := len(args) == 1 && args[0] == "--json"
	if len(args) != 0 && !asJSON {
		fmt.Fprint(stderr, workspaceHelp)
		return 2
	}
	client, err := merchant.FromEnv()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	res, err := client.Get(context.Background(), "workspace", nil)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	var result struct {
		Mode string
		Data struct {
			ID, Name, Slug, Currency, DefaultLocale string
			EnabledLocales                          []string
		}
	}
	if json.Unmarshal(res.Body, &result) != nil || result.Data.ID == "" || result.Data.EnabledLocales == nil {
		fmt.Fprintln(stderr, "Invalid workspace response.")
		return 1
	}
	if asJSON {
		_, err = fmt.Fprintln(stdout, strings.TrimSpace(string(res.Body)))
	} else {
		w := result.Data
		_, err = fmt.Fprintf(stdout, `Workspace        %s
Mode             %s
ID               %s
Slug             %s
Currency         %s
Default locale   %s
Enabled locales  %s
`,
			terminalText(w.Name),
			result.Mode,
			terminalText(w.ID),
			terminalText(w.Slug),
			strings.ToUpper(terminalText(w.Currency)),
			terminalText(w.DefaultLocale),
			terminalText(strings.Join(w.EnabledLocales, ", ")),
		)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

// Keep API values on one line and prevent terminal control sequences.
func terminalText(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value)
}
