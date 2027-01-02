#!/usr/bin/env bash
# The withheld-take study of docs/physical-objective-validation.md, Result 18:
# two arms with the same render budget, each fitted to half the committed series
# and scored on the other half, both ways round.
#
#   scripts/study-withheld.sh <seed> [output directory]
#
# ARMS names the arms, "profiled searched" unless set. Result 29 compares
# "profiled anchored", in a directory of its own. Result 34 adds "-pitch" to either,
# which searches with the pitch term.
#
# FOLDS names what is fitted, "1 2" unless set: the odd takes, the even takes, or "all"
# for all sixteen with none withheld. ITERATIONS overrides the length of every search.
# Result 36 uses both.
#
# NOISE=false scores as the results up to 36 were scored, without the noise of the
# recordings (Result 38).
#
# SET holds parameters in every search, as -set takes them: SET="AIR=1" (Result 41).
#
# The searches run side by side, one single-threaded one for each arm and fold, at low
# priority. Each writes a report, a log and a checkpoint, named after the reference
# class; running the script again skips finished ones. The fitter is built once for
# each directory, so that every search of a study is scored by the same objective.
set -euo pipefail

seed="${1:?usage: study-withheld.sh <seed> [output directory]}"
out="${2:-fits/study-withheld}"
class="tt08x08/lp/hd"
takes="reference/$class"

cd "$(dirname "$0")/.."
mkdir -p "$out"
[[ -x "$out/fit-physical" ]] || go build -o "$out/fit-physical" ./cmd/fit-physical
read -ra arms <<<"${ARMS:-profiled searched}"
read -ra folds <<<"${FOLDS:-1 2}"
read -ra held <<<"${SET:-}"

for arm in "${arms[@]}"; do
	case "$arm" in
	profiled | searched | anchored | profiled-pitch | anchored-pitch) ;;
	*)
		echo "study-withheld.sh: no arm is called $arm" >&2
		exit 2
		;;
	esac
done

for fold in "${folds[@]}"; do
	case "$fold" in
	1 | 2 | all) ;;
	*)
		echo "study-withheld.sh: no fold is called $fold" >&2
		exit 2
		;;
	esac
done

fit() {
	local arm="$1" fold="$2"
	shift 2

	local name="$out/${class//\//-}-$arm-fit-$fold-seed$seed"
	local -a files=()

	if [[ -s "$name.json" ]]; then
		echo "$name.json exists, skipping"
		return
	fi

	for take in $(seq -w 1 16); do
		if [[ $fold == all ]] || (((10#$take % 2 == 1) == (fold == 1))); then
			files+=(-reference "$takes/v$take.wav")
		else
			files+=(-holdout "$takes/v$take.wav")
		fi
	done

	for setting in ${held[@]+"${held[@]}"}; do
		files+=(-set "$setting")
	done

	# Geometry is what the pack states: 8" x 8".
	GOMAXPROCS=2 nice -n 10 "$out/fit-physical" "${files[@]}" -channel mono \
		-set SIZE=0.2032 -set DEPTH=0.2032 \
		-restarts 1 -pop 12 -seed "$seed" -velocity-grid 12 -progress 100 \
		-checkpoint "$name.checkpoint" -o "$name.partial" -reference-noise="${NOISE:-true}" "$@" \
		>"$name.txt" 2>"$name.log"
	mv "$name.partial" "$name.json"
}

# 24 + 37 x iterations candidates at this population. A profiled candidate costs
# 12 renders and a searched one 8, so 20 and 30 iterations are 9,168 and 9,072.
jobs=()
for fold in "${folds[@]}"; do
	for arm in "${arms[@]}"; do
		case "$arm" in
		profiled) fit "$arm" "$fold" -profile-velocities -iterations "${ITERATIONS:-20}" & ;;
		anchored) fit "$arm" "$fold" -profile-velocities -iterations "${ITERATIONS:-20}" -anchor-pitch & ;;
		profiled-pitch) fit "$arm" "$fold" -profile-velocities -iterations "${ITERATIONS:-20}" -pitch-term & ;;
		anchored-pitch) fit "$arm" "$fold" -profile-velocities -iterations "${ITERATIONS:-20}" -anchor-pitch -pitch-term & ;;
		searched) fit "$arm" "$fold" -iterations "${ITERATIONS:-30}" & ;;
		esac
		jobs+=($!)
	done
done

failed=0
for job in "${jobs[@]}"; do
	wait "$job" || failed=1
done
exit "$failed"
