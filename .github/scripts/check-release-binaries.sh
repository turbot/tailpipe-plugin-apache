#!/usr/bin/env bash
# Checks the Linux binaries GoReleaser built into a dist folder, so a change that makes the release binary dynamic, or built with
# another Go version, fails before it merges (test-pr) and before a release goes out (test-candidate).
#
#   check-release-binaries.sh [--latest] [<dist dir>]     (default dist)
#
# Each Linux binary (amd64 and arm64) must be statically linked, so it runs on any Linux whatever its glibc, and must report the
# Go version go.mod pins on its `toolchain` line. With --latest, that pin must also be the newest patch of its Go line today:
# only a release needs that, so test-candidate asks and test-pr does not (a Go patch released mid-week must not fail every PR).
# `go` and `file` must be on PATH. A failed read or an empty folder fails the check; it never passes by finding nothing.
set -euo pipefail

latest=0
if [ "${1:-}" = "--latest" ]; then latest=1; shift; fi
dist=${1:-dist}
status=0

fail() { echo "FAIL: $*" >&2; status=1; }

# The pinned Go version, from go.mod's `toolchain` line. A repo with no such line gets whatever Go the runner picks, which is
# the drift this check exists to stop.
pin=$(awk '$1 == "toolchain" { print $2 }' go.mod)
if [ -z "$pin" ]; then
  echo "FAIL: go.mod has no toolchain line; pin the Go version there (for example: toolchain go1.26.12)" >&2
  exit 1
fi
echo "pinned Go version: $pin"

if [ "$latest" = 1 ]; then
  line=$(printf '%s\n' "$pin" | sed -E 's/^go([0-9]+\.[0-9]+)\..*$/\1/')
  versions=$(curl --fail --silent --show-error --retry 3 --retry-all-errors 'https://go.dev/dl/?mode=json&include=all')
  newest=$(printf '%s' "$versions" | jq -r '.[].version' | grep -E "^go${line//./\\.}\.[0-9]+$" | sort -V | tail -1 || true)
  if [ -z "$newest" ]; then
    echo "FAIL: found no go$line release at go.dev/dl" >&2
    exit 1
  fi
  if [ "$pin" != "$newest" ]; then
    fail "go.mod pins $pin but the newest patch of Go $line is $newest; bump the toolchain line"
  else
    echo "$pin is the newest patch of Go $line"
  fi
fi

[ -d "$dist" ] || { echo "FAIL: $dist is not a folder; build the release binaries first" >&2; exit 1; }

seen=""
for arch in amd64 arm64; do
  bins=$(find "$dist" -type f -name '*.plugin' -path "*linux*${arch}*" | sort)
  if [ -z "$bins" ]; then
    fail "no linux/$arch binary under $dist"
    continue
  fi
  for bin in $bins; do
    seen="$seen $bin"
    kind=$(file -b "$bin")
    case "$kind" in
      ELF*) ;;
      *) fail "$bin is not an ELF binary: $kind"; continue ;;
    esac
    case "$kind" in
      *"statically linked"*) echo "ok: $bin is statically linked" ;;
      *) fail "$bin is not statically linked: $kind" ;;
    esac
    reported=$(go version "$bin" | awk '{ print $2 }')
    if [ "$reported" = "$pin" ]; then
      echo "ok: $bin reports $reported"
    else
      fail "$bin reports ${reported:-no Go version} but go.mod pins $pin"
    fi
  done
done

[ -n "$seen" ] || fail "checked no binary"
exit "$status"
