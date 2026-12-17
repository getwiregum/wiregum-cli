package main

import (
	"fmt"
	"io"
	"strings"
)

const help = `WireGum CLI

Usage
  wiregum <command> [options]

Account
  login              Verify and save a Merchant API key
  whoami             Check the active key and mode
  logout             Remove the saved key for this API origin

Project
  workspace          Show project settings
  usage              Check remaining requests and reset times
  products list|get  Browse the catalog and inspect variants
  inventory list     Check stock levels
  orders list|get    Browse orders and inspect line items
  shipments list     Find shipments and tracking numbers

Examples
  wiregum inventory list --available-lte 5
  wiregum orders list --status paid --json
  wiregum help orders get

Options
  -h, --help         Show help for a command
  -v, --version      Print the CLI version
      --json         Print machine-readable results for read commands

Run wiregum login or set WIREGUM_MERCHANT_KEY to get started.
https://wiregum.com/docs/merchant-api
`

const pagingHelp = `  --limit N              Page size (1-100, default 50)
  --after CURSOR         Continue with the same filters and the previous cursor
  --json                 Print the complete API response
`
const datesHelp = `  --created-after DATE   Created at or after DATE
  --created-before DATE  Created before DATE
  --updated-after DATE   Updated at or after DATE
  --updated-before DATE  Updated before DATE
`

const productsListHelp = `Usage: wiregum products list [options]

Options
  --status STATUS        active or draft
  --sku SKU              Match an exact SKU
` + pagingHelp + `
Examples
  wiregum products list --status active --limit 10
  wiregum products list --sku "SHIRT-BLUE" --json

Requires products:read.
`

const productsGetHelp = `Usage: wiregum products get <publicId> [--json]

Show a product and its variants. Use the ID from wiregum products list.
Use --json for the complete record, including prices and translations.

Examples
  wiregum products get prod_123
  wiregum products get prod_123 --json

Requires products:read.
`

const ordersListHelp = `Usage: wiregum orders list [options]

Options
  --status STATUS        draft, pending_payment, paid, fulfilling, shipped,
                         cancelled or refunded
` + datesHelp + pagingHelp + `
Examples
  wiregum orders list --status paid --limit 10
  wiregum orders list --created-after 2026-12-01 --json

Requires orders:read. Use YYYY-MM-DD (UTC) or an ISO timestamp with a time zone.
`

const ordersGetHelp = `Usage: wiregum orders get <id> [--json]

Show line items and totals. Copy the ID from wiregum orders list.
The order number is a display label. JSON amounts use currency minor units.

Examples
  wiregum orders get ord_123
  wiregum orders get ord_123 --json

Requires orders:read.
`

var topics = map[string]string{
	"": help, "help": help, "version": "Usage: wiregum version\n\nPrint the CLI version.\n",
	"login": loginHelp, "logout": logoutHelp, "whoami": whoamiHelp,
	"usage": usageHelp, "workspace": workspaceHelp,
	"products": productsHelp, "products list": productsListHelp, "products get": productsGetHelp,
	"orders": ordersHelp, "orders list": ordersListHelp, "orders get": ordersGetHelp,
	"shipments": shipmentsHelp, "shipments list": shipmentsHelp,
	"inventory": inventoryHelp, "inventory list": inventoryHelp,
}

func showHelp(out, errOut io.Writer, args []string) int {
	text, ok := topics[strings.Join(args, " ")]
	if !ok {
		return usageError(errOut, "", "Unknown help topic.")
	}
	d := terminal(out)
	if d.color {
		lines := strings.Split(text, "\n")
		for i, line := range lines {
			switch line {
			case "WireGum CLI", "Usage", "Account", "Project", "Examples", "Options":
				lines[i] = d.style("1", line)
			default:
				if strings.HasPrefix(line, "Usage: ") {
					lines[i] = d.style("1", "Usage:") + " " + strings.TrimPrefix(line, "Usage: ")
				}
			}
		}
		text = strings.Join(lines, "\n")
	}
	fmt.Fprint(out, text)
	return 0
}

func usageError(out io.Writer, topic string, reason any) int {
	command := "wiregum"
	if topic != "" {
		command += " " + topic
	}
	fmt.Fprintf(out, "%s %v\nRun '%s --help' for usage.\n", terminal(out).style("1;31", "Error:"), reason, command)
	return 2
}
