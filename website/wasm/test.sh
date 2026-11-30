#!/bin/sh
# Runs every example through the built playground wasm under Node and
# checks its output against pun run. Run build.sh first.
set -e
cd "$(dirname "$0")"
pg=$(cd ../public/playground && pwd)
# wasm_exec_node.js passes the environment on, and a CI one is too big for
# js/wasm, so the tools run with an empty one.
exec_js="env -i PATH=$PATH node $(go env GOROOT)/lib/wasm/wasm_exec_node.js"
pun=$(mktemp -d)/pun
go build -o "$pun" ../../cmd/pun
w=$(mktemp -d)
sed "s|.*|packagefile &=$pg/pkg/&.a|" "$pg/pkg/list.txt" >"$w/importcfg"
fail=0
for f in ../../examples/*.pun; do
	[ "$(basename "$f")" = server.pun ] && continue # serves forever
	cp "$f" "$w/main.pun"
	got=$( (
		$exec_js "$pg/pun.wasm" "$pg/pkg" "$w/main.pun" "$w/main.go" &&
			$exec_js "$pg/compile.wasm" -o "$w/main.a" -p main -complete -importcfg "$w/importcfg" -pack "$w/main.go" &&
			$exec_js "$pg/link.wasm" -o "$w/main.wasm" -importcfg "$w/importcfg" -buildmode=exe "$w/main.a" &&
			$exec_js "$w/main.wasm"
	) 2>&1) || true
	want=$("$pun" run "$f" 2>&1) || true
	if [ "$got" = "$want" ]; then
		echo "ok   $f"
	else
		echo "FAIL $f"
		echo "$got" | head -10
		fail=1
	fi
done
exit $fail
