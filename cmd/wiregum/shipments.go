package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/getwiregum/wiregum-cli/internal/merchant"
)

const shipmentsHelp = `Usage: wiregum shipments list [options]

Options
  --order ID             Filter by order ID
  --status STATUS        draft, label_created, in_transit, delivered,
                         failed or returned
` + datesHelp + pagingHelp + `
Examples
  wiregum shipments list --status in_transit
  wiregum shipments list --order ord_123 --json

Requires shipments:read. JSON includes status history.
Use YYYY-MM-DD (UTC) or an ISO timestamp with a time zone.
`

func shipments(args []string, stdout, stderr io.Writer) int {
	if args[0] != "list" {
		return usageError(stderr, "shipments", "Expected list.")
	}
	args = args[1:]
	q, asJSON, err := listQuery(args, "order", "status", "created-after", "created-before", "updated-after", "updated-before")
	statuses := []string{"draft", "label_created", "in_transit", "delivered", "failed", "returned"}
	if q.Has("status") && !slices.Contains(statuses, strings.ToLower(q.Get("status"))) {
		err = fmt.Errorf("Invalid shipment status.")
	}
	if err != nil {
		return usageError(stderr, "shipments list", err)
	}
	client, err := merchant.FromEnv()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	res, err := client.Get(context.Background(), "shipments", q)
	if err == nil {
		err = printShipments(stdout, res.Body, asJSON)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func printShipments(out io.Writer, body []byte, asJSON bool) error {
	var page struct {
		Mode, NextCursor string
		Data             []struct {
			ID, OrderID, Status, Carrier, TrackingNumber string
		}
	}
	if json.Unmarshal(body, &page) != nil || page.Data == nil || page.NextCursor != "" && !identifier.MatchString(page.NextCursor) {
		return fmt.Errorf("Invalid shipment list response.")
	}
	for _, s := range page.Data {
		if !identifier.MatchString(s.ID) || !identifier.MatchString(s.OrderID) || s.Status == "" {
			return fmt.Errorf("Invalid shipment response.")
		}
	}
	if asJSON {
		_, err := fmt.Fprintln(out, strings.TrimSpace(string(body)))
		return err
	}
	var buf strings.Builder
	d := terminal(out)
	d.heading(&buf, "Shipments", page.Mode)
	if len(page.Data) == 0 {
		fmt.Fprintln(&buf, "No shipments found.")
	} else {
		rows := make([][]string, 0, len(page.Data))
		for _, v := range page.Data {
			rows = append(rows, []string{v.ID, v.OrderID, terminalText(v.Status), optionalText(v.Carrier), optionalText(v.TrackingNumber)})
		}
		d.table(&buf, []string{"ID", "ORDER ID", "STATUS", "CARRIER", "TRACKING NUMBER"}, rows)
	}
	d.next(&buf, page.NextCursor)
	_, err := io.WriteString(out, buf.String())
	return err
}

func optionalText(value string) string {
	text := strings.TrimSpace(terminalText(value))
	if text == "" {
		return "-"
	}
	return text
}
