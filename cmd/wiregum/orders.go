package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/getwiregum/wiregum-cli/internal/merchant"
)

const ordersHelp = `Usage
  wiregum orders list [options] [--json]
  wiregum orders get <id> [--json]

List options
  --status STATUS        draft, pending_payment, paid, fulfilling, shipped, cancelled, refunded
  --created-after DATE   Created at or after DATE
  --created-before DATE  Created before DATE
  --updated-after DATE   Updated at or after DATE
  --updated-before DATE  Updated before DATE
  --limit N              Page size (1-100, default 50)
  --after CURSOR         Continue from the previous page

Requires orders:read. Use YYYY-MM-DD (UTC) or an ISO timestamp with a time zone.
Use the ID column for get. The key selects test or live orders.
`

type order struct {
	ID, Number, Status, Currency, CreatedAt                                                string
	TotalAmount, SubtotalAmount, ShippingAmount, TaxAmount, DiscountAmount, RefundedAmount *int64
	LineItems                                                                              []struct {
		Name, SKU   string
		Quantity    int
		TotalAmount *int64
	}
}

func orders(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || len(args) <= 2 && (args[len(args)-1] == "--help" || args[len(args)-1] == "-h") {
		fmt.Fprint(stdout, ordersHelp)
		return 0
	}
	path, query, asJSON, err := orderRequest(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		fmt.Fprint(stderr, ordersHelp)
		return 2
	}
	client, err := merchant.FromEnv()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	res, err := client.Get(context.Background(), path, query)
	if err == nil {
		err = printOrders(stdout, res.Body, args[0] == "list", asJSON)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func orderRequest(args []string) (string, url.Values, bool, error) {
	switch args[0] {
	case "get":
		if (len(args) == 2 || len(args) == 3 && args[2] == "--json") && identifier.MatchString(args[1]) && !strings.HasPrefix(args[1], "--") {
			return "orders/" + args[1], nil, len(args) == 3, nil
		}
		return "", nil, false, fmt.Errorf("Expected an order ID and optional --json.")
	case "list":
		q, asJSON, err := listQuery(args[1:], "status", "created-after", "created-before", "updated-after", "updated-before")
		statuses := []string{"draft", "pending_payment", "paid", "fulfilling", "shipped", "cancelled", "refunded"}
		if q.Has("status") && !slices.Contains(statuses, strings.ToLower(q.Get("status"))) {
			return "", nil, false, fmt.Errorf("Invalid order status.")
		}
		return "orders", q, asJSON, err
	default:
		return "", nil, false, fmt.Errorf("Expected list or get.")
	}
}

func printOrders(out io.Writer, body []byte, list, asJSON bool) error {
	var page struct {
		Mode, NextCursor string
		Data             []order
	}
	if list {
		if json.Unmarshal(body, &page) != nil || page.Data == nil || page.NextCursor != "" && !identifier.MatchString(page.NextCursor) {
			return fmt.Errorf("Invalid order list response.")
		}
	} else {
		var detail struct {
			Mode string
			Data order
		}
		if json.Unmarshal(body, &detail) != nil || detail.Data.LineItems == nil {
			return fmt.Errorf("Invalid order response.")
		}
		page.Mode, page.Data = detail.Mode, []order{detail.Data}
	}
	for _, o := range page.Data {
		if !identifier.MatchString(o.ID) || o.Number == "" || o.Status == "" || o.Currency == "" || o.TotalAmount == nil {
			return fmt.Errorf("Invalid order response.")
		}
	}
	if asJSON {
		_, err := fmt.Fprintln(out, strings.TrimSpace(string(body)))
		return err
	}

	var buf strings.Builder
	fmt.Fprintln(&buf, "Mode:", page.Mode)
	table := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', 0)
	switch {
	case !list:
		page.Data[0].writeDetail(table)
	case len(page.Data) == 0:
		fmt.Fprintln(table, "No orders found.")
	default:
		fmt.Fprintln(table, "ID\tNUMBER\tSTATUS\tTOTAL\tCREATED")
		for _, o := range page.Data {
			fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\n", o.ID, terminalText(o.Number), terminalText(o.Status), o.money(o.TotalAmount), terminalText(o.CreatedAt))
		}
	}
	table.Flush()
	if page.NextCursor != "" {
		fmt.Fprintln(&buf, "Next page: --after", page.NextCursor)
	}
	_, err := io.WriteString(out, buf.String())
	return err
}

func (o *order) writeDetail(w io.Writer) {
	fmt.Fprintf(w, "Order: %s\nID: %s\nStatus: %s\nCreated: %s\n\n", terminalText(o.Number), o.ID, terminalText(o.Status), terminalText(o.CreatedAt))
	fmt.Fprintln(w, "SKU\tITEM\tQTY\tTOTAL")
	for _, item := range o.LineItems {
		fmt.Fprintf(w, "%s\t%s\t%d\t%s\n", terminalText(item.SKU), terminalText(item.Name), item.Quantity, o.money(item.TotalAmount))
	}
	fmt.Fprintf(w, "\nSubtotal\t%s\nDiscount\t%s\nShipping\t%s\nTax\t%s\nTotal\t%s\nRefunded\t%s\n",
		o.money(o.SubtotalAmount), o.money(o.DiscountAmount), o.money(o.ShippingAmount), o.money(o.TaxAmount), o.money(o.TotalAmount), o.money(o.RefundedAmount))
}

// Match WireGum's supported currencies without floating-point rounding.
func (o *order) money(amount *int64) string {
	if amount == nil {
		return "-"
	}
	currency := strings.ToUpper(terminalText(o.Currency))
	digits := strconv.FormatInt(*amount, 10)
	if currency == "JPY" || currency == "KRW" {
		return currency + " " + digits
	}
	sign := ""
	if strings.HasPrefix(digits, "-") {
		sign = "-"
		digits = digits[1:]
	}
	for len(digits) < 3 {
		digits = "0" + digits
	}
	point := len(digits) - 2
	return currency + " " + sign + digits[:point] + "." + digits[point:]
}
