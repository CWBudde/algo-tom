set shell := ["bash", "-uc"]

export GOPRIVATE := "github.com/cwbudde"

# Default recipe - show available commands
default:
    @just --list

# ── Formatting ───────────────────────────────────────────────────────────────

# Format all code (Go + frontend) using treefmt
fmt:
    treefmt --allow-missing-formatter

# Check if code is formatted correctly
check-formatted:
    treefmt --allow-missing-formatter --fail-on-change

# ── Go ───────────────────────────────────────────────────────────────────────

# Run the Go linter (WASM target), then the nested figure-tool module.
#
# The WASM target because cmd/wasm is `js && wasm`-gated and invisible to the
# linter on the host GOOS. tools/paper-figures is its own module and needs the
# `purego` tag to resolve the raster backend, so it cannot ride along on the
# main invocation.
lint:
    GOOS=js GOARCH=wasm GOCACHE="${GOCACHE:-/tmp/gocache}" GOMODCACHE="${GOMODCACHE:-/tmp/gomodcache}" GOLANGCI_LINT_CACHE="${GOLANGCI_LINT_CACHE:-/tmp/golangci-lint-cache}" golangci-lint run --timeout=2m ./...
    cd tools/paper-figures && GOCACHE="${GOCACHE:-/tmp/gocache}" GOMODCACHE="${GOMODCACHE:-/tmp/gomodcache}" GOLANGCI_LINT_CACHE="${GOLANGCI_LINT_CACHE:-/tmp/golangci-lint-cache}" golangci-lint run --build-tags purego --timeout=2m ./...

# Run the Go linter with auto-fix (WASM target)
lint-fix:
    GOOS=js GOARCH=wasm GOCACHE="${GOCACHE:-/tmp/gocache}" GOMODCACHE="${GOMODCACHE:-/tmp/gomodcache}" GOLANGCI_LINT_CACHE="${GOLANGCI_LINT_CACHE:-/tmp/golangci-lint-cache}" golangci-lint run --fix --timeout=2m ./...

# Run the Go test suite
test:
    go test ./...

# Build and test the portable, non-assembly path — the one the browser ships.
#
# physical/midpoint_noasm.go is `!amd64 || purego`, so on any amd64 machine —
# this one, and the CI runner — it is not compiled by `just test` at all and the
# AVX2 tier is the only kernel under test. The shipped voice is js/wasm and
# always lands on the portable file, so without this recipe the code that
# actually reaches a listener is build-checked and numerically untested.
#
# `./...` for the build because the tag is a repo-wide convention that any future
# gated file anywhere must keep compiling under; only `./physical/...` for the
# test because that is the only tree where the tag selects different code, and a
# wider run would recompile an identical program. Mirrors the `purego` job in
# ci-go.yml.
test-purego:
    go build -tags purego ./...
    go test -tags purego ./physical/...

# Physical-model benchmarks on the host architecture.
#
# Deliberately not part of `ci`: there is no measured run-to-run floor for these
# numbers on a CI runner, and this repository does not ship gates it has not
# measured.
bench-physical:
    go test -run '^$' -bench . ./physical/

# The same benchmarks on js/wasm — the target the voice actually ships to.
#
# Needs the wrapper script because wasm_exec.js caps argv+environ at 4096 bytes;
# see scripts/bench-wasm.sh. Extra arguments are forwarded to `go test`, e.g.
# `just bench-physical-wasm -run '^$' -bench . -benchtime 20x ./physical/`.
# Not part of `ci`, for the same unmeasured-floor reason as `bench-physical`.
#
# `[positional-arguments]` plus `"$@"` rather than `{{ ARGS }}`, and the
# difference is not cosmetic. `{{ ARGS }}` interpolates the arguments into the
# recipe line as *text*, which bash then re-parses: a `-bench` pattern
# containing `(A|B)` — an ordinary Go benchmark regex, and the exact shape
# needed to select a subset of the nonlinear benchmarks — dies with a shell
# syntax error before a single iteration runs. `"$@"` hands the arguments to
# the script as an argument vector, so no regex metacharacter, space or quote
# in a caller's pattern is ever seen by the shell.
#
# Needs just >= 1.29 for the attribute.
[positional-arguments]
bench-physical-wasm *ARGS:
    bash scripts/bench-wasm.sh "$@"

# Ensure go.mod / go.sum are tidy
check-tidy:
    GOARCH=wasm GOOS=js go mod tidy
    git diff --exit-code go.mod go.sum

# ── Generated artefacts ──────────────────────────────────────────────────────

