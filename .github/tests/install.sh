#!/bin/sh
# Exercise the installer against local release assets, including a failed update.
set -eu
fixtures=$(mktemp -d)
export fixtures
trap 'rm -rf "$fixtures"' EXIT
export WIREGUM_INSTALL_DIR="$fixtures/test bin"
export PATH="$fixtures:$PATH"

go build -o "$fixtures/wiregum" ./cmd/wiregum
asset="wiregum_0.1.0_$(go env GOOS)_$(go env GOARCH).tar.gz"
(
    cd "$fixtures"
    tar -czf "$asset" wiregum
    shasum -a 256 "$asset" > checksums.txt
)
cat > "$fixtures/curl" <<'MOCK'
#!/bin/sh
set -eu
while [ "$1" != -o ]; do shift; done
case "$3" in
    https://github.com/getwiregum/wiregum-cli/releases/latest/download/checksums.txt|\
    https://github.com/getwiregum/wiregum-cli/releases/download/v0.1.0/wiregum_*.tar.gz)
        cp "$fixtures/${3##*/}" "$2" ;;
    *) exit 1 ;;
esac
MOCK
chmod +x "$fixtures/curl"
sh < install.sh
target="$WIREGUM_INSTALL_DIR/wiregum"
"$target" version
printf 'old version' > "$target"
sh install.sh
cmp "$target" "$fixtures/wiregum"
printf 'corrupt' >> "$fixtures/$asset"
if sh install.sh; then exit 1; fi
cmp "$target" "$fixtures/wiregum"
