#!/bin/sh
# Keep the entire installer in a function so a truncated pipe cannot run it.
install_wiregum() (
    set -eu
    fail() { printf 'wiregum: %s\n' "$*" >&2; exit 1; }
    for tool in curl tar awk mktemp; do
        command -v "$tool" >/dev/null || fail "Missing required command: $tool"
    done
    case "$(uname -s)" in
        Darwin) os=darwin ;;
        Linux) os=linux ;;
        *) fail "Use macOS or Linux, or install.ps1 on Windows." ;;
    esac
    case "$(uname -m)" in
        arm64|aarch64) arch=arm64 ;;
        x86_64|amd64) arch=amd64 ;;
        *) fail "Only AMD64 and ARM64 are supported." ;;
    esac

    dir=${WIREGUM_INSTALL_DIR:-"$HOME/.local/bin"}
    case "$dir" in
        /*) ;;
        *) fail "WIREGUM_INSTALL_DIR must be an absolute path." ;;
    esac
    target="$dir/wiregum"
    if [ -L "$target" ] || [ -d "$target" ]; then
        fail "Refusing to replace a symlink or directory at $target."
    fi
    mkdir -p "$dir"
    tmp=$(mktemp -d "$dir/.wiregum.XXXXXXXX")
    trap 'rm -rf "$tmp"' EXIT
    trap 'exit 1' HUP INT TERM

    base=https://github.com/getwiregum/wiregum-cli/releases
    download() {
        curl -q --proto '=https' --proto-redir '=https' -fsSL --connect-timeout 15 --max-time 120 -o "$2" "$1" ||
            fail "Download failed. Check your connection and that a stable release is available."
    }
    download "$base/latest/download/checksums.txt" "$tmp/checksums.txt"
    # Resolve the version once so a concurrent release cannot mix assets.
    entry=$(awk -v suffix="_${os}_${arch}[.]tar[.]gz$" '
        NF == 2 && length($1) == 64 && $1 ~ /^[a-fA-F0-9]+$/ &&
        $2 ~ ("^wiregum_[0-9]+[.][0-9]+[.][0-9]+" suffix) {
            print $1, $2
            count++
        }
        END { if (count != 1) exit 1 }
    ' "$tmp/checksums.txt") || fail "Expected one checksum for $os/$arch."
    expected=${entry%% *}
    asset=${entry#* }
    version=${asset#wiregum_}
    version=${version%%_*}
    printf 'Downloading WireGum CLI %s for %s/%s...\n' "$version" "$os" "$arch"
    download "$base/download/v$version/$asset" "$tmp/archive"
    if command -v sha256sum >/dev/null; then
        digest=$(sha256sum < "$tmp/archive")
    elif command -v shasum >/dev/null; then
        digest=$(shasum -a 256 < "$tmp/archive")
    else
        fail "Install sha256sum or shasum to verify the download."
    fi
    [ "${digest%% *}" = "$expected" ] || fail "SHA-256 checksum mismatch."
    tar -xOzf "$tmp/archive" wiregum > "$tmp/wiregum"
    [ -s "$tmp/wiregum" ] || fail "Missing executable in archive."
    chmod 755 "$tmp/wiregum"
    mv -f "$tmp/wiregum" "$target"
    printf 'Installed WireGum CLI %s at %s\n' "$version" "$target"
    if [ "$(command -v wiregum || true)" != "$target" ]; then
        printf 'Add %s to the front of your PATH, then run wiregum --help.\n' "$dir"
    else
        printf 'Run wiregum --help to get started.\n'
    fi
)

install_wiregum
