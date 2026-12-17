package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/getwiregum/wiregum-cli/internal/merchant"
)

const usageHelp = `Usage: wiregum usage [--json]

Check the project quota shared by all test and live keys.
Each check counts as one API request. Reset times in JSON are in seconds.

Examples
  wiregum usage
  wiregum usage --json
`

func usage(args []string, stdout, stderr io.Writer) int {
	asJSON := len(args) == 1 && args[0] == "--json"
	if len(args) != 0 && !asJSON {
		return usageError(stderr, "usage", "Expected only the optional --json flag.")
	}
	client, err := merchant.FromEnv()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	result, err := client.Usage(context.Background())
	if err == nil {
		if asJSON {
			err = json.NewEncoder(stdout).Encode(result)
		} else {
			err = printUsage(stdout, result)
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func printUsage(out io.Writer, result merchant.Usage) error {
	d := terminal(out)
	var buf strings.Builder
	fmt.Fprintln(&buf, d.style("1", "Project quota (test and live keys combined)"))
	if d.width > 0 {
		fmt.Fprintln(&buf)
	}
	row := func(label string, q merchant.Quota) []string {
		return []string{label, fmt.Sprint(q.Remaining), fmt.Sprint(q.Limit), (time.Duration(q.ResetAfterSeconds) * time.Second).String()}
	}
	d.table(&buf, []string{"WINDOW", "REMAINING", "LIMIT", "RESETS IN"}, [][]string{row("1 minute", result.Minute), row("24 hours", result.Day)})
	if result.WaitSeconds > 0 {
		fmt.Fprintln(&buf, d.style("33", fmt.Sprintf("Wait %s before the next request.", time.Duration(result.WaitSeconds)*time.Second)))
	}
	_, err := io.WriteString(out, buf.String())
	return err

}
