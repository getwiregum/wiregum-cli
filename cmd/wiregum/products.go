package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"text/tabwriter"
	"unicode/utf16"

	"github.com/getwiregum/wiregum-cli/internal/merchant"
)

const productsHelp = `Usage
  wiregum products list [--status active|draft] [--sku SKU] [--limit N] [--after CURSOR] [--json]
  wiregum products get <publicId> [--json]

Requires products:read. Each list request returns one page (1-100 products, default 50).
Repeat the filters with --after and the previous page's nextCursor to continue.
`

var identifier = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

type product struct {
	PublicID, Slug, Status string
	Variants               []struct{ PublicID, SKU, Title string }
}

func products(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || (len(args) <= 2 && (args[len(args)-1] == "--help" || args[len(args)-1] == "-h")) {
		fmt.Fprint(stdout, productsHelp)
		return 0
	}
	path, query, asJSON, err := productRequest(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		fmt.Fprint(stderr, productsHelp)
		return 2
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
	q := url.Values{}
	asJSON := false
	for i := 1; i < len(args); i++ {
		flag := args[i]
		if flag == "--json" && !asJSON {
			asJSON = true
			continue
		}
		name := strings.TrimPrefix(flag, "--")
		if name == flag || q.Has(name) || i+1 == len(args) || strings.HasPrefix(args[i+1], "--") {
			return "", nil, false, fmt.Errorf("Invalid or repeated list option.")
		}
		i++
		value := strings.TrimSpace(args[i])
		switch name {
		case "status":
			if value != "active" && value != "draft" {
				return "", nil, false, fmt.Errorf("Use --status active or draft.")
			}
		case "limit":
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || n > 100 || len(value) > 3 || value[0] == '+' {
				return "", nil, false, fmt.Errorf("Use a limit from 1 to 100.")
			}
		case "after":
			if !identifier.MatchString(value) {
				return "", nil, false, fmt.Errorf("Invalid cursor.")
			}
		case "sku":
			if value == "" || len(utf16.Encode([]rune(value))) > 255 || strings.ContainsRune(value, 0) {
				return "", nil, false, fmt.Errorf("Invalid SKU.")
			}
		default:
			return "", nil, false, fmt.Errorf("Unknown list option.")
		}
		q.Set(name, value)
	}
	return "products", q, asJSON, nil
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
	fmt.Fprintln(&buf, "Mode:", page.Mode)
	table := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', 0)
	if list {
		if len(page.Data) == 0 {
			fmt.Fprintln(&buf, "No products found.")
		} else {
			fmt.Fprintln(table, "ID\tSLUG\tSTATUS\tVARIANTS")
			for _, p := range page.Data {
				fmt.Fprintf(table, "%s\t%s\t%s\t%d\n", p.PublicID, terminalText(p.Slug), terminalText(p.Status), len(p.Variants))
			}
		}
	} else {
		p := page.Data[0]
		fmt.Fprintf(&buf, "Product: %s\nID: %s\nStatus: %s\nVariants: %d\n", terminalText(p.Slug), p.PublicID, terminalText(p.Status), len(p.Variants))
		if len(p.Variants) > 0 {
			fmt.Fprintln(table, "VARIANT ID\tSKU\tTITLE")
			for _, v := range p.Variants {
				fmt.Fprintf(table, "%s\t%s\t%s\n", terminalText(v.PublicID), terminalText(v.SKU), terminalText(v.Title))
			}
		}
	}
	table.Flush()
	if page.NextCursor != "" {
		fmt.Fprintln(&buf, "Next page: --after", page.NextCursor)
	}
	_, err := io.WriteString(out, buf.String())
	return err
}
