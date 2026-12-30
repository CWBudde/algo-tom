#!/usr/bin/env bash
# The known-drum study of docs/physical-objective-validation.md, Result 19: the
# profiled fit of Result 18, budget unchanged, against the model's own renders.
#
#   scripts/study-known-drum.sh <fitter> <seed>...
#
# <fitter> is the binary scripts/study-withheld.sh left behind, so that both
# studies are searched and scored by the same objective. One single-threaded
# search per drum and seed runs at low priority; finished ones are skipped.
#
# DRUMS names the drums, "fitted drawn" unless set; Result 21 uses random-1 to
# random-6. All of one call's searches run at once.
set -euo pipefail

usage="usage: study-known-drum.sh <fitter> <seed>..."
fitter="${1:?$usage}"
shift
: "${1:?$usage}"

cd "$(dirname "$0")/.."
out="fits/study-known-drum"
read -ra drums <<<"${DRUMS:-fitted drawn}"

takes() {
	for take in 02 04 06 07 08 09 10 12; do printf -- '-reference\n%s/v%s.wav\n' "$1" "$take"; done
	for take in 01 03 05 11; do printf -- '-holdout\n%s/v%s.wav\n' "$1" "$take"; done
}

fit() {
	local drum="$1" seed="$2"
	local name="$out/$drum-seed$seed"

	if [[ -s "$name.json" ]]; then
		echo "$name.json exists, skipping"
		return
	fi

	takes "$out/$drum" | GOMAXPROCS=2 xargs nice -n 10 "$fitter" -channel mono \
		-set SIZE=0.2032 -set DEPTH=0.2032 -profile-velocities -velocity-grid 12 \
		-restarts 1 -pop 12 -iterations 20 -seed "$seed" -progress 50 \
		-checkpoint "$name.checkpoint" -o "$name.partial" \
		>"$name.txt" 2>"$name.log"
	mv "$name.partial" "$name.json"
}

jobs=()
for drum in "${drums[@]}"; do
	go run ./scripts/known-drum "$drum" "$out/$drum"

	# What the right answer scores, which noise keeps from being zero.
	{
		takes "$out/$drum"
		cat "$out/$drum/bank.args"
	} | xargs "$fitter" -channel mono -profile-velocities -velocity-grid 12 \
		-report-only -o "$out/$drum-truth.json" >"$out/$drum-truth.txt" 2>&1

	for seed in "$@"; do
		fit "$drum" "$seed" &
		jobs+=($!)
	done
done

failed=0
for job in "${jobs[@]}"; do
	wait "$job" || failed=1
done
exit "$failed"
