#!/bin/sh

workdir=$(mktemp -d) || exit 1
trap 'rm -rf "$workdir"' 0
trap 'exit 1' HUP INT TERM

status=0
: > "$workdir/summary"
for command do
	if sh -c "$command" > "$workdir/output" 2>&1; then
		printf 'PASS %s\n' "$command" >> "$workdir/summary"
	else
		status=1
		printf '== FAIL %s\n' "$command"
		cat "$workdir/output"
		printf '\n'
		printf 'FAIL %s\n' "$command" >> "$workdir/summary"
	fi
done

printf 'check summary:\n'
cat "$workdir/summary"
exit "$status"
