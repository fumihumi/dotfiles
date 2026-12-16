#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")"
tools_dir="$PWD"
repo_dir="$(cd ../.. && pwd)"
bin_dir="$repo_dir/.bash/bin"

usage() {
    echo '使い方: ./build.sh [build|test] [ツール名 ...]'
}

action=build
case "${1:-}" in
    build|test) action="$1"; shift ;;
    -h|--help|help) usage; exit 0 ;;
esac

if [[ $# -eq 0 ]]; then
    for module in "$tools_dir"/*/go.mod; do
        [[ -f "$module" ]] || continue
        set -- "$@" "$(basename "$(dirname "$module")")"
    done
fi

mkdir -p "$bin_dir"
for tool in "$@"; do
    if [[ "$tool" == *[!a-zA-Z0-9_-]* || ! -f "$tools_dir/$tool/go.mod" ]]; then
        echo "不明なツール: $tool" >&2
        exit 1
    fi
    echo "$action: $tool"
    if [[ "$action" == test ]]; then
        (cd "$tools_dir/$tool" && go test -race ./...)
    else
        (cd "$tools_dir/$tool" && go build -trimpath -o "$bin_dir/$tool" .)
    fi
done
