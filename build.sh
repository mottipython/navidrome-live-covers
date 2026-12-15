#!/bin/sh
# Build live-covers.ndp with TinyGo in a container. Needs the Navidrome PDK checkout in nd-src/.
set -e
cd "$(dirname "$0")"
[ -d nd-src/plugins/pdk/go ] || {
  git clone -q --depth 1 --filter=blob:none --sparse https://github.com/navidrome/navidrome.git nd-src
  git -C nd-src sparse-checkout set plugins/pdk/go
}
podman run --rm --user root --cpus 6 --memory 6g -v "$PWD":/src:Z -w /src/plugin docker.io/tinygo/tinygo:latest \
  sh -c 'export HOME=/tmp GOFLAGS=-mod=mod; go mod tidy && tinygo build -o plugin.wasm -target wasip1 -buildmode=c-shared .'
rm -f plugin/live-covers.ndp
zip -j -q plugin/live-covers.ndp plugin/manifest.json plugin/plugin.wasm
echo "built plugin/live-covers.ndp"
