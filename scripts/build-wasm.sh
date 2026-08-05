#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
OUT_DIR="$ROOT_DIR/web/public"

mkdir -p "$OUT_DIR"

# Copy wasm_exec.js from Go installation
WASM_EXEC=""
for candidate in \
	"$(go env GOROOT)/lib/wasm/wasm_exec.js" \
	"$(go env GOROOT)/misc/wasm/wasm_exec.js"; do
	if [[ -f $candidate ]]; then
		WASM_EXEC="$candidate"
		break
	fi
done

if [[ -z $WASM_EXEC ]]; then
	echo "ERROR: wasm_exec.js not found under GOROOT=$(go env GOROOT)" >&2
	exit 1
fi

cp "$WASM_EXEC" "$OUT_DIR/wasm_exec.js"
# -s -w strip the symbol table and DWARF debug info: shaves several hundred KB
# off the WASM payload with no behaviour change. Used for both dev and CI builds
# so the two never drift apart.
GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o "$OUT_DIR/algo_tom.wasm" "$ROOT_DIR/cmd/wasm/"

# The demo's reference picker serves the committed CC BY 4.0 subset as static
# assets. They are copied rather than committed a second time: 9.3 MB of audio
# is already in reference/ and git has no reason to hold it twice. The
# destination is gitignored for the same reason.
#
# Only the tracked subset is copied, deliberately. A developer's own local packs
# under reference/ are not the repository's to redistribute, and a glob over the
# whole directory would quietly publish them to a GitHub Pages deploy.
REFERENCE_SRC="$ROOT_DIR/reference/tt08x08/lp/hd"
REFERENCE_OUT="$OUT_DIR/reference/tt08x08/lp/hd"

if [[ -d $REFERENCE_SRC ]]; then
	mkdir -p "$REFERENCE_OUT"
	copied=0
	for take in "$REFERENCE_SRC"/v[0-9][0-9].wav; do
		[[ -f $take ]] || continue
		cp "$take" "$REFERENCE_OUT/"
		copied=$((copied + 1))
	done
	cp "$ROOT_DIR/reference/CREDITS.md" "$OUT_DIR/reference/CREDITS.md"
	echo "Copied $copied reference takes to $REFERENCE_OUT"
else
	echo "WARNING: $REFERENCE_SRC not found; the demo's reference picker will be empty" >&2
fi

echo "Built $OUT_DIR/algo_tom.wasm"
echo "Copied $OUT_DIR/wasm_exec.js"
