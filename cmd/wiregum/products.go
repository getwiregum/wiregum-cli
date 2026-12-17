package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"

	"github.com/getwiregum/wiregum-cli/internal/merchant"
)

const productsHelp = `Usage
  wiregum products list [options]
  wiregum products get <id> [--json]

Examples
  wiregum products list --limit 10
  wiregum products get prod_123

Run wiregum products list --help for filters and pagination.
Run wiregum products get --help for details.
`

type product struct {
	PublicID, Slug, Status string
	Variants               []struct{ PublicID, SKU, Title string }
}

func products(args []string, stdout, stderr io.Writer) int {
	path, query, asJSON, err := productRequest(args)
	if err != nil {
		topic := "products"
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
		err = printProducts(stdout, res.Body, path == "products", asJSON)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func productRequest(args []string) (string, url.Values, bool, error) {
	if args[0] == "get" {
		if (len(args) == 2 || len(args) == 3 && args[2] == "--json") && identifier.MatchString(args[1]) && !strings.HasPrefix(args[1], "--") {
			return "products/" + args[1], nil, len(args) == 3, nil
		}
		return "", nil, false, fmt.Errorf("Expected a product public ID and optional --json.")
	}
	if args[0] != "list" {
		return "", nil, false, fmt.Errorf("Expected list or get.")
	}
	q, asJSON, err := listQuery(args[1:], "status", "sku")
	if q.Has("status") && q.Get("status") != "active" && q.Get("status") != "draft" {
		return "", nil, false, fmt.Errorf("Use --status active or draft.")
	}
	return "products", q, asJSON, err
}

func printProducts(out io.Writer, body []byte, list, asJSON bool) error {
	var page struct {
		Mode, NextCursor string
		Data             []product
	}
	if list {
		if json.Unmarshal(body, &page) != nil || page.Data == nil || page.NextCursor != "" && !identifier.MatchString(page.NextCursor) {
			return fmt.Errorf("Invalid product list response.")
		}
	} else {
		var detail struct {
			Mode string
			Data product
		}
		if json.Unmarshal(body, &detail) != nil {
			return fmt.Errorf("Invalid product response.")
		}
		page.Mode, page.Data = detail.Mode, []product{detail.Data}
	}
	for _, p := range page.Data {
		if !identifier.MatchString(p.PublicID) || p.Variants == nil {
			return fmt.Errorf("Invalid product response.")
		}
	}
	if asJSON {
		_, err := fmt.Fprintln(out, strings.TrimSpace(string(body)))
		return err
	}
	var buf strings.Builder
	d := terminal(out)
	if list {
		d.heading(&buf, "Products", page.Mode)
		if len(page.Data) == 0 {
			fmt.Fprintln(&buf, "No products found.")
		} else {
			var rows [][]string
			for _, p := range page.Data {
				rows = append(rows, []string{p.PublicID, terminalText(p.Slug), terminalText(p.Status), fmt.Sprint(len(p.Variants))})
			}
			d.table(&buf, []string{"ID", "SLUG", "STATUS", "VARIANTS"}, rows)
		}
		d.next(&buf, page.NextCursor)
	} else {
		p := page.Data[0]
		d.heading(&buf, "Product", page.Mode)
		d.fields(&buf,
			[2]string{"Slug", terminalText(p.Slug)},
			[2]string{"ID", p.PublicID},
			[2]string{"Status", terminalText(p.Status)},
			[2]string{"Variants", fmt.Sprint(len(p.Variants))},
		)
		if len(p.Variants) > 0 {
			fmt.Fprintln(&buf)
			var rows [][]string
			for _, v := range p.Variants {
				rows = append(rows, []string{terminalText(v.PublicID), terminalText(v.SKU), terminalText(v.Title)})
			}
			d.table(&buf, []string{"VARIANT ID", "SKU", "TITLE"}, rows)
		}
	}
	_, err := io.WriteString(out, buf.String())
	return err
}
