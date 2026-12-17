package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/getwiregum/wiregum-cli/internal/merchant"
	"golang.org/x/term"
)

const loginHelp = `Usage: wiregum login [--stdin]

Verify a Merchant API key and replace the saved key for this API origin.
Input is hidden. Use --stdin to pipe a key from a secret manager.
WIREGUM_MERCHANT_KEY takes precedence over saved credentials.
`
const logoutHelp = `Usage: wiregum logout

Remove the saved key for this API origin. The key remains valid on WireGum.
Unset WIREGUM_MERCHANT_KEY separately if you use it.
`
const whoamiHelp = `Usage: wiregum whoami [--json]

Check the active key, its source, API origin, mode and accessible workspace.
`

func auth(args []string, in io.Reader, out, errOut io.Writer) int {
	command := args[0]
	if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
		return showHelp(out, errOut, args[:1])
	}
	stdin := command == "login" && len(args) == 2 && args[1] == "--stdin"
	asJSON := command == "whoami" && len(args) == 2 && args[1] == "--json"
	if len(args) != 1 && !stdin && !asJSON {
		return usageError(errOut, command, "Invalid arguments.")
	}
	origin, err := merchant.Origin()
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 2
	}
	var identity merchant.Identity
	switch command {
	case "logout":
		err = merchant.Logout()
		if err == nil {
			fmt.Fprintln(out, "Signed out locally from", origin)
		}
	case "login":
		key, readErr := readKey(in, errOut, origin, stdin)
		if readErr != nil {
			fmt.Fprintln(errOut, readErr)
			return 2
		}
		identity, err = merchant.Login(context.Background(), key)
		if err == nil {
			fmt.Fprintln(out, "Merchant API key verified and saved.")
		}
	case "whoami":
		identity, err = merchant.Whoami(context.Background())
	}
	if err != nil {
		fmt.Fprintln(errOut, err)
		if errors.Is(err, merchant.ErrCredentials) {
			return 2
		}
		return 1
	}
	if _, set := os.LookupEnv("WIREGUM_MERCHANT_KEY"); set && command != "whoami" {
		fmt.Fprintln(errOut, "WIREGUM_MERCHANT_KEY is still set and takes precedence over saved credentials.")
	}
	if command == "logout" {
		return 0
	}
	if asJSON {
		if err = json.NewEncoder(out).Encode(identity); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		return 0
	}
	fields := [][2]string{{"API", identity.Origin}, {"Source", identity.Source}, {"Mode", identity.Mode}}
	if identity.Workspace == nil {
		fields = append(fields, [2]string{"Workspace", "Requires workspace:read"})
	} else {
		fields = append(fields, [2]string{"Workspace", terminalText(identity.Workspace.Name)}, [2]string{"ID", terminalText(identity.Workspace.ID)})
	}
	terminal(out).fields(out, fields...)
	return 0
}

func readKey(in io.Reader, errOut io.Writer, origin string, stdin bool) (string, error) {
	file, ok := in.(*os.File)
	interactive := ok && term.IsTerminal(int(file.Fd()))
	var data []byte
	var err error
	switch {
	case interactive && !stdin:
		fmt.Fprintf(errOut, "Merchant API key for %s (hidden): ", origin)
		data, err = term.ReadPassword(int(file.Fd()))
		fmt.Fprintln(errOut)
	case !interactive && stdin:
		data, err = io.ReadAll(io.LimitReader(in, 1025))
	default:
		return "", errors.New("use 'wiregum login' in a terminal or pipe a key to 'wiregum login --stdin'")
	}
	if err != nil || len(data) > 1024 {
		return "", errors.New("could not read Merchant API key")
	}
	key := strings.TrimSpace(string(data))
	if key == "" || strings.ContainsAny(key, " \t\r\n") {
		return "", errors.New("expected a single Merchant API key")
	}
	return key, nil
}
