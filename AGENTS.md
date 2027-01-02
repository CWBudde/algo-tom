# AGENTS.md

This file provides guidance to ai agents (Claude Code, Codex etc.) when working with code in this repository.

## Project Overview

algo-tom is a physically modelled double-headed tom and the objective it is fitted
with, extracted from [algo-drum](https://github.com/cwbudde/algo-drum) so that the
model, the measurement discipline and the evidence record have a home of their
own. algo-drum consumes this module for its physical Tom voice.

Two products come out of one Go module: the offline research tooling under
`cmd/`, built for the host architecture, and a WebAssembly demo that runs the
model *and* the objective in the browser.

## Build Commands

`just` (or `just --list`) prints the current recipe list; the justfile is the
primary dev interface and the authority on what each gate actually runs.

```bash
just dev             # build the WASM, then the demo's dev server
just build           # build the WASM, then the production bundle → web/dist/
just test            # the Go suite
just test-purego     # build and test the portable path — see below
just gen-tomparams   # regenerate the TS mirror of the parameter table (CI diffs it)
just gen-physical-reference   # regenerate the calibration fixture (CI diffs it)
just fmt             # treefmt (gofumpt, gci, shfmt, prettier)
just lint            # golangci-lint against the js/wasm target, plus tools/paper-figures
just ci              # the full local gate — run this before pushing
just web-e2e         # Playwright against a production build (not part of `ci`)
```

`just ci` mirrors `.github/workflows/ci.yml`; treat a green `just ci` as the bar.
`bench-physical-wasm` needs `just` >= 1.29 for `[positional-arguments]`.

### Tests

There is a real test suite; run it before claiming a change works.

```bash
go test ./...                      # the model, the objective, the analysis tooling
go build -tags purego ./...        # the portable path compiles
go test -tags purego ./physical/...# and is numerically correct
GOOS=js GOARCH=wasm go build ./... # the browser target compiles

cd web
bun run test       # Vitest over the pure modules: scales, bessel, format, knobMath
bun run test:e2e   # Playwright: builds WASM + a production bundle, serves it on
                   # :4173, then drives the real demo in headless Chromium
```

## The model (`physical/`)

Modal banks per head (`modes.go`), the two-head + lumped-cavity + Berger-tension
real-time model (`double_head.go`), the P2 linear single-head reference
(`single_head.go`), the three-band stochastic attack layer that covers what modal
synthesis cannot reach, decaying at rates read off the head's own loss law
(`attack.go`), a versioned SI-valued config with a migration chain (`config.go`),
and an offline continuous-time reference solve (`frequency_response.go`).

The elementwise half of the midpoint solve is factored into `midpoint.go` with an
AVX2 kernel beside it (`midpoint_amd64.{go,s}`, `!purego`) and a portable
fallback (`midpoint_noasm.go`). The shipped voice is js/wasm and always takes the
fallback, so the assembly only runs in the offline tools. **The kernel is
bit-exact against the Go reference, and that is a requirement rather than a
courtesy:** the calibration fixture and the rendered-WAV digest both compare
exactly, so no FMA and no reassociation (`midpoint_exact_test.go` pins it).

### The portable path is what ships

`midpoint_amd64.{go,s}` is the only architecture-specific code in this repository
or in algo-drum, and the rule it establishes applies to whatever joins it.

**Every `!purego`/arch-gated file needs a portable twin, and the twin is the one
that ships.** The browser gets js/wasm, which is not amd64, so it takes
`midpoint_noasm.go` every time; the assembly runs only in the offline tools. The
asymmetry that follows is the trap: a developer machine and the CI runner are
both amd64, so `go test ./...` compiles the assembly tier and **never compiles
the portable file at all**. Left alone, a new `_amd64.s` could land beside a
broken twin and every gate would stay green.

**So CI gates both.** `just test-purego` and the `purego` job in `ci-go.yml` run
`go build -tags purego ./...` and `go test -tags purego ./physical/...`. `./...`
for the build because the tag is a repo-wide convention and a future gated file
anywhere must compile under it; only `physical/...` for the test because that is
the one tree where the tag selects different code, and a wider run would
recompile an identical program. Both digests,
`TestMidpointKernelMatchesReferenceExactly` and
`TestAxisymmetricResonantHeadIsBitExact` pass unchanged under the tag, so the
portable kernel and the AVX2 kernel agree bit-for-bit on the amd64 host.

**`purego` on amd64 is a stand-in, not the shipped target**, and the distance is
measured rather than assumed: under `GOOS=js GOARCH=wasm` the render digests
`TestCouplingDisabledMatchesTheShippedEngine` and `TestCoupledRenderIsBitExact`
**do not reproduce** — the coupled render hashes `51a1d5d6…` against the
committed `86bc4756…`, the uncoupled one `e982d32c…` against `9090a197…`. The
same two tests pass on amd64 under `-tags purego`, so this is the *target*, not
the fallback.

**And it is not this repository's code — it is `math.Exp`.** Go ships an
FMA-accelerated `exp_amd64.s`, selected at run time on any CPU with AVX+FMA, and
`-tags purego` does not reach into the standard library to turn it off. Probed
directly, `math.Exp(1.7)` is `4015e552770df8a7` on amd64 and `…a6` on js/wasm —
one ULP — and `math.Pow(55.5, 1.37)` differs by two, `math.Pow` being built on
`Exp`/`Log`. The loss laws call `Exp` per mode per sample, so one ULP is all it
takes. **No repository-level build tag can close this**, which is why the
`purego` job is the gate and js/wasm is not: a js/wasm test job would need its
own digests and its own fixture, a second set of committed facts to keep in step
with the first. `scripts/bench-wasm.sh` (`just bench-physical-wasm`) is how you
run the js/wasm test binary under Node when you want to look. **The consequence
is worth stating plainly: the committed digests and
`testdata/physical-reference-v2.json` are amd64 facts, and the audio the browser
makes is not bit-identical to them.**

**The fixture is generated under `-tags purego`, and that is not optional.**
algo-fft picks its kernels by CPU, so without the tag two amd64 machines disagree
in the last digits and CI passes or fails by which runner it lands on.

## The knob mapping (`tomparams/`)

`tomparams.Config` is **the only correct spelling** of the normalized-knob → SI
mapping. It lives in its own package, depending on `physical` and nothing else,
because both algo-drum's engine and this repository's offline tools must reach
it: a tool that reimplemented the mapping would be measuring a different
instrument than the one that ships, and nothing but ears would catch it.

algo-drum consumes it through **type aliases** (`type ParamSpec =
tomparams.Spec`), not defined types, so that exactly one `Map`, one `ByteStep`
and one default derivation exist anywhere. A defined type would fork `Map`, and a
drifted `Map` silently retunes the shipped sound.

`web/src/model/format.ts` holds the one unavoidable second implementation — a
browser knob must show metres while the engine is told a position — and it is
answered by a test rather than by care: every spec in the generated table carries
both its shipped SI constant and the normalized position Go derived for it, and
`map(spec, spec.default)` must return the former. That includes the **detent**,
which is easy to miss: `Map` returns `Shipped` verbatim within half a persistence
byte of `Default`, because persistence quantises to one byte and 0.4648
round-trips as 0.4667.

## The objective (`physical/match/`)

What a fit is scored with, and the instrument that judges that instrument.

- `features.go` — the fast estimator `cmd/fit-physical` runs per candidate (FFT
  peak picking, heterodyned envelopes).
- `decay.go` — fits each partial's ring time as an exponential standing on a
  stationary noise floor (Karjalainen et al., JAES 50(11), 2002) rather than a
  straight line through a truncated trace. `slowestSupportedT60` carries the
  admissibility criterion: **evidence is the fall, not the duration** — ISO
  3382's ≥20 dB inside the fit window.
- `noise.go` — reads the noise a recording ends in, band by band, so that the spectral
  envelope can add it to a render before comparing. Most bands of a take are down to
  their noise within half a second, and until Result 38 the objective rewarded a render
  for imitating it. It is part of the fingerprint: totals from before compare with none
  from after, and `-reference-noise=false` gives the old ones.
- `distance.go` — the nine-term perceptual distance, aggregated as a trimmed RMS
  and weighted by reciprocals of measured reproducibility gates
  (`AdoptionGates`). A term at its gate contributes exactly 1.0, so **a total is
  a property of a weight set** and totals from different gate sets are not
  comparable.
- `explore.go` — the exploration surface: `Explain`, `DecayTrace`, `Spectrum`,
  `OverGates`, `DecodeReference`. See below.
- `esprit.go` / `linalg.go` — subband ESPRIT with a stabilisation sweep,
  deliberately **not** in any fit loop: high resolution, seconds per extraction,
  used to establish what the fast estimator is getting wrong. `linalg.go` holds
  the dense complex eigen/least-squares routines it needs, which exist because no
  linear-algebra dependency belongs in a module compiled for js/wasm.

### The exploration surface is wrappers, never reimplementations

`explore.go` exists so the demo can *draw* the objective rather than only
evaluate it, and every function in it runs the code a fit already runs. This is
not a style preference. A chart whose spectrum came from its own FFT, or whose
decay curve came from its own envelope, would be drawing something other than
what the objective scored — and it would look right, because both would be
plausible pictures of the same recording.

So: `Distance` and `Explain` share one body, and `Explain(...).Terms` *is*
`Distance(...)` by construction. `measureDecays` and `DecayTrace` share
`buildDecayTrace` + `readDecay`, so `trace.T60Seconds` equals the corresponding
`Partials[i].T60Seconds` **exactly**, which `TestDecayTraceAgreesWithExtract`
pins. `LoadReference` is a two-line wrapper over `DecodeReference`.

`OverGates` is there for a subtler reason, and it is worth keeping: `Terms` is
keyed by *unit* (`partialFrequencyCents`) and `Weights` by *term name*
(`partialFrequency`), so the obvious object-wise division across the JSON
boundary yields `undefined` nine times over and a chart of blanks. Doing the
pairing in Go means it is made once, in the package that defines both.

## The tools

| Tool | What it is for |
| ---- | -------------- |
| `cmd/measure-tom/` | Turns recordings into the committable tables [docs/physical-measurement-protocol.md](docs/physical-measurement-protocol.md) asks for, through the same code a fit scores with. `-high-resolution` adds the ESPRIT table, `-series` (`just measure-series`) treats takes as an ordered set, and `-jitter-manifest` separates repeated-hit per-mode variation from strike-level detuning and coincident-channel estimator noise |
| `cmd/measure-objective/` | Measures the objective's reproducibility floor and proposes the gates `DefaultWeights` inverts. It scores each channel of a **coincident** stereo pair against the other through `match.Distance` itself, so the floor is measured by the shipped code rather than a reimplementation of it, and it refuses a spaced pair, where the disagreement would be two arrival times |
| `cmd/fit-physical/` | Searches the parameter bank for the drum closest to a recording. `-inspect` reads a running checkpoint and stops, emitting the full report without disturbing the run. `-floor` states the measured floor to read the total against, and has no default because a floor is a property of a reference set. `-profile-velocities` solves each take's velocity instead of searching for it, and `-holdout` scores the finished bank on takes it was not fitted to, beside what a real recording would have scored. `-anchor-pitch` solves the batter tension from the takes' measured pitch instead of searching for it. Every report states the pitch of each take and its render, warns of every take where they differ by more than 100 cents, and calls the fit off pitch when half of them do |
| `cmd/compare-fits/` | Asks of the **search** what `measure-objective` asks of the objective: does it agree with itself? Refuses reports scored under different weight sets. Shows each fit's pitch against the recording's, flags one that is off, counts the single takes that are, and says "not recorded" for a report older than the check |
| `cmd/analyze-physical/` | The analysis report and the reference fixture (`just gen-physical-reference`; CI diffs it) |
| `cmd/render-physical/` | Renders the voice to a WAV for offline auditioning |
| `physical/series/` | Rank correlation over take series |

**Every term is reported over its adoption gate.** `weight = 1/gate`, so a term
divided by its gate *is* its additive contribution to the total, and the total is
the plain sum of the nine ratios. A ratio below 1.0 is inside the objective's own
measured noise and has not moved in any sense that means anything. Reports also
carry a fingerprint of the weight set they were scored under, because **a total
is a property of a weight set** and comparing across two of them is meaningless —
a mistake this repository has actually made.

**A free parameter pinned against a stop is a bound, not a fit.** `fit-physical`
and `compare-fits` both flag any non-fixed parameter within 1 % of 0 or 1. Read
it as evidence that the shipped range excludes the optimum. `physicalTom.damping`
trips this in two independent runs.

**Gates are hand-edited.** `measure-objective` proposes; a human applies. There is
deliberately no generated or CI-diffed gate fixture — a gate is a judgement about
what counts as agreement, and it should cost a person a decision.

## Fitting discipline

`-reference` is repeatable, and every take given is fitted by **one shared bank**
with **one free strike velocity each**, scored as the mean of the per-take
distances (`just fit-physical-series <directory>`). A single-file run is a
diagnostic, since with one recording the contact parameters and the Berger
nonlinearity trade freely against an assumed strike. `-set` pins a parameter in
its own unit (metres, N/m) where `-fix` takes a normalized position; the geometry
of a committed pack is pinned this way, read off `reference/<WxH>/`.

**Read the pitch before the total.** No term of the objective states what note the
drum sounds, and a search often settles where the model's (1,1) sits on the
recording's (0,1): a drum about a fifth too low, with a total like any other.
Seven of the eight fits of Result 18 are off pitch. The report prints the lowest
strong partial of every take and of its render and warns when the fit is off. Two
fits in different basins are two different drums, so do not compare their totals.

`-anchor-pitch` prevents it: the batter tension is no longer a dimension but is
solved for every candidate, so that the model's own coupled (0,1) sounds at the
pitch read off the takes. It is off by default, refuses takes that share no pitch,
and is part of the checkpoint fingerprint. It holds every candidate to the
reading, a wrong one included, so check the reading it prints. Use it for takes that
share a pitch: without it all eight searches of Result 29 ended flat. It gives the right
note and not a lower total, and the attack noise or a slack resonant head can still
sound below it, so read the pitch check anyway. `-pitch-term` also scores the note; it
stays optional after two studies without a verdict, does not replace the anchor, and its
totals compare with no others. See Results
26, 29, 34 and 35 of
[docs/physical-objective-validation.md](docs/physical-objective-validation.md).

**Anything a fit produces is named after the reference it was made against.**
`just fit-physical` derives `fits/fit-tt08x08-lp-hd-v08.{json,checkpoint}` from
the path and `just fit-physical-series` derives
`fits/fit-tt08x08-lp-hd-series.{json,checkpoint}` from the directory; a hand-run
`-o` must carry at least the drum/tuning/style class. A fit report is only
meaningful beside the recording it targeted — the gates, the totals and the whole
partial table are properties of that drum at that tuning, and they do not
transfer between sets.

Parallelism is one goroutine per restart and nothing below it: the takes, the
feature extraction and the FFTs inside one evaluation are sequential, so
`-restarts N` occupies N cores and no more. Throughput is memory-bandwidth bound
rather than core bound — on a 12-core machine 1/4/11 restarts measured
1.0×/1.8×/2.9× aggregate.

## What the takes do and do not tell you

The reference series was played by hand with velocity in mind, which means
**velocity is not the only thing that varied between strikes** — position, mallet
angle and contact obliquity moved too, and the fit has nowhere to put them.

- **The file order is never read as evidence.** The v01…v16 labelling is a claim,
  so reversing the take list leaves the cost bit-identical.
- **Searched per-take velocities are not a measurement of anything**, and were
  once described as an independent measurement of the file order. Two searches
  over the same sixteen takes (5,002 and 8,976 evaluations, totals 15.835 and
  15.186) returned velocity vectors correlating **ρ = +0.15 with each other**,
  −0.07 and −0.05 with the file index, and −0.22 and −0.18 with the takes' own
  attack brightness: a search fills those sixteen dimensions with noise. Solved with
  `-profile-velocities` their **order** repeats, at ρ = +0.86 or more between any two
  of eight searches, but their values do not (Result 36).
- **What does measure the order is the recordings alone.** Crest factor over the
  first 50 ms from the onset runs **ρ = +0.91** against the file index and attack
  balance **ρ = +0.85**, both gain-invariant and so unharmed by the per-file peak
  normalisation that leaves absolute level at ρ = +0.16. Read a velocity ramp off
  these, never off a fit. (The coefficient is +0.91…+0.93 for every window
  between 20 and 80 ms, so it is the quantity that carries the trend, not the
  window; `just measure-series` prints the shipped 50 ms figure.)
- **Scatter or trend — pick the right reduction.** `measure-tom`'s repeatability
  block summarises scatter across takes, which is right for repeats at one
  dynamic and wrong for a deliberate ramp, where a clean monotone trend reads as
  enormous "spread". `-series` reduces the same takes as an ordered set and
  reports rank correlation against the take index instead. Both are printed;
  neither is the default reading.
- **One shared bank is structurally wrong across the series.** On
  `tt08x08/lp/hd` the 358 Hz partial's level relative to the fundamental scatters
  over 14.8 dB (sd 3.5 dB), and a partial at 255.7 Hz is absent from all nine of
  v01–v09 and present in six of the seven of v10–v16 at a consistent height (sd
  0.7 dB). A mode that switches on above a strike level is a nonlinear signature,
  not a positional one — so the loud takes are not the quiet takes scaled up, and
  a single linear bank fitted to both must compromise in exactly the spectrum and
  level terms that dominate the residual.

## The demo (`web/`)

React 19 + Vite, mirroring algo-drum's stack. What is specific to this one:

**Two Go runtime instances of one binary.** Go's js/wasm is single-threaded, so
concurrency comes from two runtimes rather than goroutines:
`web/src/model/audioWorker.ts` holds the live `DoubleHead` and serves the
`AudioWorkletNode`; `web/src/model/analysisWorker.ts` runs everything FFT-heavy —
`extract`, `explain`, `decayTrace`, `spectrum`, the sweep loop — where a
multi-second call stalls nothing audible. The module is compiled **once** on the
main thread and the `WebAssembly.Module` posted to both.

**The parameter bank lives on the main thread and is pushed to both.** The
analysis runtime holds its own drum, and a sweep or an extraction is only about
the drum the user can hear if the two agree.

**`REQUIRED_METHODS` is checked at load.** `algo_tom.wasm` is a gitignored,
unhashed artefact and caches version it independently of the hashed JS bundle, so
a stale binary otherwise loads happily and throws
`AlgoTom.<name> is not a function` on some later user action. algo-drum has been
bitten by exactly this.

**`scripts/build-wasm.sh` copies only the tracked reference subset.** A glob over
`reference/` would publish a developer's own local packs — which are not this
repository's to redistribute — to a public Pages deploy.

**Panel notes are part of the deliverable.** Nearly every number the demo shows
is a measurement with a caveat attached, and a panel that shows the number
without the caveat teaches the wrong thing. `glideCents` is the sharpest case: it
is zero both when the drum does not bend and when no partial survived the glide
probes, and only `glideMeasured` tells them apart.

## The design record

Read [docs/physical-objective-validation.md](docs/physical-objective-validation.md)
before quoting any fit number or adoption gate — it is the evidence record for
how far the objective can be trusted, and it carries the results that have been
superseded as well as the ones that stand.

| Document | Subject |
| -------- | ------- |
| [physical-model-research.md](docs/physical-model-research.md) | The literature the model is built from |
| [physical-calibration.md](docs/physical-calibration.md) | Calibration and the microphone model |
| [physical-cavity.md](docs/physical-cavity.md) | The lumped cavity and the two-head coupling |
| [physical-nonlinearity.md](docs/physical-nonlinearity.md) | Berger tension, the tanh cap, discrete-gradient passivity |
| [physical-contact.md](docs/physical-contact.md) | The strike: prescribed half-sine and Hunt–Crossley |
| [physical-excitation-gap.md](docs/physical-excitation-gap.md) | What the excitation could not reach |
| [physical-hybrid.md](docs/physical-hybrid.md) | Why the attack layer exists; quality tiers |
| [physical-product-integration.md](docs/physical-product-integration.md) | How the voice reaches a product |
| [physical-measurement-protocol.md](docs/physical-measurement-protocol.md) | How a recording becomes a committable table |
| [physical-objective-validation.md](docs/physical-objective-validation.md) | How far the fitting objective can be trusted |
| [physical-measured-fit.md](docs/physical-measured-fit.md) | The measured fit results and their gates |
| [physical-tom-review.md](docs/physical-tom-review.md) | The measured review the P8 work came from |
| [physical-sound-audit.md](docs/physical-sound-audit.md) | Listening audit of the rendered voice |
| [physical-real-instrument-departures.md](docs/physical-real-instrument-departures.md) | What the model is not, and the gate for adding it |
| [reference/CREDITS.md](reference/CREDITS.md) | Licence and provenance (CC BY 4.0). Recordings are laid out `reference/<drum>/<tuning>/<style>/v<NN>.wav`; `reference/` is otherwise gitignored, and only the 8"x8" low-pitch head-strike subset (`tt08x08/lp/hd`) is tracked |

`docs/paper/` holds a Typst working paper on the matching method (`just paper`);
`tools/paper-figures/` draws its figures and is its **own Go module**,
deliberately: matplotlib-go's graphics tree and its FreeType-linking raster
backend have no business in this module's go.mod, and `go mod tidy` ignores the
`purego` build tag the pure-Go rasteriser needs.

## Key Dependencies

Versions below are the pinned ones in `go.mod` / `web/package.json` — check those
files rather than trusting this list after a bump.

- **Go 1.25**
- **[algo-dsp](https://github.com/cwbudde/algo-dsp)** — biquad filters and
  metrics used by the physical analysis
- **[algo-fft](https://github.com/cwbudde/algo-fft)** — the FFT backend, used
  directly by the analysis and matching code
- **[mayfly](https://github.com/cwbudde/mayfly)** — the optimiser behind
  `cmd/fit-physical`
- **React 19 / Vite 8 / bun** for the demo, with the same TypeScript 7-and-6
  alias split algo-drum documents (the native TS 7 compiler type-checks;
  `typescript-eslint` needs the TS 6 compiler API)
- **treefmt**, **golangci-lint** (v2 config schema) — always lint against the
  `js/wasm` target, since `cmd/wasm/main.go` is invisible on the host GOOS

## Deployment

GitHub Actions builds the WASM + demo and deploys `web/dist/` to GitHub Pages,
gated on a successful CI run for the same commit (`deploy.yml` uses
`workflow_run`, since `needs:` cannot express a cross-workflow dependency).
