package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/getwiregum/wiregum-cli/internal/merchant"
)

const inventoryHelp = `Usage: wiregum inventory list [options]

  --available-lte N      Show variants with at most N available units
  --sku SKU              Match an exact SKU
  --product ID           Filter by product public ID
  --updated-after DATE   Include updates at or after DATE
  --updated-before DATE  Include updates before DATE
  --limit N              Page size (1-100, default 50)
  --after CURSOR         Continue from the previous page
  --json                 Print the full API response

Requires inventory:read. Use YYYY-MM-DD (UTC) or an ISO timestamp with a time zone.
`

func inventory(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "list" {
		args = args[1:]
	} else if len(args) == 0 || len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprint(stdout, inventoryHelp)
		return 0
	} else {
		fmt.Fprint(stderr, inventoryHelp)
		return 2
	}
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprint(stdout, inventoryHelp)
		return 0
	}
	query, asJSON, err := listQuery(args, "sku", "product", "available-lte", "updated-after", "updated-before")
	if err != nil {
		fmt.Fprintln(stderr, err)
		fmt.Fprint(stderr, inventoryHelp)
		return 2
	}
	client, err := merchant.FromEnv()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	res, err := client.Get(context.Background(), "inventory", query)
	if err == nil {
		err = printInventory(stdout, res.Body, asJSON)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func printInventory(out io.Writer, body []byte, asJSON bool) error {
	var page struct {
		Mode, NextCursor string
		Data             []struct {
			PublicID, SKU                         string
			Product                               struct{ PublicID string }
			StockOnHand, StockReserved, Available *int
		}
	}
	if json.Unmarshal(body, &page) != nil || page.Data == nil || page.NextCursor != "" && !identifier.MatchString(page.NextCursor) {
		return fmt.Errorf("Invalid inventory response.")
	}
	for _, v := range page.Data {
		if !identifier.MatchString(v.PublicID) || !identifier.MatchString(v.Product.PublicID) ||
			v.StockOnHand == nil || v.StockReserved == nil || v.Available == nil {
			return fmt.Errorf("Invalid inventory variant.")
		}
	}
	if asJSON {
		_, err := fmt.Fprintln(out, strings.TrimSpace(string(body)))
		return err
	}
	var buf strings.Builder
	fmt.Fprintln(&buf, "Mode:", page.Mode)
	if len(page.Data) == 0 {
		fmt.Fprintln(&buf, "No inventory found.")
	} else {
		table := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', 0)
		fmt.Fprintln(table, "SKU\tAVAILABLE\tON HAND\tRESERVED\tVARIANT ID\tPRODUCT ID")
		for _, v := range page.Data {
			fmt.Fprintf(table, "%s\t%d\t%d\t%d\t%s\t%s\n", terminalText(v.SKU), *v.Available, *v.StockOnHand, *v.StockReserved, v.PublicID, v.Product.PublicID)
		}
		table.Flush()
	}
	if page.NextCursor != "" {
		fmt.Fprintln(&buf, "Next page: --after", page.NextCursor)
	}
	_, err := io.WriteString(out, buf.String())
	return err
}
