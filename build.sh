#!/bin/sh
# Builds the GUI: ./build.sh [linux|windows] [amd64|arm64]
# Windows cross-compiles from anywhere; Linux needs cgo, so only the host arch builds.
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
target=${1:-linux}
arch=${2:-amd64}
case "$arch" in amd64|arm64) ;; *) echo 'Architecture must be amd64 or arm64.' >&2; exit 1 ;; esac
out="$root/dist/cyberchefgo-$target-$arch"
case "$target" in
    linux) cgo=1; flags='-s -w' ;;
    windows) cgo=0; flags='-s -w -H=windowsgui'; out="$out.exe" ;;
    *) echo 'Target must be windows or linux.' >&2; exit 1 ;;
esac
(cd "$root" && CGO_ENABLED=$cgo GOOS="$target" GOARCH="$arch" go build -trimpath "-ldflags=$flags" -o "$out" ./cmd/cyberchefgo)
printf 'Built: %s\n' "$out"
