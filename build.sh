#!/bin/sh
set -eu

root=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
target=${1:-}
arch=${2:-amd64}
if [ -z "$target" ]; then
    printf 'Build target: [1] Windows (.exe)  [2] Linux\nChoose 1 or 2: '
    read -r choice
    case "$choice" in
        1) target=windows ;;
        2) target=linux ;;
        *) echo 'Choose 1 (Windows) or 2 (Linux).' >&2; exit 1 ;;
    esac
fi
case "$target" in windows|linux) ;; *) echo 'Target must be windows or linux.' >&2; exit 1 ;; esac
case "$arch" in amd64|arm64) ;; *) echo 'Architecture must be amd64 or arm64.' >&2; exit 1 ;; esac
if ! command -v go >/dev/null 2>&1; then
    echo 'Go 1.26.12 or later is required and must be on PATH.' >&2
    exit 1
fi
filename="cyberchefgo-$target-$arch"
[ "$target" != windows ] || filename="$filename.exe"
mkdir -p "$root/dist"
printf 'Building GOOS=%s GOARCH=%s CGO_ENABLED=0 ...\n' "$target" "$arch"
(cd "$root" && CGO_ENABLED=0 GOOS="$target" GOARCH="$arch" go build -trimpath '-ldflags=-s -w' -o "$root/dist/$filename" ./cmd/cyberchefgo)
printf 'Built: %s\n' "$root/dist/$filename"
