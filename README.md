# algo-tom

A physically modelled double-headed tom, and the objective it is fitted with.

Two modal banks coupled through a lumped air cavity, Berger tension nonlinearity,
Hunt–Crossley contact and a three-band stochastic attack layer — plus the
nine-term perceptual distance that scores a candidate drum against a recording,
the feature extraction it is built on, and the tooling that measures how far
either can be trusted.

**[Live demo →](https://cwbudde.github.io/algo-tom/)** — the model running in the
browser next to the objective, with the matching drawn rather than described.

## What this is

This started as one experimental voice inside
[algo-drum](https://github.com/cwbudde/algo-drum), an algorithmic drum machine,
and outgrew it. What lives here is a research line with its own measurement
discipline: an evidence record in `docs/`, a committed calibration fixture that
every structural change is diffed against, a set of adoption gates measured from
the objective's own reproducibility, and a working paper.

algo-drum still ships the voice, and now consumes this module to do it.

## Quick start

```bash
just            # list every recipe
just dev        # build the WASM, then run the demo's dev server
just test       # the Go suite
just ci         # the full local gate — run this before pushing
```

The demo needs [bun](https://bun.sh); the offline tools need only Go 1.25.

## What is in here

| Package              |                                                                                                                                                                 |
| -------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `physical/`          | The model: modal banks, the two-head + cavity + Berger real-time solve, the attack layer, a versioned SI config, and an offline continuous-time reference solve |
| `physical/match/`    | The objective: feature extraction, decay fitting on a stationary noise floor, the nine-term distance, and subband ESPRIT for checking the fast estimator        |
| `physical/analysis/` | Offline report and suite generation; backs the committed calibration fixture                                                                                    |
| `physical/series/`   | Rank correlation over take series                                                                                                                               |
| `tomparams/`         | The normalized-knob → SI mapping. The **only** correct spelling of it — algo-drum imports this rather than keeping its own                                      |
| `wavio/`             | Mono 16-bit PCM WAV export                                                                                                                                      |

| Command                 |                                                                                                 |
| ----------------------- | ----------------------------------------------------------------------------------------------- |
| `cmd/fit-physical`      | Fits the parameter bank to one or more recordings (Mayfly)                                      |
| `cmd/measure-objective` | Measures the objective's own reproducibility floor and proposes the gates the weights invert    |
| `cmd/measure-tom`       | Turns recordings into the committable tables the protocol asks for                              |
| `cmd/compare-fits`      | Asks of the _search_ what `measure-objective` asks of the objective: does it agree with itself? |
| `cmd/analyze-physical`  | The analysis report and the CI-diffed calibration fixture                                       |
| `cmd/render-physical`   | Renders the voice to a WAV for offline auditioning                                              |
| `cmd/wasm`              | The `AlgoTom` browser API                                                                       |
| `cmd/gen-tomparams`     | Generates the demo's mirror of the parameter table                                              |

## Three things worth knowing before quoting a number

**A total is a property of a weight set.** Every weight is the reciprocal of a
measured adoption gate, so a term divided by its gate _is_ its additive
contribution and the nine ratios sum to the total. A term below 1.0 is inside the
objective's own measured noise and has not moved in any sense that means
anything — and two totals scored under different gate sets are not comparable.
This repository has made that mistake, which is why reports carry a fingerprint
of the weights they were scored under.

**A free parameter pinned against a stop is a bound, not a fit.** `fit-physical`
and `compare-fits` both flag it. Read it as evidence that the shipped range
excludes the optimum.

**A fitted per-take velocity is not a measurement.** Two searches over the same
sixteen takes returned velocity vectors correlating ρ = +0.15 _with each other_.
Velocity is a nuisance parameter this objective does not identify. What does
carry the reference series' dynamic ramp is the recordings themselves — crest
factor over the first 50 ms runs ρ = +0.91 against the file index.

[docs/physical-objective-validation.md](docs/physical-objective-validation.md) is
the evidence record, and it carries the results that have been superseded as well
as the ones that stand. Read it before quoting any fit number or gate.

## What is still open

[PLAN.md](PLAN.md) is the forward backlog — the P-numbered build phases with the
document that holds each one's evidence, the N-numbered work on the objective
itself, and the items that are closed on evidence and should not be re-opened.
Its numbers are cited from code comments and from `docs/`, so treat them as
stable identifiers rather than an ordering.

The headline open question is **N-series**: the objective cannot resolve much of
what it reports, one shared parameter bank is structurally wrong across a
velocity series, and `physicalTom.damping` pins against its stop in two
independent runs — a bound, not a fit.

## Versioning

`v0.x`. Nothing here is behind `internal/`, because algo-drum needs `physical`
and `tomparams` and hiding `match` would mean only this module's own commands
could ever score anything. Treat every exported name as movable until `v1`.

## Licence

MIT, except the committed reference recordings under `reference/`, which are
CC BY 4.0 — see [reference/CREDITS.md](reference/CREDITS.md) for provenance and
attribution.
