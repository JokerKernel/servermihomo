#!/bin/sh
set -eu

usage() {
	printf '%s\n' '用法：sh scripts/build.sh [--only]' '  --only  使用现有资源构建，跳过资源下载'
}

case "${#}:${1-}" in
	0:) refresh_assets=true ;;
	1:--only) refresh_assets=false ;;
	1:-h|1:--help) usage; exit 0 ;;
	*) usage >&2; exit 2 ;;
esac

script_dir=$(CDPATH= cd "$(dirname "$0")" && pwd)
cd "$script_dir/.."

: "${GOCACHE:=$PWD/.cache/go-build}"
export GOCACHE
mkdir -p "$GOCACHE"

if [ "$refresh_assets" = true ]; then
	GOOS=linux go generate ./internal/assets
fi

version=${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || printf dev)}
commit=$(git rev-parse --short HEAD 2>/dev/null || printf unknown)
build_date=$(date -u '+%Y-%m-%dT%H:%M:%SZ')
ldflags="-X snailproxy/internal/version.Version=$version -X snailproxy/internal/version.Commit=$commit -X snailproxy/internal/version.BuildDate=$build_date"

GOOS=linux go build -ldflags "$ldflags" -o snailproxy ./cmd/snailproxy
