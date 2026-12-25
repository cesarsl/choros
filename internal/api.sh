#!/bin/sh
# Compare the working tree with a release using the same toolchain for both.
# With --check, fail when a declaration was removed or changed and is not
# listed in internal/api-breaking.txt. Additions always pass.
set -eu
check=false
if [ "${1:-}" = --check ]; then
	check=true
	shift
fi
if [ "$#" -gt 0 ]; then
	base=$1
else
	if ! base=$(git describe --tags --abbrev=0 --match 'v1.[0-9]*.[0-9]*' HEAD 2>/dev/null); then
		echo "No matching v1.* tag found; fetch tags or pass a base ref explicitly." >&2
		exit 1
	fi
fi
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
	exit 0
else
	status=$?
	[ "$status" = 1 ] || exit "$status"
	echo 'Review these changes for compatibility.'
	echo
	echo '```diff'
	cat "$tmp/diff"
	echo '```'
fi
[ "$check" = true ] || exit 0

# A changed declaration appears as a removal plus an addition.
sed -n '1,2d; s/^-//p' "$tmp/diff" > "$tmp/removed"
grep -v -e '^#' -e '^$' internal/api-breaking.txt > "$tmp/accepted" || [ $? = 1 ]
if grep -Fxv -f "$tmp/accepted" "$tmp/removed" > "$tmp/breaking"; then
	{
		echo "Breaking API changes since $base:"
		sed 's/^/-/' "$tmp/breaking"
		echo 'Restore these declarations, or list them in internal/api-breaking.txt if the break is intended.'
	} >&2
	exit 1
else
	status=$?
	[ "$status" = 1 ] || exit "$status"
fi
