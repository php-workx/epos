#!/usr/bin/env bash
set -euo pipefail

if [[ $# != 1 ]]; then
    echo "Usage: $0 /absolute/path/to/epos" >&2
    exit 2
fi
binary=$1
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
cd "$scratch"
"$binary" --version
id=$("$binary" new "Release smoke" --type task)
[[ -n "$id" ]]
"$binary" show "$id" | grep -F 'Release smoke'
"$binary" ready | grep -F "$id"
"$binary" validate "$id"
"$binary" close "$id"
ready=$("$binary" ready)
if grep -F "$id" <<< "$ready"; then
    echo 'Closed ticket unexpectedly remains ready' >&2
    exit 1
fi