# Build the WASM binary, copy wasm_exec.js and the tracked reference takes
build-wasm:
    bash scripts/build-wasm.sh

# Regenerate the TypeScript mirror of the tom's parameter table
gen-tomparams:
    go run ./cmd/gen-tomparams -o web/src/model/tomParams.generated.ts
    cd web && bunx prettier@3.9.5 --write src/model/tomParams.generated.ts

# Fail if the generated parameter table is stale (Go table changed without `just gen-tomparams`)
check-tomparams: gen-tomparams
    git diff --exit-code web/src/model/tomParams.generated.ts

# Regenerate the deterministic physical-model calibration metrics
#
# `purego` because algo-fft otherwise picks its kernels by CPU, and two amd64
# machines then disagree in the last digits. amd64 only: an arm64 host fuses
# multiply-adds, so take the values from the diff CI prints.
gen-physical-reference:
    go run -tags purego ./cmd/analyze-physical -suite -o testdata/physical-reference-v2.json

# Fail if the physical-model calibration metrics are stale.
#
# 152 KB of deterministic renders and analyses over the whole suite. Nothing in
# the mapping, the modal bank, the cavity solve or the render can move without
# this showing it, which makes it the strongest behaviour gate in the repository.
check-physical-reference: gen-physical-reference
    git diff --exit-code testdata/physical-reference-v2.json

# ── Fitting and measurement ──────────────────────────────────────────────────

# Fit the tom's parameter bank to a recorded hit.
#
# Minutes, not seconds, so it is deliberately not part of `just ci`. See
# docs/physical-measured-fit.md.
#
# Reports and checkpoints go to fits/, audio to renders/; both are gitignored
# and created on demand, so nothing a run produces lands in the project root.
#
# **Every fit file carries the reference it was made against**, so this recipe
# derives its own names rather than taking them: reference/tt08x08/lp/hd/v08.wav
# gives fits/fit-tt08x08-lp-hd-v08.{json,checkpoint}. A fit report is only
# meaningful beside the recording it targeted — the gates, the totals and the
# whole partial table are properties of that drum at that tuning — and a
# directory of fit-report.json, fit-v2.json, fit-final.json says nothing about
# which. Hand-run commands should follow the same rule; see AGENTS.md.
#
# The progress log is stderr, which the tool does not open, so redirect it into
# fits/ under the matching name:
#
#   just fit-physical reference/tt08x08/lp/hd/v08.wav 2> fits/fit-tt08x08-lp-hd-v08.log
#
# The default reference is the committed, CC BY 4.0, 8"x8" tom at **low** pitch
# and mid velocity — see reference/CREDITS.md for licence, provenance and the
# measured properties.
#
# -channel mono is spelled out rather than left implicit because the choice is
# load-bearing. This pair is *coincident* (peak inter-channel correlation at 0
# samples of lag on thirteen of the sixteen and 1 sample on the rest), so
# averaging it is a clean reduction — a single sample at 48 kHz is 21 µs and
# combs nothing in band. A spaced pair must never be summed; the demo's reference
# picker explains why at length. A -channel in {{args}} comes later on the
# command line and still wins.
#
# **The drum's geometry is pinned, not fitted.** Every committed pack states its
# shell as <diameter>x<depth> inches in the directory name, so this recipe reads
# it off the path and passes it as -set SIZE=/-set DEPTH= in metres. Leaving them
# free let the search answer an 8"x8" recording with a 12" head on a 20 cm shell —
# the shipped defaults — and then report the result as a fit. Two parameters of
# eighteen become constants, and they are two the recording cannot argue with.
#
# Derived rather than typed so it cannot drift from the reference: point the
# recipe at another pack and the geometry follows. A recording outside
# reference/<WxH>/ has no geometry to read, so the recipe leaves both free and
# says so — that is the honest default for an unknown drum.
#
# One hit does not identify this model's parameters — the fit wants the whole
# sixteen-velocity series jointly, which is what `just fit-physical-series` runs.
# Treat a single-file run as a diagnostic.
fit-physical reference="reference/tt08x08/lp/hd/v08.wav" *args="":
    #!/usr/bin/env bash
    set -euo pipefail
    slug="$(printf '%s' '{{reference}}' | sed -e 's|^reference/||' -e 's|\.wav$||' -e 's|/|-|g')"
    geometry=()
    if [[ '{{reference}}' =~ reference/[a-z]*([0-9]+)x([0-9]+)/ ]]; then
        diameter="$(awk -v inches="${BASH_REMATCH[1]}" 'BEGIN { printf "%.4f", inches * 0.0254 }')"
        depth="$(awk -v inches="${BASH_REMATCH[2]}" 'BEGIN { printf "%.4f", inches * 0.0254 }')"
        geometry=(-set "SIZE=$diameter" -set "DEPTH=$depth")
        echo "geometry from the path: ${BASH_REMATCH[1]}\" x ${BASH_REMATCH[2]}\" = $diameter m x $depth m" >&2
    else
        echo "no <diameter>x<depth> in the reference path: SIZE and DEPTH stay free" >&2
    fi
    go run ./cmd/fit-physical -reference '{{reference}}' -channel mono \
        "${geometry[@]}" \
        -o "fits/fit-$slug.json" -checkpoint "fits/fit-$slug.checkpoint" {{args}}

