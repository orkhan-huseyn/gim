#!/bin/sh
# Builds the playground into ../public/playground: the Pun compiler, Go's
# compiler and linker, all for WebAssembly, the js/wasm archives of the
# standard library (pkg/<import path>.a, listed in pkg/list.txt) and the
# wasm_exec.js loader. Everything comes from one Go toolchain, as the
# archives must match the compiler that reads them.
set -e
cd "$(dirname "$0")"
out=../public/playground
rm -rf $out && mkdir -p $out/pkg
export GOOS=js GOARCH=wasm
go build -trimpath -ldflags='-s -w' -o $out/pun.wasm .
go build -trimpath -ldflags='-s -w' -o $out/compile.wasm cmd/compile
go build -trimpath -ldflags='-s -w' -o $out/link.wasm cmd/link
go list -trimpath -export -deps -f '{{if .Export}}{{.ImportPath}} {{.Export}}{{end}}' std |
while read -r path file; do
	mkdir -p "$out/pkg/$(dirname "$path")"
	cp "$file" "$out/pkg/$path.a"
	echo "$path" >>$out/pkg/list.txt
done
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" $out/
