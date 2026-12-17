package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/getwiregum/wiregum-cli/internal/merchant"
)

const inventoryHelp = `Usage: wiregum inventory list [options]

Options
  --available-lte N      Show variants with at most N available units
  --sku SKU              Match an exact SKU
  --product ID           Filter by product public ID
  --updated-after DATE   Include updates at or after DATE
  --updated-before DATE  Include updates before DATE
` + pagingHelp + `
Examples
  wiregum inventory list --available-lte 5
  wiregum inventory list --product prod_123 --json

Requires inventory:read.
Use YYYY-MM-DD (UTC) or an ISO timestamp with a time zone.
`

func inventory(args []string, stdout, stderr io.Writer) int {
	if args[0] != "list" {
		return usageError(stderr, "inventory", "Expected list.")
	}
	args = args[1:]
	query, asJSON, err := listQuery(args, "sku", "product", "available-lte", "updated-after", "updated-before")
	if err != nil {
		return usageError(stderr, "inventory list", err)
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
	d := terminal(out)
	d.heading(&buf, "Inventory", page.Mode)
	if len(page.Data) == 0 {
		fmt.Fprintln(&buf, "No inventory found.")
	} else {
		rows := make([][]string, 0, len(page.Data))
		for _, v := range page.Data {
			rows = append(rows, []string{
				terminalText(v.SKU), fmt.Sprint(*v.Available), fmt.Sprint(*v.StockOnHand), fmt.Sprint(*v.StockReserved), v.PublicID, v.Product.PublicID,
			})
		}
		d.table(&buf, []string{"SKU", "AVAILABLE", "ON HAND", "RESERVED", "VARIANT ID", "PRODUCT ID"}, rows)
	}
	d.next(&buf, page.NextCursor)
	_, err := io.WriteString(out, buf.String())
	return err
}
