#!/bin/sh
# docs-run.sh runs a command for a docgen:output marker and fails unless it
# exits with the wanted code, so a moved example or a new failure never
# leaves an empty or wrong block that docgen check accepts.
#
#	scripts/docs-run.sh [-x code] [-g pattern] [-e sed] [-n lines] [-t lines] [-s] dir command [arg...]
#
# -x  wanted exit code (default 0)
# -g  keep only lines that match pattern (grep -E)
# -e  edit each line with this sed expression (sed -E)
# -n  keep only the first lines lines
# -t  keep only the last lines lines
# -s  print "exit status N" last, as a shell shows it
#
# The output is stdout and stderr together, without the "exit status N" line
# that go run adds when the program fails.
set -eu

want=0
pattern=
lines=
tail=
edit=
status=
while getopts x:g:e:n:t:s opt; do
	case $opt in
	x) want=$OPTARG ;;
	g) pattern=$OPTARG ;;
	e) edit=$OPTARG ;;
	n) lines=$OPTARG ;;
	t) tail=$OPTARG ;;
	s) status=1 ;;
	*) exit 2 ;;
	esac
done
shift $((OPTIND - 1))
[ $# -ge 2 ] || {
	echo "usage: docs-run.sh [-x code] [-g pattern] [-e sed] [-n lines] [-t lines] [-s] dir command [arg...]" >&2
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
if [ "$rc" != "$want" ]; then
	printf '%s\n' "$out" >&2
	echo "docs-run.sh: $* in $dir exited $rc, want $want" >&2
	exit 1
fi

out=$(printf '%s\n' "$out" | sed '/^exit status [0-9]*$/d')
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
if [ -n "$status" ]; then
	[ -z "$out" ] || printf '%s\n' "$out"
	echo "exit status $rc"
	exit 0
fi
[ -n "$out" ] || {
	echo "docs-run.sh: $* in $dir printed nothing" >&2
	exit 1
}
printf '%s\n' "$out"
