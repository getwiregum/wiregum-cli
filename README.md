# WireGum CLI

A command-line interface for the [WireGum Merchant API](https://wiregum.com/docs/merchant-api).

Use `wiregum whoami` to check the active key source, API origin, mode and workspace. Help and version information are available offline.

## Install or update

The installers below will be available after the first stable [GitHub release](https://github.com/getwiregum/wiregum-cli/releases).
Until then, [build locally](#build-locally). Review the [shell script](install.sh)
or [PowerShell script](install.ps1) before running it.

### macOS and Linux

```sh
curl -fsSL https://github.com/getwiregum/wiregum-cli/releases/latest/download/install.sh | sh
```

The default directory is `$HOME/.local/bin`. If needed, add the following line
to your shell profile and open a new terminal.

```sh
export PATH="$HOME/.local/bin:$PATH"
```

### Windows PowerShell

```powershell
Invoke-RestMethod https://github.com/getwiregum/wiregum-cli/releases/latest/download/install.ps1 | Invoke-Expression
```

The default directory is `%LOCALAPPDATA%\WireGum\bin`. If needed, add this
directory to your user Path in Environment Variables and open a new terminal.

### Verify or remove the installation

Run `wiregum version` and `wiregum --help`. Both installers support AMD64 and
ARM64. Set `WIREGUM_INSTALL_DIR` to an absolute directory to override the default.
Neither script edits shell profiles or environment settings.

Rerun the same installer to update. It verifies the archive against the release's
SHA-256 checksum before replacing the executable. Close any running Windows CLI
processes before updating.

To uninstall, run `wiregum logout` for each origin whose saved key you want to
remove, then delete `wiregum` or `wiregum.exe` from the installation directory.

## Run from source

Use Go 1.26 or later. Run these commands from the repository root.

```sh
go run ./cmd/wiregum --help
go run ./cmd/wiregum version
```

## Build locally

On macOS and Linux, build the executable and add it to the current shell session.

```sh
go build -o bin/wiregum ./cmd/wiregum
export PATH="$PWD/bin:$PATH"
wiregum --help
```

On Windows, use PowerShell.

```powershell
go build -o bin/wiregum.exe ./cmd/wiregum
$env:Path = "$PWD\bin;$env:Path"
wiregum --help
```

Local builds report `wiregum dev` by default.

## Explore commands

Help works offline. Use either form to see examples, filters and required scopes.

```sh
wiregum --help
wiregum help orders list
wiregum orders get --help
```

Interactive output highlights the current mode and status. If a table is too
wide for the terminal, the CLI shows each record vertically and keeps the full
IDs and tracking numbers. Set `NO_COLOR=1` to disable ANSI styling.
Redirected output and pipes are plain text. For scripts, use `--json` to avoid
depending on table formatting. Errors go to stderr.

## Authenticate

Create a Merchant API key in Developers and grant the scopes needed for your commands.

```sh
wiregum login
wiregum whoami
wiregum whoami --json
wiregum logout
```

Paste the key at the hidden prompt. To pipe a key from a secret manager, use
`wiregum login --stdin`. Login verifies the key before replacing the saved key
for the current API origin. The CLI uses macOS Keychain, Windows Credential
Manager or a Secret Service keyring on Linux. If the keyring is unavailable,
use an environment variable instead. The CLI has no plaintext file fallback.

The default origin is `https://wiregum.com`. Set `WIREGUM_BASE_URL` to
`https://develop.wiregum.com` or a local origin such as `http://localhost:3000`
before logging in to that environment. Each origin has one saved key.
Logging in with a live key replaces a saved test key for the same origin.

For scripts and CI, inject `WIREGUM_MERCHANT_KEY` through your secret manager.
When set, this variable takes precedence over the keyring, even if it is empty
or invalid. Unset it to use the saved key. Use a key issued by the selected origin.

Both `login` and `whoami` make one workspace request. With a valid key that lacks
`workspace:read`, the CLI infers the mode from the key prefix and reports
`workspace: null` in JSON. A rate limit error leaves the saved key unchanged.

Logout removes the saved key for the current origin without making a network
request. Environment variables remain active. To revoke a key, use Developers.

## Inspect your workspace

Use a key with the `workspace:read` scope.

```sh
wiregum workspace
wiregum workspace --json
wiregum workspace --json | jq -r '.data.slug'
```

Each invocation makes one request. The default output shows the project name, mode,
ID, slug, currency and locales. Use `--json` to preserve the entire API response,
including `mode` and `data`. Errors go to stderr. Exit codes are 0 for success,
1 for request or response failures and 2 for invalid usage or configuration.

## Browse products

Use a Merchant API key with the `products:read` scope. Both test and live keys
read the same catalog.

```sh
wiregum products list
wiregum products list --status active --limit 10
wiregum products list --sku "SHIRT-BLUE"
wiregum products list --json | jq -r '.data[].publicId'
wiregum products get "$PRODUCT_ID"
wiregum products get "$PRODUCT_ID" --json
```

Each list command fetches one page of up to 50 products by default. Set
`--limit` to a number from 1 to 100. To continue, repeat the same filters and
pass the displayed cursor with `--after`. In JSON, `nextCursor` is null on the last page.

Use the product's public ID from the list for `get`. The detail view includes
variant IDs, SKUs and titles. Use `--json` for the full record, including prices
and translations.

## Check inventory

Use a key with the `inventory:read` scope. Each row represents one variant.
Test and live keys read the same stock levels.

```sh
wiregum inventory list --available-lte 5
wiregum inventory list --available-lte 0 --json | jq -r '.data[].sku'
wiregum inventory list --sku "SHIRT-BLUE"
wiregum inventory list --product "$PRODUCT_ID" --limit 10
wiregum inventory list --updated-after 2026-12-01 --updated-before 2026-12-08
```

The threshold includes the specified quantity. Use zero to find variants with
no available units. Dates start at midnight UTC. Timestamps must include a time
zone. The start is inclusive and the end is exclusive.

Each call fetches one page (default 50, maximum 100). Keep the same filters and
use `--after` with the displayed cursor or the JSON `nextCursor` for the next page.

## Browse orders

Use a key with the `orders:read` scope. The key selects test or live orders.
Simulated orders are separate and do not appear in these results.

```sh
wiregum orders list --status paid --limit 10
wiregum orders list --created-after 2026-12-01 --created-before 2026-12-08
wiregum orders list --updated-after 2026-12-01T12:00:00Z --json
wiregum orders get "$ORDER_ID"
wiregum orders get "$ORDER_ID" --json | jq '.data.lineItems'
```

Pass the ID from the list to `get`. The order number is a display label.
Use `--status` with `draft`, `pending_payment`, `paid`, `fulfilling`, `shipped`,
`cancelled` or `refunded`. Status matching is case-insensitive.

Creation and update filters can be combined. Both ranges include their start and
exclude their end. Use UTC dates or timestamps with a time zone. Each request
fetches one page (default 50, maximum 100). Repeat the filters with `--after`
and the previous page's cursor to continue.

The detail view shows line items, discounts, shipping, tax and refunds. Terminal
output formats amounts in the order currency. JSON preserves the API's integer
amounts in minor units.

## Track shipments

Use a key with the `shipments:read` scope. The key selects test or live shipments.
Filter by the order ID shown by `wiregum orders list` or by shipment status.

```sh
wiregum shipments list --status in_transit
wiregum shipments list --order "$ORDER_ID"
wiregum shipments list --updated-after 2026-12-01 --limit 10
wiregum shipments list --order "$ORDER_ID" --json | jq '.data[].events'
```

Valid statuses are `draft`, `label_created`, `in_transit`, `delivered`, `failed`
and `returned`. Matching is case-insensitive. Use the same creation, update and
pagination options as for orders. Each invocation fetches one page.

A dash indicates a missing carrier or tracking number. Use `--json` for the
complete response, including the service, shipment dates and status history.

## Check API usage

```sh
wiregum usage
wiregum usage --json
wiregum usage --json | jq '.day.remaining'
```

All test and live keys in the project share the minute and 24-hour quotas.
Each check makes one request to `GET /api/v1/workspace` and counts toward both
limits. The remaining counts already reflect that request. To check usage
without consuming quota, project owners can open **Developers → API usage**.

The command reads quota headers only. A valid key without `workspace:read` can
still check usage. If the quota is exhausted, the command displays the wait
time and exits successfully when the headers are valid. It never retries.

The CLI builds the JSON result from the headers. Each of `minute` and `day`
contains `limit`, `remaining` and `resetAfterSeconds`. The top-level `waitSeconds`
is zero while requests remain in both windows. Otherwise it reports how long
to wait before the next request.

## Development

```sh
go fmt ./...
go test ./...
go vet ./...
```

## Release builds

Use GoReleaser 2.20.6 to check the configuration and build a local snapshot.
Run these commands from the repository root with an empty or absent `dist/` directory.

```sh
goreleaser check
goreleaser release --snapshot
```

Snapshots stay in `dist/`. The version printed by `wiregum version` includes the
short commit ID. A snapshot does not create a tag or upload files.

Pushing a version tag such as `v0.1.0` or `v0.1.0-rc.1` runs the checks and then
prepares a draft GitHub release. Review the notes and assets before publishing.
Keep `THIRD_PARTY_NOTICES.txt` in sync with the dependencies in the binaries.

Each release includes AMD64 and ARM64 archives for macOS (`darwin`), Linux and
Windows. Extract the archive for your platform and run `wiregum version` to
confirm the version. For example, the macOS ARM64 archive for `v0.1.0` is
`wiregum_0.1.0_darwin_arm64.tar.gz` and contains `wiregum`. Windows ZIP archives
contain `wiregum.exe`. Compare the SHA-256 digest of the downloaded archive
with its entry in `checksums.txt` before extracting it.

## License

[MIT](LICENSE)
