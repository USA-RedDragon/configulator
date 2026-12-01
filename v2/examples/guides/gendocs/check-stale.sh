#!/bin/sh
# Make stale copies of the generated files, then run each -check against them.
cd "$(dirname "$0")" || exit 1
mkdir stale
trap 'rm -rf stale' EXIT
cp README.md config.example.yaml stale
sed -i 's/`8080`/`9090`/' stale/README.md
sed -i 's/port: 8080/port: 9090/' stale/config.example.yaml

go tool configulator -type Config -markdown -markdown-file stale/README.md -env-prefix MYAPP_ -check
echo "exit status $?"
go tool configulator -type Config -sample -sample-file stale/config.example.yaml -check
echo "exit status $?"
go tool configulator -type Config -sample -sample-file config.example.yaml -check
echo "exit status $?"
