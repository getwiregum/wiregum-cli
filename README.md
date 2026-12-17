# WireGum CLI

A command-line interface for the [WireGum Merchant API](https://wiregum.com/docs/merchant-api).

Use `wiregum workspace` to check which project and mode your Merchant API key selects. Help and version information are available offline.

## Run from source

Use a supported Go release compatible with the minimum version in [go.mod](go.mod). Run these commands from the repository root.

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

## Inspect your workspace

Set `WIREGUM_MERCHANT_KEY` in your environment to a key with the `workspace:read` scope.
The CLI defaults to `https://wiregum.com`. For staging or local development, set
`WIREGUM_BASE_URL` to `https://develop.wiregum.com` or `http://localhost:3000`
and use a key issued by that environment.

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

## Development

```sh
go fmt ./...
go test ./...
go vet ./...
```

## License

[MIT](LICENSE)
