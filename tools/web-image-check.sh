#!/usr/bin/env bash
# web-image-check.sh <image>: start the image of the browser client and see that
# it serves a client that runs.
#
# What a build cannot tell: that the page's files are where the server looks for
# them, that it may read them as the user it runs as, and that the program starts.
# Needs curl and node.
set -euo pipefail

image=${1:?usage: web-image-check.sh <image>}
tool=${OCI:-docker}
dir=$(mktemp -d)
cid=$("$tool" run -d -p 127.0.0.1::8080 "$image")
trap '"$tool" rm -f "$cid" >/dev/null; rm -r "$dir"' EXIT
url=http://$("$tool" port "$cid" 8080/tcp | head -n 1)

fail() {
	echo "web-image-check: $*" >&2
	"$tool" logs "$cid" 2>&1 | tail -20 >&2
	exit 1
}

curl -fsS --retry 30 --retry-delay 1 --retry-all-errors -o "$dir/index.html" "$url/" 2>/dev/null || fail "no page at /"
grep -q 'main\.wasm' "$dir/index.html" || fail "the page at / is not the client's"
curl -fsS -o "$dir/wasm_exec.js" "$url/wasm_exec.js" || fail "no /wasm_exec.js"
type=$(curl -fsS -o "$dir/main.wasm" -w '%{content_type}' "$url/main.wasm") || fail "no /main.wasm"
[ "$type" = application/wasm ] || fail "a browser does not start a program of the type $type"

# The program as it was served, which says its version and ends.
version=$(node - "$dir" <<'JS'
const dir = process.argv[2];
require(dir + "/wasm_exec.js");
const go = new Go();
go.argv = ["client", "-version"];
WebAssembly.instantiate(require("fs").readFileSync(dir + "/main.wasm"), go.importObject)
	.then((program) => go.run(program.instance));
JS
) || fail "the program does not run"
[ -n "$version" ] || fail "the program does not say its version"
if grep -qi unknown <<<"$version"; then fail "the program does not know its version: $version"; fi

for text in LICENSE NOTICE THIRD_PARTY_NOTICES; do
	"$tool" cp "$cid:/usr/share/doc/goscape-client/$text" "$dir/" >/dev/null || fail "the image lacks $text"
done

echo "web-image-check: $image serves the client"
echo "$version" | head -3
