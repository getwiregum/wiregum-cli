# WireGum CLI

A command-line interface for the [WireGum Merchant API](https://wiregum.com/docs/merchant-api).

This early development build supports help and version information. Both commands run offline and require no API key.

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

## Development

```sh
go fmt ./...
go test ./...
go vet ./...
```

## License

[MIT](LICENSE)