# Fit one parameter bank jointly to a whole velocity series.
#
# This is the fit whose result is worth quoting. `just fit-physical` scores a
# bank against a single hit, which does not identify this model: the strike
# velocity is itself fitted, so one recording leaves the contact parameters and
# the Berger nonlinearity free to trade against how hard the drum is assumed to
# have been hit. A series pins that trade — sixteen takes, one shared bank, and
# one velocity per take.
#
# **The file order is not used as evidence, and this matters.** The takes are
# named v01…v16 in what the pack says is increasing strike order, but they were
# played by hand and nothing verified the labelling. So each take carries its own
# free velocity, no take is constrained to be harder than the one before it, and
# a series whose middle files are swapped costs the fit nothing.
#
# Sixteen takes is sixteen renders and sixteen feature extractions per candidate,
# so this is roughly sixteen times a single-file run: hours, not minutes. It
# checkpoints like any other fit, so an interrupt keeps what it found — and the
# checkpoint fingerprint carries the take list *in order*, since the velocities
# occupy the tail of every stored position and a re-ordered list would hand each
# take another take's velocity without saying so.
#
# The directory names the drum, so geometry is read off it exactly as
# fit-physical does, and the fit is named after the series rather than a file.
fit-physical-series directory="reference/tt08x08/lp/hd" *args="":
    #!/usr/bin/env bash
    set -euo pipefail
    slug="$(printf '%s' '{{directory}}' | sed -e 's|^reference/||' -e 's|/$||' -e 's|/|-|g')"
    takes=()
    for wav in $(ls '{{directory}}'/*.wav | sort); do
        takes+=(-reference "$wav")
    done
    if [[ ${#takes[@]} -eq 0 ]]; then
        echo "no .wav files under {{directory}}" >&2
        exit 1
    fi
    geometry=()
    if [[ '{{directory}}' =~ reference/[a-z]*([0-9]+)x([0-9]+)/ ]]; then
        diameter="$(awk -v inches="${BASH_REMATCH[1]}" 'BEGIN { printf "%.4f", inches * 0.0254 }')"
        depth="$(awk -v inches="${BASH_REMATCH[2]}" 'BEGIN { printf "%.4f", inches * 0.0254 }')"
        geometry=(-set "SIZE=$diameter" -set "DEPTH=$depth")
        echo "geometry from the path: ${BASH_REMATCH[1]}\" x ${BASH_REMATCH[2]}\" = $diameter m x $depth m" >&2
    else
        echo "no <diameter>x<depth> in the reference path: SIZE and DEPTH stay free" >&2
    fi
    echo "fitting $(( ${#takes[@]} / 2 )) takes jointly" >&2
    go run ./cmd/fit-physical "${takes[@]}" -channel mono \
        "${geometry[@]}" \
        -o "fits/fit-$slug-series.json" -checkpoint "fits/fit-$slug-series.checkpoint" {{args}}

# Derive the measurement tables from recordings of a real drum.
#
# The capture protocol is docs/physical-measurement-protocol.md. Like
# fit-physical this can be pointed at files that are not in the repository, so it
# is not part of `just ci`; unlike fit-physical its output is meant to be
# committed.
measure-tom +files:
    go run ./cmd/measure-tom -o tom-measurements.json {{files}}

# Reduce a set of takes as an ordered *series* rather than as repeats.
#
# `measure-tom` alone summarises scatter across takes, which is the right
# reduction for repeats at one dynamic and the wrong one for a deliberate
# velocity ramp: there a clean monotone trend reads as enormous "spread". This
# adds the rank correlation of each measured quantity against the take index,
# and the cross-take partial correspondence table — which is what makes a
# partial that is present in some takes and absent in others visible at all.
#
# The take order is a claim, not a measurement (AGENTS.md). Correlating against
# it tests that claim; it never assumes it.
measure-series directory="reference/tt08x08/lp/hd":
    #!/usr/bin/env bash
    set -euo pipefail
    slug="$(echo "{{directory}}" | sed 's#^reference/##; s#/#-#g')"
    go run ./cmd/measure-tom -channel mono -series \
        -o "fits/measure-$slug-series.json" {{directory}}/v*.wav

# Compare two or more fit reports: do two runs of the search agree?
#
# cmd/measure-objective asks this of the objective and calls the disagreement
# the floor. This asks it of the search, which has the larger opportunity to
# disagree with itself — it is stochastic and it is stopped by hand. The headline
# is the rank correlation of the per-take fitted velocities: a quantity two runs
# cannot agree on is not a measurement, and nothing may be read off it.
#
# It refuses reports scored under different weight sets, because a total is a
# property of its weights and comparing across them is meaningless.
compare-fits +reports:
    go run ./cmd/compare-fits {{reports}}

# ── The paper ────────────────────────────────────────────────────────────────

# Regenerate the derived artefact behind the paper's model figures.
#
# Unlike testdata/physical-reference-v2.json this is not CI-diffed: it is a paper
# artefact, regenerated deliberately when the model changes, in the same way the
# committed PNGs are. Everything in it is closed-form — the modal bank and the
# continuous-time cavity solve — so it needs no render and no recording.
paper-data:
    go run ./cmd/analyze-physical -paper-data -o docs/paper/model-data.json

# Regenerate the paper's figures.
#
# tools/paper-figures is its own module so that matplotlib-go's graphics tree
# stays out of this module's go.mod; `purego` selects its pure-Go rasteriser, so
# this needs no FreeType headers. comb.png is not produced here: it is measured
# from the two channels of a recording the repository does not contain.
#
# The default report is the one the committed fit figures were drawn from — the
# run the paper's @results reads, total 11.252. It matters: passing a different
# report silently redraws bands/decay/partials/terms.png from a fit the prose
# does not describe, and the figures carry no record of which run made them.
#
# Fit reports are gitignored, so this recipe needs a local fit run first. The
# committed PNGs, not this recipe, are what lets the paper build from the
# repository alone.
paper-figures report="fits/fit-final-prescribed.json":
    report="$(realpath {{report}})"; \
    cd tools/paper-figures && go run -tags purego . \
        -report "$report" \
        -model-data "{{justfile_directory()}}/docs/paper/model-data.json" \
        -o "{{justfile_directory()}}/docs/paper/figures"

# Regenerate the two figures of the paper's @refit chapter.
paper-figures-refit report="fits/s3-right-prescribed.json":
    report="$(realpath {{report}})"; \
    cd tools/paper-figures && go run -tags purego . \
        -report "$report" -suffix -refit -only terms,decay \
        -o "{{justfile_directory()}}/docs/paper/figures"

# Build the model-matching paper (docs/paper/paper.typ -> PDF).
#
# Needs typst on PATH. Deliberately not part of `just ci`: the figures are
# committed, so the PDF is reproducible from the repository alone, but nothing
# in the build depends on it.
paper:
    cd docs/paper && typst compile --root . \
        --input revision="$(git rev-parse --short HEAD)" \
        paper.typ physical-tom-matching.pdf

# ── The demo ─────────────────────────────────────────────────────────────────

# Install frontend dependencies
web-install:
    cd web && bun install

# Type-check the frontend
web-typecheck:
    cd web && bun run typecheck

# Frontend unit tests (Vitest)
web-test:
    cd web && bun run test

# Frontend lint (ESLint)
web-lint:
    cd web && bun run lint

# End-to-end smoke test against the production build (Playwright)
web-e2e:
    cd web && bun run test:e2e

# Build the WASM binary, then run the Vite dev server
dev: build-wasm
    cd web && bun run dev

# Build the production demo (WASM + Vite)
build: build-wasm
    cd web && bun run build

# Preview the production build locally
preview: build
    cd web && bun run preview

# ── Quality gates ────────────────────────────────────────────────────────────

# Run all CI checks, mirroring .github/workflows/ci.yml.
#
# A green `just ci` must mean the same thing as a green CI run. web-e2e is
# deliberately not here — it builds WASM and a production bundle and drives a
# real browser, which is its own workflow rather than part of the fast gate.
ci: check-formatted lint check-tidy check-tomparams check-physical-reference test test-purego web-typecheck web-lint web-test

# Remove build artefacts
clean:
    rm -rf web/dist web/public/algo_tom.wasm web/public/wasm_exec.js web/public/reference

# Auto-fix what can be auto-fixed, then format
fix: lint-fix fmt
