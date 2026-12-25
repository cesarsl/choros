#!/bin/sh
# Report statement-weighted coverage, including tests from other packages.
set -eu
tmp=$(mktemp -d)
trap 'rm -f "$tmp/public.out" "$tmp/internal.out" "$tmp/gen.out" "$tmp/functions"; rmdir "$tmp"' EXIT

grep -v '/internal/' "$1" > "$tmp/public.out"
grep -E '^mode:|/internal/' "$1" | grep -v '/internal/gen/' > "$tmp/internal.out" || :
grep -E '^mode:|/internal/gen/' "$1" > "$tmp/gen.out"

report() {
	go tool cover -func="$2" > "$tmp/functions"
	total=$(awk '/^total:/ {print $NF}' "$tmp/functions")
	test -n "$total"
	printf '| %s | %s |\n' "$1" "$total"
	if [ -n "${3:-}" ]; then
		awk -v actual="$total" -v floor="$3" 'BEGIN {exit (actual+0 < floor+0)}' || {
			echo "$1 coverage $total below $3%" >&2
			failed=1
		}
	fi
}

failed=0
echo '| Scope | Statement coverage |'
echo '|---|---:|'
report 'Public packages' "$tmp/public.out" "${MIN_PUBLIC_COVERAGE:-}"
if grep -q '/internal/' "$tmp/internal.out"; then
	report 'Internal helpers' "$tmp/internal.out"
fi
report 'Generator' "$tmp/gen.out" "${MIN_GEN_COVERAGE:-}"
report 'Repository' "$1"
exit "$failed"
