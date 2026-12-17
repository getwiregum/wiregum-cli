package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/getwiregum/wiregum-cli/internal/merchant"
)

const shipmentsHelp = `Usage: wiregum shipments list [options]

  --order ID             Filter by order ID
  --status STATUS        draft, label_created, in_transit, delivered, failed, returned
  --created-after DATE   Created at or after DATE
  --created-before DATE  Created before DATE
  --updated-after DATE   Updated at or after DATE
  --updated-before DATE  Updated before DATE
  --limit N              Page size (1-100, default 50)
  --after CURSOR         Continue from the previous page
  --json                 Print the full API response, including status history

Requires shipments:read. Use YYYY-MM-DD (UTC) or an ISO timestamp with a time zone.
`

func shipments(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "list" {
		args = args[1:]
	} else if len(args) == 0 || len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprint(stdout, shipmentsHelp)
		return 0
	} else {
		fmt.Fprint(stderr, shipmentsHelp)
		return 2
	}
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprint(stdout, shipmentsHelp)
		return 0
	}
	q, asJSON, err := listQuery(args, "order", "status", "created-after", "created-before", "updated-after", "updated-before")
	statuses := []string{"draft", "label_created", "in_transit", "delivered", "failed", "returned"}
	if q.Has("status") && !slices.Contains(statuses, strings.ToLower(q.Get("status"))) {
		err = fmt.Errorf("Invalid shipment status.")
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		fmt.Fprint(stderr, shipmentsHelp)
		return 2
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
	fmt.Fprintln(&buf, "Mode:", page.Mode)
	if len(page.Data) == 0 {
		fmt.Fprintln(&buf, "No shipments found.")
	} else {
		table := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', 0)
		fmt.Fprintln(table, "ID\tORDER ID\tSTATUS\tCARRIER\tTRACKING NUMBER")
		for _, s := range page.Data {
			fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\n", s.ID, s.OrderID, terminalText(s.Status), optionalText(s.Carrier), optionalText(s.TrackingNumber))
		}
		table.Flush()
	}
	if page.NextCursor != "" {
		fmt.Fprintln(&buf, "Next page: --after", page.NextCursor)
	}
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
