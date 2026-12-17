package main

import (
	"fmt"
	"io"
	"os"
)

// Release builds set version with -ldflags "-X main.version=...".
var version = "dev"

const help = `WireGum CLI

Usage
  wiregum <command> [options]

Commands
  login      Verify and save a Merchant API key
  logout     Remove the saved key for this API origin
  whoami     Check the active credentials and workspace
  workspace  Show the project and mode for your Merchant API key
  products   List products or inspect a product and its variants
  inventory  List stock levels and find low-stock variants
  orders     List orders or inspect an order and its line items
  shipments  List shipments and tracking numbers
  usage      Check remaining project API requests and reset times
  help       Show this help
  version    Print the CLI version

Options
  --json     Print the result as JSON

Merchant API documentation
  https://wiregum.com/docs/merchant-api
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, help)
		return 0
	}
	switch args[0] {
	case "login", "logout", "whoami":
		return auth(args, os.Stdin, stdout, stderr)
	case "usage":
		return usage(args[1:], stdout, stderr)
	case "shipments":
		return shipments(args[1:], stdout, stderr)
	case "orders":
		return orders(args[1:], stdout, stderr)
	case "inventory":
		return inventory(args[1:], stdout, stderr)
	case "products":
		return products(args[1:], stdout, stderr)
	case "workspace":
		return workspace(args[1:], stdout, stderr)
	}
	if len(args) == 1 {
		switch args[0] {
		case "help", "--help", "-h":
			fmt.Fprint(stdout, help)
			return 0
		case "version", "--version", "-v":
			fmt.Fprintln(stdout, "wiregum", version)
			return 0
		}
	}
	fmt.Fprintln(stderr, "Invalid command or arguments. Run 'wiregum --help' for usage.")
	return 2
}
