#!/usr/bin/env bash
# Wall seconds of five ripwire CLI calls - the bound the repo-index tool has to answer under.
#
#   tools/measure/ripgwire-verb-latency.sh [repo]     # default: this repository
#
# The first call also pays whatever index the repository needs, so the pair for-cold / for-warm
# is the difference between a cold start and a warm lookup. The edit runs in a scratch directory
# holding one small Go file, so nothing in the repository is touched.
set -u
repo=${1:-$(git rev-parse --show-toplevel)}
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT

row() { # name, seconds, exit code, answer bytes
	printf '%-12s %8.2f s   rc=%s   answer=%s B\n' "$1" "$2" "$3" "$4"
}

timeit() {
	local name=$1
	shift
	local t0 t1 rc bytes secs
	t0=$(date +%s.%N)
	"$@" >"$out/$name.out" 2>&1
	rc=$?
	t1=$(date +%s.%N)
	bytes=$(wc -c <"$out/$name.out" | tr -d ' ')
	secs=$(awk -v a="$t0" -v b="$t1" 'BEGIN{printf "%.2f", b-a}')
	row "$name" "$secs" "$rc" "$bytes"
}

echo "repo: $repo"
echo "ripwire: $(ripwire --version | head -1)"
echo
timeit for-cold ripwire "$repo" --for="change the telegram callback query handler"
timeit for-warm ripwire "$repo" --for="change the telegram callback query handler"
timeit callers ripwire "$repo" --callers=registerAdvertMenu
timeit grep ripwire "$repo" --grep=applyMenuCommands

printf '%s\n' \
	"callers:registerAdvertMenu" \
	"grep:applyMenuCommands" \
	"grep:narrowMenuToDeclared" \
	"grep:registerAllowedUserFrom" \
	"impact:HandleCallbackQuery" \
	"uses:registerAdvertMenu" \
	"callers:registerAllowedUserFrom" \
	"grep:harnessCallIsWhole" >"$out/batch.txt"
timeit batch8 ripwire "$repo" --batch="$out/batch.txt"

mkdir -p "$out/scratch"
printf 'package main\n\nfunc greet() string {\n\treturn "old"\n}\n' >"$out/scratch/a.go"
printf 'func greet() string {\n\treturn "new"\n}\n' >"$out/payload.go"
cp "$out/scratch/a.go" "$out/before.go"
timeit edit ripwire "$out/scratch" --replace-symbol-body=greet --edit-payload="$out/payload.go"
echo
echo "scratch file after the edit:"
cat "$out/scratch/a.go"
echo "bytes outside the definition span (package line + blank + trailing newline), before vs after:"
head -c 13 "$out/before.go" | od -c | head -2
head -c 13 "$out/scratch/a.go" | od -c | head -2
