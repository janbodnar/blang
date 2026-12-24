#!/bin/sh
set -eu

case "${1-}" in
    "") ;;
    --tinygo) ;;
    *) echo "Usage: $0 [--tinygo]" >&2; exit 2 ;;
esac
if [ "$#" -gt 1 ]; then
    echo "Usage: $0 [--tinygo]" >&2
    exit 2
fi

cd "$(dirname "$0")"
build_dir=$(mktemp -d "${TMPDIR:-/tmp}/blang-wasm.XXXXXX")
trap 'rm -rf "$build_dir"' EXIT
trap 'exit 1' HUP INT TERM

goroot=$(go env GOROOT)
support="$goroot/lib/wasm/wasm_exec.js"
if [ ! -f "$support" ]; then
    support="$goroot/misc/wasm/wasm_exec.js"
fi
GOOS=js GOARCH=wasm go build -o "$build_dir/blang.wasm" ./wasm
cp "$support" "$build_dir/wasm_exec.js"
mv "$build_dir/blang.wasm" "$build_dir/wasm_exec.js" web/
echo "Standard Go build ($(go version))"
wc -c web/blang.wasm web/wasm_exec.js

if [ "${1-}" = --tinygo ]; then
    if ! command -v tinygo >/dev/null 2>&1; then
        echo "TinyGo build skipped: tinygo is not installed." >&2
    elif tinygo build -target=wasm -o "$build_dir/tinygo.wasm" ./wasm; then
        printf 'TinyGo experimental wasm bytes: '
        wc -c < "$build_dir/tinygo.wasm"
    else
        echo "TinyGo build failed; the standard Go build is available in web/." >&2
    fi
fi
