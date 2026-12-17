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

	"github.com/getwiregum/wiregum-cli/internal/merchant"
)

const ordersHelp = `Usage
  wiregum orders list [options]
  wiregum orders get <id> [--json]

Examples
  wiregum orders list --limit 10
  wiregum orders get ord_123

Run wiregum orders list --help for filters and pagination.
Run wiregum orders get --help for details.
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
	path, query, asJSON, err := orderRequest(args)
	if err != nil {
		topic := "orders"
		if args[0] == "list" || args[0] == "get" {
			topic += " " + args[0]
		}
		return usageError(stderr, topic, err)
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
	d := terminal(out)
	if !list {
		d.heading(&buf, "Order", page.Mode)
		page.Data[0].writeDetail(&buf, d)
	} else {
		d.heading(&buf, "Orders", page.Mode)
		if len(page.Data) == 0 {
			fmt.Fprintln(&buf, "No orders found.")
		} else {
			var rows [][]string
			for _, o := range page.Data {
				rows = append(rows, []string{o.ID, terminalText(o.Number), terminalText(o.Status), o.money(o.TotalAmount), terminalText(o.CreatedAt)})
			}
			d.table(&buf, []string{"ID", "NUMBER", "STATUS", "TOTAL", "CREATED"}, rows)
		}
		d.next(&buf, page.NextCursor)
	}
	_, err := io.WriteString(out, buf.String())
	return err
}

func (o *order) writeDetail(w io.Writer, d display) {
	d.fields(w,
		[2]string{"Number", terminalText(o.Number)},
		[2]string{"ID", o.ID},
		[2]string{"Status", terminalText(o.Status)},
		[2]string{"Created", terminalText(o.CreatedAt)},
	)
	fmt.Fprintln(w)
	var rows [][]string
	for _, item := range o.LineItems {
		rows = append(rows, []string{terminalText(item.SKU), terminalText(item.Name), strconv.Itoa(item.Quantity), o.money(item.TotalAmount)})
	}
	d.table(w, []string{"SKU", "ITEM", "QTY", "TOTAL"}, rows)
	fmt.Fprintln(w)
	d.fields(w,
		[2]string{"Subtotal", o.money(o.SubtotalAmount)},
		[2]string{"Discount", o.money(o.DiscountAmount)},
		[2]string{"Shipping", o.money(o.ShippingAmount)},
		[2]string{"Tax", o.money(o.TaxAmount)},
		[2]string{"Total", o.money(o.TotalAmount)},
		[2]string{"Refunded", o.money(o.RefundedAmount)},
	)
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
