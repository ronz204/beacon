#!/bin/sh
set -eu

repository="ronz204/beacon"

fail() {
  echo "install: $1" >&2
  exit 1
}

if [ -n "${BEACON_RELEASE_URL:-}" ]; then
  base="$BEACON_RELEASE_URL"
elif [ -n "${BEACON_VERSION:-}" ]; then
  base="https://github.com/$repository/releases/download/$BEACON_VERSION"
else
  base="https://github.com/$repository/releases/latest/download"
fi

case "$(uname -s)" in
  Linux) os="linux" ;;
  Darwin) os="darwin" ;;
  MINGW* | MSYS* | CYGWIN*) fail "on Windows run scripts/install.ps1 in PowerShell" ;;
  *) fail "unsupported system: $(uname -s)" ;;
esac

case "$(uname -m)" in
  x86_64 | amd64) arch="amd64" ;;
  arm64 | aarch64) arch="arm64" ;;
  *) fail "unsupported architecture: $(uname -m)" ;;
esac

asset="beacon_${os}_${arch}.tar.gz"
target="${BEACON_INSTALL_DIR:-$HOME/.local/bin}"

if command -v curl >/dev/null 2>&1; then
  download() { curl -fsSL "$1" -o "$2"; }
elif command -v wget >/dev/null 2>&1; then
  download() { wget -q "$1" -O "$2"; }
else
  fail "curl or wget is required"
fi

if command -v sha256sum >/dev/null 2>&1; then
  digest() { sha256sum "$1" | cut -d ' ' -f 1; }
elif command -v shasum >/dev/null 2>&1; then
  digest() { shasum -a 256 "$1" | cut -d ' ' -f 1; }
else
  fail "sha256sum or shasum is required"
fi

work="$(mktemp -d)"
trap 'status=$?; rm -rf "$work"; exit $status' EXIT

echo "downloading $asset"
download "$base/$asset" "$work/$asset"
download "$base/checksums.txt" "$work/checksums.txt"

expected="$(grep " $asset\$" "$work/checksums.txt" | cut -d ' ' -f 1)"
[ -n "$expected" ] || fail "checksums.txt has no entry for $asset"
[ "$expected" = "$(digest "$work/$asset")" ] || fail "checksum mismatch for $asset"

tar -xzf "$work/$asset" -C "$work"
mkdir -p "$target"
install -m 755 "$work/beacon" "$target/beacon"

case ":$PATH:" in
  *":$target:"*) ;;
  *) echo "add $target to your PATH to use beacon" ;;
esac

"$target/beacon" --version
