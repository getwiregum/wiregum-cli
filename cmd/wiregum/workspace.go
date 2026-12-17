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

Show the project and mode for the active key (requires workspace:read).
Use --json to print the full API response.

Examples
  wiregum workspace
  wiregum workspace --json
`

func workspace(args []string, stdout, stderr io.Writer) int {
	asJSON := len(args) == 1 && args[0] == "--json"
	if len(args) != 0 && !asJSON {
		return usageError(stderr, "workspace", "Expected only the optional --json flag.")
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
		var buf strings.Builder
		terminal(stdout).fields(&buf,
			[2]string{"Workspace", terminalText(w.Name)},
			[2]string{"Mode", result.Mode},
			[2]string{"ID", terminalText(w.ID)},
			[2]string{"Slug", terminalText(w.Slug)},
			[2]string{"Currency", strings.ToUpper(terminalText(w.Currency))},
			[2]string{"Default locale", terminalText(w.DefaultLocale)},
			[2]string{"Enabled locales", terminalText(strings.Join(w.EnabledLocales, ", "))},
		)
		_, err = io.WriteString(stdout, buf.String())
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
