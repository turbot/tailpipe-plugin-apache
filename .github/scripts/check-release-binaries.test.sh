#!/usr/bin/env bash
# Proves check-release-binaries.sh passes a good release and fails each bad one, with this repo's own code built each way.
# Run from the repo root; `go` and `file` must be on PATH. A dynamic binary needs cgo, so that case runs only on linux/amd64
# with a C compiler (CI), and says so when it skips.
set -euo pipefail

check=.github/scripts/check-release-binaries.sh
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
pin=$(awk '$1 == "toolchain" { print $2 }' go.mod)
failures=0

# build <dist> <arch> [env...]: builds the plugin for linux/<arch> into the folder GoReleaser would use, on the toolchain go.mod
# pins (GOTOOLCHAIN=auto, as .goreleaser.yml sets; a runner that set up Go has GOTOOLCHAIN=local), unless an env argument says otherwise.
build() {
  local dist=$1 arch=$2; shift 2
  mkdir -p "$dist/plugin-linux-${arch}_linux_$arch"
  env GOTOOLCHAIN=auto "$@" GOOS=linux GOARCH="$arch" go build -o "$dist/plugin-linux-${arch}_linux_$arch/tailpipe-plugin-apache.plugin" .
}

# expect <name> <pass|fail> <dist>: runs the check on a dist folder and compares its exit status.
expect() {
  local name=$1 want=$2 dist=$3 got=pass
  "$check" "$dist" >"$work/out" 2>&1 || got=fail
  if [ "$got" = "$want" ]; then
    echo "PASS: $name ($got as expected)"
  else
    echo "FAIL: $name wanted $want, got $got" >&2
    sed 's/^/    /' "$work/out" >&2
    failures=$((failures + 1))
  fi
}

build "$work/good" amd64 CGO_ENABLED=0
build "$work/good" arm64 CGO_ENABLED=0
expect "pure-Go amd64 and arm64 binaries on the pinned Go" pass "$work/good"

build "$work/one-arch" amd64 CGO_ENABLED=0
expect "an arm64 binary missing" fail "$work/one-arch"

mkdir -p "$work/empty"
expect "no binary at all" fail "$work/empty"

older="${pin%.*}.0"
if [ "$older" != "$pin" ]; then
  build "$work/old-go" amd64 CGO_ENABLED=0 GOTOOLCHAIN="$older"
  build "$work/old-go" arm64 CGO_ENABLED=0 GOTOOLCHAIN="$older"
  expect "binaries built with $older, not the pinned $pin" fail "$work/old-go"
else
  echo "SKIP: wrong Go version (the pin is already $older)"
fi

if [ "$(go env GOHOSTOS)/$(go env GOHOSTARCH)" = linux/amd64 ] && command -v gcc >/dev/null; then
  build "$work/dynamic" amd64 CGO_ENABLED=1
  build "$work/dynamic" arm64 CGO_ENABLED=0
  expect "a dynamically linked amd64 binary" fail "$work/dynamic"
else
  echo "SKIP: dynamic binary (needs linux/amd64 and gcc)"
fi

[ "$failures" = 0 ] || { echo "$failures case(s) failed" >&2; exit 1; }
