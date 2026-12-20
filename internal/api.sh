#!/bin/sh
# Compare the working tree with a release using the same toolchain for both.
set -eu
base=${1:-$(git describe --tags --abbrev=0 --match 'v1.[0-9]*.[0-9]*' HEAD)}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git archive --format=tar --output="$tmp/base.tar" "$base"
mkdir "$tmp/base"
tar -xf "$tmp/base.tar" -C "$tmp/base"
go build -o "$tmp/api" internal/api.go
(cd "$tmp/base" && "$tmp/api") > "$tmp/before"
"$tmp/api" > "$tmp/after"
printf '### Public API compared with %s (%s)\n\n' "$base" "$(go env GOVERSION)"
if diff -U0 -L "$base" -L current "$tmp/before" "$tmp/after" > "$tmp/diff"; then
	echo 'No exported declaration changes.'
else
	status=$?
	[ "$status" = 1 ] || exit "$status"
	echo 'Review these changes for compatibility.'
	echo
	echo '```diff'
	cat "$tmp/diff"
	echo '```'
fi
