package main

import (
	"fmt"
	"io"
	"os"
)

// Release builds set version with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return showHelp(stdout, stderr, nil)
	}
	if len(args) == 2 && args[0] == "help" && (args[1] == "--help" || args[1] == "-h") {
		return showHelp(stdout, stderr, nil)
	}
	if args[0] == "help" {
		return showHelp(stdout, stderr, args[1:])
	}
	if last := args[len(args)-1]; last == "-h" || last == "--help" {
		return showHelp(stdout, stderr, args[:len(args)-1])
	}
	if len(args) == 1 {
		switch args[0] {
		case "products", "inventory", "orders", "shipments":
			return showHelp(stdout, stderr, args)
		case "version", "--version", "-v":
			fmt.Fprintln(stdout, "wiregum", version)
			return 0
		}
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
	return usageError(stderr, "", "Invalid command or arguments.")
}
