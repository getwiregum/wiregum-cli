package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"github.com/getwiregum/wiregum-cli/internal/merchant"
)

const usageHelp = `Usage: wiregum usage [--json]

Check the project quota shared by all test and live keys.
Each check counts as one API request. Reset times in JSON are in seconds.
`

func usage(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprint(stdout, usageHelp)
		return 0
	}
	asJSON := len(args) == 1 && args[0] == "--json"
	if len(args) != 0 && !asJSON {
		fmt.Fprint(stderr, usageHelp)
		return 2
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
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "Project quota (test and live keys combined)")
	fmt.Fprintln(table, "WINDOW\tREMAINING\tLIMIT\tRESETS IN")
	row := func(label string, q merchant.Quota) {
		fmt.Fprintf(table, "%s\t%d\t%d\t%s\n", label, q.Remaining, q.Limit, time.Duration(q.ResetAfterSeconds)*time.Second)
	}
	row("1 minute", result.Minute)
	row("24 hours", result.Day)
	if result.WaitSeconds > 0 {
		fmt.Fprintf(table, "Wait %s before the next request.\n", time.Duration(result.WaitSeconds)*time.Second)
	}
	return table.Flush()
}
