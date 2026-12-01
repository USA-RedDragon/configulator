#!/bin/sh
# docs-run.sh runs a command for a docgen:output marker and keeps only part of
# its output. docgen has no filter, so a marker that must show some lines of a
# longer output goes through this script. A marker that shows all the output
# uses exec="cd dir && command" with exit=N instead, and does not need it.
# The command must exit 0, and must print a line that the filters keep.
#
#	scripts/docs-run.sh [-g pattern] [-e sed] [-n lines] [-t lines] dir command [arg...]
#
# -g  keep only lines that match pattern (grep -E)
# -e  edit each line with this sed expression (sed -E)
# -n  keep only the first lines lines
# -t  keep only the last lines lines
#
# The output is stdout and stderr together.
set -eu

pattern=
lines=
tail=
edit=
while getopts g:e:n:t: opt; do
	case $opt in
	g) pattern=$OPTARG ;;
	e) edit=$OPTARG ;;
	n) lines=$OPTARG ;;
	t) tail=$OPTARG ;;
	*) exit 2 ;;
	esac
done
shift $((OPTIND - 1))
[ $# -ge 2 ] || {
	echo "usage: docs-run.sh [-g pattern] [-e sed] [-n lines] [-t lines] dir command [arg...]" >&2
	exit 2
}

dir=$1
shift
[ -d "$dir" ] || {
	echo "docs-run.sh: no directory $dir" >&2
	exit 1
}
cd "$dir"

set +e
out=$("$@" 2>&1)
rc=$?
set -e
if [ "$rc" != 0 ]; then
	printf '%s\n' "$out" >&2
	echo "docs-run.sh: $* in $dir exited $rc, want 0" >&2
	exit 1
fi

if [ -n "$pattern" ]; then
	out=$(printf '%s\n' "$out" | grep -E -- "$pattern") || {
		echo "docs-run.sh: no line of $* in $dir matches $pattern" >&2
		exit 1
	}
fi
if [ -n "$edit" ]; then
	out=$(printf '%s\n' "$out" | sed -E -- "$edit")
fi
if [ -n "$lines" ]; then
	out=$(printf '%s\n' "$out" | sed -n "1,${lines}p")
fi
if [ -n "$tail" ]; then
	out=$(printf '%s\n' "$out" | tail -n "$tail")
fi
[ -n "$out" ] || {
	echo "docs-run.sh: $* in $dir printed nothing" >&2
	exit 1
}
printf '%s\n' "$out"
