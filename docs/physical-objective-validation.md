# Validating the fitting objective against itself

Written **2026-08-01**. This document is the evidence record for one question that
had never been asked: **how much of what the fitting objective reports is real?**

It is deliberately narrow. The _conclusions_ drawn from these measurements live in
[`docs/physical-measured-fit.md`](physical-measured-fit.md) and in `PLAN.md` §P10;
this file holds the **method, the commands to reproduce it, and the raw numbers**,
so that the conclusions elsewhere can be checked rather than believed. Nothing
here should be restated at length elsewhere — link to it instead.

> **Which drum these numbers are from (2026-08-01).** Everything below Result 1
> was measured on `reference/tt08x08/mp/hd/`, the medium-pitch head strikes. The
> project's reference has since moved to the **low-pitch** set,
> `reference/tt08x08/lp/hd/`, chosen on the sound. Two things follow, and the
> distinction between them is the whole point of this document:
>
> - **The gate measurement has been redone on the new set** and the shipped gates
>   are the low-pitch ones. The comparison, and the finding that came out of it —
>   the glide term's floor improves by a factor of 120 on a drum whose fundamental
>   outlives the estimator's late probe — are in
>   [`reference/CREDITS.md`](../reference/CREDITS.md) and in
>   [`physical-measured-fit.md`](physical-measured-fit.md). It refutes this
>   document's standing assumption that the floor is a property of the estimator
>   alone; it is a property of estimator _and_ target.
> - **Results 5, 8 and 10 have now been re-measured** on the low-pitch set through
>   the post-N17 estimator — **Result 11**, which supersedes them and is what
>   should be quoted. **Results 2, 3 and 6 have not**, and cannot be without
>   rewriting tooling that was never committed; Result 11's last subsection says
>   which and why. Results 2 onward remain true statements about the medium-pitch
>   set with working reproduction commands. Re-running them is `PLAN.md` N16.
> - **Every result below, Result 10 included, was measured through the analysis
>   and decay windows that shipped before `PLAN.md` N17** — `analysisSeconds` 1.2
>   and `decayFitEndSeconds` 0.60. Those are now 2.0 and 1.60, and the estimator
>   they front has changed with them: a ring time must now be supported by a
>   20 dB fall inside its own window, and the decay refinement is bounded per
>   partial instead of spanning the whole window. This is a second, independent
>   reason not to quote a number here without re-running it.
>
>   **The gates are no longer among them.** `cmd/measure-objective` was re-run on
>   `reference/tt08x08/lp/hd/v*.wav` through the post-N17 estimator on
>   2026-08-01 and the gates in `DefaultWeights` are that measurement — partial
>   decay 0.6 → 0.55, glide 10 → 30, unmatched and spurious 0.3 → 0.25, the rest
>   unchanged. Read the comment on `DefaultWeights` for the four-column table; the
>   floor is now **6.32 median / 8.25 p90** (6.23 / 8.16 since the tail-window
>   repair, Result 16), so **no total below it means anything**. It was first recorded here as 6.54 / 7.86, from a run made minutes
>   before the gates were edited — right per term, wrong in the totals, which are a
>   property of the weight set. The p90 moves _up_ under the tighter gates for the
>   reason Result 7 already gave: a tighter gate is a heavier weight.
>
>   That re-run is also what found the one N17 defect nothing in N17 could see.
>   The per-partial refinement bound had no lower limit, so a fast partial's level
>   became unidentifiable, one bad fit re-based the whole level table, and the
>   glide floor went from 2.3 ¢ to 286 ¢ with four other terms following it.
>   `minimumRefinementSpanSeconds` in `internal/physical/match/decay.go` records
>   the measurement and the repair. The lesson generalises: **an estimator change
>   justified by a stability measurement has to be checked against a
>   reproducibility one**, because the two can move in opposite directions and
>   this one did.
>
>   Direction was reasoned about before it was measured, and Result 11 settles
>   both guesses: `f^-0.52` steepened to **`f^-0.70`**, as predicted; the
>   fast-versus-ESPRIT disagreement **widened** rather than narrowing, though on a
>   different drum, so the prediction is untested rather than refuted.

## Why this was needed

Every judgement on the physical path had been made by
`internal/physical/match`'s nine-term distance: three adoption gates (partial
frequency 25 cents, partial decay 0.25, spectral envelope 4 dB), six rounds of
intervention against them, and a standing conclusion that the model had hit a
ceiling. The objective's own **reproducibility had never been measured**. There
was no bootstrap, no jackknife, no repeat-measurement figure, and no error bar on
any term anywhere in the repository.

## The method

A stereo recording of one drum hit contains **two observations of the same
acoustic event**. Reducing each channel independently and scoring one against the
other gives a direct empirical floor: no model can be expected to match a
recording more closely than the recording matches itself.

`cmd/fit-physical -report-only` runs `match.Extract` on the chosen reduction,
writes the reduced feature vector into the report's `target` field, scores the
shipped defaults and stops — seconds, not minutes. So the whole experiment is two
extractions and one distance evaluation:

```bash
go run ./cmd/fit-physical -reference reference/tt08x08/mp/hd/v08.wav \
    -channel left  -report-only -o /tmp/target-left.json
go run ./cmd/fit-physical -reference reference/tt08x08/mp/hd/v08.wav \
    -channel right -report-only -o /tmp/target-right.json
# then evaluate match.Distance(target_right, target_left)
```

The distance was evaluated by a standalone reimplementation of `match.Distance`,
**validated bit-exactly** before use: recomputing the shipped fit's terms from its
own report reproduces all ten to within 10⁻¹⁵. That validation must be repeated if
`distance.go` changes, or the numbers below stop meaning anything.

Two details of the real matcher that a naive reimplementation gets wrong, and
which materially change the result:

- matching is **greedy over all pairs sorted by cents, without replacement** — a
  candidate partial cannot match two reference partials;
- the match tolerance **widens with reference index**, `120 × (1 + 0.15 i)` cents,
  so high partials are matched far more permissively than low ones.

An earlier hand-rolled matcher that allowed double assignment reported 29.3 cents
where the real objective reports 58.5. Use the validated path.

## Result 1 — the objective disagrees with itself

### On a coincident pair (the strong result), medium pitch

Superseded as a gate source by the low-pitch measurement — see the note at the
top — but kept in full, because the three-way comparison in
[`reference/CREDITS.md`](../reference/CREDITS.md) is only readable against it.

`reference/tt08x08/mp/hd/v*.wav` is a **coincident** XY pair: peak inter-channel
correlation falls at **exactly 0 samples of lag**, at 0.87–0.97. Two microphones
at the same point in space. There is no room-path or arrival-time explanation
available for any disagreement between them.

Full distribution over **32 scorings** — sixteen velocities, each scored in both
directions, since the objective is not symmetric:

| Term              |    min |     median |     p75 |         p90 |     max |
| ----------------- | -----: | ---------: | ------: | ----------: | ------: |
| Partial frequency | 15.333 | **71.785** | 102.824 | **113.034** | 122.093 |
| Partial level     |  0.000 |      9.076 |  14.174 |  **17.849** |  23.577 |
| Partial decay     |  0.419 |  **0.618** |   0.778 |   **1.262** |   3.877 |
| Spectral envelope |  2.522 |  **3.163** |   3.411 |   **3.653** |   3.843 |
| Envelope          |  1.544 |      3.127 |   3.395 |   **3.812** |   3.842 |
| Glide             |  0.000 |     40.000 | 136.992 | **310.348** | 345.434 |
| Attack balance    |  0.151 |  **0.258** |   0.630 |   **1.116** |   1.725 |
| Unmatched share   |  0.000 |      0.252 |   0.326 |   **0.880** |   1.000 |
| Spurious share    |  0.000 |      0.166 |   0.293 |   **0.346** |   1.000 |
| **Total**         |  8.584 | **12.893** |  16.998 |      19.080 |  25.254 |

To reproduce: run the two `-report-only` extractions above for each of
`reference/tt08x08/mp/hd/v01.wav` … `v16.wav`, then evaluate the validated
`match.Distance` reimplementation both ways round on each pair and take the order
statistics per term. The reimplementation is a scratch file rather than repository
code, deliberately — it is only trustworthy while it reproduces `distance.go`
bit-exactly, and pinning a second copy in the tree would invite the two to drift.

Reading it:

- **The 25-cent and 0.25 gates were never achievable by any model.** Nothing can
  beat 113 cents or a 1.26 log-ratio on this evidence.
- **The spectral envelope is the only gate that was right** — 3.65 dB at p90
  against a gate of 4, and the tightest spread in the table (2.52–3.84).
- **Attack balance is the most reproducible term in the whole objective** — median
  0.258 dB, better than the spectral envelope — and it carried the _smallest_
  weight, `1/6`. This was not previously noticed and is a real finding.
- **Glide's median is exactly 40.0**, which is `unreadableGlideCents`: in over half
  the pairs one channel's fundamental did not survive far enough to place two
  probes on. The term is broken, not merely noisy. Note this is _per-hit_ glide;
  glide-**across velocities** (−130 ¢ at v04 → −353 ¢ at v12) is a different and
  perfectly sound measurement, and is what P10/N5 uses.

### What this was used for

`match.DefaultWeights()` was re-derived from this table on 2026-08-01: **every gate
is the p90 above, rounded, and every weight is 1/gate.** The rule that a term at
its gate contributes exactly 1.0 was already the intent; it is now also true, which
it had not been for `PartialDecay` (weight `1/0.35` against a documented gate of
0.25).

| Weights  | Floor: min |     median |    p90 |    max |
| -------- | ---------: | ---------: | -----: | -----: |
| old      |      8.584 | **12.893** | 19.080 | 25.254 |
| measured |      3.180 |  **4.320** |  6.457 |  7.490 |

Under the old weights the best fit ever recorded (10.38) scored **below the
objective's own noise floor (12.89)**. Under the measured weights no single term
contributes more than 0.79 at its median, which is the commensurability the weights
always claimed. **Totals recorded before this change are not comparable to totals
after it.**

One deliberate departure from the rule: `Spurious`' measured floor of 0.346 would
give it 2.6× `Unmatched`'s weight, and that asymmetry has already been refuted by a
fit run — it abandoned the drum for two partials, because outweighing the blend's
pressure toward completeness makes emptiness the cheapest bank on offer. Both terms
therefore keep `Unmatched`'s gate. The reasoning is on `DefaultWeights` and pinned,
as far as it can be, by `TestSpuriousDoesNotOutweighCompleteness`.

Re-derive all of this if `features.go` changes: the floor is a property of the
estimator, not of the drum.

> **This table is superseded. Read Result 7 instead.** Result 5a found that the
> estimator these gates were measured through was collapsing `v09`, `v10` and
> `v14` to one- or two-partial tables, which is what those takes contributed to
> the distribution above. The reciprocal-gate rule and two of the three findings
> stand; the numbers do not, and the re-measurement moved five of the nine gates.
> The table is kept because Result 7's "which repair did what" comparison is
> against it.

### On the retired spaced pair, for comparison

`reference/tom.wav` (44.1 kHz, channels 1.56 ms apart, correlating 0.36 at zero
lag — a _spaced_ pair, so summing it combs):

| Term              | Left vs right | Best fitted model | Gate |
| ----------------- | ------------- | ----------------- | ---- |
| Partial frequency | 58.5 ¢        | 48.9 ¢            | 25   |
| Partial level     | 14.67 dB      | 9.08 dB           | —    |
| Partial decay     | 0.844         | 0.573             | 0.25 |
| Envelope          | 1.42 dB       | 0.72 dB           | —    |
| Glide             | 9.60 ¢        | 0.03 ¢            | —    |
| Spectral envelope | 3.44 dB       | **11.07 dB**      | 4    |
| Spurious share    | 0.121         | **0.327**         | —    |
| **Total**         | **11.76**     | **10.38**         | —    |

The fitted model scores **better than one channel scores against the other**. That
is not paradoxical — the model is fitted to that specific microphone, whereas the
left-vs-right figure bounds what a _microphone-position-independent_ model could
do — but it does establish that the partial-based terms are dominated by
position-dependent detail. Pushing them harder fits the room, not the drum.

### Why the terms are unreliable: outliers, not noise

The estimator is bimodal rather than noisy. Across matched partials the _median_
disagreement is ~1 cent and ~0.1 in log-T60 — excellent — with a handful of
catastrophic mis-assignments that RMS aggregation converts into the headline
number. The clearest single case, from the retired recording: the 139.6 Hz partial
reads **−38.2 dB with T60 1.55 s** on one channel and **0.0 dB — the loudest
partial — with T60 0.128 s** on the other.

Two structural causes, both in `internal/physical/match/features.go`:

- **`MinSeparationHz = 15`** is **105 cents at 240 Hz**, the fundamental of the
  current reference `reference/tt08x08/lp/hd/` (measured 239.9 Hz; see Result 10).
  Restated 2026-08-02 (`PLAN.md` N18): this used to read _207 cents at 118 Hz_,
  which is the fundamental of the retired `reference/tom.wav`, so the claim was
  being made at roughly twice its size against a drum the fit no longer aims at.
  The claim itself survives the correction, because it does not turn on the
  factor of two: the extractor structurally cannot resolve the mode pairs that
  `TensionAsymmetry`/`ASYM` exists to model — a 2 % split at this drum's (1,1),
  378.8 Hz, is 7.6 Hz, and a 2 % split does not reach 15 Hz anywhere below
  **750 Hz** — so `ASYM` is fitted against a target with asymmetry averaged out
  of it. (The retired _2 % split at 213 Hz is 4.3 Hz_ was a partial of `tom.wav`
  and is replaced above; it illustrated the same thing, and less sharply, since
  it did not say where the guard stops binding.) Merged pairs also **beat**, and the log-linear
  decay fit over a beating envelope terminates at the first null and returns a
  slope with a _high_ R², so `FitQuality` does not protect against this and may
  reward it.
- The decay estimator is plain log-linear regression with hard truncation at
  −45 dB. Karjalainen et al. (JAES 50(11):867–878, 2002) exists to replace exactly
  that, with an explicit exponential-plus-noise-floor model.

## Result 2 — the residual, budgeted

> **Historical result, superseded numerically by Result 14.** This section is the
> experiment against the retired recording. Result 14 reruns the same questions
> on the committed low-pitch reference through repository tooling. Its two
> qualitative conclusions survive; none of the numbers in this section transfer.

Against the retired recording the fit reached 11.07 dB spectral envelope. Three
independent routes agree on how it decomposes:

| Component                                       | Size        | Reachable?           |
| ----------------------------------------------- | ----------- | -------------------- |
| Measurement floor (room, mic, estimator)        | ~3.2–3.4 dB | No                   |
| **Time-varying — the spectrum evolves wrongly** | **~7.8 dB** | **Yes — the target** |
| Static spectral shape                           | ~1.7–3.3 dB | Partly               |

Per time window: attack **6.46** / early **9.99** / body **14.36** / tail
**13.47** dB. Flat at onset, diverging monotonically with time. This is a
**damping-distribution** defect, not a spectral-shape one — the spectral-envelope
and partial-decay terms are one defect seen twice.

The concrete instance: the model synthesizes a partial at **186.0 Hz with
T60 1.81 s — the longest-ringing thing it produces** — with no counterpart in the
recording (which has nothing between 139.6 and 212.8 Hz). It is simultaneously the
top contributor to the envelope term, most of the 0.327 spurious share, and part
of the frequency error. Together with four others (269.7, 341.9, 428.3, 742.0 Hz)
it makes the spurious term worth **0.654 of the 10.38 total**.

## Result 3 — falsification tests, all negative

> **Historical result, rerun as Result 14.** The band-coverage and static-filter
> hypotheses are still negative on the current target. The current values and
> reproduction path are in Result 14 below.

Each hypothesis below was proposed, tested and refuted. They are recorded so the
work is not repeated.

### The envelope term is not a band-coverage artifact

The standing hypothesis was that the 11.07 dB is unreachable because the term runs
to 12.5 kHz while the model has only the stochastic attack layer above the top
retained mode. Measured, by re-centring and band-limiting:

| Band                                    | Spectral envelope |
| --------------------------------------- | ----------------- |
| 50 Hz – 10.2 kHz (as shipped, 24 bands) | 11.07 dB          |
| ≤ 3.2 kHz                               | 9.36              |
| ≤ 2.0 kHz                               | **9.11**          |
| ≤ 1.6 kHz                               | 9.18              |

Band-limiting to where the model has full modal content buys **2 dB of 11**. Even
restricted to 50 Hz–2 kHz the split is attack 4.69 / early 4.08 (at the gate) vs
body 12.51 / **tail 15.16**. The hypothesis is real but small, and cannot rescue
the term.

A related claim also fails: the top band's upper edge is 11.4 kHz, below the
12 kHz `Pickup.LowpassHz`, so the configured 12.5 kHz maximum never generates a
band the pickup filter zeroes.

### A static body/radiation post-filter cannot fix it

The topology is physically correct — membranes → shell/edge → radiation → room →
mic really are linear at drum SPLs — and the design literature is solid (Bank,
ICMC 2007, gives ~13 pole pairs for ±1 dB fractional-octave accuracy). The
falsification criterion was: five free parameters should take 11.07 → 3–4 dB.

Fitting a static `g(f)`, mean-removed, across all four windows:

| Free parameters                 | Spectral envelope |
| ------------------------------- | ----------------- |
| 2 (tilt)                        | 10.09 dB          |
| 3                               | 9.96              |
| **5**                           | **9.34**          |
| 7                               | 8.40              |
| **24 (fully free per-band EQ)** | **7.81**          |

It fails at five and it fails at twenty-four — and 24 free bands against 24 bands
is the absolute limit of any static filter. **The 7.81 dB floor is the
time-varying component**, which is where Result 2's budget comes from.

This is worth recording precisely because it forecloses the dishonest version: a
26–40-coefficient filter against ~24 bands would drive the term to zero **by
construction** and teach nothing. Any future observation-model work must start at
~5 physically-parameterised terms and report the full-band number alongside.

### Exterior air loading is not the missing mechanism

**Withdrawn 2026-12-31 (Result 27a).** The ratio below was taken on a two-headed drum,
where the air spring and the air's mass can cancel. It does not test the mass alone.

The argument for it was strong: the model's (1,1)/(0,1) ratio is structurally
pinned at 1.588 with no parameter able to move it, the retired recording showed
1.802, tom measurements in the literature run 1.77–1.85 (Bork & Meyer 1.772,
Sørensen 1.85), and an added-mass calculation predicts 1.783.

The licensed reference settles it, because its **geometry is known**: fixing the
fundamental predicts every other mode with no free parameter.

| Source                        | (1,1)/(0,1) |
| ----------------------------- | ----------- |
| Ideal circular membrane       | 1.594       |
| **`tt08x08/mp/hd`, measured** | **1.584**   |
| Air-loaded prediction         | ~1.78       |

An **11-cent** match to the ideal model, ~200 cents from the air-loaded
prediction. The 1.802 seen in the retired recording belongs to that drum's
two-head tuning — a mechanism the model already has — not to missing physics. This
**confirms** the original rejection of air loading in
[`physical-tom-review.md`](physical-tom-review.md) rather than overturning it, and
on far better evidence than the scatter argument it originally rested on.

### No more sophisticated formulation is warranted

**The reasons below are void, the conclusion is not (Result 27).** They rest on the
under-damped (0,1) that Result 8 withdrew, and search has since turned out to be a limit
(Results 18–21 and 26). What the model lacked was in its existing terms.

A survey of the alternatives — FDTD and 3D air fields, waveguide meshes, the
Functional Transformation Method, FEM/BEM, port-Hamiltonian formulations,
mass-interaction, and differentiable/learned synthesis — found none that targets
the defect that survives measurement. Detail and citations in
[`physical-model-research.md`](physical-model-research.md). The short version:
FDTD is dead on cost and on fittability; FTM _is_ this model's modal expansion for
a separable circular membrane; a 3D air field changes nothing about the coupling
stiffness because non-uniform cavity modes have zero net volume; and
differentiable modal synthesis upgrades the **search**, which is not the ceiling —
two independent runs already agree term for term.

## Result 4 — the two references, characterised

|                 | `tom.wav` (retired)                             | `tt08x08/mp/hd` (superseded)                         |
| --------------- | ----------------------------------------------- | ---------------------------------------------------- |
| Provenance      | unknown                                         | Freesound `quartertone`, stated                      |
| Licence         | none                                            | **CC BY 4.0**                                        |
| Committed       | no, and may not be                              | **yes**                                              |
| Instrument      | unknown                                         | 8" × 8" tom, Remo coated Ambassador / clear Diplomat |
| Sample rate     | 44.1 kHz                                        | **48 kHz**, 24-bit — no resampling                   |
| Stereo geometry | **spaced**, 1.56 ms apart, r = 0.36 at zero lag | **coincident**, 0 lag, r = 0.87–0.97                 |
| Mono summing    | **combs the target**                            | safe                                                 |
| Takes           | one hit                                         | 16 velocities × 7 tunings × 3 strike types           |

Provenance and checksums are in [`reference/CREDITS.md`](../reference/CREDITS.md).

The velocity series is the most valuable property: measured glide rises
monotonically with strike velocity (**−130 ¢** at v04, **−174 ¢** at v08,
**−353 ¢** at v12), so the Berger nonlinearity is finally constrained by a curve
rather than by a single scalar. **That last sentence is withdrawn for the set the
project ships**, where the shipped estimator finds only a small glide. Result 17
measures it directly and does find a velocity curve there, 13 ¢ to 45 ¢.

Two practical constraints: the analysis window is 1.2 s and the medium-pitch files
are 1.25 s, so the higher tunings (down to 0.52 s) need the tail window shortened
before they are usable; and `v05`/`v06` are near-duplicate takes, agreeing to
seven decimal places through the analysis chain.

## Result 5 — the estimator, measured against a second one

> Superseded by **Result 11b/11c** on the low-pitch reference. 5a's defect and its
> fix are unaffected; 5b–5g's numbers are medium-pitch, and 5c's finding is not
> merely reproduced there but inverted.

Added 2026-08-01 for `PLAN.md` §N2, which required the fast estimator to be
compared partial by partial against a high-resolution one **before** anything is
refitted against either.

The second estimator is subband ESPRIT with a stabilisation sweep
(`internal/physical/match/esprit.go`), run over all sixteen medium-pitch
head-strike velocities, mono, with
`go run ./cmd/measure-tom -channel mono -high-resolution reference/tt08x08/mp/hd/v*.wav`.
It is measurement equipment: nothing in a fit calls it, and `Distance` does not
know it exists. Its accuracy is pinned on synthetic signals of known content in
`esprit_test.go` — 0.1 Hz on frequency, 2 % on ring time.

### 5a — a defect that made three of sixteen takes unusable

**Found, fixed, and it is worse than either defect §N2 named.**

`measureDecays` reports a partial's level as its decay fit extrapolated back to
the strike. The fit itself was admitted on a **sample count** — sixteen — with no
lower bound on the time it spans. On `v10`, a candidate at 2349.6 Hz was fitted
over **6.1 ms** of trace at **−4034 dB/s** and extrapolated back 50 ms to an
intercept of **+137 dB**, against the loudest genuine partial's −6.6 dB. Levels
are relative to the strongest partial, so all sixty-three others fell below the
−42 dB floor and were discarded.

The tool then reported the drum's fundamental as 2349.6 Hz with a T60 of 15 ms.

| take  | partials before | after |
| ----- | --------------- | ----- |
| `v09` | 2               | 16    |
| `v10` | **1**           | 16    |
| `v14` | 1               | 16    |
| `v02` | 5               | 16    |

Any fit scored against those takes was scoring a target of one partial, with
Unmatched, Spurious and all three partial terms computed from it. Nothing warned.

The fix is one condition: a fitted ring time faster than the envelope filter's
own fastest pole cannot be a measurement, because no input produces such an
output. See `fastestObservableT60`. The bound is the _faster_ of the cascade's
two pole pairs, deliberately — the slower one (287 ms at the 10 Hz cutoff floor)
would have discarded this drum's own fundamental, and the argument for using it
is wrong for a reason that was measured rather than reasoned about; see 5d.

### 5b — the merge defect is real, and it is at the modes that matter

Across the sixteen takes, **24 fast partials stand for two or more subspace
components**, recurring at the same frequencies: 304 Hz, 351 Hz, 586–613 Hz,
851 Hz. Spreads run 1.5–22 Hz, most inside the 15 Hz separation guard. Examples:

| fast partial | components                       | fast T60 | R²   |
| ------------ | -------------------------------- | -------- | ---- |
| 304.6 Hz     | 301.6 / 0.256 s, 306.2 / 0.213 s | 0.317 s  | 0.88 |
| 606.7 Hz     | 598.9 / 0.170 s, 606.9 / 2.155 s | 0.864 s  | 0.98 |
| 851.3 Hz     | 851.1 / 1.010 s, 860.8 / 0.755 s | 0.889 s  | 0.94 |

So `TensionAsymmetry` is indeed being fitted against a target with the asymmetry
averaged out of it, as §N2 predicted.

### 5c — `FitQuality` does not do the job it is used for

`partialDecayError` weights each matched pair by the product of the two fits' R²,
on the stated belief that a beating or buried partial scores low there and is
weighted down. Measured across all 164 paired partials:

| fast R² | median \|ΔT60\| vs the subspace estimator | n   |
| ------- | ----------------------------------------- | --- |
| ≥ 0.95  | 39 %                                      | 98  |
| < 0.95  | 44 %                                      | 66  |

R² does not separate the partials the two estimators agree about from the ones
they do not. The confidence weighting is not protecting the decay term.

### 5d — the ring-time disagreement is not an estimator defect

The two estimators agree closely on **frequency** — median 3.7 ¢, p90 21.5 ¢
across 164 pairs, against a 115 ¢ gate — and, once the difference in normalising
partial is removed, on **level**. They disagree on **ring time**: median **+27 %**
with the fast one longer, p10 −34 %, p90 +149 %, longer in **71 %** of pairs.

The obvious explanation was that the fast estimator is filter-limited: the
envelope filter's cutoff is half the neighbour spacing, so two modes 18 Hz apart
are both read through a 10 Hz low-pass whose slower pole rings for 287 ms —
longer than the partials do.

**That explanation is wrong.** `TestCloseNeighboursDoNotBiasEitherRingTime` puts
exactly that configuration through both estimators with the answer known, and
both land within 3 %. The fit is dominated by the signal term, which stands well
above the filter transient until the −45 dB truncation has already ended it.

What is left is that the reference's partials are **not single decaying
exponentials**, which the two methods summarise differently and neither
incorrectly, plus the merged pairs of 5b. Neither is repaired by fixing an
estimator. §N2 says so rather than claiming a defect the measurement does not
support.

### 5e — ESTER's criterion is unusable on this signal

§N2 named ESTER (Badeau, David & Richard 2006) for order selection. It is
implemented, and it is reported rather than used, because its argmax is wrong by
a wide margin. On the 960–1358 Hz band of `v08` the criterion runs

```
33.7  32.0  20.9  9.3  9.9  15.7  16.7  25.5  21.5  25.4  19.8  11.2   (dB)
```

whose argmax is **order 1**, for a band in which the fast estimator alone finds
four partials. It is not near-unimodal with a wrong peak; it is not unimodal.
ESTER assumes a white noise subspace, and a struck drum's — attack layer, room,
residual glide — is not.

The order is chosen instead by a **stabilisation sweep**, the standard answer to
this problem in experimental modal analysis: every order is fitted, and a
component is kept only if it appears at several of them within 20 ¢ and 40 % of
ring time. ESTER's choice is carried in the report as `esterOrder` so the
disagreement is in the committed table rather than in this paragraph alone.

### 5f — the decay term's confidence weighting does not work, and neither does its replacement

`partialDecayError` weighted each pair by the product of the two fits' R², on the
reasoning that a partial whose envelope is not an exponential has a meaningless
slope. The reasoning is right. R² does not implement it — §5c — and the reason it
cannot is that a slope drawn through a noise floor is perfectly straight, so the
statistic that measures straightness is blind to exactly the failure it was hired
to catch.

The obvious replacement is the dynamic range the slope was read over:
`Partial.DecayRangeDB`, how far the partial falls inside the fit window before the
fitted noise floor catches it. It was implemented and measured against the
subspace estimator on the same 153 pairs, and it does not discriminate either —
it is not even monotone:

| fitted decay range | pairs | median \|ΔT60\| |
| ------------------ | ----: | --------------: |
| 20–35 dB           |     5 |           5.0 % |
| 35–50 dB           |    33 |          93.4 % |
| 50–70 dB           |    17 |          42.1 % |
| ≥ 70 dB            |    98 |          36.9 % |

So the weighting is **gone rather than replaced**. An unmeasured confidence is
worse than no confidence, because it reads as a guard. What does the job instead
is trimming — see Result 7 — which needs no per-partial confidence estimate.

The field is still reported, because "how much evidence is there for this ring
time" is worth having in a committed table even when it does not predict this
particular disagreement.

### 5g — the Karjalainen decay model, implemented, and measured to change nothing here

Karjalainen, Antsalo, Mäkivirta, Peltonen & Välimäki (JAES 50(11):867–878, 2002)
fit an explicit exponential-plus-noise-floor model rather than truncating before
the floor arrives. It is now what `measureDecays` reports
(`decayFloorFit`): three parameters held as logarithms, Levenberg–Marquardt from
the log-linear estimate, over the whole window rather than the top 45 dB of it.

On its own model it is exact where truncation is not. A partial standing 30 dB
above its own noise floor cannot show 45 dB of decay, so the truncation never
fires and the straight line is drawn through a trace whose last third has already
flattened: the log-linear reading comes back **+930 %**, the floor model within
0.1 %. That is an ordinary configuration, not a pathological one, and it is pinned
by `TestTruncationReadsARingTimeLongAndTheFloorModelDoesNot`.

**On the licensed reference it changes nothing measurable.** Against the subspace
estimator, over the 108 pairings both estimators produce:

|                        | median \|ΔT60\| |    p75 |     p90 |
| ---------------------- | --------------: | -----: | ------: |
| truncated log-linear   |          37.8 % | 78.2 % | 181.7 % |
| exponential plus floor |          41.4 % | 79.3 % | 176.3 % |

and the refinement lands closer to the subspace estimate on **53 of 108** pairings
— a coin flip. The one thing that did move in the predicted direction is the long
bias: the fast estimator reads longer than the subspace one in 63 % of pairs
rather than 71 %.

The explanation is checkable and is not a defence of the change. These traces
mostly never reach a floor inside the fit window — the median fitted range is
86 dB — so the term the model adds is inactive on most of them, and where it is
inactive the two estimators differ only in how much of a _non_-exponential trace
they fit a straight line through. Which is §5d again, arriving from a third
direction.

It is kept because it is right where the old one is wrong, and because it removes
a threshold whose correctness depended on the signal being measured. It is not
kept because it improved this reference, and it did not.

### What 5a–5g leave open

Frequency and level are trustworthy; the decay term is not, and the reason is a
property of the drum rather than of the code — three independent measurements now
say so. What the estimator work does not do is make the ring time of one partial
of this drum a well-defined quantity.

## Result 6 — identifiability had never been measured

_Superseded by Result 12, which measured it and got a refusal. Kept because it is
the item the work came from, and because two of the three claims it makes are
wrong in ways worth having on the record._

The converged fits show the textbook sloppy-model signature (Gutenkunst et al.,
PLoS Comput. Biol. 3(10):e189, 2007): a search that reaches the same point from
diverse seeds, flat to four digits. There is **no Jacobian, Hessian or
Fisher-information code in the repository**, so how many of the ~17 free
parameters one hit actually constrains is unknown.

One flat direction is provable without running anything. Each mode's observed
amplitude goes as Φ(r_strike)·Φ(r_mic), which is **symmetric under exchange of
strike and pickup**, and for the axisymmetric modes the angles enter only through
their difference. So `(HIT.R, MIC.R)` is identifiable at best up to a swap and
`(HIT.A, MIC.A)` only through Δθ — four parameters carrying at least two exactly
flat directions, by construction.

A central-difference Hessian at the optimum costs ~600 evaluations against the
88 584 a full fit already spends. `PLAN.md` §P10/N6 carries this.

**What Result 12 changes in the paragraphs above.** The Hessian code now exists
(`cmd/fit-physical -hessian`), so the first paragraph's premise is gone. The
second paragraph's "at least two exactly flat directions" is wrong twice over:
the angle direction is **three**-dimensional rather than two, because `AXIS` is
itself a fitted parameter, and the radius swap is **not** exact and was never
going to be. And the sloppy-spectrum framing the first paragraph opens with does
not apply to this objective at all — a sloppy spectrum is a statement about the
eigenvalues of a Hessian, and Result 12 is that this objective does not have one
at the resolution its parameters live at.

## Result 7 — the gates, re-measured after the repair

Result 1's gates were taken through the pre-5a estimator, so `v09`, `v10` and
`v14` contributed one- or two-partial tables to them. This is the same
measurement after the repair, and after two changes to the objective itself: the
decay term's confidence weighting removed (§5f), and the three partial terms
aggregated by a **trimmed** RMS over the smallest 80 % of their squared errors
rather than a plain one.

The measurement is now repository code — `cmd/measure-objective` — and calls the
real `match.Distance`. Result 1's method note describes a standalone
reimplementation kept outside the tree and trustworthy only while it reproduced
`distance.go` bit-exactly; that is a standing invitation to silent drift, and the
drift would have been invisible in exactly the way 5a was. The tool also refuses a
pair whose channels are not coincident, which the old procedure relied on the
operator to check.

All sixteen files: inter-channel delay **0 samples**, correlation 0.85–0.93.

| Term              | 2026-08-01 p90 | re-measured p90 | gate now |
| ----------------- | -------------: | --------------: | -------: |
| Partial frequency |        113.0 ¢ |      **76.2 ¢** |     80 ¢ |
| Partial level     |       17.85 dB |     **6.81 dB** |     7 dB |
| Partial decay     |          1.262 |       **0.558** |      0.6 |
| Spectral envelope |        3.65 dB |         3.67 dB |     4 dB |
| Envelope          |        3.81 dB |         3.84 dB |     4 dB |
| Glide             |        310.3 ¢ |         280.1 ¢ |    290 ¢ |
| Attack balance    |        1.12 dB |         1.13 dB |   1.2 dB |
| Unmatched share   |          0.880 |       **0.250** |      0.3 |
| Spurious share    |          0.346 |       **0.245** |  0.3 (†) |

(†) Spurious keeps Unmatched's gate. Its measured floor would make it marginally
the heavier of the two, and that direction has already been refuted by a fit run
that abandoned the drum for two partials. The margin is now small enough that it
would probably not reproduce, which is not a reason to find out.

Gates are rounded **up** from the p90: a gate is what a candidate has to beat, and
rounding a measured floor down publishes a threshold below the floor.

### Which repair did what

Re-running the campaign with the trimming disabled separates the two causes
instead of asserting a split:

| Term              | 2026-08-01 | repaired only | repaired + trimmed |
| ----------------- | ---------: | ------------: | -----------------: |
| Partial frequency |    113.0 ¢ |       112.4 ¢ |         **76.2 ¢** |
| Partial level     |   17.85 dB |   **7.24 dB** |            6.81 dB |
| Partial decay     |      1.262 |     **0.608** |              0.558 |
| Unmatched share   |      0.880 |     **0.250** |              0.250 |
| Spurious share    |      0.346 |     **0.245** |              0.245 |

The estimator repair fixed level, decay, unmatched and spurious — those four were
measuring the collapsed takes and almost nothing else. The trimming fixed
frequency, which the repair did not touch at all. Two different defects; neither
substitutes for the other.

### What survives from Result 1, and what does not

- **The spectral envelope is still the only gate that was ever right** — 3.67 dB
  against a gate of 4, unmoved by either repair. Note _why_ it is unmoved: it was
  never the term the defects were in. Every conclusion drawn from it stands.
- **Attack balance is still the most reproducible term in the objective**, 0.245 dB
  at the median, better than the spectral envelope.
- **Glide is still broken**: median 50.0 ¢ against an `unreadableGlideCents` of 40,
  so more than half the pairs still cannot place two probes on a surviving
  fundamental. Repairing the decay estimator did not repair this, which is
  evidence the two are unrelated.
- **"The partial terms were never gateable" is withdrawn.** It was true of the
  collapsed measurement — nothing could beat 113 cents or a 1.26 log-ratio. It is
  not true of this one. 80 cents is still not a fine tolerance and 7 dB of partial
  balance is still a wide one, but they are thresholds a model can be held to. What
  stands is the narrower claim: the six rounds of intervention aimed at the old
  25-cent and 0.25 gates were aimed at thresholds nothing could reach.

### On totals

At these weights the objective's disagreement with itself totals **5.73 median,
6.38 p90**. That is a larger number than the 4.32/6.46 the previous gates
produced, and it is not a regression: tightening a gate raises its weight, so the
same raw disagreement scores higher. Scored under the previous weights this
distribution totals 3.74/4.29, which is the like-for-like comparison.

Which is the difficulty with totals in one paragraph — not even the sign of a
change across a re-weighting is meaningful. The readable quantity is the per-term
contribution, and there the weights' claim holds: no term contributes more than
**0.81** at its own median, against the 1.0 that means "at the gate".

**No total recorded before this change is comparable to any after it.** That was
true of the previous change too. `cmd/measure-objective` writes the floor into its
own report so a total always arrives beside the floor it should be read against.

> Superseded in its measured numbers by **Result 11d**, which confirms both halves
> of the sign-pattern check on the low-pitch set. The structural argument below —
> that the longest-ringing mode is forced to be the lowest uncorrected one — is a
> property of the model and does not depend on either reference.

## Result 8 — N3's damping defect is at a different mode than N3 says

PLAN item N3 names one instance: "the model synthesizes a mode at 186 Hz with
T60 1.81 s, the longest-ringing thing it produces", and prescribes damping "the
coupled (0,1) doublet specifically". **Those are two different modes.**

The 186 Hz mode is the **batter head's (1,1)**, at the config in
`testdata/physical-fit-tom.json` where the fitted DAMP and D.TILT scale the loss
law down by about 2.6× on its k¹ term. It is not a doublet member, it is not
axisymmetric, and it does not couple to the cavity at all through the compliance
that makes a doublet: the swept area of every m > 0 mode is exactly zero, so the
(1,1)'s only cavity path is to a transverse mode at 907 Hz, five times above it.

Its budget, at that config:

| term       | value |      share |
| ---------- | ----: | ---------: |
| `Loss1`·k  | 3.329 | **86.7 %** |
| `Loss0`    | 0.490 |     12.8 % |
| radiation  | 0.014 |      0.4 % |
| `Loss2`·k² | 0.005 |      0.1 % |
| correction | 0.000 |        0 % |

And it is not an accident of the fit. γ is monotone in k with exactly one
exception, the (0,1) correction, so **the longest-ringing mode is forced to be the
lowest-wavenumber mode the correction table does not name** — the (1,1), at every
tuning and every value of DAMP and D.TILT, both of which scale the whole law.
At shipped defaults it is the (1,1) at 238.7 Hz, T60 587 ms, against the (0,1)'s
213 ms. `TestTheLongestRingingModeIsTheLowestUncorrectedOne` pins it.

So the prescribed fix cannot reach the named defect. The (0,1) is already the most
heavily damped mode in the bank — its correction, 24.6 /s shipped, is more than
twice its structural rate — and damping it further moves the (1,1) not at all.

### The sign-pattern check N3 requires, run

N3 says: before fitting any per-mode damping vector, check the sign pattern; if it
reproduces the predicted pairwise alternation it is physics, if it is structureless
it is fitted noise. That check is now possible, because the subspace estimator
resolves the close pairs the fast one merges. Fourteen two-member pairs across the
sixteen velocities:

- **The pairwise structure is real and large.** Within a resolved pair the two
  members' ring times differ by a median factor of **1.55**, minimum 1.11, maximum
  7.25 — 0.222 s against 1.006 s at 587 Hz, 0.169 s against 1.226 s at 851 Hz. The
  members sit 3–22 Hz apart, a 1–6 % split, across which any smooth γ(k) gives a
  ratio of essentially 1.00. **No smooth loss law can express this**, which is the
  half of N3's second thread that the evidence supports.
- **The predicted sign is not there.** A cavity doublet's squeezing member is the
  upper branch and should always be the more damped one. The upper member decays
  faster in **6 of 13** pairs. That is a coin flip, and it is the answer N3's own
  test asks for: on this evidence the alternation is not the in-phase/out-of-phase
  signature.

One limitation, stated because it bounds the conclusion rather than rescuing it:
every resolved pair sits between 300 Hz and 2.7 kHz. The cavity doublet lives at
the (0,1), and no pair was resolved there — the low band shows 155, 232–235, 289
and 305 Hz components whose pairing is ambiguous. So this refutes the squeezing/
sliding hypothesis **for the pairs that were measurable**, and is silent about the
fundamental. What it establishes positively is that the model is missing pairwise
damping freedom across the whole retained band, not only at m = 0 — which is a
larger gap than N3 describes and points away from the cavity as its cause.

## Result 9 — the 1.55 is the drum, not the estimator

Result 8 left the decisive question open. A median ratio of 1.55 between the ring
times of two modes 1–6 % apart is either a real per-pair damping freedom the model
lacks, or the artefact of a subspace estimator trading energy between two
components it can barely separate. Those readings call for opposite work — one
says fit a per-pair damping split, the other says fix the measurement — and
nothing in the reference distinguishes them, because there the truth is unknown.

So it was measured against a signal where the truth is known by construction.
Pairs were synthesised at the four frequencies and the splits the resolved pairs
actually had (304, 613, 1200 and 2700 Hz; 1 %, 2 %, 4 % and 6 %), the upper member
0, 3 and 6 dB down since an off-centre strike does not excite a pair equally, over
a −60 dB noise floor, and **both members given exactly the same decay**. Any ratio
reported is manufactured.

|                     | equal damping | true ratio 1.55 |
| ------------------- | ------------- | --------------- |
| mean reported ratio | **1.001**     | 1.550           |
| worst cell          | **1.003**     | 1.551           |
| cells resolved      | 39 of 48      | 12 of 12        |

Both halves are needed and neither alone would settle it. The first says the
estimator does not invent a split: against a measured 1.55 the worst it
manufactures anywhere in the regime is 1.003. The second says it is not merely
insensitive — an estimator that always returned equal ring times would pass the
first test perfectly — and recovers a real 1.55 to better than a fifth of a per
cent at every frequency and every split.

The nine unresolved cells are all at a 1 % split, and they matter: where the
estimator cannot separate the pair it **merges**, reporting one value twice, and
does not fabricate two. That is the conservative failure, and it is what keeps the
control meaningful — an estimator that split noise into two components when it ran
out of resolution would have produced the ratio being tested for.

`TestEqualDampingIsNotSplitByTheEstimator` and
`TestARealDampingSplitIsRecoveredAtItsMeasuredSize` pin both directions.

**What this settles.** N3's first thread is answered: the pairwise damping split
is a property of the drum. The model is missing a real freedom, it spans the
retained band rather than only the m = 0 modes the cavity can reach, and — from
Result 8 — it does not carry the cavity's in-phase/out-of-phase sign. A per-pair
damping split with no predicted sign is now the shape the evidence supports, and
it is measurement-backed rather than conjectural.

It also settles N15, which was blocked on exactly this. The two members of a pair
differ in **damping**, and `ASYM` splits only **frequency**. Whatever is done about
the fast estimator's merging, `ASYM` is not the parameter that would represent
this, so fitting it against a target with the asymmetry averaged out is not worth
repairing the target for.

A third measurement, taken for another purpose, agrees. The excitation-gap sweep
([`physical-excitation-gap.md`](physical-excitation-gap.md)) drives `ASYM` from its
default to 1 and the spectral envelope moves 13.02 → **13.12** dB, against
13.02 → 16.18 for the loss-law tilt in the same table. The objective is not merely
mismeasuring `ASYM`; it barely responds to it at all.

`ASYM` is now held out of the search at its default, and a report marks it `blind`
as well as `fixed` so that its value cannot be read as a fitted result. It remains
a user knob — it is audible, and a player setting it is making no claim about a
recording. `-search-blind` puts it back for the deliberate experiment of
re-testing this, which is the only way the claim above stays revisable.

## Result 10 — the reference's ring time falls as f^-0.52, not as 1/f

> Measured through the pre-N17 windows and superseded by **Result 11a**, which
> re-reads the same set at `f^-0.70`. Kept because its window study is what
> established N17 and because the size of the correction is only legible against
> it.

Results 8 and 9 established a defect in the model's damping _distribution_ and
that its pairwise part is real. Neither says what shape the reference actually
wants, and the model's loss law has been calibrated to a stated one since P2:
"measured membrane behaviour is \(T_{60} \propto 1/f\)", i.e. constant
\(\zeta\), which is why \(d_1\) dominates and \(d_0\) is held at a small
floor ([`physical-calibration.md`](physical-calibration.md)). That premise is now
measurable against the committed reference, and it does not survive.

Measured on **`tt08x08/lp/hd`**, the set that became the reference on 2026-08-01:

```bash
go run ./cmd/measure-tom -channel mono -analysis-seconds 2.0 \
    reference/tt08x08/lp/hd/v*.wav
```

16 takes, 256 partials, at the shipped 0.05-0.6 s decay window. Third-octave
medians, with the median fit quality beside each because it is what disqualifies
one of the bands outright:

| band (Hz) |   n | median T60 (s) | median R2 |
| --------- | --: | -------------: | --------: |
| 227-286   |  34 |          0.686 |      0.92 |
| 286-360   |  17 |      _(4.688)_ |      0.77 |
| 360-454   |   8 |          0.348 |      0.86 |
| 454-571   |  19 |          0.714 |      0.95 |
| 571-720   |  11 |          0.318 |      0.95 |
| 720-907   |  15 |          0.764 |      0.94 |
| 907-1143  |  30 |          0.394 |      0.97 |
| 1143-1440 |  32 |          0.400 |      0.96 |
| 1440-1814 |  37 |          0.292 |      0.96 |
| 1814-2286 |  23 |          0.257 |      0.96 |
| 2286-2880 |  27 |          0.208 |      0.95 |

Fitting a power law to the 209 partials with R2 >= 0.90 and a ring time the file
could actually contain:

\[
T_{60} \propto f^{-0.52}.
\]

**Constant \(\zeta\) is \(f^{-1}\) and a flat \(\gamma\) is \(f^{0}\).**
The reference sits almost exactly halfway between them, in log slope. Anchored at
the 240 Hz measurement, the constant-\(\zeta\) law the model is calibrated to
predicts 64 ms at 2.6 kHz where the reference gives **208 ms**, too short by 3.3x.
The law is not wrong in kind — it is roughly twice too steep.

The mode identification is not in doubt, because the geometry is known: the
fundamental is 239.9 Hz and the \((1,1)\) is 378.8 Hz, a ratio of **1.579**
against the ideal 1.594.

### The window, checked before the conclusion, and what it found

A decay estimate can be manufactured by the window it is fitted over, so this was
checked rather than assumed. Every partial was re-measured at four other window
ends and matched to its own 0.6 s estimate by frequency, within 0.5 %:

| window end | matched pairs | median dT60 | below 1 kHz | above 1 kHz |
| ---------- | ------------: | ----------: | ----------: | ----------: |
| 0.30 s     |           148 |      15.4 % |      29.2 % |       7.5 % |
| 0.45 s     |           202 |       6.0 % |      11.9 % |       1.8 % |
| 0.90 s     |           200 |       3.1 % |      18.9 % |       0.9 % |
| 1.30 s     |           186 |       4.6 % |      25.6 % |       1.0 % |

Above 1 kHz the shipped window is settled: extending it to 1.3 s moves the
estimate by 1 %. **Below 1 kHz it is not** — 19 % at 0.9 s and 26 % at 1.3 s, and
moving _away_ from the shipped value in both directions. That is the window
failing to span the decay, and it is a property of the new reference rather than
of the estimator: this drum's fundamental rings for 0.686 s, so the 0.6 s window
does not reach \(T_{60}\) at all, where the medium-pitch set it replaced rang for
0.28 s and comfortably did.

Two numbers size that:

- **70 of 256 partials (27.3 %) are assigned a ring time longer than the 0.6 s
  window they were fitted in.**
- **11 (4.3 %) are assigned one longer than the 2.08 s file** — up to 10.4 s. All
  eleven are the same partial near 358 Hz seen across takes, at R2 0.12-0.66, and
  they are what makes the 286-360 Hz row above unusable. A ring time longer than
  the recording is not a measurement, and N2's guard does not catch it: that guard
  bounds a fit against the _envelope filter's_ fastest pole, which is the opposite
  failure.

So the low band's numbers are the ones the conclusion leans on and the ones the
window serves worst. The power-law slope is quoted over partials the file can
hold, and the direction of the residual error is known: a window that cannot
reach \(T_{60}\) truncates long decays, so the true low-frequency ring times are
if anything _longer_ than the table says, and the true slope **steeper** than
\(-0.52\) — that is, further from constant \(\gamma\) and closer to, but on
this evidence not at, constant \(\zeta\).

### What it means for N3

The lever is already in the bank and it is not a correction-table entry. `D.TILT`
scales \(d_1\) and \(d_2\) and leaves \(d_0\) alone, so the
\(d_0\):\(d_1\) balance — the whole difference between a constant-\(\gamma\)
law and a constant-\(\zeta\) one — is exactly what it moves, over a 0-3 range
whose zero is the flat law and whose 1 is the calibrated constant-Q one. Result
8's structural finding follows directly from which end of that range the model
ships at: with \(d_1\) dominant \(\gamma \propto k\), so the lowest
uncorrected mode necessarily rings longest, and the \((1,1)\) is that mode.

An \(f^{-0.52}\) target puts the answer **between the two ends, not at either**,
which is the useful part: it says the fit should land `D.TILT` well below 1 and
not at its stop, and that a bank which pins it at 0 is reporting a measurement
artefact rather than this drum. A correction entry at the \((1,1)\) would be
patching one mode of a law whose slope is the thing the reference disagrees with.

The measurement that settles it is a fit against this reference, read for where
`D.TILT` lands and whether it pins. That run is what N3 now waits on, and it
should not be started before the decay window is re-sized: 27 % of the target's
own partials are currently fitted over a window shorter than their ring time, and
the fit would be matching the model to that.

### Superseded: the same measurement on `tt08x08/mp/hd`

Made first, on the set that was the reference until 2026-08-01, and kept because
it is what prompted the window checks. There the ring time is **flat** — 0.280 s
at 352 Hz against 0.256 s at 2.9 kHz, an exponent near zero, against which
constant \(\zeta\) is wrong by 7.5x. The 0.6 s window is ample for that drum
(2.2 % on extension to 0.9 s), so the flatness is not a window artefact of the
kind found above. Two drums from one pack, one tuning apart, give exponents of
roughly 0.0 and -0.52; **neither supports \(1/f\)**, which is the claim under
test, and the disagreement between them is itself a caution against
re-calibrating a shipped law on a single recording.

## Result 11 — Results 5, 8 and 10 re-measured on the low-pitch reference

Added **2026-08-01** for `PLAN.md` N16, and it is the first pass that measures
the current target through the current estimator. One command produces all of it:

```bash
go run ./cmd/measure-tom -channel mono -high-resolution \
    -o lp-hd-hires.json reference/tt08x08/lp/hd/v*.wav
```

at the shipped defaults — analysis window 2.0 s, decay fit 0.05–1.6 s,
`minimumRefinementSpanSeconds` in force. 16 takes, 256 fast partials, 111 of them
paired against the subspace estimator. Every number below Result 10 in this
document is superseded by the corresponding number here, except where it is
explicitly about the medium-pitch set.

### 11a — the ring time falls as f^-0.70, and the window was the reason it read -0.52

| band (Hz) |   n | median T60 (s) | median R2 |
| --------- | --: | -------------: | --------: |
| 227-286   |  22 |      **1.094** |      0.97 |
| 286-360   |  15 |      _(2.449)_ |      0.97 |
| 360-454   |   5 |          0.445 |      0.86 |
| 454-571   |  18 |          0.703 |      0.96 |
| 571-720   |   4 |          0.654 |      0.97 |
| 720-907   |  15 |          0.830 |      0.95 |
| 907-1143  |  34 |          0.436 |      0.96 |
| 1143-1440 |  43 |          0.415 |      0.96 |
| 1440-1814 |  50 |          0.307 |      0.96 |
| 1814-2286 |  24 |          0.258 |      0.95 |
| 2286-2880 |  24 |          0.207 |      0.93 |

Fitting the same power law as Result 10 — the 221 partials with R2 >= 0.90 and a
ring time the file could hold — gives

\[
T_{60} \propto f^{-0.70},
\]

against the \(f^{-0.52}\) the 0.6 s window produced. **The direction predicted
in this document's header is confirmed and the size of it was not guessable**:
truncation was costing 0.18 in the exponent, a third of the distance between the
measured law and the constant-\(\zeta\) one the model is calibrated to. Anchored
at the 240 Hz band the fitted law predicts 0.207 s at 2.58 kHz where the
measurement gives 0.207 s; constant \(\zeta\) predicts 0.102 s, **too short by
2.0x** rather than Result 10's 3.3x.

So the conclusion survives in kind and shrinks in size. \(1/f\) is still not what
this drum does, but it is half as wrong as the truncating window made it look, and
the useful consequence for N3 is unchanged and now better sized: `D.TILT` should
land clearly below 1 and clearly above 0.

The fundamental is where the truncation was worst. Its ring time reads **1.076 s
mean, SD 3.1 %** across the sixteen takes, against the 0.686 s Result 10 recorded
— the 0.6 s window was cutting 36 % off the single partial the whole fit is
anchored to.

**The 286-360 Hz row is still unusable for the power law, and for the opposite
reason to before.** Twelve of 256 partials (4.7 %) are assigned a ring time longer
than the 2.08 s file, and all twelve are the same component at **357-360 Hz**, one
per take, in twelve of the sixteen takes. Result 10 recorded it at R2 0.12-0.66
and read it as a failed fit. Through the wider window and the floor model it comes
back at **R2 0.95-0.99 with T60 2.3-2.6 s**, close to but not at the \((1,1)\) at
378.8 Hz.

**A ring time longer than the file is not by itself a defect, and the first draft
of this subsection said it was.** Every one of the twelve falls **35-40 dB inside
the fit window** — a T35 to T40, roughly twice the evidence ISO 3382 asks of a
reported T60, and more than most partials in this reference have. Extrapolating a
T60 from that is the ordinary arithmetic of a decay measurement, not a fabrication;
it is how a room's own RT60 is measured. `slowestSupportedT60` already implements
the correct criterion — evidence is the **fall**, not the duration — and it admits
these twelve deliberately. Attempting to bound a ring time against the file's
length instead was tried, measured, and refuted, twice: once in N17 and once again
on 2026-08-01 when the same idea was re-proposed from this row. The second attempt
was scored through `cmd/measure-objective`, and the only term it moved was partial
decay, **worse** — p90 0.535 → 0.537.

So what is excluded, and why, is narrower than "unmeasurable". The component is
well measured; it is a _long_ one, longer than this material can bound tightly,
so the band is left out of the power-law fit where a 2.5 s value would carry the
low end. Whether the **model** should be asked to reproduce it is a separate and
still-open question — it is 12-22 dB below the fundamental, it is not at a mode
frequency the geometry predicts, and a fit will spend real parameter budget on it
(one did: see the joint-fit note in `PLAN.md` N5). That question is about what
belongs in a target, not about whether the estimator can read it.

### 11b — the fast-versus-subspace disagreement got wider, not narrower

The header predicted this would narrow, since part of it was the fast estimator
fitting past the end of its partials. **It did not.**

|                       | `mp/hd`, pre-N17 | `lp/hd`, current |
| --------------------- | ---------------: | ---------------: |
| paired partials       |              108 |          **111** |
| frequency, median     |            3.7 ¢ |        **8.9 ¢** |
| frequency, p90        |           21.5 ¢ |       **48.8 ¢** |
| ring time, median     |           41.4 % |       **62.6 %** |
| ring time, p90        |          176.3 % |      **317.7 %** |
| fast reads longer, in |             63 % |         **80 %** |

Both the estimator and the target changed, so this is not a controlled comparison
and the prediction is not cleanly refuted — it is untested, by a move that made a
controlled test impossible. What can be said is that the disagreement is not small
on the drum the fit now aims at, and that frequency agreement, while four times
worse than on the medium-pitch set, is still far inside the 120 ¢ match tolerance.

§5c re-run on this set does more than fail again — it **inverts**:

| fast R2 | median \|ΔT60\| vs the subspace estimator |   n |
| ------- | ----------------------------------------- | --: |
| ≥ 0.95  | **85 %**                                  |  70 |
| < 0.95  | **50 %**                                  |  41 |

The partials the fast estimator is most confident about are the ones it agrees
with the subspace estimator about least. §5f removed that weighting on the
evidence that it did not discriminate; on this set keeping it would have been
actively harmful.

### 11c — the fundamental is a cluster, and the subspace estimator is not ground truth there

The single most consequential disagreement is at the partial everything else is
normalised to. Matching each take's base partial to its subspace counterpart
within 15 Hz:

|                       | fast          | subspace          |
| --------------------- | ------------- | ----------------- |
| median T60            | **1.078 s**   | **0.413 s**       |
| range across 15 takes | 1.001–1.128 s | **0.174–1.589 s** |
| spread                | **±6 %**      | **9.1x**          |

Fifteen nominally identical strikes on one drum, and the high-resolution
estimator's answer for the fundamental's ring time moves by a factor of nine while
the fast one moves by six per cent. The matched subspace component is also often
not at 239.7 Hz but at 232, 243 or 246 Hz — the low band holds several components
inside 15 Hz and the subspace estimator resolves a different member of the cluster
on each take, where the fast one reads the composite.

This does not say the fast estimator is right. It says the presumption running
through Result 5 — that where the two disagree, the high-resolution one is the
measurement and the fast one the approximation — **does not hold at this drum's
fundamental**, which is where it would matter most. Result 9's control does not
cover this case either: it synthesised _two_-component cells, and what is here is
three or more inside the resolution limit.

Both readings stay open. Either the low cluster's energy really does redistribute
drastically strike to strike, or the subspace estimator is not identifying the
same component twice. The one thing that is settled is that no repair to the fast
estimator can be justified by a disagreement with a reference that is itself
unrepeatable at the mode in question.

### 11d — the pairwise damping split is confirmed on this drum, at 1.39

Result 8's pairing was done by hand on the medium-pitch set. Re-run on the
low-pitch subspace tables with a stated criterion — adjacent components 1–25 Hz
apart, split ≤ 7 %, above 200 Hz, with no third component within 25 Hz on either
side, so that only clean two-member pairs are counted:

|                        | `mp/hd`, Result 8 | `lp/hd`, current |
| ---------------------- | ----------------: | ---------------: |
| pairs                  |                14 |           **29** |
| median ring-time ratio |          **1.55** |         **1.39** |
| range                  |         1.11–7.25 |        1.04–4.86 |
| upper member faster in |    6 of 13 (46 %) |  18 of 29 (62 %) |

**Both halves of Result 8 hold on the new reference.** The split is large — a
median factor of 1.39 between members 0.1–6 % apart in frequency, across which any
smooth \(\gamma(k)\) gives essentially 1.00 — and the cavity's predicted sign is
still not there. 62 % is closer to a preference than 46 % was, but with 29 pairs
it is two pairs away from a coin flip and is not evidence of the alternation.

Result 8 was explicitly silent about the fundamental, no pair having been resolved
there. Pairs now are — 232/239 Hz at ratio 4.39, 239/243 Hz at 2.18, 304/322 Hz at
2.90 — but by 11c those are exactly the components the subspace estimator does not
resolve repeatably, so they are excluded from the summary above rather than read as
the doublet finally appearing. The conclusion is still the one Result 8 reached
from the modes between 300 Hz and 2.7 kHz.

### 11e — the glide is small, falls with time, and does follow velocity

> **Rewritten 2026-12-29.** This section used to say that all sixteen glides mean
> the pitch _rises_, that they show no velocity trend, and that this set therefore
> cannot constrain the Berger nonlinearity. The sign was read backwards and the
> trend was lost in the estimator. Result 17 has the measurement.

The shipped estimator's readings on `lp/hd` are:

| take  |  v01 |   v04 |   v08 | v12 |    v15 |   v16 |
| ----- | ---: | ----: | ----: | --: | -----: | ----: |
| glide | +2 ¢ | +16 ¢ | +30 ¢ | n/a | +133 ¢ | +40 ¢ |

**Positive means the pitch fell** (`measureGlide` returns
`1200 * log2(early / late)`), which is the direction tension modulation bends a
drum. Three takes (`v10`, `v11`, `v12`) are not measurable through this estimator
and `v15` is an outlier, which is what hid the trend.

What still stands from the original: the glide gate of **30 ¢** is about the size
of the whole effect on this drum, so the glide _term_ gives a fit little to work
with. That is a limit of the term, not of the recordings.

### Results 2, 3 and 6 are now discharged

Result 6 is Result 12 below. Results 2 and 3 are Result 14: the missing analysis
is now `cmd/fit-physical -residual-analysis`, it is tested, and it reruns the
four-window budget, band-limit sweep and static-EQ lower bound from freshly
rendered features. The old sections remain because they are the hypotheses as
originally tested, not because their values are current.

## Result 12 — the objective has no Hessian at the resolution its parameters live at

Result 6's measurement was built (`cmd/fit-physical -hessian`, `PLAN.md` N6) and
run against `fits/fit-tt08x08-lp-hd-series-deep.checkpoint` — the sixteen-take
joint fit of `tt08x08/lp/hd`, 6 875 search evaluations, total **15.186413** under
weights `aab79d40fd96`. **It returned a refusal, and the refusal is the result.**

The run was the 5×5 block {`HIT.A`, `MIC.A`, `AXIS`, `HIT.R`, `MIC.R`} — the only
one whose answer was claimed in advance. 109 evaluations at 11.75 s each, 21
minutes; on that rate the 14 free parameters would be ~77 min and the full 30-wide
space (14 free + 16 velocities) ~5.9 h, which is what makes those runs affordable
whenever there is something to run them for.

### The sweep

Second differences on the diagonal, in normalized parameter units, over the swept
step grid. Every entry is a curvature the tool would have believed if it had been
told which `h` to use:

| `h` →   |    1e-4 |    3e-4 |    1e-3 |    3e-3 |    1e-2 |  3e-2 |
| ------- | ------: | ------: | ------: | ------: | ------: | ----: |
| `HIT.A` | 4.881e6 | 5.430e5 | 1.355e5 | 5.692e4 | 1.050e4 | 1 197 |
| `MIC.A` | 3.184e6 | 9.401e5 | 2.267e5 | 2.619e4 | 4.949e3 | 1 295 |
| `AXIS`  | 1.697e6 | 5.858e5 | 2.168e5 | 2.927e4 | 6.427e3 | 1 205 |
| `HIT.R` |   2 695 |   1 013 | 2.142e4 | 1.174e4 | 2.729e3 |   819 |
| `MIC.R` |   −75.3 | 3.538e5 | 8.100e4 | 1.306e4 | 2.996e3 |   874 |

**All five components report `unavailable`.** The criterion is three consecutive
steps agreeing to within a third of the larger — deliberately coarse, against an
objective whose own reproducibility gates are set at tens of percent — and no
component has such a run anywhere in the grid. `MIC.R` even changes sign.

### Why it is a staircase and not a step-size problem

A genuine curvature is the limit of a second difference as `h → 0`, so the
_numerator_ — the raw finite difference `f(x+h) − 2f(x) + f(x−h)` — must fall as
`h²`. It does not. Multiplying each entry back out, for `HIT.A`:

| h                | 1e-4   | 3e-4   | 1e-3  | 3e-3  | 1e-2 | 3e-2 |
| ---------------- | ------ | ------ | ----- | ----- | ---- | ---- |
| curvature × `h²` | 0.0488 | 0.0489 | 0.136 | 0.512 | 1.05 | 1.08 |

`h²` moves by a factor of 90 000 and the numerator by a factor of 22 — that
is a finite jump in the cost divided by a shrinking `h²`, not a curvature. The
other four behave the same way. What the jumps _are_ is not mysterious: a partial
entering or leaving the matched set, a peak crossing an FFT bin, a decay fit
crossing `slowestSupportedT60`'s admissibility test. **The objective is
deterministic and piecewise-constant at the scale its own parameters live at**,
down to `h = 1e-4` normalized, which for `HIT.A` is 0.036°.

This is a property of the objective, not of the differentiation, and no averaging
removes it — the cost is exactly reproducible, so there is no noise to average.
`PLAN.md` N20 carries the successor question of which of the nine terms steps and
whether any of it is removable.

### The two predictions, both checked, one of them wrong as stated

Direction probes rather than a matrix: one second-difference stencil along a unit
vector, on the same step grid, which needs no Hessian and so survives the sweep's
refusal.

- **The common-angle rotation is exact, and it is three-dimensional.** Every angle
  enters the model only as `Strike.AngleRad − PrincipalAxisAngleRad` or
  `Pickup.AngleRad − PrincipalAxisAngleRad`, and `AXIS` is a free fit parameter,
  so rotating all three together changes nothing. In normalized coordinates that
  direction is **(1, 1, 2)/√6** — the 2 because `AXIS` spans ±90° where the other
  two span ±180°. Measured, it sits **6.07e8 to 7.13e11 times below** the same
  rotation with `AXIS` held, at every one of the six steps: 1.87e−9 against 1 333
  at `h = 3e-2`, on a cost of 15.186413. Result 6's (HIT.A, MIC.A)-only version
  would have reported a failure the model does not have.
- **The radius swap is not flat**, as predicted — the strike side carries a
  contact footprint the pickup side does not, and the pickup side a directivity, a
  radiating moment, a distance gain and a near-field term the strike side does
  not. It stands **7.95e5 to 3.02e11 times above** the floor the exact symmetry
  reaches. The prediction's other half, that it is nonetheless _soft_, is
  **untested rather than confirmed**: the swap and the stiff (HIT.R + MIC.R)
  direction agree to three significant figures at three of the six steps —
  3.521e5 against 3.520e5, 1.021e5 against 1.018e5, 1.756e4 against 1.755e4 — and
  disagree in both directions at the other three. Two directions that cannot be
  told apart are not evidence that one is softer.

How far a broken symmetry stands above the floor is **not** a measure of how
weakly it is broken. That distance is set by the staircase, so it cannot be read
as "the 0.4 % split costs this much".

### Four ways this measurement could have returned confident garbage

Three were anticipated and refused rather than repaired; the fourth was found by
running it.

1. `cost` returns `+Inf` for a config the validator rejects. Retried once at
   `h/3`, then the entry is nulled and its row and column dropped, with the
   reduced dimension reported. Neither happened here.
2. `apply` clamps to [0, 1], so a component within `h` of a bound has a one-sided
   stencil that looks two-sided. Refused and reported, not differentiated.
3. `angleRad` is bounded to ±2π, so the rotation probe has to stay inside it.
4. **`drum.ParamSpec.Map` returns `Shipped` verbatim within half a persistence
   byte of `Default`** — a ±0.196 % detent in normalized units. A component
   sitting on its default is genuinely constant across it, so every stencil point
   returns a bit-identical cost and the second difference is exactly zero. A
   plateau detector that admitted runs of zeros would pick a step inside the
   detent and report a flat spectrum for **every** parameter, which is the most
   confident wrong answer this tool could give. Exact zeros are therefore refused
   as plateau members.

### 12a — which of the nine terms steps, and the line it falls on

`-hessian-terms` decomposes the sweep above into the nine distance terms. It
costs nothing: `match.Distance` returns all nine on every call and
`evaluator.cost` keeps one of them, so the decomposed run is the **same 109
evaluations**, and its total column reproduces the five rows above entry for
entry — checked, not assumed.

The prediction was written before the run: `Unmatched` and `Spurious` are shares
of a matched set and should step hardest; `SpectralEnvelope` and `Envelope`
involve no matching and are the candidates for a genuine plateau; `PartialDecay`
carries `slowestSupportedT60`'s admissibility test and should behave like the
matching terms. All three held.

Median absolute curvature across the five components, at the coarsest and finest
swept step. The ratio is the discriminator, and both ends of it are predicted
rather than chosen: a genuine curvature is `h`-independent and gives **≈ 1**,
while a staircase with a constant numerator gives `(3e-2/1e-4)² =` **9e4** —
divided by the factor ~22 by which the numerator itself grows over that range,
so **≈ 4e3** is what a staircase looks like here.

| term        | reads the matching? | plateaus | \|c\| at 3e-2 | \|c\| at 1e-4 |     ratio |
| ----------- | ------------------- | -------: | ------------: | ------------: | --------: |
| `freq`      | yes                 |      0/5 |          59.9 |       2.236e5 | **3 736** |
| `level`     | yes                 |      0/5 |          77.7 |       1.214e4 |   **156** |
| `decay`     | yes                 |      0/5 |         227.2 |       3.468e5 | **1 526** |
| `unmatched` | yes                 |      0/5 |         582.3 |        1.25e6 | **2 146** |
| `spurious`  | yes                 |      0/5 |         380.8 |       7.781e5 | **2 043** |
| `spectrum`  | no                  |  **5/5** |          34.1 |          64.7 |      1.90 |
| `envelope`  | no                  |  **4/5** |          64.9 |          62.0 |      0.96 |
| `glide`     | no                  |  **3/5** |           2.8 |           1.2 |      0.42 |
| `attack`    | no                  |  **3/5** |          27.0 |          14.2 |      0.53 |

**The line falls on `matchPartials`'s reference-to-candidate assignment, and on
nothing else.** Every term that reads that assignment steps, and none of them
produces a plateau at any component. Every term that does not is smooth, three of
the four within a factor of two of ideal `h`-independence, and `envelope` at 0.96
is as close to a textbook second derivative as this objective has. It is not a
property of the terms' own arithmetic — `decay` and `envelope` are both decay
measurements and land on opposite sides of the line.

Two qualifications, because the smooth column is smooth in a particular way and
not unconditionally. `glide` reads its fundamental off the same partial table
(§5's `measureGlide`), so it is not free of peak picking — what it is free of is
the _cross_-assignment. And the smooth terms' plateaus sit at the **small** end:
`glide` reads −1.243 identically at 1e-4, 3e-4 and 1e-3 and then jumps to 20.31
at 3e-3, which is a peak-picking change crossed by the larger step. That is the
opposite failure from the matched-set terms, which are worst at small `h`, and it
is why three of the four score 3/5 or 4/5 rather than 5/5.

**And the staircase is where the weight is.** At `h = 3e-2` the five matched-set
terms carry 83–95 % of the summed absolute curvature at every component, the four
smooth terms 5–17 %. So this is not a case of a large smooth objective with a
small rough correction: the terms that cannot be differentiated are the terms
that dominate.

That gives `PLAN.md` N20's second question a target it did not have. The
staircase is **one mechanism** — the discrete assignment in `matchPartials` —
shared by five terms rather than nine separate quantization effects, and any
attempt at a soft assignment would be a change to what those five terms _mean_,
which is N20's third question and a decision rather than a measurement.

### What it costs to believe a fitted bank

Nothing here says the fitted bank is bad. It says the local instrument that would
have measured how well-determined it is cannot be built against this objective, so
the only evidence on that question remains the two independent `compare-fits` runs
— which agree poorly on the per-take velocities (ρ = +0.15). A staircase is a
sufficient explanation for that, and now a measured one.

## Result 13 — the proposed (1,1) damping correction has the wrong sign

N3's cheapest remaining hypothesis was an explicit decay correction on the
batter (1,1): the longest-ringing mode is forced to be the lowest-wavenumber mode
the existing correction table does not name, so damp that mode and ask whether
the objective improves before paying for another search.

The experiment needed one missing guard. Hand-editing an archived report would
reuse stored features and prove nothing, while reconstructing a bank from rounded
engineering values would not reconstruct it. `cmd/fit-physical -rescore-report`
therefore reads every **normalised** parameter and every per-take velocity from a
report, but nothing measured: it reloads all WAVs, re-renders all sixteen takes
and re-extracts every feature. It refuses a different reference order, objective
options, duration, quality, parameter table or weight set. Reports predating the
weight fingerprint are admitted only when their complete stored weight object is
exactly equal.

Against `fits/fit-tt08x08-lp-hd-series-deep.json`, at the current two-second
objective and weight set `aab79d40fd96`:

| effective (1,1) correction |  total | spectral dB | envelope dB | decay log ratio |
| -------------------------: | -----: | ----------: | ----------: | --------------: |
|                       0 /s | 15.186 |      14.287 |       3.813 |           0.620 |
|                       1 /s | 18.823 |      14.317 |       9.124 |           0.635 |
|                       2 /s | 21.446 |      14.354 |      13.039 |           0.640 |
|                       4 /s | 23.140 |      14.426 |      15.537 |           0.643 |
|                       8 /s | 23.333 |      14.586 |      15.729 |           0.641 |
|                      16 /s | 23.525 |      15.279 |      15.669 |           0.640 |
|                      32 /s | 23.820 |      15.821 |      15.574 |           0.651 |

The zero row reproduces the archived total to the displayed precision and is the
control that makes the rest readable. The smallest nonzero rate worsens the total
by **3.64**, overwhelmingly through amplitude envelope; the partial decay term
it was meant to help moves slightly worse. Every larger rate stays worse.

**What this settles.** The proposed second correction-table entry is rejected,
and no full refit is earned: the local perturbation already points the wrong way.
This does not withdraw Results 8, 9 and 11d. The reference still shows real
per-pair damping freedom, but with no stable sign and no supported mechanism a
freely fitted vector would be structureless fitted noise. The honest product
change is no change, with that limitation recorded.

Reproduction is the same sixteen-reference command as the fit, plus
`-rescore-report fits/fit-tt08x08-lp-hd-series-deep.json` and
`-mode-correction 1,1=<rate>`. The rate is effective, applied after the fitted
global damping and tilt.

## Result 14 — the residual findings survive on the current target

Results 2 and 3 were stranded on the retired recording because the scripts that
made their four-window budget, band-limit sweep and static-filter fits were never
committed. `cmd/fit-physical -residual-analysis` now performs all three from the
fresh features produced by `-rescore-report` and stores the result in the report.

The full-band result exactly reproduces the fit's spectral-envelope term,
**14.2873595 dB**, both as an aggregate and as the mean of its sixteen take
terms. By window:

| attack 0–20 ms | early 20–100 ms | body 100–400 ms | tail 400–2000 ms |
| -------------: | --------------: | --------------: | ---------------: |
|       8.865 dB |       12.565 dB |       17.974 dB |        17.746 dB |

The error is already above the 3.5 dB reproducibility gate at attack, then nearly
doubles. The later spectrum is wrong; the conclusion does not depend on the old
recording's particular partial at 186 Hz.

### Band coverage is real and insufficient

Every restricted vector is re-centred after selecting its bands, so a removed
high-band offset cannot leak into the retained shape:

| maximum centre | bands | mean error | attack |  early |   body |   tail |
| -------------: | ----: | ---------: | -----: | -----: | -----: | -----: |
|       12.5 kHz |    24 |     14.287 |  8.865 | 12.565 | 17.974 | 17.746 |
|        3.2 kHz |    19 |     12.189 |  8.528 | 10.008 | 11.857 | 18.361 |
|        2.0 kHz |    16 |     11.697 |  9.137 | 10.439 |  9.741 | 17.471 |
|        1.6 kHz |    16 |     11.697 |  9.137 | 10.439 |  9.741 | 17.471 |

Restricting the comparison to where the modal bank carries full content buys
**2.59 dB of 14.29**. It cannot reach the gate, and the tail remains the worst
window. Result 3's first falsification survives.

### No static observation filter can reach the gate

The correction is a piecewise-linear curve over the logarithmically spaced
bands, shared by every take and window. Since each window is mean-removed,
overall gain is unidentifiable and `controls - 1` is the number of shape degrees.
IRLS minimises the exact reported quantity — the mean of per-window RMS norms —
rather than a proxy global RMS.

| controls | shape degrees |     residual |
| -------: | ------------: | -----------: |
|        2 |             1 |    12.710 dB |
|        3 |             2 |    11.426 dB |
|        5 |             4 |    11.414 dB |
|        7 |             6 |    11.199 dB |
|       24 |            23 | **9.813 dB** |

At 24 controls the basis spans every possible static mean-free per-band shape.
Its 9.81 dB floor is therefore not a statement about a chosen filter topology;
it is the lower bound for **any** static post-filter on these features, and it is
still 2.80 times the 3.5 dB gate. Result 3's second falsification survives too.

The positive claim is bounded deliberately. These measurements establish a
time-varying residual and reject two observation-side explanations. They do not
identify a unique physical mechanism. Result 13 simultaneously rejects the one
mode correction that had been proposed as that mechanism.

## Result 15 — the current objective cannot identify cavity loss

N19 establishes that the cavity's 659.5 Hz transverse mode is under-damped
against the head loss law, but the default pressure loss of 5 /s has no physical
calibration. Before asking a new capture to calibrate it, the existing licensed
recordings can answer a narrower question: does the current objective constrain
the field at all?

`cmd/fit-physical -cavity-loss` is the engineering override for that experiment.
Like `-mode-correction`, it is not a product parameter and is recorded in the
report and checkpoint fingerprint. An explicit zero means a lossless cavity;
leaving the flag unset keeps the configured default. With `-rescore-report`, the
normalised bank and all sixteen per-take velocities stay fixed while every WAV is
reloaded, every take is re-rendered and every feature is re-extracted.

Against the same archived joint fit as Results 13–14:

| cavity loss λ |  total | decay log ratio | spectral dB | envelope dB | glide cents |
| ------------: | -----: | --------------: | ----------: | ----------: | ----------: |
|          0 /s | 15.209 |           0.621 |      14.287 |       3.813 |      25.296 |
|          5 /s | 15.186 |           0.620 |      14.287 |       3.813 |      25.195 |
|         10 /s | 15.183 |           0.620 |      14.288 |       3.814 |      25.092 |
|         15 /s | 15.168 |           0.620 |      14.288 |       3.814 |      24.617 |
|         20 /s | 15.154 |           0.620 |      14.288 |       3.815 |      24.201 |
|         30 /s | 15.131 |           0.620 |      14.288 |       3.816 |      23.470 |
|         40 /s | 15.112 |           0.620 |      14.289 |       3.818 |      22.866 |
|         60 /s | 15.104 |           0.620 |      14.290 |       3.820 |      22.547 |
|         80 /s | 15.125 |           0.620 |      14.290 |       3.822 |      23.122 |

The shallow minimum near 60 /s is **not a fitted value**. It improves the
shipped 5 /s total by only **0.083**, against a measured total-objective floor of
6.32 on these references, and the complete 0–80 /s span moves only 0.106. Even
the terms designed to read decay barely respond: partial decay is unchanged to
the displayed precision and amplitude envelope moves by 0.007 dB, against gates
of 0.55 and 1.5 dB. Almost all of the apparent improvement is 2.65 cents in
glide, itself only 0.088 of its 30-cent gate.

**What this settles.** The licensed velocity series cannot calibrate λ through
this objective, and a full search at 60 /s is not earned. N19 therefore stays
physical-measurement-bound and the shipped default stays at 5. The result also
prevents a tempting circular argument: choosing 60 because it matches the head
ζ and then pointing at the 0.083 objective improvement would not be two pieces of
evidence; neither exceeds the measurement floor.

Reproduction is the same sixteen-reference `-rescore-report` command as Result
13, with `-cavity-loss <rate>`. The sweep spans the lossless control, the shipped
default, the 13.6 /s threshold at which N19's under-damping regression begins to
close, and approximately 60 /s where the 659.5 Hz cavity mode reaches the head
law's ζ.

## Result 16 — the tail window was a fifth of its name

_Measured 2026-12-29._ The spectral tail window is declared as 0.4–2.0 s. Until
this date it was cut to `WindowFFTSize` = 16 384 samples before the transform, so
at 48 kHz it ended at **0.741 s** and covered 21 % of its span. A 2 kHz tone
entering at 1.0 s changed the tail's 2 kHz band by exactly 0.00 dB. The transform
is now sized to hold its segment; windows that already fitted are unchanged.

The floor, re-measured with `cmd/measure-objective` on
`reference/tt08x08/lp/hd/v*.wav`:

| Quantity                            | Before |     After |
| ----------------------------------- | -----: | --------: |
| Spectral envelope, median (dB)      |  2.842 | **2.428** |
| Spectral envelope, p90 (dB)         |  3.242 | **2.835** |
| Spectral envelope, proposed gate    |    3.5 |   **3.0** |
| Total under shipped weights, median |  6.324 | **6.126** |
| Total under shipped weights, p90    |  8.251 | **8.056** |

The other eight terms are identical to the last printed digit.

**The gate moved from 3.5 to 3.0 later the same day**, after the runs of Result 18
and separately from them. That is a heavier weight, so the floor rises again, to
**6.230 median / 8.155 p90**, and that is the pair to read a total against now.

**Totals recorded before either change are not comparable with totals after it.**
The weight fingerprint catches the second and not the first, because repairing the
window moved no weight. Re-score an archived report with `-rescore-report` before comparing it.

## Result 17 — the glide curve exists on the low-pitch set

**Its windows start at 50 ms and miss most of the bend: see Result 27b.**

_Measured 2026-12-29_, independently of `measureGlide`: heterodyne the mono
reduction at 240 Hz, smooth with a 12 ms Gaussian, and fit the phase slope over
0.05–0.12 s and 0.40–0.60 s after the onset. Positive means the pitch fell.

| take | early → late | shipped | take | early → late |  shipped |
| ---- | -----------: | ------: | ---- | -----------: | -------: |
| v01  |      +13.2 ¢ |  +2.1 ¢ | v09  |      +28.5 ¢ |  +40.5 ¢ |
| v02  |      +16.0 ¢ | +12.1 ¢ | v10  |      +35.1 ¢ |      n/a |
| v03  |      +19.4 ¢ | +20.5 ¢ | v11  |      +37.9 ¢ |      n/a |
| v04  |      +19.4 ¢ | +16.2 ¢ | v12  |      +38.9 ¢ |      n/a |
| v05  |      +19.1 ¢ | +20.7 ¢ | v13  |      +36.9 ¢ |  +13.9 ¢ |
| v06  |      +25.9 ¢ | +35.9 ¢ | v14  |      +39.4 ¢ |  +37.3 ¢ |
| v07  |      +17.6 ¢ | +14.2 ¢ | v15  |      +40.1 ¢ | +132.8 ¢ |
| v08  |      +20.4 ¢ | +30.0 ¢ | v16  |      +44.5 ¢ |  +40.1 ¢ |

The curve is close to monotone, from 13 ¢ on the softest take to 45 ¢ on the
hardest. The late frequency stays within 238.7–240.1 Hz throughout, so it is the
early frequency that moves, as tension modulation predicts.

- ~~The Berger coefficient **can** be calibrated from these recordings, against
  this curve.~~ Result 23 tried: the model cannot bend this far within its knobs.
- It cannot be read off the archived joint fits, whose glide term saw the shipped
  column: three takes missing and one off by a factor of three.
- The two windows here start later than the shipped 30 ms early probe, so the two
  columns are not expected to agree take by take.

## Result 18 — velocities solved instead of searched, and takes the fit never saw

A joint fit on this set searches 14 bank parameters and 16 strike velocities. The
velocities are a nuisance: two searches returned vectors correlating at +0.15.
Given a bank they are also independent of each other, so each can be picked off a
grid. `cmd/fit-physical -profile-velocities` does that, at a cost that does not
grow with the number of takes.

> Seven of the eight fits below are tuned to the wrong pitch; see Result 26.

**Searched velocities misranked the archived fits** (_measured 2026-12-29_, both
banks frozen and re-scored through the Result 16 window with `-rescore-report`, a
12-point grid):

| Bank          | Recorded velocities | Solved velocities |
| ------------- | ------------------: | ----------------: |
| `series-deep` |          **15.475** |            14.750 |
| `series`      |              16.110 |        **13.912** |

The run with the worse total had the better drum. A solved total is a minimum over
the grid, so compare it only with other solved totals.

### 18a — the withheld-take protocol

_Written 2026-12-29, before any of these runs was started._

No fit in this file has been scored on a take it was not fitted to.
`scripts/study-withheld.sh` does it for `lp/hd`: odd takes fitted and even takes
withheld, then the reverse, so each of the sixteen is withheld once.

- **Arms.** _Profiled_ solves the velocities (14 dimensions); _searched_ carries
  them (22). Both get about 9,100 renders per fit, one unseeded restart, and
  seeds 1 and 2.
- **Score.** The mean total over the sixteen withheld takes, pooled over the two
  halves. Both arms pick each withheld take's velocity from the same 12 points.
- **Yardsticks**, on the same withheld takes: the shipped bank; the one fitted
  _recording_ closest to the other fitted ones; and, harder, the closest fitted
  recording for each withheld take.

What will be concluded, decided in advance:

1. _Profiled_ becomes the recommended way to fit a series only if it scores lower
   than _searched_ under **both** seeds.
2. A fitted bank is said to describe the drum better than one recording of it only
   if its pooled score is below the single-recording yardstick under both seeds.
3. A difference between arms smaller than the difference between seeds is reported
   as no difference.

This is a small budget: about a quarter of the renders per restart that
`series-deep` had. A poor score therefore says the search did not get there, and
not that the model cannot.

### 18b — what came out

_Measured 2026-12-29_ under the 3.5 dB spectral-envelope gate, which has since
moved to 3.0; re-score these reports before comparing them with newer ones. Lower is better.
"Fitted" is the total on the fit's own takes; its searched rows use searched
velocities, so compare them with each other and not across the arms.

| Seed | Arm      | Odd takes fitted: fitted → withheld | Even takes fitted: fitted → withheld | Pooled withheld |
| ---- | -------- | ----------------------------------: | -----------------------------------: | --------------: |
| 1    | profiled |                     13.885 → 14.432 |                      14.008 → 14.542 |      **14.487** |
| 1    | searched |                     16.012 → 16.285 |                      14.432 → 14.025 |      **15.155** |
| 2    | profiled |                     15.636 → 17.321 |                      17.479 → 17.179 |      **17.250** |
| 2    | searched |                     17.745 → 18.274 |                      18.795 → 17.021 |      **17.648** |

| Yardstick on the same withheld takes    | Pooled |
| --------------------------------------- | -----: |
| Shipped bank                            | 39.909 |
| One recording (v05 for even, v06 odd)   | 13.129 |
| Closest fitted recording, for each take |  7.824 |

Against the rules in 18a:

1. _Profiled_ scored lower under both seeds, by 0.67 and 0.40. That was necessary
   for a recommendation, not sufficient.
2. **No fitted bank beat one recording of the drum.** All four pooled scores are
   above 13.129, the closest by 1.36.
3. **The arms are reported as no different.** Changing the seed moves the pooled
   score by 2.76 (profiled) and 2.49 (searched), four to seven times what changing
   the arm does. _Profiled_ also won only the odd-fitted half, under both seeds,
   and lost the other.

So profiled velocities are **not** established as the better way to search. What
stands is the narrower result above: a finished bank should be _scored_ with
solved velocities, because searched ones reversed a ranking.

The seed is the finding. One restart of about 9,100 renders returns a drum whose
score depends mostly on where the search happened to start, so no change to the
fitter worth less than about 2.5 points can be seen at this budget with one
restart. The next comparison needs several restarts per arm before it needs a
better idea. The withheld totals do not run away from the fitted ones, so the
gap to the recording is not over-fitting: the search stops short, the model cannot
get there, or both. Fitting the model's own renders, where the answer is known,
would tell those apart.

## Result 19 — fitting a drum whose parameters are known

Result 18 left open why no fit reaches a recording: the search stops short, or the
model cannot get there. Here the target is the model itself, so the second cannot
be the reason.

### 19a — the known-drum protocol

_Written 2026-12-29, before any of these searches was started._

- **Targets.** `scripts/known-drum` renders two drums at the twelve velocities of
  the fitter's grid. _Fitted_ is the bank Result 18b's profiled run found under
  seed 1. _Drawn_ was drawn uniformly from [0.1, 0.9] and owes nothing to a search.
- **Noise.** White, 90 dB below each take's peak, which is where the recordings
  end. Without it the right answer is not 0 either once a file is written: the
  band levels have no floor, so rounding alone moved the shipped drum 6.4 points
  from itself at 16 bits and 4.9 at 24.
- **Fits.** `scripts/study-known-drum.sh`, seeds 11, 12 and 13: Result 18's
  profiled arm and budget (764 candidates, 9,168 renders), the same binary and the
  same 3.5 dB gate. Eight takes fitted, four withheld.
- **What the right answer scores**, measured beforehand on the fitted takes:
  3.121 (_fitted_) and 1.112 (_drawn_). The solver returns fifteen of the sixteen
  true velocities.
- **Comparison.** The four profiled fits to recordings ended at 13.885, 14.008,
  15.636 and 17.479 on their own takes, a mean of 15.25.

What will be concluded, decided in advance, from the mean total over the three
seeds for each drum:

1. **At least 10 for both drums:** the search is the main limit at this budget. It
   leaves most of the distance seen on recordings even when a perfect answer
   exists.
2. **At most 6.126 for both drums**, the objective's median floor under this gate:
   the search arrives, and what remains on recordings is the model.
3. **Anything else:** both contribute, and the numbers are given without a verdict.
4. A parameter counts as recovered if all three seeds end within 0.1 of its
   normalized value. A blind guess does that about once in a hundred.

### 19b — what came out

_Run 2026-12-29. Totals under the 3.5 dB gate, on the takes fitted and the takes
withheld._

| Drum     | Seed         | Fitted takes | Withheld takes |
| -------- | ------------ | -----------: | -------------: |
| _fitted_ | right answer |        3.121 |          3.428 |
|          | 11           |        7.598 |          8.823 |
|          | 12           |        7.960 |          9.256 |
|          | 13           |        9.382 |         12.119 |
|          | mean         |    **8.313** |     **10.066** |
| _drawn_  | right answer |        1.112 |          1.853 |
|          | 11           |        7.727 |          9.954 |
|          | 12           |        2.949 |          4.358 |
|          | 13           |        4.576 |          7.162 |
|          | mean         |    **5.084** |      **7.158** |

**Rule 3 applies: no verdict.** _Fitted_ is above 6.126 and below 10, so neither
of the first two rules holds for both drums. What the numbers do show:

- **The search stops short even when a perfect answer exists**, by 5.2 points on
  _fitted_ and 4.0 on _drawn_ on average. A total cannot be read as the model's
  distance from a recording without allowing for several points of search.
- **Fits to recordings end higher still.** The worst of these six (9.382) is below
  the best of the four profiled fits to recordings (13.885). That gap is not the
  model's share: the search may also do worse where no exact answer exists, which
  this study cannot see.
- **The last third of the budget gained little.** From candidate 500 to the end
  the six improved by 0.13 to 1.04 points, while the seeds of _drawn_ ended up to
  4.8 apart. More seeds look like the better use of renders; this was not tested.

**A low total does not mean the parameters were found.** By rule 4, one of
fourteen free parameters was recovered on _fitted_ (batter tension) and two on
_drawn_ (attack level and attack tone). A single run had five to seven of the
fourteen within 0.1. The best of the six, _drawn_ under seed 12 at 2.949, is
inside the objective's floor and still puts the resonant tension 0.20, the
nonlinearity 0.23 and the hardness 0.17 away from the truth.

**The velocities can come out backwards.** _Drawn_ under seed 11 gave the takes
struck at 2, 4, 6, 7, 8, 9, 10 and 12 twelfths the velocities 12, 12, 11, 9, 8, 8,
7 and 7. At the true bank the solver keeps the order, 10 and 12 tying, so this is a wrong
bank compensating through the velocities. The other five runs kept the order, but
for one pair under _drawn_ seed 13.

One detail of the tool: under _drawn_ seed 13 the search returned a point scoring
4.814 after it had evaluated one at 4.576. The report holds the better one, which
the checkpoint had kept.

## Result 20 — one long search or several short ones

Result 19b saw the last third of a search gain little while seeds ended far apart,
and guessed that more seeds would use the renders better. This tests the guess.

### 20a — the split-budget protocol

_Written 2026-12-30, before any of the new searches was started._

- **Targets.** The two known drums of Result 19, unchanged.
- **Fits.** `scripts/study-known-drum.sh` with six new seeds per drum, 14 to 19:
  same budget (764 candidates), same binary, same 3.5 dB gate.
- **No short searches are run.** mayfly's `ma` variant never looks at its iteration
  budget, so a short search is the first part of a long one under the same seed.
  Checked on a toy objective in 14 dimensions: 200 seeds, stopped after 3, 4, 6
  and 9 of 20 iterations, gave identical curves.
- **Comparison.** One search of 20 iterations (764 candidates) against the best of
  three stopped after 6 (738 candidates). `scripts/split-budget` averages the
  second over all twenty ways of picking three of the six seeds. Both sides read
  the search's own convergence curve, on the fitted takes.
- **Already seen.** Seeds 11, 12 and 13 point both ways: three short searches would
  have been better on _drawn_ (3.659 against 5.163) and worse on _fitted_ (8.669
  against 8.313). They prompted the question, so they do not count towards the
  answer.

What will be concluded, decided in advance, from the six new seeds:

1. **Three short searches at least 1.0 lower on both drums:** split the budget. 1.0
   is one term moving by its whole gate.
2. **One long search at least 1.0 lower on both drums:** keep it.
3. **Anything else:** the split makes no difference this study can show.
4. The splits into 2, 4 and 5 searches are reported but decide nothing.

### 20b — what came out

_Run 2026-12-30. Totals of the search's own curve on the fitted takes, seeds 14 to 19._

| Searches × iterations | Candidates | _fitted_ | _drawn_ |
| --------------------- | ---------: | -------: | ------: |
| 1 × 20                |        764 |    9.002 |   5.897 |
| 2 × 9                 |        714 |    9.082 |   4.609 |
| 3 × 6                 |        738 |    9.859 |   3.909 |
| 4 × 4                 |        688 |   11.724 |   5.690 |
| 5 × 3                 |        675 |   13.557 |   5.841 |

**Rule 3 applies: no difference this study can show.** Three short searches are
1.988 lower on _drawn_ and 0.857 higher on _fitted_. The guess of Result 19b, that
more seeds use the renders better, does not hold in general.

**What separates the seeds is the batter tension.** The ends are 2.034, 3.043 and
2.444 on _drawn_ where the tension came out at 0.81 to 0.87 against a true 0.865,
and 9.173, 9.356 and 9.329 where it came out at 0.50 or 0.51. On _fitted_ five seeds
found it (0.30 to 0.33 against 0.299) and ended between 7.275 and 9.235; the sixth
settled at 0.61 and ended at 12.848. The four searches with a wrong tension are the
three worst on one drum and the worst on the other. Their last fourteen iterations took off 1.0 to 1.4 points.

**It shows early.** After six iterations the three good searches on _drawn_ stood
at 3.3 to 4.2 and the three stuck ones at 10.2 to 10.8.

### 20c — starting from the partial frequencies does not help

> The lowest strong partial alone does settle the tension; see Result 26d.

`-seeded-restarts` starts a search where the modal frequencies fit the recording's
partials, which should settle the tension. An exploratory check on random drums,
without any search, says it does not. The code was not kept.

- **The frequencies it compares with are not the drum's.** They are those of each
  head alone. The air between the heads moves the lowest axisymmetric modes. With
  the coupled frequencies the error at the true parameters fell from 23 and 10 cents
  to 0.7 and 1.8 on two of 24 drums.
- **On the others, many partials are not modes.** On four drums looked at closely,
  up to about half were peaks of the attack noise, 100 cents and more from any mode.
  With the attack layer off, all lay within 8 cents of a coupled mode.
- **Repairing both was not enough.** On 40 drums the shipped measure put the batter
  tension within 0.1 on 16. Coupled frequencies, a cap on what one partial may cost,
  three strike strengths and leaving out up to the first 0.4 s gave 5 to 19. A set of
  partials is matched about as well by a wrong tension as by the right one.

## Result 21 — a race between searches

Stuck searches are behind after a few iterations (Result 20b). So start three, stop
the two that trail, and spend the rest of the budget on the leader.

### 21a — the race protocol

_Written 2026-12-30, before any of the searches counted here was started._

- **The race.** Three searches run 3 iterations; the one with the lowest total goes
  on to 12. That is 738 candidates, against 764 for one search of 20.
- **Where it comes from.** It was picked by looking at the curves of Results 19 and 20. Over seeds 11 to 19 it scores 8.55 against 8.77 on _fitted_ and 3.65 against
  5.65 on _drawn_. Heats of 2 and 4 iterations come out within 0.6 of it. Those
  curves chose the rule, so they do not count as evidence for it.
- **Targets.** Six new drums of `scripts/known-drum`, drawn like _drawn_: `random-2`,
  `-6`, `-12`, `-13`, `-14` and `-15`. New drums rather than new seeds, because the
  two old ones disagree.
- **How they were chosen.** They are the first six whose right answer scores at most
  6.126, the objective's median floor under this gate: 4.936, 5.310, 2.217, 1.656,
  4.004 and 5.709. Of the first 24 drums 16 score higher, up to 16.828, mostly the
  strongly damped ones. They fade into the noise, and a total made of noise cannot
  tell a good search from a bad one.
- **Changed after a first start.** The protocol first named `random-1` to `random-6`.
  Its searches were stopped within three minutes, when the right answer for
  `random-1` came out at 11.396. None had reported a total, and the rules below are
  unchanged.
- **Fits.** `scripts/study-known-drum.sh`, seeds 1, 2 and 3 on each drum, with the
  budget, binary and 3.5 dB gate of Result 20. The race is read off the same curves,
  which Result 20a explains.
- **Comparison.** For each drum, the mean end of the three long searches minus the
  end of the race between them. `scripts/split-budget` prints both.

What will be concluded, decided in advance, from the mean gain over the six drums:

1. **At least 0.5, and a gain on at least four drums:** build the race into
   `fit-physical`.
2. **Zero or less:** drop the idea.
3. **Anything else:** no verdict.

Drawing six drums at a time from the old curves, rule 1 fires 77 times in 100. With
their mean gain subtracted it still fires 18 times in 100, so a pass is good
evidence and not proof.

### 21b — what came out

_Run 2026-12-30. Totals on the fitted takes; the race column is the search that led
after 3 iterations, read at 12._

| Drum        | Right answer | Three searches of 20  |  Mean |  Race |   Gain |
| ----------- | -----------: | --------------------- | ----: | ----: | -----: |
| `random-2`  |        4.936 | 8.336 / 6.205 / 8.251 | 7.597 | 6.406 | +1.191 |
| `random-6`  |        5.310 | 6.765 / 5.993 / 7.734 | 6.830 | 7.935 | −1.105 |
| `random-12` |        2.217 | 6.090 / 6.987 / 8.286 | 7.121 | 7.199 | −0.078 |
| `random-13` |        1.656 | 2.584 / 9.131 / 8.922 | 6.879 | 9.078 | −2.199 |
| `random-14` |        4.004 | 6.084 / 9.050 / 8.287 | 7.807 | 9.211 | −1.403 |
| `random-15` |        5.709 | 6.694 / 6.493 / 8.094 | 7.093 | 6.848 | +0.246 |

**Rule 2 applies: the idea is dropped.** The mean gain is −0.558, with a gain on two
drums of six.

**Three iterations are too early to pick a winner.** The leader at that point ended
best on two drums of six, which is what drawing one of three blindly gives. On
`random-13` the search that ended at 2.584 stood at 11.548, behind one at 10.783
that never got below 8.922. That the stuck searches show early (Result 20b) was a
property of _drawn_.

**Other settings are not evidence either way.** With the same 738 candidates, heats
of 2 and 4 iterations score 6.383 and 6.576 on these drums, against 7.780 for the 3
that was tested and 7.221 for one long search. Neighbouring settings that differ by
1.4 show how much six drums leave to chance. Adopting one of them now would repeat
the choice that failed here.

**Splitting evenly changes little as well.** One search of 20 scores 7.221, two of 9
score 6.982 and three of 6 score 7.011.

**The batter tension separates the searches here too.** Twelve of eighteen came
within 0.1 of the true value and six did not. On all four drums with a miss, every
search that missed ended behind every one that found it. The reverse does not hold:
two searches on `random-2` ended above 8.2 with the right tension.

**What did help is keeping the best of several full searches.** The best of three
averages 5.575 against 7.221 for one, at three times the candidates. On every drum
the search with the lowest total was also the lowest on the four withheld takes,
6.710 on average against 8.330. `fit-physical` already works this way: by default it
runs one restart per available core and keeps the best.

## Result 23 — what the glide says about the tension nonlinearity

Result 17 says the Berger coefficient can be calibrated against its glide curve.
This checks that claim before anyone uses it. (Result 22 is the known-tension
study, which was still running when this was written.)

### 23a — the glide protocol

_Written 2026-12-30, before any render was scored._

**The problem.** The curve is sixteen glides. The model answers it with one `NLIN`
and sixteen strike velocities, and nobody measured the velocities. A soft strike
on a strongly nonlinear head and a hard strike on a weakly nonlinear one may bend
alike, in which case the recordings fix the product and not `NLIN`.

**The reading.** `scripts/glide-curve` repeats Result 17's measurement, whose code
was never committed. A test holds it to that table within 1 ¢ per take.

**The drums.** Thirty drums drawn as Result 19's `random-N`, seeds 101 to 130, at
8" × 8" and the draft tier. Each then gets the two things the recordings do fix,
at `NLIN` 0: `B.TUNE` so that its fundamental reads the takes' mean late
frequency, searched between 1000 and 2000 N/m so that it is the (0,1) mode that
lands there, and `DAMP` so that the fundamental falls between the two windows by
the takes' mean amount. A drum counts as matched within 0.5 Hz and 1 dB. The
others are dropped and counted.

**The renders.** Every matched drum at `NLIN` 0.25, 0.5, 1 and 2, each at twelve
velocities up to a full strike, which is 3 m/s in this model.

1. **Product or value.** For a 30 ¢ glide, compare `NLIN` × velocity² across the
   four settings. A median largest-to-smallest ratio below 1.2 means the glide
   fixes the product only.
2. **Can the attack supply the velocity?** Crest factor over the first 50 ms
   follows the take order (ρ = +0.91) and ignores gain. With velocities chosen to
   give the right glides, each setting predicts sixteen crest factors, and the one
   closest to the measured ones is the estimate. _Control:_ let every matched drum
   play the recording at `NLIN` 0.5 and at 1, and estimate it from the other drums,
   as the real drum would have to be.
3. **The bound.** The smallest `NLIN` at which a full strike still bends by the
   44.5 ¢ of the hardest take.

**Rules.**

1. Fewer than ten matched drums: no answer.
2. The control lands within a factor of 1.5 of the truth in at least 80 % of its
   cases, and the recorded crest factors lie inside the range the drums produce:
   `NLIN` is reported as a value with its spread over the drums.
3. Otherwise `NLIN` **cannot be determined** from these recordings. What is
   reported is the bound, and whether the shipped setting of 1 respects it. The
   bound assumes that nobody struck harder than the model's full strike.

No rule changes a default. A new one changes the shipped sound and is a decision
for a person.

### 23b — the first run stopped at rule 1, and an amendment

_Run 2026-12-30._ **Three of thirty drums matched**, so rule 1 gives no answer. The
other 27 died too fast: at the lowest `DAMP` the knob has, their fundamental still
fell 22 to 103 dB between the windows, where the recordings fall 18.9. The
protocol caused that. It drew `D.TILT` from 0.3 to 2.7, `D.TILT` multiplies the
same loss law as `DAMP`, and the three that matched all had 0.35 to 0.41.

Those three bent by 1 to 4 ¢ at a full strike with `NLIN` at 2, the end of the
knob, where the recordings bend by 13 to 45 ¢. So there may be a question before
the one asked above.

**Amended before the second run**, with everything not named here unchanged:

- `D.TILT` is drawn uniformly from 0 to 0.5. The seeds and all other draws stay.
- **Reach.** For each matched drum, the largest bend a full strike produces at
  `NLIN` 2, 4, 8, 16, 32 and 64. Above 2 this scales the coefficients past what the
  knob allows. It is reported for Result 17's early window and for one at
  0.02–0.05 s, to tell a head that hardly bends from one that has finished bending
  before the reading starts.
- **Rule 4.** If fewer than half of the matched drums reach 44.8 ¢ at `NLIN` 2, the
  model cannot produce the recorded curve with this knob, and rules 2 and 3 do not
  apply. What is reported is how far short it falls, and whether any larger
  coefficient closes the gap.

### 23c — what came out

_Run 2026-12-30_, `go run ./scripts/glide-curve -study reference/tt08x08/lp/hd/v*.wav`.
Twenty-two of thirty drums matched. **Rule 4 applies: at `NLIN` 2, the end of the
knob, none of them bends by the 44.8 ¢ of the hardest take at a full strike.** So
these recordings give no value for `NLIN`, and rules 2 and 3 do not apply.

Sixteen of the 22 are the ones to read. The other six bend by 4 to 63 ¢ with the
nonlinearity off, which is beating between neighbouring modes. That split was made
after seeing the result, and it does not change which rule applies.

| Full strike                   | Median bend | Largest | Reach 44.8 ¢ |
| ----------------------------- | ----------: | ------: | -----------: |
| 3 m/s, `NLIN` 1 (as shipped)  |       6.4 ¢ |    18.0 |      0 of 16 |
| 3 m/s, `NLIN` 2 (end of knob) |       9.1 ¢ |    21.7 |      0 of 16 |
| 3 m/s, as if `NLIN` were 8    |      19.1 ¢ |    39.1 |      0 of 16 |
| 3 m/s, as if `NLIN` were 32   |      55.9 ¢ |    92.9 |      9 of 16 |
| 6 m/s, `NLIN` 1               |      20.9 ¢ |    83.9 |      1 of 16 |
| 9 m/s, `NLIN` 1               |      35.2 ¢ |    48.9 |      1 of 16 |
| 12 m/s, `NLIN` 1              |      50.7 ¢ |   100.4 |      8 of 16 |

- **Coefficient and strike speed both close the gap, and the recordings cannot say
  which is right.** The 3 m/s of a full strike is a constant of the model, not a
  measurement of this drummer. A measured stick speed would decide it.
- The bend is not hidden before the reading starts. Between 0.02 and 0.05 s the
  same 16 drums bend by a median of 9.3 ¢ at `NLIN` 2.
- The 16-take fit of N5 has the same gap. Rendered at its own velocities, it bends
  by less than 1 ¢ on every take.
- _Cross-check._ On four of the drums at `NLIN` 2 the shipped glide estimator, which
  starts earlier, also stays below 21 ¢.

The attack does not help with the velocity either. In the control, crest factors
found the right setting in 4 of 11 cases, and the recorded ones run from 2.77 to
5.96 where the drums give 3.15 to 3.71.

## Result 24 — how hard a full strike is, and what the tension coefficient should be

Result 23 left two explanations for a glide that is too small: the coefficients, or
the 3 m/s of a full strike. Published measurements bear on both.

### 24a — the protocol

_Written 2026-12-30, before anything below was rendered._ Known beforehand and
therefore not a test: the bends at 3, 6, 9 and 12 m/s in Result 23c, and the
arithmetic on the shipped pulse in the next paragraph.

**What the shipped strike is.** The prescribed pulse carries mallet mass times
speed and no rebound, so mass and speed are one number in the sound: 0.045 Ns at a
full strike.

**What was measured.**

| Source                                     | Drum                         | Reading                                                          |
| ------------------------------------------ | ---------------------------- | ---------------------------------------------------------------- |
| Dahl & Altenmüller 2008, Table 1           | 14" rototom, Ambassador head | seven strokes, 50–90 N, 5.1–5.7 ms, 0.114–0.172 Ns               |
| Dahl, Grossbach & Altenmüller 2011, Fig. 3 | the same kind                | forte 4–6 m/s for one player, about 7–12 m/s for another         |
| the same, Fig. 4, read by eye to ±0.4 ms   | the same kind                | 6.9 ms at 5 N, 6.4 at 20 N, 5.8 at 45 N, 5.4 at 68 N             |
| Rossing 1992, p. 46                        | bass drum, 80–100 cm         | "typical": 6 mm of deflection raises the frequency by about 10 % |

No stroke of the 2008 table has a stated dynamic level, no source measured an 8"
tom, and nobody measured the drummer of the reference takes.

**A. Stick mass.** A twin of the rototom: one head, 0.3556 m, struck 12.5 cm from
the rim, Hertzian contact as `DefaultContact` has it, tuned to 100, 150 and 200 Hz
because its pitch is not given. For stick masses of 5, 10, 15 and 20 g, find the
speed that gives the peak force of each stroke in the table and compare the
impulse. _A mass is supported_ if the impulse is within 25 % for at least five
strokes of seven at every tuning. The contact time against force is reported beside
Fig. 4 and decides nothing.

**B. Tension coefficient.** Berger's law for a film of thickness \(h\) gives
\(\beta = Eh / \left(2(1-\nu^2)A\right)\), so it falls with the head's area \(A\).
`tomparams.Config` changes the radius and leaves the coefficient alone.

1. _The formula_ holds if it puts Rossing's 6 mm between 5 and 20 % on a bass drum
   of 82 cm with a 0.25 mm head at 40 to 60 Hz, with \(E\) from 3.5 to 5.5 GPa and
   \(\nu = 0.38\).
2. _The shipped coefficient_ is physical for the 12" default if it is within a
   factor of 1.5 of the formula at \(E = 4.5\) GPa.
3. If both hold, the 8" drum should have 2.25 times the coefficient it gets.

**C. The bend.** The matched drums of Result 23 that are free of beating, `NLIN` 1,
full strikes at 3, 8, 10, 12 and 14 m/s, with the coefficient as shipped and times 2.25. _A combination passes_ if at least half of the drums reach the 44.8 ¢ of the
hardest take.

**D. What else changes.** On the default drum, for each speed: peak level, spectral
centroid of the first 50 ms, bend, how much of the tension cap is used, and the
samples solved without mode coupling. Reported, not judged.

**What will be recommended.** The lowest speed from 8 m/s up that passes C, with the
coefficient that B supports. If none passes, the gap has a third cause and nothing
is recommended. A stick mass that A supports stays; if A supports another one,
speed and mass are recommended together so that the impulse is the measured one.
No rule changes a default.

### 24b — what came out

_Run 2026-12-30_, `go run ./scripts/glide-curve -strikes ABCD
reference/tt08x08/lp/hd/v*.wav`.

**A. No stick mass is supported.** None gets five strokes of seven at every tuning.

| Mass | Impulse over the measured one at 100 / 150 / 200 Hz | Speeds needed |
| ---: | --------------------------------------------------: | ------------: |
|  5 g |                                  0.75 / 0.77 / 0.71 |     10–18 m/s |
| 10 g |                                  1.52 / 1.33 / 1.18 |      8–17 m/s |
| 15 g |                                  2.23 / 1.82 / 1.62 |      6–15 m/s |
| 20 g |                                  2.77 / 2.25 / 1.81 |      5–14 m/s |

The entries are means over the seven strokes. 15 g is too heavy at every tuning. A
probe outside the protocol moved the tip stiffness tenfold either way: ten times
stiffer puts 10 g at 0.90–0.94 and 15 g at 1.4–1.5, and 5 g at 0.4. So **about 10 g
fits best**, and that depends on a tuning and a stiffness nobody measured.

None of this reaches the shipped sound, whose prescribed pulse knows only mass
times speed. There the comparison is direct: a full strike carries 0.045 Ns and the
seven real ones carry 0.114 to 0.172, **2.5 to 3.8 times as much**. At the shipped
15 g that is 7.6 to 11.5 m/s.

**B. The shipped coefficient is the physical one for a 12" drum.** The formula gives
9.07e6 N/m³ for the batter head against 9.6e6 shipped, and 6.48e6 against 6.4e6 for
the resonant head. Those values were chosen by how the bend sounded.

The bass drum does not settle the formula. With the head's own mass alone it rises
by 4.4 to 14.7 %, inside the range asked for in eight cases of nine. With the air
that moves along, which the protocol forgot, it rises by 1.3 to 6.9 % and mostly
misses. That Rossing's figure is a rounded one for no particular drum does not help.

So rule B3 does not fire. What does not depend on the bass drum is the area: Berger's
coefficient carries \(1/A\) by construction, and `tomparams.Config` leaves it out.

**C. The bend.** Sixteen drums free of beating, `NLIN` 1:

| Full strike | Coefficient as shipped | Reach 44.8 ¢ | Coefficient × 2.25 | Reach 44.8 ¢ |
| ----------: | ---------------------: | -----------: | -----------------: | -----------: |
|       3 m/s |                  6.4 ¢ |      0 of 16 |              9.4 ¢ |      0 of 16 |
|       8 m/s |                 30.6 ¢ |      0 of 16 |             38.3 ¢ |      5 of 16 |
|      10 m/s |                 37.8 ¢ |      5 of 16 |             51.5 ¢ |  **9 of 16** |
|      12 m/s |                 50.7 ¢ |  **8 of 16** |             66.3 ¢ |     10 of 16 |
|      14 m/s |                 51.0 ¢ |  **9 of 16** |             75.3 ¢ |     10 of 16 |

The 3 and 12 m/s rows as shipped repeat Result 23c to the digit. At 3 m/s the
coefficient alone does not help: **the strike is the main cause.**

**What is recommended.** By the letter of the rules, 12 m/s with the coefficient as
shipped. That is 0.180 Ns, just above every impulse measured. With the area in the
coefficient 10 m/s is enough, and its 0.150 Ns lies inside the measured range. That
second reading was made after seeing the result.

**D. What else changes**, on the 12" default drum, where the area factor is 1:

| Full strike | Peak level | Centroid, 50 ms |   Bend |
| ----------: | ---------: | --------------: | -----: |
|       3 m/s |  −1.2 dBFS |         3681 Hz |  2.3 ¢ |
|       8 m/s |      +11.1 |            3383 | 54.5 ¢ |
|      10 m/s |      +12.8 |            3244 | 73.4 ¢ |
|      12 m/s |      +13.7 |            3185 | 93.5 ¢ |
|      14 m/s |      +16.4 |            3278 | unread |

- **The output gain has to come down by about 14 dB** at 10 m/s, or a full strike
  clips.
- The strike does not get brighter. The prescribed pulse has the same shape at any
  speed, so only the bend and the level move.
- The tension cap is 93 % used at 3 m/s and fully used from 8 m/s up, but only for
  an instant. On four of the matched drums, with the coefficient
  times 2.25, caps of 0.1, 0.2 and 0.23 changed the
  bend read at 3 m/s by at most 8 ¢.
- No sample had to be solved without mode coupling.

**What this does not say.** Which speed the reference drummer reached, or what an 8"
tom does to a stick. And a full strike three times as fast is a full strike at every
position of the velocity control, so quiet playing changes with it.

### 24c — built, and what it breaks

_Built 2026-12-30 on `feat/full-strike-10`, not merged:_ a full strike of 10 m/s,
the coefficients scaled with the head's area, the output gain from 0.0048 to
0.00096. The 24b recommendation looked at 8" drums. The 12" default objects:

| Full strike | Bend of the isolated 12" fixture | Without mode coupling |
| ----------: | -------------------------------: | --------------------: |
|       3 m/s |                            105 ¢ |                  97 ¢ |
|       5 m/s |                              163 |                   143 |
|       6 m/s |                              177 |                   150 |
|       8 m/s |                              312 |                   155 |
|      10 m/s |                          **324** |                   156 |

Published hard hits on toms bend by 130 to 165 ¢. **The mode coupling causes the
excess**: the uniform tension has a cap and the coupling has none. So the coupling
has to be bounded at loud strikes before a full strike can be this fast.

Eight tests fail besides the two render digests, and none was loosened. They cover
the bend, the decay slope of the bands (2), the coupling's stability at its validated
ceiling (2), the attack's brightness against velocity, the attack layer's share of
the top band, and the recorded contact table. At 5 or 6 m/s most of them fail as
well, so a slower full strike does not avoid the work.

### 24d — the coupling gets the cap the tension has

_Built 2026-12-31 on the same branch, not merged._ The coupling channels now share
one cap, the tension cap in their own units. It adds no parameter. A first version
with one cap per channel still bent by 212 ¢, because ten channels add up. The joint
one was the second and last form tried.

| Full strike of 10 m/s                                 | Uncapped | Capped, limit 0.20 | Capped, limit 0.15 |
| ----------------------------------------------------- | -------: | -----------------: | -----------------: |
| Bend of the isolated 12" fixture (published: 130–165) |    324 ¢ |              192 ¢ |              149 ¢ |
| Median bend of the 8" drums, area in the coefficient  |   51.5 ¢ |             57.8 ¢ |             63.6 ¢ |
| 8" drums that reach 44.8 ¢                            |  9 of 16 |            8 of 16 |            8 of 16 |
| Failing tests besides the two digests                 |        8 |                  4 |                  6 |

- **The strike no longer decides stability.** The guard never fires, at coefficients
  up to 7e12 N/m and with a 1 kg stick at 20 m/s. Without the cap it fires 14 to 16
  times on the three drums its test uses. The capped solve also needs fewer
  iterations and runs about 5 % faster.
- **At 0.20 the 12" drum still bends too far; at 0.15 it does not.** 0.15 is
  `MaximumTensionRatio`, chosen here after seeing the numbers. The branch keeps 0.20.
- **Four tests still fail at 0.20:** the bend; the attack's centroid, which falls from
  325 to 321 Hz between velocity 0.4 and 0.6 without coupling; the decay slope of the
  modal bank without the attack layer; and the recorded contact table.

### 24e — the tension limit goes to 0.15, and the failing tests are settled

**The published range this was set by is not about toms (Result 27a).**

_2026-12-31, same branch._ `MaximumTensionRatio` is now 0.15, chosen by ear and
because it puts the 12" bend inside the published range. The output gain is 0.00128,
which brings a full strike back to a peak of 0.87. The six failures of the last
column above, one by one:

| Test                                 | Cause                                                                                      | What was done                                                                                  |
| ------------------------------------ | ------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------- |
| Bend, 149 ¢ against a ceiling of 140 | The ceiling came from the old cap, not from a drum                                         | Ceiling is now the largest published bend, 165; a full strike must bend 1.25 times half a one  |
| Attack centroid against velocity     | The control without coupling levels off at the cap, by 0.13 Hz                             | Only the coupled drum, which the test is about, must rise at every step                        |
| Modes the strike cannot reach        | Picked (0,3), which the enclosed air drives without any coupling                           | Axisymmetric modes are left out; the bounds of 30 and 40 dB stay                               |
| Decay slope without the attack layer | Transverse air modes ring for 2.8 s, and a hard strike drives them to 76 dB below the peak | Measured with the uniform air mode only: −0.999 and −1.057. **This is N19, now easier to see** |
| Contact table                        | Recorded at 3 m/s                                                                          | Re-measured; above 2.5 kHz the conclusion holds, around 1 kHz the advantage shrinks to 5–8 dB  |
| Endpoints that `Validate` rejects    | A smaller detune lets the lowest sample rate pass                                          | Five instead of six                                                                            |

**What it costs.** The bend levels off: on the 12" fixture it is 100 ¢ at half
velocity, 125 at 0.6 and 149 at a full strike. At 3 m/s it grew up to the last step.

**Before a merge** the two render digests and the calibration fixture have to be
regenerated on an amd64 runner, and algo-drum has to be checked against the new
defaults, because a stored preset keeps its knobs and changes its sound.

## Result 25 — a tom struck alike sounds alike, mode by mode

`PLAN.md` N10 would shift every mode by a random amount at each hit. It waits for 36
stereo hits at three strengths. Until then there is one open recording that bears on
it: Castro 2026, [doi:10.5281/zenodo.22783800](https://doi.org/10.5281/zenodo.22783800),
CC BY 4.0, thirty hits on one 12" × 10" tom with a felt mallet on a released
pendulum, one microphone, 32-bit float, about 55 dB above the noise. It is not
committed here; the archive's MD5 is `6c3e7eb8da09e2ae0fd59849c1d06cc1`.

_Run 2026-12-31_, `go run ./scripts/mode-jitter TR*.wav`. There was no protocol
written beforehand: a throwaway script had already shown the numbers. The threshold
is N10's own, set in August: a median of at least 1 cent.

| Window after the onset | All modes together | One mode on its own, median | Largest |
| ---------------------- | -----------------: | --------------------------: | ------: |
| 0.1–0.5 s              |             2.19 ¢ |                  **0.27 ¢** |    3.68 |
| 0.1–0.3 s              |             2.06 ¢ |                      0.27 ¢ |    7.85 |
| 0.3–0.6 s              |             2.33 ¢ |                      0.37 ¢ |    1.39 |

Standard deviations over the thirty hits, fourteen modes from 115 to 761 Hz. The
largest value is not one mode: at 761 and 768 Hz stand two partials of equal level,
closer than the reader separates. Without them the largest is 0.65 in the first
window. The first version of the tool lost half of the modes to fixed 4 Hz bins and
read a median of 0.20. With
synthetic takes at the same noise that only drift together, the tool reads less than
0.03 ¢ of a mode's own.

- **The drum itself does not jitter by an amount N10 would model**: about a quarter of
  the threshold, and that still includes the estimator's error.
- The modes drift together by about 2 ¢, ten times as much. Tuning, temperature or
  strength would all do that, and the recording cannot tell them apart.
- **On its own it does not close N10**; what listeners can hear does (Result 27c). One strength, one microphone, a felt mallet, and a
  machine that always hits the same spot. What a player adds by varying strength and
  place is a change of strike, which the model already has parameters for.

## Result 26 — fits that settled on the wrong mode

Most of the archived fits to `tt08x08/lp/hd` are not tuned like the drum. Their
batter tension sits where the model's (1,1) falls on the recording's fundamental, so
the drum they describe is about a fifth too low. Nothing in the reports said so.

### 26a — how it was read

_Measured 2026-12-31, after the fact._ There was no protocol: the archived fits had
been made, and the pattern had been seen before this was written.

- **The pitch of a take** is its lowest strong partial, the lowest one within 20 dB of
  the loudest. That is the rule and the window the glide has always used
  (`GlidePartialWindowDB`), taken over and not tuned. The frequency comes from the
  detection windows, 0.05 to 0.85 s after the onset, so the sharp first 50 ms of a
  hard stroke are not in it.
- **On the sixteen takes** it gives 239.0 to 240.6 Hz, and so does any window from 3 to
  25 dB. The estimator finds no partial below 206 Hz in any of them. Result 9 to 11
  read this partial as the (0,1), and that reading is assumed here.
- **The pitch of a fit** is read the same way off its renders, and solved: the coupled
  (0,1) and (1,1) of the undamped two-head model (`physical.CoupledModes`), because the
  air and the second head move both.
- **Off** means more than 100 cents. **A swap** means that the wrong mode lies within
  150 cents of the recorded pitch. Both lines were drawn after seeing the table; any
  from 74 to 479 cents and from 140 to 182 sort these eleven fits the same way.

`go run ./scripts/pitch-anchor reports <report>...` prints the table from the reports,
which are not committed.

### 26b — the archived fits

| Fit                    |  Total | Tension, N/m | Fitted (0,1) | Fitted (1,1) | Recorded | Pitch error | Reading          |
| ---------------------- | -----: | -----------: | -----------: | -----------: | -------: | ----------: | ---------------- |
| profiled, odd, seed 1  | 13.885 |          625 |     162.2 Hz |     253.3 Hz | 239.5 Hz |      −675 ¢ | (1,1) on (0,1)   |
| profiled, odd, seed 2  | 15.636 |          631 |     161.3 Hz |     254.5 Hz | 239.5 Hz |      −684 ¢ | (1,1) on (0,1)   |
| profiled, even, seed 1 | 14.008 |          574 |     155.7 Hz |     242.7 Hz | 239.9 Hz |      −749 ¢ | (1,1) on (0,1)   |
| profiled, even, seed 2 | 17.479 |          659 |     168.0 Hz |     260.0 Hz | 239.9 Hz |      −616 ¢ | (1,1) on (0,1)   |
| searched, odd, seed 1  | 16.012 |          794 |     181.6 Hz |     285.4 Hz | 239.5 Hz |      −480 ¢ | off, but no swap |
| searched, odd, seed 2  | 17.745 |          783 |     178.8 Hz |     283.5 Hz | 239.5 Hz |      −506 ¢ | off, but no swap |
| searched, even, seed 1 | 14.432 |         1289 |     230.0 Hz |     363.6 Hz | 239.9 Hz |       −73 ¢ | in tune          |
| searched, even, seed 2 | 18.795 |          621 |     162.8 Hz |     252.3 Hz | 239.9 Hz |      −671 ¢ | (1,1) on (0,1)   |
| `series-deep`          | 15.186 |         1437 |     241.8 Hz |     384.0 Hz | 239.6 Hz |       +15 ¢ | in tune          |
| `series`               | 15.835 |         1275 |     232.9 Hz |     361.2 Hz | 239.6 Hz |       −49 ¢ | in tune          |
| `series-quick`         | 34.796 |          690 |     168.4 Hz |     266.3 Hz | 239.6 Hz |      −611 ¢ | off, but no swap |

The first eight are Result 18's, fitted to the odd or the even takes. Totals compare
only within a set of takes and one way of treating velocities. The pitch error is that
of the solved (0,1).

**The objective does not object.** The best total of the eight belongs to a drum 675
cents flat, and on the even takes the drum in tune (14.432) ends behind a swapped one
(14.008). A partial the fit invents below the recording's lowest costs nothing, levels
are read against the loudest matched pair, and partials are paired within a tolerance
that grows to 390 cents. Changing any of that is a new objective version and is not done
here. **So an anchored search need not reach a lower total than a free one.**

On the known drums of Results 19 to 21, where the truth is written down, the pitch
separates the searches completely. In the 25 of 36 that found the tension within 0.1 the
solved (0,1) is at most 113 cents off; in the 11 that did not, 263 or more. Eight of
those 11 are swaps by the rule above, in both directions.

### 26c — what this does to Results 18 to 21

It weakens them. It does not reverse any.

- **Result 18.** The arms were compared on drums of which one in eight was in tune, so
  "no different" says little about solving velocities. That no fitted bank beat one
  recording stands for those banks. It is no evidence about a bank in tune, of which
  there is one here. Part of the spread between seeds is the basin they fell into.
- **The 13.885 fit is not a match to listen to or to ship.**
- **Result 19.** Its drum _fitted_ is a rounding of that fit. It remains a valid target,
  because its parameters are known, but it is not what the recorded drum looks like.
- **Results 20 and 21** found that the batter tension separates good searches from stuck
  ones. This says what most of the wrong tensions are. Result 20c is true of the measure
  it tried, the distance from all partials to their nearest modes, and does not extend to
  using the lowest strong partial alone.

### 26d — solving the tension instead

`fit-physical -anchor-pitch` takes the batter tension out of the search. Every candidate
is tuned so that its own coupled (0,1) is at the recorded pitch, given the resonant head
and the air spring it has. The solve costs about 10 ms per candidate. Several takes must
agree: more than half within 100 cents of their median, and of those the lowest reading
counts, because a stroke can only tighten the head. Otherwise the run stops.

_Validated 2026-12-31_ on 40 random drums, `random-1` to `random-40` of
`scripts/known-drum`, twelve takes each, with `go run ./scripts/pitch-anchor drums`. No
search is involved.

| With every other parameter given            | Drums |
| ------------------------------------------- | ----: |
| Tension within 0.05 of the knob             |    19 |
| Further off                                 |     5 |
| Refused, because the takes share no pitch   |    16 |
| Refused, because no tension gives the pitch |     0 |

- **Where the pitch is read right the solve is exact**, to 0.002 of the knob on 18 drums.
  The nineteenth, `random-4`, is within 0.05 by luck: its reading is a noise peak 70
  cents below the drum.
- **Four of the five misses are one artefact.** They read a peak at 154 Hz that belongs to
  the model's attack layer, which draws the same noise for every stroke and so repeats
  it in every take. A recording does not. The errors are −0.15 to −0.48, though, and the
  anchor did not notice. The fifth, `random-27` at +0.056, bends by 180 cents, so its
  four softest takes lie more than 100 cents below the median and were left out.
- **The refusals are mostly heavily damped drums**, where the attack noise outlasts the
  (0,1).
- **Another window would not have helped much.** At 6, 10, 12, 15, 20 and 25 dB the counts
  within 0.05 are 21, 22, 23, 20, 19 and 19, and the misses 2, 3, 4, 4, 5 and 6. 12 dB
  looks best on these drums, and they are not the reason to choose it.
- **Two of Result 21's six drums are among the misses**, `random-6` and `random-15`.
  A comparison of searches with and without the anchor has to expect that.

With every _other_ searched parameter drawn at random instead, 50 banks for each of the
19 drums, 93 % of the solved tensions are still within 0.05, 2 % are further off and 5 %
of the banks cannot reach the pitch. The median error is 0.007. The pitch settles the
tension nearly by itself, and the other head and the air only trim it.

**What it does not do.** It makes every candidate agree with the reading, a wrong reading
included, so look at the takes before trusting it. Where the resonant head is much
slacker than the batter, the lowest strong partial can be the other head's and says
little about this one.

**It has not been shown to give better fits.** Two searches of 64 candidates on the odd
takes only show that it runs: the drums came out at 1408 and 1386 N/m, 239.0 Hz both,
with every take within 11 cents. Repeating Result 18 with the anchor, rules written
first, is what would answer the question. It has been
answered since: the pitch is right more often and the total is not lower (Result 29b).

## Result 27 — the decisions, read against the literature

_Done 2026-12-31._ Nine independent reviews checked every shipped constant, "closed"
verdict and open item against primary sources, and the findings that would change
something were then recomputed. Where a source was only read about, the table says so.
Several of this repository's firmest statements do not survive.

### 27a — what does not hold

| Shipped or stated                                              | What the sources and recordings say                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| -------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| "Published toms bend by 130 to 165 ¢" (24c–24e)                | 130 is one 14" drum **without a resonant head** ([Gärder 2005](https://publications.lib.chalmers.se/records/fulltext/5768.pdf), §C.4.3). 165 is 10 %, the figure for a **bass drum**; that this is its origin is inferred. A 12" two-headed tom bends by "as much as 20 Hz … almost 4 semitones" at 110 Hz, about 290–355 ¢ ([Dahl 1997](https://www.speech.kth.se/qpsr/1997/1997_38_1_059-065.pdf), p. 61). See 27b                                                                                                            |
| `MaximumTensionRatio` 0.15                                     | Set to meet that range. It also makes the bend hold and then drop, where every recording falls fastest at the start                                                                                                                                                                                                                                                                                                                                                                                                             |
| "The glide is small on this drum", 45 ¢ (Results 11e, 17, 23)  | Those windows start at 50 ms, when most of the bend is over. At 20–30 ms the hardest take reads 140–210 ¢                                                                                                                                                                                                                                                                                                                                                                                                                       |
| The (0,1) correction, T60 0.21 s                               | The 5.07 % behind it is a 36 cm **snare**, measured by [Skrodzka et al. 2006](https://acoustics.ippt.pan.pl/index.php/aa/article/download/674/592/1079) and not by Rossing. Mounted toms ring for 0.8–1.05 s (Fletcher & Rossing, Table 18.8) and longer, and the recordings for 0.6–3.2 s                                                                                                                                                                                                                                      |
| ζ = 0.72 %                                                     | 611 partials above 1 kHz in the 8", 10" and 12" packs have a median of 0.21 % and a maximum of 0.62 %. Both archived series fits pinned `DAMP` at its floor, 0.18 %                                                                                                                                                                                                                                                                                                                                                             |
| `RadiationLossPerSecond` 1.5                                   | 80 times too small for the axisymmetric modes. One compact head loses \(\rho_a T/(2c\sigma^2)\), 17.8 /s here, whatever the mode's radial order. Two heads moving against each other lose about 31 /s and two moving together about 4                                                                                                                                                                                                                                                                                           |
| `StiffnessScale` 0.083                                         | The anchor was misread: Fischer's 186 → 215 Hz is one head against two, not two branches of one drum. [Richardson 2010](https://hdl.handle.net/10779/aru.23752332.v1), Table 6.2, tunes a 12"×9" tom ten ways: with the tensions taken from the two (1,1), the fundamental comes out with a scatter of 5.5 % at 0.083 and 0.8 % at 1. [Castro 2026](https://doi.org/10.5281/zenodo.22783358) gives 0.5–0.65 on a 12"×10" tom while the air has no mass, and more than 1 with it, so 1 is the best value and not a confirmed one |
| "Exterior air loading is not the missing mechanism" (Result 3) | It rested on a ratio (1,1)/(0,1) of 1.584 on a **two-headed** drum. There the air spring raises the (0,1) and the air's mass lowers it, so a near-ideal ratio can be two errors cancelling: Gärder's 14" tom reads 1.96 with one head and 1.52 with two. The added mass is a quarter to a third of the head's own                                                                                                                                                                                                               |
| Bending stiffness 0.001 and 0.0007 N m                         | 0.006–0.008 and 0.002–0.0034 for 10 and 7 mil PET ([data sheet](https://people.physics.carleton.ca/~msd/tpc_archival_reports/results_2004/docs/mylar.pdf)). 40–50 ¢ at 1 kHz                                                                                                                                                                                                                                                                                                                                                    |
| 0.150 Ns is a full strike (Result 24)                          | Dahl's own slides call those strokes "[single mf strokes](https://www.speech.kth.se/music/sim10/slides/Sofia_Dahl-KTH_Sound_is_Motion_20100211.pdf)". [Wagner 2006](https://www.speech.kth.se/publications/masterprojects/2006/AndreasWagner.pdf) has forte at about 100 N, which is about 0.23 Ns                                                                                                                                                                                                                              |
| "15 g is too heavy" (24b)                                      | An artefact of the pulse shape. A stick pivoted at a third of its length has a quarter of its mass at the tip: 13–15 g                                                                                                                                                                                                                                                                                                                                                                                                          |
| Contact time 8 → 5.5 ms                                        | For blows at the centre. The model strikes at 0.30 R, where Wagner's Fig. 4.7 has 6.6 → 4.25 ms                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| Coupling coefficient 7·10⁵ N/m                                 | Freezes the head's in-plane motion, which is the stiffest case. Against von Kármán with a fixed edge the term from (0,1) to (0,2) is twice too large with the wrong sign, and the one to (0,3) eight times too large                                                                                                                                                                                                                                                                                                            |
| `NearFieldScale` 1, "cannot be computed"                       | The term lacks a factor 1/z of the mode's Bessel zero: too loud by 4 dB at the (1,1) and 12 dB at the (5,1)                                                                                                                                                                                                                                                                                                                                                                                                                     |
| Attack layer                                                   | Linear in force with a fixed spectrum, so the model gets _darker_ with strength, by 5 dB. The recordings get brighter by about 12                                                                                                                                                                                                                                                                                                                                                                                               |
| "Search is not the ceiling"                                    | Results 18–21 already said otherwise, and most of the withheld-take fits settled on the wrong mode: Result 26                                                                                                                                                                                                                                                                                                                                                                                                                   |

### 27b — the bend and the ring time, read early

`go run ./scripts/early-glide`, cents above the pitch at 0.35–0.5 s. It times zero
crossings; one of the reviews fitted the phase instead and got the same curves within
about 20 ¢, except on the slackest 12", which has not settled by then.

| Drum, hardest take | Late pitch | 20 ms | 30 ms | 50 ms | 100 ms | 150 ms |    T60 |
| ------------------ | ---------: | ----: | ----: | ----: | -----: | -----: | -----: |
| 12" low            |   118.5 Hz |   452 |   365 |   306 |    217 |    156 | 2.83 s |
| 12" medium         |   136.9 Hz |   341 |   270 |   187 |    125 |    104 | 2.80 s |
| 12" high, centre   |   177.0 Hz |   149 |   160 |   111 |     52 |     21 | 1.11 s |
| 10" low            |   141.2 Hz |   506 |   439 |   319 |    164 |     94 | 2.68 s |
| 10" medium         |   187.8 Hz |   279 |   196 |   160 |     64 |     35 | 1.06 s |
| 10" high           |   270.6 Hz |    42 |    70 |    58 |     27 |     −4 | 0.64 s |
| 8" low (committed) |   240.6 Hz |   141 |   209 |   118 |     37 |     30 | 1.16 s |

- **The bend depends on the tuning far more than on anything else**, so no single range
  can be a target. It is a curve per size and tuning.
- The ring time falls as the pitch rises. On the 12" it is 2.5 times shorter at 177 Hz
  than at 118 Hz, where the tension is 2.2 times higher. Radiation predicts a loss in
  proportion to the tension; a constant ζ predicts one in proportion to its root.
- Only the 8" set is committed. The 10" and 12" packs are from the same series and stay
  local; their room, microphone and mount are not stated.

### 27c — what was confirmed

- The tension coefficients (Mylar gives 7.1–11.1·10⁶ N/m³ at 12", shipped 9.6·10⁶) and
  their 1/area; Berger's uniform tension for the bend; no in-plane inertia.
- Surface densities, tensions and the 0.4 % split, in size.
- The far-field weight; no shell, no vent resonance, no static post-filter; the
  transverse air modes; strike radius 0.30 R; hysteresis; the prescribed pulse as the
  default, with other numbers.
- `LossPerSecond` 5 as a floor. It is the viscothermal minimum. A tom measured from
  inside ([Wijnand et al. 2026](https://doi.org/10.46298/jtcam.13030)) allows at most
  about 25, losses through the heads included.
- N10. A mode's own 0.27 ¢ (Result 25) is a sixteenth of the smallest change heard in
  tones this short, 4.5–22 ¢ ([Micheyl et al. 2012](https://pmc.ncbi.nlm.nih.gov/articles/PMC3455123/)).
  Even N10's threshold of 1 cent would not be heard.

### 27d — what is still open

- **Unequal damping inside a mode pair** (N3) has a candidate, a mount or lug that
  absorbs at one angle, as in vibratory gyroscopes. It predicts no sign, and none was
  found. No drum paper measures it.
- **The radiation loss of the (0,2)**: the formula says 6–23 /s, and the 13" tom of
  Wijnand et al. loses 1.4 in all. Its lower head is a loudspeaker.
- **What carries the sound above 1 kHz**: stick, shell or head. No source separates them.
- **No listening test exists.** Every "sounds right" in this repository is one pair of
  ears. Sixteen ABX trials would find a difference one listener hears 80 % of the time.

## Result 28 — the shipped drum, set by the literature

_Done 2026-12-31._ The default drum now takes its numbers from Result 27's sources and
from what the model computes itself. Two things do come from the recordings it is
compared with below: the film loss, read off their partials above 1 kHz, and the attack
layer. **Their fundamentals and their bend were not used to set anything**; the strength
of a full strike is Wagner's, and was kept after seeing that the bend agrees.

| What                   | Until v0.2.0                                           | Now                                                                    | Where from                                                         |
| ---------------------- | ------------------------------------------------------ | ---------------------------------------------------------------------- | ------------------------------------------------------------------ |
| Air mass and radiation | none; a fitted (0,1) loss                              | computed (`airLoad` 1/1), no correction entry                          | field solution, checked on eight single heads                      |
| Air spring             | 0.083                                                  | 1                                                                      | best value on two published tuning series, not confirmed by either |
| Film loss              | ζ 0.72 %                                               | d₁ 0.15 and 0.16 m/s, ζ 0.2 %; d₀ 0.5 /s is a floor and not identified | recorded partials above 1 kHz                                      |
| Loss against tension   | grew with its root                                     | film loss fixed, radiation grows by itself                             | recordings at four tunings                                         |
| Cavity loss            | 5 /s                                                   | 10 /s                                                                  | between 5, the viscothermal floor, and 20                          |
| Bending stiffness      | 0.001 and 0.0007 N m                                   | 0.007 and 0.0025                                                       | film data                                                          |
| Tension                | 1250 and 1040 N/m                                      | 1953 and 1625, for the same 150 Hz                                     | **chosen**: the pitch is the product's                             |
| Full strike            | 15 g, 10 m/s, no rebound, 0.150 Ns                     | 13 g, 10 m/s, rebound 0.8, 0.234 Ns                                    | Wagner's forte                                                     |
| Pulse                  | half-sine, 5.5 ms                                      | measured shape, 4.2 ms                                                 | Wagner Figs. 4.6 and 4.7                                           |
| Mode coupling          | film frozen in its plane                               | von Kármán with a held edge                                            | derived                                                            |
| Tension limit          | 15 % of the static tension                             | what the retained modes can take; never reached                        | derived                                                            |
| Microphone             | far field plus a fitted near field, 0.32 of the radius | Rayleigh integral, 0.65 of the radius                                  | derived; the place is **chosen**                                   |
| Attack layer           | 0.05, flat, proportional to force                      | 0.008, −8 dB per octave, level grows with velocity^0.3                 | fitted to recorded 12" toms                                        |

### 28a — against the recordings

`go run ./scripts/early-glide -model`: the shipped drum at the size and pitch of each
recorded one, a full strike, read as the hardest take was. Cents above the late pitch.

| drum                      | late Hz | 20 ms | 30 ms | 50 ms | 100 ms | 150 ms | T60 s |
| ------------------------- | ------: | ----: | ----: | ----: | -----: | -----: | ----: |
| 12" at 118.5 Hz, recorded |   118.5 |   452 |   365 |   306 |    217 |    156 |  2.83 |
| 12" at 118.5 Hz, model    |   121.8 |   331 |   309 |   276 |    200 |    143 |  2.47 |
| 12" at 136.9 Hz, recorded |   136.9 |   341 |   270 |   187 |    125 |    104 |  2.80 |
| 12" at 136.9 Hz, model    |   138.3 |   238 |   221 |   188 |    131 |     89 |  1.97 |
| 12" at 177.0 Hz, recorded |   177.0 |   149 |   160 |   111 |     52 |     21 |  1.11 |
| 12" at 177.0 Hz, model    |   177.1 |    88 |    77 |    59 |     32 |     17 |  1.11 |
| 10" at 141.2 Hz, recorded |   141.2 |   506 |   439 |   319 |    164 |     94 |  2.68 |
| 10" at 141.2 Hz, model    |   143.9 |   373 |   351 |   303 |    214 |    150 |  2.04 |
| 10" at 187.8 Hz, recorded |   187.8 |   279 |   196 |   160 |     64 |     35 |  1.06 |
| 10" at 187.8 Hz, model    |   188.0 |   151 |   136 |   108 |     60 |     34 |  1.24 |
| 10" at 270.6 Hz, recorded |   270.6 |    42 |    70 |    58 |     27 |     -4 |  0.64 |
| 10" at 270.6 Hz, model    |   270.6 |    30 |    13 |     2 |      1 |     -0 |  0.47 |
| 8" at 240.6 Hz, recorded  |   240.6 |   141 |   209 |   118 |     37 |     30 |  1.16 |
| 8" at 240.6 Hz, model     |   240.6 |  -144 |  -121 |   -13 |     19 |      1 |  0.93 |

- **The ring time follows the tuning**, from 2.5 s down to 0.5 s, within a factor of 1.5
  on all seven. It was 0.1 to 0.3 s.
- **The bend has the right shape**, fastest at the start, where the limit used to hold it
  and then let go. In size it is 0.9 to 1.6 times the recorded one from 100 ms on at the
  low tunings and about 60 % at 177 Hz. How hard the recorded takes were struck is not
  known, so size alone decides nothing.
- **The 8" row cannot be read before 100 ms.** Its second (0,1) at 345 Hz is as loud as the
  first for that long and passes the reader's filter.
- **The two (0,1) branches** of the default are at 150 and 266 Hz, a ratio of 1.77. Published
  two-headed drums have 1.53 to 1.89.
- **The peak at 630 Hz is gone** (`PLAN.md` N19). The bands at 500, 630 and 794 Hz ring for
  0.76, 0.75 and 0.36 s; with the old air spring 630 Hz rings for 1.00.

### 28b — what it does not do

- **Soft strokes give the head up to 13 % more energy than the stick brings**, because a
  prescribed force does not feel the head give way. A full strike is in balance at 0.87. A
  test holds the excess where it is. A contact that reacts would remove it, and
  [`physical-contact.md`](physical-contact.md) says why it is not the default yet.
- **On a very slack 12" head the bend is too large**: 588 ¢ at 20 ms at 110 Hz and a centre
  stroke, where Dahl has about 290 to 355. The cause is the same.
- **Two-headed toms come out 2 to 4 % low** in the published tunings.
- **It costs more to render**: about 13 % on this machine without the browser, and 7 to
  16 % more solver iterations. In the browser it still meets the contract (Results 32, 33).
- **A slack drum struck hard has no single pitch to anchor a fit to** (Result 26d): half a
  full strike already bends it by more than 100 ¢. Give `-anchor-pitch` soft takes. Its
  forty random drums were drawn from the old default and have not been repeated.
- **Every fit and every total before this one belongs to another drum.** The objective and
  its gates are untouched, but no archived bank can be compared with a new one, and stored
  knob positions now describe a different sound.
- **Whether it sounds better has not been tested.** One listener hears each of the five
  changes and prefers the new drum, but not blind (Result 30b). `PLAN.md` N30.

**Stored documents keep their sound.** All ten older schema versions and a v0.2.0 document
decode to the values they had, field by field; the engine renders the v0.2.0 drum to the
committed digests.

## Result 29 — searches held at the recorded pitch

`fit-physical -anchor-pitch` solves the batter tension of every candidate instead of
searching it (Result 26d). Whether that gives better fits was left open there.

### 29a — the anchored protocol

_Written 2026-12-31, before any of the searches counted here was started._

- **Data.** Result 18's: the sixteen takes of `tt08x08/lp/hd`, the odd ones fitted and
  the even ones withheld, then the reverse, so each take is withheld once.
- **Arms.** _Free_ searches the batter tension, _anchored_ solves it. Both solve the
  velocities. That is Result 18's _profiled_ arm with and without `-anchor-pitch`. Both
  get one unseeded restart of 20 iterations, 764 candidates, and the seeds 1 to 4.
- **The free arm is run again** because the drum, the knob ranges and the model behind
  them changed with Result 28. Nothing here is compared with the totals of Result 18.
- **Score.** The mean total over the sixteen withheld takes, one number for each arm and
  seed. A withheld take's velocity is picked from 12 points, in both arms.
- **Pitch.** The check every report carries: off means more than 100 cents (Result 26a).
- **Command.** `ARMS="profiled anchored" scripts/study-withheld.sh <seed> <directory>`.

What will be concluded, decided in advance:

1. **The problem persists** on the new drum if at least two of the eight free fits are
   off pitch. The anchored fits are in tune by construction, so their pitch is a check of
   the option and no evidence for it.
2. **Anchored fits are better** only if they score lower under all four seeds, and
   **worse** only if they score higher under all four. Anything else is reported as no
   difference. If the arms were alike, each would happen once in sixteen times.
3. **Anchoring is recommended** for a series that shares a pitch if the problem persists
   and the anchored fits are not worse.

_Added 2026-12-31, while the searches ran and before any had finished:_ seed 1 runs on the
arm64 Mac it was started on, seeds 2 to 4 on an amd64 server, from the same commit. Both
arms of a seed share a machine, which is what the rules compare. The two machines print
the same baseline, readings and anchor for all four fits.

No default changes on the strength of this. The budget is Result 18's and small, so a
poor score says that the search did not get there, and not that the model cannot.

### 29b — what came out

_Done 2026-12-31._ All sixteen searches finished, each with 764 candidates, under one weight
set.

| Fit, half fitted, seed | Fitted total | Withheld total | Pitch read | Solved (0,1) |
| ---------------------- | -----------: | -------------: | ---------: | -----------: |
| free, odd, 1           |       15.764 |         17.823 |     −663 ¢ |     163.1 Hz |
| free, odd, 2           |       15.654 |         16.968 |     −603 ¢ |     168.8 Hz |
| free, odd, 3           |       14.177 |         14.556 |     −319 ¢ |     199.2 Hz |
| free, odd, 4           |       13.862 |         14.306 |     −745 ¢ |     155.4 Hz |
| free, even, 1          |       19.485 |         19.320 |     −758 ¢ |     201.9 Hz |
| free, even, 2          |       17.934 |         18.377 |     −642 ¢ |     164.2 Hz |
| free, even, 3          |       16.484 |         16.206 |     −256 ¢ |     206.1 Hz |
| free, even, 4          |       16.610 |         17.196 |     −787 ¢ |     151.5 Hz |
| anchored, odd, 1       |       16.044 |         17.356 |       +6 ¢ |     239.0 Hz |
| anchored, odd, 2       |       15.794 |         17.327 |       +6 ¢ |     239.0 Hz |
| anchored, odd, 3       |       17.425 |         18.537 |       −2 ¢ |     238.9 Hz |
| anchored, odd, 4       |       17.830 |         19.289 |     −758 ¢ |     239.0 Hz |
| anchored, even, 1      |       18.296 |         17.733 |       +3 ¢ |     239.3 Hz |
| anchored, even, 2      |       18.599 |         17.834 |       −2 ¢ |     239.3 Hz |
| anchored, even, 3      |       18.394 |         17.716 |       +1 ¢ |     239.6 Hz |
| anchored, even, 4      |       19.361 |         19.149 |    −1124 ¢ |     239.3 Hz |

| Withheld, all sixteen takes | Seed 1 | Seed 2 | Seed 3 | Seed 4 |  Mean |
| --------------------------- | -----: | -----: | -----: | -----: | ----: |
| free                        | 18.571 | 17.673 | 15.381 | 15.751 | 16.84 |
| anchored                    | 17.544 | 17.581 | 18.126 | 19.219 | 18.12 |

1. **The problem persists, and it is worse than before.** All eight free fits are off pitch,
   by the reading and by the solved (0,1), and all are too low. In Result 18 it was seven.
2. **No difference** by the rule: anchored is lower under two seeds and higher under two.
   The two are not alike in size, though. Anchored is ahead by 1.0 and 0.1 and behind by 2.7
   and 3.5, so on this evidence it is more likely to cost score than to gain it.
3. **Anchoring is recommended** for a series that shares a pitch, as the rule has it. What it
   buys is the right note, not a lower total.

**The best totals belong to drums that are out of tune.** The lowest fitted total, 13.862, is
745 cents flat. More search does not help there: a free search gets lower by going flat.

**Two anchored fits still read off pitch, and 29a was wrong to rule that out.** Their (0,1) is
where it should be, and something else sounds below it. In the even one it is the attack
layer, whose noise is the same for every stroke and rings at 125, 155 and 223 Hz; rendered
without it the lowest partial is 240 Hz. In the odd one the search also slackened the
resonant head to 522 N/m, which adds a tone of its own at 160 Hz, 15 to 20 dB down. The
anchor holds one mode and knows nothing of either. Result 26d had seen both causes.

**No bank beats a recording yet.** The best scores 14.3 on the withheld takes, where simply
playing one of the fitted takes scores 12.8 and 13.9, and the nearest one 8.0. _Result 34b has
two that do beat the single take._

## Result 30 — which of the changes can be heard

Result 28 changed the shipped sound in five ways (`PLAN.md` N23 to N27). Whether anybody
hears them was never tested.

### 30a — the listening protocol

_Written 2026-12-31, before anybody listened._

- **Pairs.** The drum that ships against the same drum with **one** of the five changes
  set back to v0.2.0. A test holds that the five together are the whole difference between
  the two drums, so nothing that changed is left out.
- **What is heard.** A stroke at velocity 0.4 and one at 1.0, 3.2 s in all. Both sides
  have the same small-signal pitch, 150 Hz, and the same loudness over the phrase (ITU-R
  BS.1770). For N23 that takes a new batter tension, 1173 N/m where v0.2.0 had 1250. How
  loud the soft stroke is against the full one is part of a change and is not matched.
- **Task.** ABX, sixteen trials for each change, X drawn afresh every time. The order of
  the changes and which side is A are drawn for each listener. The listener may play
  everything as often as they like and is told a score only after the sixteenth trial.
- **Command.** `go run ./scripts/listening-test -listener <name>`. The answers go to
  `fits/listening-test/`, which is not committed.

What will be concluded, decided in advance:

1. **At least 12 of 16 right: audible** to that listener. Guessing gets there in 3.8 % of
   tests, and at least once in five tests in 18 %, so a single 12 among five is weak.
2. **Fewer than 12: not shown to be audible.** That is not the same as inaudible. A
   listener who hears a difference half of the time, and guesses otherwise, is right in
   three of four trials and still misses the twelve in 37 % of tests.
3. **Audible is not better.** Nothing here says which version sounds more like a tom.
4. What the first listener hears goes to twenty listeners. What they do not hear does not.

### 30b — the first listener

_Done 2026-12-31_, all eighty trials, on the drum as it ships in 2ae585a.

| Change                                                  | Right    | Verdict |
| ------------------------------------------------------- | -------- | ------- |
| N23: air spring, mass of the air, stiffness of the film | 16 of 16 | audible |
| N24: losses                                             | 16 of 16 | audible |
| N25: the stroke                                         | 16 of 16 | audible |
| N26: pitch bend and coupling between the modes          | 16 of 16 | audible |
| N27: microphone and attack noise                        | 16 of 16 | audible |

- **All five are audible** to this listener. Guessing gets sixteen of sixteen once in
  65 536 tests, so the caution of rule 1 about a single 12 does not apply.
- **Which change matters most is not in the table.** Every score is at its ceiling, and
  a barely noticeable difference and an obvious one look the same there.
- **Nor is which version is better.** That was not asked (rule 3).
- By rule 4 all five go to the twenty listeners.

One listener, who knew which changes were under test. The playback was not recorded.

**Asked afterwards which sounds more like a real tom**, the same listener chose the new
drum over v0.2.0, from three phrases rendered with both. That was not blind: the files are
named before and after. It is one opinion and no result of the test.

## Result 31 — what a pitch term would cost and fix

No term of the objective says what note a drum sounds (Result 26b). `PLAN.md` N29 asks
whether one should, which would make a new objective version. This measures the choice and
changes nothing: no weight, no gate and no total.

### 31a — the protocol

_Written 2026-12-31, before any report of Result 29's searches was opened._ The running
totals of its first seed had been seen, their pitch had not.

- **Term A, pitch.** The cents between the lowest strong partial of the take and that of
  its render, the reading of Result 26a. It is capped at 120, which is what a missing
  partial already costs in cents, and a render with no partial to read pays the cap.
- **Term B, too low.** The share of invented partials as it is, with the partials below
  the recording's lowest counted as well. Today those are free. It would replace that
  term and not join it.
- **Gates.** As for the other nine (Result 1): the two channels of each of the sixteen
  takes scored against each other in both directions, the 90th percentile, rounded up to
  5 cents for A and to 0.05 for B. The weight is 1/gate.
- **Drums.** The sixteen banks of Result 29, free and anchored, scored from the features
  their reports store. Off pitch means what the reports say, more than 100 cents.
- **Command.** `go run ./scripts/pitch-term -takes <directory> <report>...`.

What will be concluded, decided in advance:

1. **Usable**: the two channels of a hit agree within 100 cents on the partial the term
   hangs on, in at least 15 of 16 takes. That is the lowest strong partial for A and the
   lowest of all for B.
2. **Effective**: with the term added at its gate, every bank in tune has a lower total
   than every bank off pitch, within the odd takes and within the even ones, and that is
   not so without it. If all banks are in tune, there is nothing to tell apart, and no
   term is effective.
3. **Building one is recommended** if it is usable and effective and Result 29 finds that
   the problem persists. Otherwise closing N29 is.

This is about ranking finished drums. The searches that made them never saw the term, so
it does not show that a search with it would end up in tune.

### 31b — what came out

_Measured 2026-12-31._

| Term       | p90 between channels | Gate | Channels agree | As it is | With the term |
| ---------- | -------------------: | ---: | -------------: | -------- | ------------- |
| A, pitch   |               0.22 ¢ |  5 ¢ |       15 of 16 | mixed    | apart         |
| B, too low |                0.212 | 0.25 |       15 of 16 | mixed    | mixed         |

- **A is usable and effective, and by rule 3 building it is recommended.** The one take the
  channels disagree on is the softest, v01, where the right one has a partial at 206 Hz.
- **B is usable and not effective.** It moves the flat banks by 0.7 at most, because an
  invented low partial is one among many. It should not be built.
- **The rule was too easy for A.** "Off pitch" is the same reading the term is made of, and a
  term with a gate of 5 cents and a cap of 120 adds up to 24 points, where the totals within
  a half differ by at most 4. It could hardly fail. That it ranks finished drums by pitch is
  therefore no evidence that a search with it finds good ones.
- **At this gate it is a barrier, not a term like the others.** The banks in tune pay 0.6 to
  3.6 points, mostly because hard strokes read sharp. Gate and cap would need thought.
- **It would catch what the anchor misses.** Both anchored banks with a tone below the (0,1)
  pay for it (Result 29b). The two do different jobs, and the sensible trial is both at once.

## Result 32 — the new drum in the browser

Result 28b could not time the browser. The contract is 1.0 times real time at 8 hits a
second, and the last measurement, on an i7-1255U, gave 1.15 (`PLAN.md` N9e).

_Corrected the same day._ The first version of this result said the new drum misses the
contract at an estimated 0.85. It had timed the wrong drum. The old one ships with 256
coupling terms and the benchmark's row of that name was taken for both, but since Result
28 the default has 128. With them it **meets the contract, with little to spare**.

### 32a — how it was timed

_Measured 2026-12-31._ `BenchmarkNonlinearDoubleHeadMusical48k` as `js/wasm` under Node,
built with Go 1.27.1 from v0.1.0, v0.2.0 and 2ae585a, each at the number of coupling terms
it ships with.

- **Rule, set before timing:** 1.0 or more for the roll on the slowest machine measured,
  estimated as 1.15 times the speed of the new drum relative to v0.1.0. The 1.15 belongs to
  the code of v0.1.0: nothing in `physical/` changed in between, and both take 3.045
  solver iterations a sample.
- **Quiet rounds only:** the processor at least 65 % idle during each run of a round, the
  versions in turn and in changing order.
- **Machine:** a Xeon Gold 5520+ with 80 cores, Node v22, eight rounds side by side on
  cores of their own, sixteen in all and all of them quiet. The rounds behind the first
  version ran on an Apple M5 Pro, which is twice as fast.

### 32b — what came out

Medians of sixteen rounds, lowest and highest in brackets. The last column is an estimate;
another processor need not lose the same share.

| Version              | Terms | Roll, Xeon        | Of v0.1.0        | Iterations | i7-1255U         |
| -------------------- | ----: | ----------------- | ---------------- | ---------: | ---------------- |
| v0.1.0               |   256 | 0.99× (0.89–1.09) | 1                |       3.04 | 1.15× (measured) |
| v0.2.0               |   256 | 0.82× (0.74–0.90) | 0.85 (0.72–0.95) |       3.50 | 0.98×            |
| 2ae585a              |   128 | 0.87× (0.81–1.00) | 0.90 (0.79–1.12) |       3.85 | **1.04×**        |
| 2ae585a, not shipped |   256 | 0.76× (0.70–0.84) | 0.78 (0.67–0.91) |       3.80 | 0.89×            |

- **The rule is met**, by the median. Single rounds scatter by 15 % either way, so the
  margin of 4 % is not one to rely on.
- **v0.2.0 was just below**, since the stronger stroke came with it.
- Two physical toms share one processor, and neither version runs two on that laptop.

## Result 33 — the same solution in fewer steps

`PLAN.md` N32. The solver works out the tension at the end of every sample by iteration. It
used to start from the tension at the beginning. It now starts from the parabola through
the last three samples (`physical/solve_start.go`) and stops at the same residual as before.

_Measured 2026-12-31_, in the rounds of Result 32.

| 128 terms             | Roll, Xeon        | Of v0.1.0        | Iterations | i7-1255U  |
| --------------------- | ----------------- | ---------------- | ---------: | --------- |
| Before                | 0.87× (0.81–1.00) | 0.90 (0.79–1.12) |       3.85 | 1.04×     |
| With the better start | 1.01× (0.89–1.09) | 0.98 (0.85–1.19) |       3.37 | **1.13×** |

- **As fast as v0.1.0 again**, at the precision it had.
- **The sound is the same.** Over a roll of eight strokes the default drum stays 170 dB below
  its peak from the render before. 24 bits end at 144. Drums stored by older versions take
  another path and are unchanged to the bit, and so is the calibration fixture.
- **A slack head in a roll is chaotic**, with either start. Six extreme drums agree to 200 dB
  over the first stroke. After eight, the worst two differ by 14 and 21 dB, and just as much
  when the old solver is only asked for one more digit.

**Tried and left out.** A coarser tolerance was the plan. Beyond 2e-11 it breaks the energy
tests, which allow a drift of 1e-9, and at 1e-11 it gains 7 % of the iterations once the
start is good. Rearranging the loop over the coupling terms, bit for bit the same, gives
another 5 to 10 %. Both together reach 1.13 of v0.1.0, should that ever be needed.

## Result 34 — searches that are told the note

Result 31b recommends a term on the pitch, from drums that were already fitted. Whether a
search that has the term finds better drums was left open there. `PLAN.md` N29.

### 34a — the protocol

_Written 2026-12-31, before any of the searches counted here was started._

- **The term.** Term A of Result 31a: the cents between the lowest strong partial of the
  take and that of the render, capped at 120. `fit-physical -pitch-term` adds it to the
  nine. It is off by default, and the default weights are unchanged.
- **Its gate is 25 cents and not the 5 that Result 31b measured.** A wrong note then costs
  4.8 at most, where it was 24. This number was chosen by looking at the sixteen fits of
  Result 29: at 25 the term still puts every bank in tune ahead of every one that is off, at
  30 it does not. So those fits are no evidence for it, and the searches below have to be.
- **Data, budget and command** are Result 29's: the sixteen takes of `tt08x08/lp/hd` in two
  halves, one unseeded restart of 764 candidates, velocities solved.
- **Arms.** _Anchored_ solves the tension from the pitch. _Anchored with the term_ does the
  same and is scored with the term as well. _Free with the term_ searches the tension. The
  first two run with seeds 1 to 8, the third with seeds 1 to 4: forty searches.
- **The anchored arm is run again** and not taken from Result 29, because the solver
  changed since (Result 33) and all arms should come from one build and one machine.
- **Score.** The mean over the sixteen withheld takes, one number for each arm and seed.
  Withheld takes are scored **with the nine terms only** in every arm, and their velocities
  are chosen by those. A search is not credited for the term it was given.
- **Off pitch** is what the report says (Result 26a).
- **Command.** `scripts/study-withheld.sh <seed> <directory>` with
  `ARMS="anchored anchored-pitch profiled-pitch"`.

What will be concluded, decided in advance:

1. **The term works** if at most one of the sixteen anchored fits with it is off pitch, and
   at least three fewer than without it. If fewer than three are off without it, there was
   too little to repair and the study cannot tell.
2. **Better or worse** in score only if anchored with the term is lower, or higher, than
   anchored alone under at least seven of the eight seeds. If the arms were alike, each
   would happen in 3.5 % of studies. Anything else is reported as no difference.
3. **It is recommended together with `-anchor-pitch`** if it works and is not worse.
4. **It can replace the anchor** only if all eight free fits with the term are in tune, and
   their mean withheld score over seeds 1 to 4 is no higher than that of the anchored ones
   with the term.

No default changes on the strength of this. It is one drum at one tuning and a small
budget, and the gate is one choice of many.

### 34b — what came out

_Done 2026-12-31._ All forty searches finished with 764 candidates each, on one machine and
from one build. The anchored arm gives Result 29's numbers again for seeds 1 to 4, to nine
decimals, so the new start of the solver changed nothing here.

"Anchored", "with the term" and "free with it" are withheld totals over the nine terms.
The pitch is the median reading of the fitted takes, in bold where the report calls the fit
off. "Takes off" counts single takes, fitted and withheld, that read more than 100 cents
off, of sixteen.

| Half, seed | Anchored |       Pitch | Takes off | With the term | Pitch | Takes off | Free with it |      Pitch | Takes off |
| ---------- | -------: | ----------: | --------: | ------------: | ----: | --------: | -----------: | ---------: | --------: |
| odd, 1     |   17.356 |        +6 ¢ |         0 |        17.528 |  +4 ¢ |         0 |       18.360 | **−547 ¢** |        16 |
| odd, 2     |   17.327 |        +6 ¢ |         0 |        18.783 |   0 ¢ |         0 |       18.546 |       −2 ¢ |         0 |
| odd, 3     |   18.537 |        −2 ¢ |         2 |        18.219 |   0 ¢ |         0 |       18.900 |       +1 ¢ |         0 |
| odd, 4     |   19.289 |  **−758 ¢** |        16 |        17.769 |   0 ¢ |         0 |       17.164 | **−669 ¢** |        12 |
| odd, 5     |   16.617 |        +6 ¢ |         0 |        18.929 |  −1 ¢ |         0 |              |            |           |
| odd, 6     |   18.391 |        +4 ¢ |         5 |        19.623 |  −2 ¢ |         0 |              |            |           |
| odd, 7     |   18.634 |        −2 ¢ |         7 |        17.195 |  +4 ¢ |         0 |              |            |           |
| odd, 8     |   18.650 |        +7 ¢ |         3 |        19.522 |  +1 ¢ |         0 |              |            |           |
| even, 1    |   17.733 |        +3 ¢ |         0 |        17.068 |  +7 ¢ |         0 |       19.885 |       −1 ¢ |         0 |
| even, 2    |   17.834 |        −2 ¢ |         0 |        17.392 |  −1 ¢ |         0 |       17.721 |       +3 ¢ |         0 |
| even, 3    |   17.716 |        +1 ¢ |         0 |        17.461 |   0 ¢ |         0 |       17.438 |       +2 ¢ |         0 |
| even, 4    |   19.149 | **−1124 ¢** |        16 |        15.912 |  +7 ¢ |         0 |       17.856 | **−667 ¢** |        11 |
| even, 5    |   13.203 |        +1 ¢ |         0 |        15.052 |  +1 ¢ |         0 |              |            |           |
| even, 6    |   16.723 |         0 ¢ |         3 |        17.806 |  +2 ¢ |         0 |              |            |           |
| even, 7    |   17.944 |        +4 ¢ |         0 |        16.127 |  +5 ¢ |         0 |              |            |           |
| even, 8    |   18.061 |        +1 ¢ |        15 |        13.535 |  +3 ¢ |         0 |              |            |           |

| Withheld, all sixteen takes |      1 |      2 |      3 |      4 |      5 |      6 |      7 |      8 |  Mean |
| --------------------------- | -----: | -----: | -----: | -----: | -----: | -----: | -----: | -----: | ----: |
| anchored                    | 17.544 | 17.581 | 18.126 | 19.219 | 14.910 | 17.557 | 18.289 | 18.356 | 17.70 |
| anchored with the term      | 17.298 | 18.088 | 17.840 | 16.841 | 16.991 | 18.715 | 16.661 | 16.529 | 17.37 |
| free with the term          | 19.122 | 18.134 | 18.169 | 17.510 |        |        |        |        | 18.23 |

By the rules of 34a:

1. **The study cannot tell whether the term works.** With it none of the sixteen anchored
   fits is off, but without it only two are, and the rule wanted three. Both of the two are
   Result 29's; the new seeds added none.
2. **No difference in score.** The term is lower under five seeds and higher under three.
3. **It is therefore not recommended by this study**, and not refused by it either.
4. **It does not replace the anchor.** Three of the eight free fits are off, and the mean is
   18.23 against 17.52 for the anchored ones with the term over the same seeds.

**The rule looked at the wrong count.** A report judges a fit by its median take, and a bank
can be right in the median and wrong on single strokes. Besides the two that are off, **six
more** anchored fits have such strokes: some read a low tone, others a high partial because
the fundamental is too weak. In all it is 67 of 256 strokes, in eight of the sixteen fits.
With the term it is **not a single stroke in any fit**, and half of those strokes were
withheld from the search. This was counted after the results were seen. It is a good reason
to ask again with this count and new seeds, and not an answer to the question asked here.

**The pitch check of a report has the same blind spot.** In the anchored fit "even, 8" 15 of
16 strokes are off, some low and some high, the median of the fitted ones is +1 cent, and the
report gives no warning. Since 2027-01-01 it does (`PLAN.md` N33): a fit is off when at
least half of its takes are, and single takes that are off are counted. By that rule three of
the sixteen anchored fits are off and not two, and none of the sixteen with the term. That
does not change the verdict above, which was given by the rule that was written down.

**The term does pull a free search towards the note.** Without it all eight free fits of
Result 29 were flat; with it five are in tune. They score 1.4 worse than the flat ones did,
which is what Result 29 found too: the lowest totals belong to drums that are out of tune.
The three that stay flat are a fifth or so away, where the term is at its cap and gives the
search no direction.

**Two banks now beat a recording**, which none did in Result 29: 13.203 from the anchored arm
and 13.535 from the one with the term, both fitted to the even takes, where playing the best
single fitted take scores 13.895. Choosing the nearest take for each stroke still scores 7.951.
Two of thirty-two anchored searches got there, so it is a matter of luck at this budget.

## Result 35 — the pitch term again, stroke by stroke

Result 34 could not tell whether the pitch term works, because its rule counted fits that are
off in the median and there were too few. Counted by single strokes the difference was large,
but nobody had planned that count. This asks the same question by strokes, with new seeds.

### 35a — the protocol

_Written 2027-01-01, before any of the searches counted here was started._

- **Arms.** _Anchored_ and _anchored with the term_, as in Result 34a, with seeds 9 to 16:
  thirty-two searches. No search of Result 29 or 34 is counted again.
- **Data, budget, gate and scoring** are those of Result 34a: the sixteen takes of
  `tt08x08/lp/hd` in two halves, 764 candidates, the term at 25 cents, and the withheld takes
  scored with the nine terms only.
- **A stroke is off** when the lowest strong partial of its render lies more than 100 cents
  from that of its take, either way, or cannot be read. Each fit has sixteen strokes, eight
  fitted and eight withheld, and all sixteen count.
- **What is compared is a pair of fits**: the same seed and the same half, with the term and
  without it. There are sixteen pairs. Strokes of one fit share a bank, so they are not
  separate pieces of evidence, and a pair counts once however many strokes differ.
- **Command.** `scripts/study-withheld.sh <seed> <directory>` with
  `ARMS="anchored anchored-pitch"`.

What will be concluded, decided in advance:

1. **The term works** if the fit with the term has fewer strokes off in clearly more pairs
   than it has more. Pairs with equal counts are left out. Needed are 5 pairs for it with none
   against, 7 with one, 9 with two, 10 with three or 12 with four. If the term did nothing, each
   of these would happen in less than 5 % of studies (sign test, one-sided).
   If fewer than five anchored fits have a stroke off, there was too little to repair and the
   study cannot tell. Otherwise a miss means that it was not shown to work.
2. **Better or worse** in score by the rule of Result 34a: lower, or higher, under at least
   seven of the eight seeds, each seed being the mean over its sixteen withheld takes.
   Anything else is reported as no difference.
3. **It is recommended together with `-anchor-pitch`** if it works and is not worse.

The mean difference in score is reported with its 90 % interval over the eight seeds, because
"no difference" from eight seeds can hide a small one. Nothing is concluded from it.

No default changes on the strength of this. It is the same drum and the same sixteen takes as
before: new seeds test the luck of the search and not whether another drum behaves alike.
The sign test takes the two halves of one seed as separate, which they are in data but not in
the random numbers they start from.

### 35b — what came out

_Done 2027-01-01._ All thirty-two searches finished with 764 candidates each, on one machine
and from one build. The scoring code is that of Result 34.

The totals are withheld ones over the nine terms. "Off" counts strokes, of sixteen; bold is a
fit that its report calls off pitch.

| Seed | Odd, anchored | Off | Odd, with the term | Off | Even, anchored |    Off | Even, with the term | Off |
| ---- | ------------: | --: | -----------------: | --: | -------------: | -----: | ------------------: | --: |
| 9    |        18.103 |   7 |             18.652 |   0 |         19.346 | **16** |              18.097 |   0 |
| 10   |        14.961 |   0 |             14.980 |   0 |         14.707 |      0 |              15.165 |   0 |
| 11   |        18.419 |   0 |             18.060 |   0 |         17.037 |      0 |              13.676 |   0 |
| 12   |        18.450 |   0 |             18.533 |   1 |         17.687 |      0 |              17.812 |   0 |
| 13   |        15.850 |   0 |             18.986 |   0 |         16.206 |      0 |              17.279 |   0 |
| 14   |        18.740 |   2 |             18.725 |   0 |         16.132 |      0 |              14.356 |   0 |
| 15   |        13.691 |   0 |             14.764 |   0 |         13.492 |      0 |              14.986 |   0 |
| 16   |        14.094 |   0 |             15.388 |   0 |         14.920 |      0 |              16.081 |   0 |

| Withheld, all sixteen takes |      9 |     10 |     11 |     12 |     13 |     14 |     15 |     16 |  Mean |
| --------------------------- | -----: | -----: | -----: | -----: | -----: | -----: | -----: | -----: | ----: |
| anchored                    | 18.724 | 14.834 | 17.728 | 18.068 | 16.028 | 17.436 | 13.592 | 14.507 | 16.37 |
| anchored with the term      | 18.374 | 15.073 | 15.868 | 18.172 | 18.132 | 16.540 | 14.875 | 15.735 | 16.60 |

By the rules of 35a:

1. **The study cannot tell whether the term works.** Only three of the sixteen anchored fits
   have a stroke off, and the rule wanted five. Of the pairs, three are for the term, one is
   against it and twelve are equal, which would not have been enough either.
2. **No difference in score.** The term is lower under three seeds and higher under five. The
   mean difference is +0.23 ± 0.86.
3. **It is therefore not recommended by this study**, and not refused by it either.

**The fault is rarer than Result 34 made it look.** In Result 34, eight of sixteen anchored
fits had a stroke off. Here it is three of sixteen: 25 of 256 strokes, 23 of them from the two
fits of seed 9.

**Both studies together** have 11 of 32 anchored fits with a stroke off and 1 of 32 with the
term; eleven pairs are for it and one is against. In score the term is lower under eight of
the sixteen seeds and higher under eight, by −0.05 ± 0.62 in the mean. This points the same
way as before, but it is not a test: the first half is where the idea came from.

**With the term one stroke is off**, the first of 512: v14 in "odd, 12", 135 cents sharp and
withheld from the search.

**Decision, 2027-01-01.** The term stays an option and off by default, and `PLAN.md` N29 is
closed. This is a choice and not a finding: neither study shows that the term works, and
neither shows that it does harm. A new default would make every old total incomparable, and
nothing here pays for that. The pitch check reports a stroke that is off in either case.

## Result 36 — the series fit again, for the drum as it is now

The fit in `docs/paper/` is from August. Since then the drum has changed (Result 28), the
tail window has got its full length and the spectral gate has moved to 3.0 dB (Result 16),
so its totals compare with nothing newer and `-rescore-report` refuses it. This makes the
fit again and puts the paper's conclusions to the test on it.

### 36a — the protocol

_Written 2027-01-01, before any of the searches counted here was started._

- **Searches.** Eight on all sixteen takes of `tt08x08/lp/hd`, the _joint_ fits, and eight on
  each half with the other half withheld. All hold the pitch with `-anchor-pitch`, solve the
  velocities, and use the nine terms without the pitch term (`PLAN.md` N29).
- **Budget.** One restart of 60 iterations each, 2,244 candidates. That is the length of each
  of the old fit's four restarts, and three times that of Results 29 to 35, where several
  searches were still falling when they ended.
- **Seeds 17 to 24**, which no study has used. A longer search under an old seed begins as the
  shorter one did, so the first third of its curve would already be known.
- **A take is off** when the lowest strong partial of its render lies more than 100 cents
  from that of the recording, or cannot be read, as in Result 35a.
- **Command.** `scripts/study-withheld.sh <seed> <directory>` with `ARMS=anchored`,
  `FOLDS="all 1 2"` and `ITERATIONS=60`.

What will be concluded, decided in advance:

1. **The fit is the joint search with the lowest fitted total among those with no fitted take
   off.** If there is none, it is the one with the lowest total, and the paper says that no
   search found the note and by how much this one misses it.
2. **The withheld score is that of the same procedure**: in each half the fit is picked by rule
   1, on its fitted takes, and scored on the others. The mean over the sixteen withheld takes
   is one number. It beats a recording only if it is below the mean, over the same takes, of
   the single fitted take that each report names as its yardstick.
3. **Three conclusions of the paper are tested on the fit of rule 1**, by the analyses of
   Results 13 and 14:
   - _No static filter repairs the spectrum_ stands if the residual with one free control for
     each band stays above 3.0 dB.
   - _Nor does leaving out the upper bands_ stands if every band limit stays above 3.0 dB.
   - _An added loss on the batter (1,1) is rejected_ stands unless one of the rates 1, 2, 4, 8,
     16 and 32 /s lowers the total by at least 1.0, one term moving by its whole gate.

   One that fails is withdrawn in the paper.

4. **No parameter of the fit is a measurement of the drum** (Result 19). The range over the
   eight joint searches is reported beside each value.

The withheld scores of the other seven seeds are reported and decide nothing. The fitted
total of the best of eight is the best of eight, so it is given with all of them. Result 12,
on the staircase, is not repeated: `-hessian` needs searched velocities.

### 36b — what came out

_Done 2027-01-01._ All twenty-four searches finished with 2,244 candidates each, on one
machine, from one build and under weight set `1185f9be1fcd`. "Off" counts takes. Bold is what
rule 1 picks in each group.

| Seed | Joint, fitted | Off | Odd, fitted | Off | Even withheld | Off | Even, fitted | Off | Odd withheld | Off | Withheld, all sixteen |
| ---- | ------------: | --: | ----------: | --: | ------------: | --: | -----------: | --: | -----------: | --: | --------------------: |
| 17   |        14.945 |   0 |      14.525 |   0 |        15.470 |   0 |       15.046 |   0 |       15.383 |   0 |                15.427 |
| 18   |        13.949 |   0 |      13.702 |   0 |        15.018 |   1 |       16.272 |   2 |       16.451 |   0 |                15.734 |
| 19   |        12.883 |   0 |      14.754 |   0 |        15.762 |   0 |       12.968 |   0 |       13.427 |   0 |                14.595 |
| 20   |        13.244 |   0 |      13.966 |   0 |        15.149 |   0 |   **12.420** |   0 |   **13.200** |   0 |                14.174 |
| 21   |        16.120 |   0 |      12.937 |   0 |        14.165 |   0 |       16.179 |   2 |       15.913 |   1 |                15.039 |
| 22   |        13.597 |   0 |      13.773 |   0 |        14.627 |   0 |       13.651 |   0 |       14.727 |   0 |                14.677 |
| 23   |        17.575 |   2 |      16.677 |   0 |        18.079 |   0 |       17.800 |   0 |       17.405 |   0 |                17.742 |
| 24   |    **12.817** |   0 |  **12.653** |   0 |    **13.860** |   0 |       16.946 |   0 |       16.883 |   0 |                15.372 |

| The same sixteen withheld takes              |     Pooled |
| -------------------------------------------- | ---------: |
| The fits of rule 1 (odd, 24 and even, 20)    | **13.530** |
| One fitted recording (v05 for even, v06 odd) |     13.352 |
| The closest fitted recording for each take   |      7.981 |
| The shipped drum at this tom's size          |     27.196 |

By the rules of 36a:

1. **The fit is the joint one of seed 24, total 12.817**, with no take off. The eight joint
   totals run from 12.817 to 17.575, and only seed 23 has takes off, v11 and v12.
2. **It does not beat a recording**: 13.530 against 13.352. The odd takes are described better
   than by the recording (13.200 against 13.895), the even ones worse (13.860 against 12.809).
   The other seeds, taken through both halves, pool between 14.174 and 17.742.
3. **All three conclusions of the paper stand**, by the tables below.
4. **The parameters do not repeat**, so none is a measurement.

The chosen fit, term by term. The shipped drum's 27.196 is scored at 8" x 8" with solved
velocities, like the fit. Re-scoring prints a baseline of 23.828 instead, which is the shipped
drum at its own 12" and struck at full velocity.

| Term               |          Fit | Over its gate |
| ------------------ | -----------: | ------------: |
| partial frequency  | 68.648 cents |          0.98 |
| partial level      |     7.513 dB |          1.07 |
| partial decay      |        0.716 |          1.30 |
| spectral envelope  |    13.292 dB |          4.43 |
| amplitude envelope |     3.547 dB |          2.36 |
| glide              | 11.619 cents |          0.39 |
| attack balance     |     0.661 dB |          0.73 |
| unmatched          |        0.200 |          0.80 |
| spurious           |        0.186 |          0.75 |

_No static filter._ The best one, free in every band, leaves 9.716 dB, 3.2 times the gate. By
window the residual is 5.950, 11.064, 17.398 and 18.758 dB, attack to tail.

| Controls | Shape degrees |  Residual |
| -------: | ------------: | --------: |
|        2 |             1 | 10.851 dB |
|        3 |             2 | 10.698 dB |
|        5 |             4 | 10.509 dB |
|        7 |             6 | 10.199 dB |
|       24 |            23 |  9.716 dB |

_Nor leaving out the upper bands._ That buys 2.23 dB of 13.29, and the tail gets worse.

| Maximum centre | Bands | Mean error | Attack |  Early |   Body |   Tail |
| -------------: | ----: | ---------: | -----: | -----: | -----: | -----: |
|       12.5 kHz |    24 |     13.292 |  5.950 | 11.064 | 17.398 | 18.758 |
|        3.2 kHz |    19 |     11.537 |  5.003 |  9.243 | 11.286 | 20.617 |
|          2 kHz |    16 |     11.058 |  5.278 |  9.699 |  8.299 | 20.956 |
|        1.6 kHz |    16 |     11.058 |  5.278 |  9.699 |  8.299 | 20.956 |

_An added loss on the batter (1,1)_ raises the total at every rate, by 2.78 at the smallest.
The zero row reproduces the fit's total to the last digit.

| Added to (1,1) |  Total | Spectral dB | Envelope dB | Glide cents | Decay log ratio |
| -------------: | -----: | ----------: | ----------: | ----------: | --------------: |
|           0 /s | 12.817 |      13.292 |       3.547 |        11.6 |           0.716 |
|           1 /s | 15.593 |      13.351 |       6.050 |        31.0 |           0.736 |
|           2 /s | 16.820 |      13.317 |       7.427 |        41.7 |           0.748 |
|           4 /s | 17.764 |      13.440 |       9.076 |        38.9 |           0.759 |
|           8 /s | 17.566 |      14.036 |       8.417 |        36.2 |           0.765 |
|          16 /s | 18.488 |      14.696 |       9.639 |        32.1 |           0.772 |
|          32 /s | 19.339 |      15.018 |       9.949 |        29.4 |           0.771 |

The bank, with the range over the eight joint searches. The batter tension is solved from the
pitch. DAMP is at its lower stop and HARD at its upper one, each in this fit only.

| Parameter |      Fit |   Eight searches |
| --------- | -------: | ---------------: |
| B.TUNE    | 1540 N/m | 1481 to 1968 N/m |
| R.TUNE    | 3552 N/m | 2067 to 4962 N/m |
| DAMP      |     0.25 |     0.25 to 0.53 |
| HIT.R     |     0.51 |     0.22 to 0.84 |
| HIT.A     |      69° |      -150 to 69° |
| HARD      |     1.00 |     0.66 to 1.00 |
| AIR       |     0.86 |     0.07 to 0.91 |
| NLIN      |     1.52 |     0.48 to 1.52 |
| MIC.R     |     0.59 |     0.38 to 0.78 |
| MIC.A     |     -85° |     -100 to 149° |
| AXIS      |       2° |       -68 to 55° |
| D.TILT    |     1.93 |     0.72 to 1.97 |
| ATK.L     |   0.0104 | 0.0002 to 0.0114 |
| ATK.T     |  3425 Hz |   517 to 3485 Hz |

**Not planned: solved velocities repeat.** Between any two of the eight joint fits the order of
the sixteen velocities correlates at +0.86 to +0.995 (median +0.95), and with the take order at
+0.87 to +0.91. The +0.15 quoted in this file is from two searches that carried the
velocities as sixteen free dimensions, which points to the search and not to the objective as
the source of the disorder. Only the order repeats: the softest take is solved at 0.08 in one fit and at 0.50 in
another. This was seen in the finished reports and no rule had been written for it.

**What it does not say.** That 60 iterations are enough: seed 24 still fell by 0.23 in its last
third. Nor that a recording is out of reach: the gap is 0.18, and the best and the worst seed
lie 3.57 apart.

## Result 37 — which bands the spectrum goes wrong in

The spectral envelope is the largest error of the fit of Result 36, 4.43 times its gate, and it
grows from 6 dB at the attack to 19 dB in the tail. Static filters, missing upper bands and
added (1,1) loss are ruled out. What had not been asked is which bands are wrong, in which
direction, and whether all fits are wrong in the same ones.

### 37a — the protocol

_Written 2027-01-01, before any band was read._ The ring times of one take of one fit (v01,
seed 24) had been seen in a printout of Result 36.

- **Data.** The eight joint fits of Result 36b, from their reports. No search and no new render.
- **Signed error.** Render minus recording for each of the 24 bands and four windows, as the
  objective scores it, averaged over the sixteen takes.
- **The common pattern** is the mean of that over the eight fits.
- **Noise.** The level of a recording's last 80 ms stands for its noise. A band is _in the
  noise_ in the tail window if noise makes up at least half of its energy there in at least
  half of the takes.
- **Ring time.** The levels of a window are relative to their own mean, so one band that is
  wrong moves all others. The recorded and the rendered ring time of the (0,1) and the (1,1),
  which are absolute, are therefore read beside them: the strongest partial within 50 cents of
  each mode, median over the takes.

What will be concluded, decided in advance:

1. **The fault is shared by all fits**, and so not one of the search, if the common pattern
   holds at least half of the mean squared error of the body and tail windows together. If it
   holds less than a quarter it is the search; in between, both.
2. **A band is wrong** in a window if all eight fits err in the same direction and the common
   error is at least 3.0 dB, the gate.
3. **A mode rings wrongly** if all eight fits err in the same direction and the median error is
   at least a factor of 1.46, the gate of the decay term.
4. **Bands in the noise are set aside.** If they hold at least half of the tail's squared error,
   the fault is the objective's, which then compares a render with a noise floor.
5. **No change of the model follows from this alone.** It may be proposed if rule 1 finds a
   shared fault and rules 2 and 3 name where it is.

### 37b — what came out

_Done 2027-01-01_ with `go run ./scripts/residual-bands -vary <report>...` on the eight joint
fits.

**The noise rule of 37a did not work and was replaced after the bands had been seen.** The
recordings are faded out over their last 0.4 s, so their last 80 ms hold the fade and not the
noise, and the rule found no noise anywhere. Before the fade most bands lie flat at about 106 dB
below the peak. A band now counts as at rest if it falls by less than 3 dB from 0.8–1.2 s to
1.2–1.6 s, and its level there is its noise. The one-half limits are as they were.

1. **The fault is shared by all fits**: the common pattern holds 75.9 % of the squared error of
   the body and the tail. By the rule it is not one of the search.
2. **The wrong bands.** In the body the 252 Hz band is 33 dB too low, and everything from 4 kHz
   up is 23 to 26 dB too high. In the tail 252 Hz is 31 dB too low, 1 to 5 kHz is 8 to 20 dB too
   high, and 50 and 63 Hz are 24 and 23 dB too low. The shipped drum has the same excess from
   4 kHz up in the body, 25 to 28 dB.
3. **The (0,1) rings wrongly**, 0.47 to 0.63 s against 1.08 s recorded. The (1,1) does not by
   the rule, at 1.25 to 2.08 s against 2.48 s, but is short in all eight.
4. **The fault is the objective's too.** In the tail the recording is noise below 180 Hz and
   above 1.1 kHz, 16 of 24 bands, which hold 52.8 % of the tail's squared error. The original
   noise rule would have said 0 %. From 4 kHz up the recording is down to its noise within 0.3 s.

**The objective pays for an imitation of the noise.** This was tried because of the table above
and had no rule. The attack layer is noise, and a layer that rings on fills bands in which the
recording has nothing but noise. Shortened to a quarter of its ring time, with nothing else
changed:

| Seed | Total, the fit | Total, shortened | Spectral dB, the fit | Spectral dB, shortened | With the noise, the fit | With the noise, shortened |
| ---- | -------------: | ---------------: | -------------------: | ---------------------: | ----------------------: | ------------------------: |
| 17   |         14.945 |           18.591 |                14.29 |                  18.78 |                   13.37 |                     11.47 |
| 18   |         13.949 |           14.864 |                12.68 |                  14.20 |                   12.64 |                     13.18 |
| 19   |         12.883 |           19.331 |                13.83 |                  19.87 |                   12.17 |                      9.90 |
| 20   |         13.244 |           18.334 |                13.93 |                  19.43 |                   12.31 |                     10.02 |
| 21   |         16.120 |           17.523 |                11.43 |                  12.72 |                   11.39 |                     10.44 |
| 22   |         13.597 |           16.101 |                14.17 |                  18.14 |                   13.14 |                     10.66 |
| 23   |         17.575 |           20.969 |                11.43 |                  11.96 |                   11.42 |                     10.77 |
| 24   |         12.817 |           18.543 |                13.29 |                  19.74 |                   11.28 |                      8.95 |

The last two columns add the recording's own noise to the render before comparing. **As scored,
the shorter layer is worse in all eight fits. With the noise it is better in seven.** So
the objective pulls a search towards a longer layer than the recordings support. Doubling the
film loss instead, with the layer held, raises the total in all eight and helps the spectrum in
none once the noise is added.

**What follows.**

- **The objective should add the noise of a recording to the render before it compares them.**
  The recording can say nothing below its own noise. This is a new version of the spectral
  envelope, so no old total compares with a new one, and the gate has to be measured again.
- **The attack layer then needs a second look.** It takes its decay from the film loss, which
  Result 28 lowered from 0.72 to 0.2 % of critical, and the skirt of its lowest, slowest band
  probably carries the excess up to 10 kHz. Shortening it under today's objective would be undone by the next search.
- **Result 36's tests of the residual compare with the same noise.** No static filter and no
  band limit repairs the spectrum as it is scored today; both have to be asked again after the
  change.
- **The short (0,1) has no cause named here.** The shipped drum rings 0.93 s at this tuning
  (Result 28a), so the model can come closer than these fits do.

**What it does not change.** The ranking of today's fits stands as far as it compares totals
under one objective. The comparison with a recording (Results 18, 34 and 36) favours the
recording, because a recording brings noise of its own and a render has none.

## Result 38 — the objective with the noise of the recording

### 38a — the protocol

_Written 2027-01-01, before the code existed._ Result 37b tried the idea in a script of its own.

- **The change.** The noise of each band is read off a take as in Result 37b: where the level
  falls by less than 3 dB from 0.8–1.2 s to 1.2–1.6 s it is the later level, and elsewhere the
  median of the bands that are at rest. The spectral envelope adds the noise of the reference to
  the candidate before it compares them. What noise the candidate has of its own is taken off
  first, so that two recordings are not given it twice. No other term changes.
- **An option with a name of its own.** It is part of the objective options and of the
  fingerprint, so a total with it is never compared with one without.

**It becomes the default if all four of these hold:**

1. **The right answer scores better.** The two known drums of Result 19, rendered again by
   today's model with white noise 90 dB below the peak: the spectral envelope of the true bank is
   lower with the change, on both.
2. **Two channels of one recording do not disagree more.** The 90th percentile of the spectral
   envelope by `cmd/measure-objective` stays at or below 3.0 dB, the gate.
3. **Result 37b repeats in the shipped code**: the attack layer at a quarter of its ring time has
   the lower spectral envelope in at least seven of the eight joint fits.
4. **A render is not taken for noise**: the eight joint fits render no band that counts as at
   rest, in any take.

If one fails it stays an option, off.

**Then the 24 fits of Result 36 are scored again**, each with its bank as it is and its velocities
solved anew. That decides nothing, since they were searched under the old objective. It says how
far the order of the fits and the comparison with one recording depended on the noise.

### 38b — the first version stays off

_Measured 2027-01-01._ Two of the four conditions failed.

| Condition                                  | Measured                                              | Holds |
| ------------------------------------------ | ----------------------------------------------------- | ----- |
| 1. The right answer scores better          | _fitted_ 0.231 → 0.180 dB, _drawn_ 0.0008 → 0.0011 dB | no    |
| 2. Two channels disagree by at most 3.0 dB | 90th percentile 2.683 dB, was 2.835                   | yes   |
| 3. Result 37b repeats                      | the shorter attack layer is better in seven of eight  | yes   |
| 4. A render is not taken for noise         | 16 of 128 renders are, all of the fit of seed 18      | no    |

- **One band is not enough.** In the fit of seed 18 and in takes of both known drums one or two
  slowly fading bands passed for noise, and the rule then gave their level to all the others, as
  much as 50 dB above what they held. Low bands are narrow and 0.4 s is short, so their level wavers by a few dB.
- **Condition 1 could not show what it was for.** Today's model keeps both of these drums above
  the added noise in nearly every band, so there was nothing to gain.

### 38c — the second version, and what it has to do

_Written 2027-01-01, after 38b and before the second version existed._

- **The change.** Noise is read off a take only if at least a third of its bands are at rest. The
  sixteen recordings have 12 to 17 of 24, the renders that were misread one or two.
- **Conditions 2, 3 and 4 stay** as they are in 38a.
- **Condition 1 gets drums that do sink into the noise**: the shipped drum and the fit of
  Result 36, each at 8" x 8", at the twelve velocities and with the noise of Result 19. The
  spectral envelope of the true bank has to be lower with the change on both. On _fitted_ and
  _drawn_ it must not be higher by more than 0.01 dB.

It becomes the default if all four hold, and the 24 fits are then scored again as 38a says.

### 38d — the second version is the default

_Measured 2027-01-01._ All four conditions hold, so noise is read by default and the objective
has a new fingerprint, `674d8bdd44c6`. `-reference-noise=false` gives the old one, `1185f9be1fcd`.

| Condition                                  | Measured                                                                                         |
| ------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| 1. The right answer scores better          | shipped drum 6.078 → 0.685 dB, fit of Result 36 1.301 → 0.591 dB; _fitted_ and _drawn_ unchanged |
| 2. Two channels disagree by at most 3.0 dB | 90th percentile 2.683 dB, was 2.835; the gate stays at 3.0                                       |
| 3. Result 37b repeats                      | the attack layer at a quarter is worse as scored before in eight of eight, better now in seven   |
| 4. A render is not taken for noise         | none of 128                                                                                      |

The floor of the total is now 6.213 at the median and 8.159 at the 90th percentile, from 6.230
and 8.155. What the right answer of the shipped drum still costs is not the spectrum: its total
is 3.705, of which the spectrum has 0.23.

**The fits of Result 36, scored again** with their banks as they are:

|                                                | Without the noise |          With it |
| ---------------------------------------------- | ----------------: | ---------------: |
| The joint fit of seed 24                       |            12.817 |           12.144 |
| The eight joint fits, lowest to highest        |  12.817 to 17.575 | 12.144 to 17.572 |
| Withheld takes, the fits of rule 1             |            13.530 |       **12.964** |
| The same takes, one recording                  |            13.352 |           13.350 |
| The same takes, the closest recording for each |             7.981 |            7.977 |

- **The order of the eight joint fits is the same**, and rule 1 picks the same fit in each half.
- **The fits are below one recording now.** By 38a this decides nothing: they were searched
  under the old objective, and the number was not predicted. It does say that the 0.18 by which
  Result 36 missed was less than what the noise cost a render.
- **The spectral envelope is still the largest term**, 3.76 times its gate in the joint fit. The
  noise explains 2.0 of its 13.3 dB.

**What was open.** No search under this objective had been made when this was written. By Result 37b
it should have chosen a shorter attack layer, and only then could the two tests of the residual be
repeated. Result 39 made the searches: the layer did not get shorter, and both tests fail again.

**A limit.** The spans are those of this pack, which is faded out from about 1.7 s. Other
recordings can be faded out earlier or be shorter than 1.6 s. In the first case the fade is read
for noise that is too low, in the second no noise is read; neither stops a run.

## Result 39 — the series fit under the objective that knows the noise

### 39a — the protocol

_Written 2027-01-02, before any of the searches counted here was started._

- **Searches.** The 24 of Result 36a again: eight on all sixteen takes and eight on each half,
  60 iterations or 2,244 candidates each, pitch held, velocities solved. Only the objective is
  new, that of Result 38 with the fingerprint `674d8bdd44c6`.
- **Seeds 25 to 32**, which no study has used. Seeds 17 to 24 would start from populations whose
  luck is known.
- **Command.** `scripts/study-withheld.sh <seed> <directory>` with `ARMS=anchored`,
  `FOLDS="all 1 2"` and `ITERATIONS=60`.

What will be concluded, decided in advance:

1. **The fit, and the score on withheld takes**, by rules 1 and 2 of Result 36a. The fits beat
   one recording if their pooled withheld score is below that of the single take.
2. **The search gained from the new objective** if the fit's total is below 12.144, which is what
   the fit of Result 36 scores under it. Each is the best of eight.
3. **The attack layer got shorter** if the median ring time of its lowest band over the eight joint
   fits is at most 0.51 s. In the eight of Result 36 it is 1.02 s, so that is half. The layer has
   no ring time of its own to search: it follows the film loss, which the modes need as well.
   If it does not get shorter, that coupling is the first suspect.
4. **The residual is tested again** by rule 3 of Result 36a: the static filter, the band limits
   and the added loss on the (1,1), each with its old threshold.
5. **The (0,1) rings wrongly** by rule 3 of Result 37a: all eight joint fits on one side and a
   median error of at least a factor of 1.46.
6. **No parameter of the fit is a measurement of the drum.** The range over the eight is reported.

The withheld scores of single seeds are reported and decide nothing. The paper is not changed by
this; whether it should be is decided when the result is there.

### 39b — what came out

_Done 2027-01-02._ All twenty-four searches finished with 2,244 candidates each, from one build
and under `674d8bdd44c6`. "Off" counts takes. Bold is what rule 1 picks in each group.

| Seed | Joint, fitted | Off | Odd, fitted | Off | Even withheld | Off | Even, fitted | Off | Odd withheld | Off | Withheld, all sixteen |
| ---- | ------------: | --: | ----------: | --: | ------------: | --: | -----------: | --: | -----------: | --: | --------------------: |
| 25   |        15.374 |   0 |      16.675 |   0 |        17.747 |   0 |   **12.378** |   0 |   **12.822** |   0 |                15.285 |
| 26   |        17.667 |   0 |      17.265 |   0 |        18.580 |   0 |       15.750 |   0 |       15.859 |   0 |                17.220 |
| 27   |        14.832 |   0 |      16.903 |   1 |        18.342 |   2 |       19.526 |   1 |       19.095 |   1 |                18.719 |
| 28   |    **13.059** |   0 |  **11.628** |   0 |    **12.860** |   0 |       15.480 |   2 |       15.164 |   1 |                14.012 |
| 29   |        14.431 |   0 |      16.859 |   0 |        18.357 |   0 |       18.171 |   0 |       17.798 |   0 |                18.077 |
| 30   |        13.169 |  16 |      16.646 |   0 |        17.929 |   0 |       13.682 |   0 |       14.220 |   0 |                16.075 |
| 31   |        14.476 |   1 |      13.734 |   0 |        14.687 |   0 |       14.634 |   0 |       15.133 |   0 |                14.910 |
| 32   |        17.802 |   0 |      17.486 |   2 |        19.183 |   4 |       18.066 |   8 |       18.040 |   8 |                18.611 |

| The same sixteen withheld takes              |     Pooled |
| -------------------------------------------- | ---------: |
| The fits of rule 1 (odd, 28 and even, 25)    | **12.841** |
| One fitted recording (v05 for even, v06 odd) |     13.350 |
| The closest fitted recording for each take   |      7.977 |
| The shipped drum at this tom's size          |     25.859 |

By the rules of 39a:

1. **The fit is the joint one of seed 28, total 13.059. On withheld takes the fits beat one
   recording**, 12.841 against 13.350, the first time by a rule written beforehand. All of it
   comes from the odd takes, 12.822 against 13.895; on the even ones they are level, 12.860
   against 12.805. No single seed taken through both halves gets there: they pool between 14.012
   and 18.719.
2. **The search did not gain from the new objective**: 13.059 is above 12.144. The medians of the
   eight say the same, 14.65 now and 13.60 for the old fits scored again. Within each eight the
   totals lie 4.7 and 5.4 apart, so a difference of this size is the luck of the seeds.
3. **The attack layer did not get shorter.** The median ring time of its lowest band is 1.57 s,
   from 0.89 to 2.90 s, and was 1.02 s. The coupling to the film loss was named as the first
   suspect for that; the test below does not support it.
4. **Both repairs of the residual fail again and the added loss is rejected again**, by the tables
   below.
5. **The (0,1) rings wrongly**, in all eight too short: 0.45 to 0.71 s against 1.08 s recorded, a
   median factor of 0.52. The (1,1) is short in the seven fits that show it, 1.08 to 1.93 s
   against 2.48 s. Fit 32 renders none.
6. **The parameters do not repeat**, so none is a measurement.

**Why the layer stays long.** _Tried after the rules had been applied, with no rule of its own._
`go run ./scripts/residual-bands -vary -layer <report>...` changes the layer in the finished fits,
with everything else held. Result 37b had looked at the spectral envelope alone. The total says
something else:

- At a quarter of its ring time the layer makes the spectrum better in six of eight fits, by up to
  0.96 of the gate, and the total worse in six. In the eight fits of Result 36 the total gets
  worse in all.
- What pays for it is mostly the attack balance, by up to 1.65, because a shorter layer is also
  quieter in the attack. Unmatched and spurious partials add to it in most fits.
- A level of its own makes up for the first. So both were scanned together, which is what a ring
  time of its own would allow. Lowest total at each ring time, the level free:

| Ring time |   Seed 25 |        26 |        27 |        28 |        29 |        30 |        31 |        32 |
| --------- | --------: | --------: | --------: | --------: | --------: | --------: | --------: | --------: |
| x 2       |     21.84 |     27.61 |     15.87 |     16.01 |     17.29 |     14.91 |     17.36 |     26.74 |
| x 1       |     15.37 | **17.67** |     14.83 | **13.06** |     14.43 | **13.17** | **14.48** | **17.80** |
| x 1/2     |     16.48 |     20.34 |     15.02 |     13.34 | **13.88** |     13.49 |     16.21 |     26.45 |
| x 1/4     |     16.46 |     20.07 |     14.51 |     13.36 |     14.40 |     13.75 |     16.23 |     31.59 |
| x 1/8     |     15.13 |     19.32 |     14.57 |     14.39 |     15.26 |     14.76 |     16.32 |     31.64 |
| x 1/16    | **14.78** |     19.76 | **14.43** |     15.05 |     15.52 |     15.17 |     16.86 |     31.53 |

**A ring time of its own would help three fits, by 0.40 to 0.59, and the two lowest not at all.**
The layer is not held long by the film loss alone: the objective wants it that long, given the
rest of these fits. A search could find more than this scan, which holds the rest still, but
nothing here asks for the new parameter.

**The common fault is the same as in Result 37b**, and the noise does not explain it. The common
pattern holds 84.0 % of the squared error of the body and the tail. In the body the 252 Hz band,
where the (0,1) is, is 37 dB too low and everything from 4 kHz up 23 to 26 dB too high.

The chosen fit, term by term:

| Term               |          Fit | Over its gate |
| ------------------ | -----------: | ------------: |
| partial frequency  | 67.867 cents |          0.97 |
| partial level      |     9.223 dB |          1.32 |
| partial decay      |        0.858 |          1.56 |
| spectral envelope  |    12.791 dB |          4.26 |
| amplitude envelope |     3.760 dB |          2.51 |
| glide              | 10.748 cents |          0.36 |
| attack balance     |     0.461 dB |          0.51 |
| unmatched          |        0.201 |          0.80 |
| spurious           |        0.192 |          0.77 |

_No static filter._ The best one, free in every band, leaves 9.512 dB, 3.2 times the gate. By
window the residual is 5.064, 11.149, 19.195 and 15.757 dB, attack to tail.

_Nor leaving out the upper bands._ The best limit, 2 kHz, leaves 10.192 dB.

_An added loss on the batter (1,1)_ raises the total at every rate, by 3.39 at the smallest. The
zero row reproduces the fit's total to the last digit.

| Added to (1,1) |  Total | Spectral dB | Envelope dB | Glide cents |
| -------------: | -----: | ----------: | ----------: | ----------: |
|           0 /s | 13.059 |      12.791 |       3.760 |        10.7 |
|           1 /s | 16.447 |      12.832 |       6.860 |        41.2 |
|           2 /s | 18.161 |      12.928 |       9.142 |        42.1 |
|           4 /s | 19.661 |      13.158 |      11.011 |        39.9 |
|           8 /s | 19.688 |      13.680 |      11.282 |        37.0 |
|          16 /s | 20.149 |      13.945 |      11.748 |        32.4 |
|          32 /s | 20.052 |      14.106 |      11.212 |        28.0 |

The bank, with the range over the eight joint searches. Among the eight, DAMP reaches its lower
stop twice and R.TUNE, HIT.R and MIC.A one each.

| Parameter |      Fit |   Eight searches |
| --------- | -------: | ---------------: |
| B.TUNE    | 1613 N/m | 1548 to 2470 N/m |
| R.TUNE    | 3651 N/m |  724 to 5467 N/m |
| DAMP      |     1.04 |     0.25 to 1.04 |
| HIT.R     |     0.65 |     0.00 to 0.83 |
| HIT.A     |     -33° |     -121 to 121° |
| HARD      |     0.85 |     0.28 to 0.90 |
| AIR       |     0.75 |     0.19 to 0.88 |
| NLIN      |     1.06 |     0.41 to 1.45 |
| MIC.R     |     0.27 |     0.27 to 0.86 |
| MIC.A     |     -16° |      -177 to 86° |
| AXIS      |     -20° |       -43 to 52° |
| D.TILT    |     0.34 |     0.34 to 1.99 |
| ATK.L     |   0.0070 | 0.0006 to 0.0158 |
| ATK.T     |  3298 Hz |   818 to 3776 Hz |

**Solved velocities repeat in seven of the eight.** Between any two of those the order of the sixteen
correlates at +0.71 to +0.99 (median +0.92), and with the take order at +0.77 to +0.91. Seed 32 is
the exception, at -0.21 to +0.30 with the others and +0.13 with the take order. It is also the
highest total: it strikes the head at its centre and so has no (1,1). Result 36b had found them
to repeat in all eight.

**What follows.**

- **The short (0,1) is the best next question.** It is in all sixteen joint fits of both studies,
  it sits in the band with the largest shared error, and the shipped drum rings 0.93 s at this
  tuning (Result 28a), so the model can do better.
- **The search is the larger source of scatter.** Eight searches still end up to 4.7 apart, and
  the lowest of them is no lower than the lowest of the last eight.

**What it does not say.** That a fit is better than a recording in general: it is one drum, one
pair of halves, a margin of 0.51, and the best of eight searches in each half. The closest
recording of each take, 7.977, stays far ahead.

## Result 40 — why the fundamental rings half as long as recorded

### 40a — the protocol

_Written 2027-01-02, before anything was rendered for it._ Known so far: the (0,1) rings 0.45 to
0.71 s in the sixteen joint fits of Results 36 and 39 and 1.08 s in the recordings. The film loss
of the chosen fit of Result 39 is 1.8 /s at that mode, worked out by hand, where a ring time of
0.55 s needs 12.6 /s. So the film loss is not expected to be the answer.

- **Data.** The sixteen joint fits, as finished. No search. Ring times are read as in Result 37a,
  rule 3: the strongest partial within 50 cents, median over the takes, as decay rates
  6.91 / T60.
- **One loss at a time** is taken out of each fit, and the rest held: the film loss of both heads
  (with the attack layer's ring time held), the loss of the cavity, the radiation of the air load,
  and the nonlinearity, which can move energy from this mode into others.
- **The reach of the model.** The shipped drum at 8" x 8", with the batter tension solved so that
  the (0,1) sounds at 239.6 Hz, over 11 x 11 settings of the resonant tension and the cavity
  coupling and with the damping knob at its lowest and at its shipped position. These three and
  the tension are all that a search can change about the losses of this mode.

What will be concluded, decided in advance:

1. **A loss is named** if taking it out lowers the decay rate the most in at least 14 of the 16
   fits and by at least half of the rate at the median.
2. **It is enough by itself** if the median ring time without it is at least 0.74 s, which is the
   recorded one less the gate of the decay term, a factor of 1.46.
3. **It is too large or it is a price.** The named loss is halved. If the total falls in at least
   12 of 16 fits, the objective asks for less of it, and its constant may be looked at. If not, the
   ring time is the price of another term, and the term that rises the most is named.
4. **The model or the search.** If some setting of the reach rings for 0.74 s or more, the model
   can do it and the searches chose otherwise. If none does, no search could have.
5. **No change of the model follows from this alone.** A constant with a source in the
   literature is not fitted to this drum.

### 40b — what came out

_Done 2027-01-02_ with `go run ./scripts/residual-bands -losses -reach <report>...` on the eight
joint fits of each study. The median of the sixteen, with the range:

| Changed in the fit       | (0,1) rings, s      | Share of its decay | Total lower in | Total, median |
| ------------------------ | ------------------- | -----------------: | -------------: | ------------: |
| nothing                  | 0.56 (0.45 to 0.71) |                    |                |               |
| no film loss             | 0.67 (0.51 to 1.15) |               10 % |              1 |        +17.28 |
| no cavity loss           | 0.58 (0.47 to 0.76) |                5 % |              0 |         +0.56 |
| no radiation             | 3.50 (2.78 to 4.57) |           **85 %** |              0 |        +12.40 |
| no nonlinearity          | 0.54 (0.44 to 0.66) |               -2 % |              0 |         +7.76 |
| half the film loss       | 0.60 (0.50 to 0.73) |                7 % |              1 |         +6.85 |
| half the cavity loss     | 0.57 (0.46 to 0.74) |                2 % |              2 |         +0.12 |
| half the radiation       | 0.95 (0.78 to 1.16) |               42 % |              0 |         +2.25 |
| the (0,1) alone slowed\* | 1.01 (0.71 to 1.56) |               44 % |              1 |         +0.52 |

\* Not in the protocol; see below. Without radiation the mode is found in only fourteen fits; in the
other two it lies more than 50 cents from where it was.

By the rules of 40a:

1. **Radiation is named.** It holds 79 to 89 % of the decay in the fourteen fits that can be read,
   the most in each.
2. **It is enough by itself**: 3.50 s without it, far beyond the recorded 1.08 s. Half of it gives
   0.95 s.
3. **It is a price, not an excess.** With half the radiation the total rises in all sixteen fits,
   and the amplitude envelope rises the most, by 1.29 at the median.
4. **The model can do it, and the searches chose otherwise.** See the table of the reach.
5. So nothing in the model is proposed for a change. The radiation is computed from the size of
   the drum and is not fitted.

**The envelope does not object to the fundamental.** _Tried after the rules had been applied._
Half the radiation makes every mode ring longer. Slowing the (0,1) alone, by 6 /s or as much as each
head has to give, brings it to 1.01 s and costs the envelope nothing: its change is -0.20 to +0.13.
The total rises by 0.52, most of it glide and coverage. What matters more is what does not happen:
the partial decay term, whose subject this is, moves by 0.06 at most, and the spectrum improves by
at most 0.26. **The objective is nearly blind to the ring time of the fundamental.** It is one of
many partials in a trimmed mean. The mode a listener hears longest counts no more than any other.

**The reach of the model**, ring time in seconds at 239.0 Hz, the pitch of the first take. "–" has no
such pitch. This is a selection. The scan has eleven tensions from 470 to 5470 N/m and AIR in steps of
0.1, and `-reach` prints all of it. Left out to save room are AIR at 0.1, 0.3, 0.5 and 0.7, the
tension of 4280 N/m, and the four tensions below 1254 N/m, which have no such pitch from AIR 0.6 on.

| R.TUNE, N/m | DAMP | AIR 0 | 0.2  | 0.4  | 0.6  | 0.8  | 0.9  | 1.0      |
| ----------: | ---: | ----- | ---- | ---- | ---- | ---- | ---- | -------- |
|        1254 | 0.25 | 0.95  | 0.46 | –    | –    | 0.59 | 0.74 | **1.00** |
|        1603 | 0.25 | 0.95  | 0.47 | 0.47 | 0.55 | 0.74 | 0.93 | **1.29** |
|        2049 | 0.25 | 0.95  | 0.47 | 0.49 | 0.83 | 0.72 | 0.88 | **1.19** |
|        2620 | 0.25 | 0.95  | 0.47 | 0.50 | 0.58 | 0.66 | 0.77 | **0.97** |
|        3348 | 0.25 | 0.95  | 0.47 | 0.54 | 0.59 | 0.60 | 0.69 | **0.81** |
|        5470 | 0.25 | 0.95  | 0.47 | 0.58 | 0.53 | 0.56 | 0.60 | 0.65     |
|        1254 |    1 | 0.78  | 0.40 | –    | –    | 0.50 | 0.61 | **0.77** |
|        1603 |    1 | 0.78  | 0.40 | 0.41 | 0.48 | 0.61 | 0.73 | **0.94** |
|        2049 |    1 | 0.78  | 0.41 | 0.42 | 0.47 | 0.59 | 0.70 | **0.88** |
|        2620 |    1 | 0.78  | 0.41 | 0.42 | 0.46 | 0.55 | 0.63 | **0.75** |
|        3348 |    1 | 0.78  | 0.41 | 0.42 | 0.45 | 0.52 | 0.57 | 0.65     |
|        5470 |    1 | 0.78  | 0.41 | 0.42 | 0.44 | 0.48 | 0.51 | 0.54     |

With the cavity in place the mode rings long when both heads move the same way: what one pushes out
the other draws in, and little is radiated. That needs the full air spring between them and a
resonant head not much tighter than the batter. **AIR at 1 is the spring of the enclosed air**. It
is the best value on two published tuning series (Result 28), though neither confirms it. The
sixteen fits put it at 0.07 to 0.91, never at 1, and twelve of them have a resonant head above
2100 N/m.

**What follows.**

- **Hold AIR at 1 in the fits.** It is the computed value, a search has no business lowering it, and it
  makes the recorded ring time reachable. Whether the searches then find it, and what it does to the total, needs
  a new set of searches (`PLAN.md` N39).
- **A term for the ring time of the fundamental** would make the objective ask for it. That changes
  the objective again and needs a gate of its own, so it comes second.

**What it does not say.** That the fits would be better drums with a longer (0,1): in the finished
fits the total rises slightly, because everything else was fitted around the short one. The scan
holds the shipped losses, and values at AIR 0.4 to 0.6 jump where the second (0,1) comes within
50 cents of the first.

## Result 41 — the series fit with the full air spring

### 41a — the protocol

_Written 2027-01-02, before any of the searches counted here was started._

- **Searches.** The 24 of Result 39a again, under the same objective, `674d8bdd44c6`: eight on all
  sixteen takes and eight on each half, 2,244 candidates each, pitch held, velocities solved.
  One thing differs: AIR is held at 1, the computed spring of the enclosed air, and not searched.
- **Seeds 33 to 40**, which no study has used. With one dimension less, a seed would not start from
  the population it had before, so nothing is paired.
- **Command.** `scripts/study-withheld.sh <seed> <directory>` with `ARMS=anchored`,
  `FOLDS="all 1 2"`, `ITERATIONS=60` and `SET="AIR=1"`.

What will be concluded, decided in advance:

1. **The fit, and the score on withheld takes**, by rules 1 and 2 of Result 36a. The fits beat
   one recording if their pooled withheld score is below that of the single take.
2. **The (0,1) rings as recorded** if its median ring time over the eight joint fits is at least
   0.74 s, the recorded 1.08 s less the gate of the decay term. In Result 39 it was 0.56 s.
   If it does not, the objective is the suspect, by Result 40b, and the resonant tension of the
   fits is read against the reach given there.
3. **Holding AIR has a price** if the eight joint totals are higher than the eight of Result 39 by
   a two-sided rank-sum test at 5 %, and it pays if they are lower by the same test. In between,
   the seeds decide and nothing is said. Eight against eight finds only a large difference: the
   totals of Result 39 lie 4.7 apart.
4. **AIR at 1 is proposed for every later fit** if rule 2 holds and rule 3 finds no price. It stays
   a proposal. The knob of the product is not touched.
5. **No parameter of the fit is a measurement of the drum.** The range over the eight is reported,
   the resonant tension with it.

The withheld scores of single seeds are reported and decide nothing. The paper is not changed by
this; whether it should be is decided when the result is there.

### 41b — what came out

_Done 2027-01-02._ All twenty-four searches finished with 2,244 candidates each, from one build,
under `674d8bdd44c6` and with AIR at 1. "Off" counts takes. Bold is what rule 1 picks in each group.

| Seed | Joint, fitted | Off | Odd, fitted | Off | Even withheld | Off | Even, fitted | Off | Odd withheld | Off | Withheld, all sixteen |
| ---- | ------------: | --: | ----------: | --: | ------------: | --: | -----------: | --: | -----------: | --: | --------------------: |
| 33   |        17.120 |   0 |      11.221 |   0 |        12.531 |   0 |       11.480 |   0 |       12.413 |   0 |                12.472 |
| 34   |        14.844 |   2 |      11.237 |   0 |        12.653 |   0 |       13.632 |   0 |       14.581 |   0 |                13.617 |
| 35   |        11.992 |   0 |      11.417 |   2 |        12.603 |   1 |       12.481 |   0 |       12.592 |   0 |                12.598 |
| 36   |        12.429 |   0 |      11.977 |   0 |        13.075 |   0 |       11.265 |   0 |       11.584 |   0 |                12.330 |
| 37   |        11.651 |   0 |      12.032 |   0 |        13.105 |   0 |       11.814 |   0 |       12.341 |   0 |                12.723 |
| 38   |        15.990 |   7 |      13.160 |   0 |        14.255 |   0 |       12.284 |   0 |       12.168 |   0 |                13.211 |
| 39   |        15.109 |   0 |      15.054 |   3 |        16.496 |   4 |       15.977 |   0 |       15.953 |   0 |                16.225 |
| 40   |    **11.524** |   0 |  **10.789** |   0 |    **11.702** |   1 |   **10.920** |   0 |   **12.080** |   0 |                11.891 |

| The same sixteen withheld takes              |     Pooled |
| -------------------------------------------- | ---------: |
| The fits of rule 1 (seed 40 in both halves)  | **11.891** |
| The fits of Result 39                        |     12.841 |
| One fitted recording (v05 for even, v06 odd) |     13.350 |
| The closest fitted recording for each take   |      7.977 |
| The shipped drum at this tom's size          |     25.859 |

By the rules of 41a:

1. **The fit is the joint one of seed 40, total 11.524. On withheld takes the fits beat one
   recording**, 11.891 against 13.350, and now in both halves: 11.702 against 12.805 on the even
   takes and 12.080 against 13.895 on the odd ones.
2. **The (0,1) rings as recorded.** The median over the eight joint fits is 0.83 s, above the
   0.74 s asked for, and was 0.56 s. The range is 0.69 to 1.09 s against 1.08 s recorded, so most
   fits are still short, but within the gate of the decay term. Two lie just below 0.74 s, 0.73 and
   0.69 s.
3. **Holding AIR has no price that can be seen, and no gain either.** The median of the eight joint
   totals is 13.64 and was 14.65; by the rank-sum test p = 0.33. Within the eight the totals lie
   5.6 apart.
4. **AIR at 1 is proposed for every later fit**, because rule 2 holds and rule 3 finds no price.
5. **The parameters do not repeat**, so none is a measurement. The resonant tension runs from 1950
   to 4376 N/m, and from 724 to 5467 N/m in Result 39.

**The withheld takes say more than the joint totals.** _Seen after the rules had been applied._ Six of
the eight seeds, each taken through both halves, pool below one recording; in Result 39 none did. Their
median is 12.66 and was 16.65, by the same rank-sum test p = 0.002, and the fitted totals of the
halves are lower as well, p = 0.003 and 0.007. This is a reading picked from four after the fact,
the two halves of a seed are not independent searches, and the joint totals do not show it. So
it is a hint that searches with AIR held end well more often, and not a finding.

**What changed in the spectrum**, the error of the eight joint fits together, as in Result 37b:

| Band and window  | Result 39 | Result 41 |
| ---------------- | --------: | --------: |
| 252 Hz, the body |  -37.1 dB |  -28.3 dB |
| 252 Hz, the tail |  -36.0 dB |  -24.2 dB |
| 5 kHz, the body  |  +24.5 dB |  +24.6 dB |

`residual-bands` used to leave the noise of the recording out of this table, although the objective
adds it since Result 38. It is in here, for both studies. That moves the body by 0.6 dB at most and
the tail by more: without it, the tail at 252 Hz reads -34.8 and -18.5 dB.

The band of the (0,1) is closer and still far too low in the body. Everything from 4 kHz up is as much
too high as before. The (1,1) rings 1.69 to 2.09 s in all eight, against 2.48 s recorded.

**Radiation is a smaller part of the decay of the (0,1)**, 72 to 78 % in the seven fits that can be
read, where it was 79 to 89 %. Half of it raises the total in all eight again. The objective still
does not ask for the longer ring: AIR was held, and that is what moved it.

The chosen fit, term by term:

| Term               |          Fit | Over its gate |
| ------------------ | -----------: | ------------: |
| partial frequency  | 68.511 cents |          0.98 |
| partial level      |     7.193 dB |          1.03 |
| partial decay      |        0.688 |          1.25 |
| spectral envelope  |    10.563 dB |          3.52 |
| amplitude envelope |     2.797 dB |          1.86 |
| glide              | 25.035 cents |          0.83 |
| attack balance     |     0.413 dB |          0.46 |
| unmatched          |        0.202 |          0.81 |
| spurious           |        0.194 |          0.78 |

The tests of the residual, run again without a rule of their own, end as before. The best static filter,
free in every band, leaves 8.058 dB, 2.7 times the gate, and the best band limit, 2 kHz, 8.361 dB. By window the
residual is 5.142, 11.275, 16.707 and 9.128 dB, attack to tail; the tail was 15.757 dB. An added
loss on the batter (1,1) raises the total at every rate, by 2.32 at the smallest, and the zero row
reproduces the fit's total. The attack layer rings 1.01 s at the median, and a ring time of its own
would help three fits, by 0.20 to 0.55, and none of the four lowest.

The bank, with the range over the eight joint searches. DAMP reaches its lower stop once, and nothing
else reaches one.

| Parameter |      Fit |   Eight searches |
| --------- | -------: | ---------------: |
| B.TUNE    | 1547 N/m | 1388 to 1854 N/m |
| R.TUNE    | 2895 N/m | 1950 to 4376 N/m |
| DAMP      |     0.38 |     0.25 to 0.65 |
| HIT.R     |     0.39 |     0.29 to 0.58 |
| HIT.A     |     -82° |      -120 to 75° |
| HARD      |     0.77 |     0.31 to 0.91 |
| AIR       |  1, held |                  |
| NLIN      |     1.13 |     0.62 to 1.79 |
| MIC.R     |     0.45 |     0.32 to 0.79 |
| MIC.A     |      87° |      -86 to 144° |
| AXIS      |      -3° |       -61 to 35° |
| D.TILT    |     1.28 |     0.74 to 1.95 |
| ATK.L     |   0.0061 | 0.0011 to 0.0130 |
| ATK.T     |  3401 Hz |   995 to 3536 Hz |

Solved velocities repeat in all eight: the order of the sixteen correlates at +0.81 to +1.00 between
any two (median +0.94), and with the take order at +0.73 to +0.88.

**What follows.**

- **Hold AIR at 1 in later fits.** The product has it there already, as its default.
- **The next fault is the top.** From 4 kHz up every fit is 23 to 26 dB too loud in the body, in both
  studies, and neither the noise nor the air spring explains it.
- **The term for the ring time of the fundamental can wait.** The ring is within the gate without it.

**What it does not say.** That the lower total comes from AIR: the joint totals do not separate the
two studies, and the lowest of eight is partly luck. Nor that the fits sound better. Nobody has
listened to them.

## What this changes

1. ~~The adoption gates must be re-derived from measured reproducibility rather
   than from aspiration~~ — **done twice**, Result 1 and then Result 7 after the
   estimator repair invalidated it. RMS aggregation is now trimmed in the three
   partial terms, which is what fixed the frequency gate.
2. The one actionable model defect is the **distribution of damping across modes**
   — but ~~specifically the under-damped coupled (0,1) doublet~~ is wrong, and
   Result 8 replaces it. The (0,1) is the most heavily damped mode in the bank.
   What is missing is **pairwise** damping freedom across the whole retained band,
   measured at a median factor of 1.55 between members of a resolved pair, and it
   does not carry the cavity's in-phase/out-of-phase signature. Result 9 closes the
   remaining escape route: on synthesised pairs with identical damping the
   estimator reports 1.001, so the 1.55 is the instrument being modelled and not
   the instrument measuring it. Result 13 then rejects the only concrete product
   patch proposed for it: an added (1,1) loss makes the total worse from its first
   nonzero step. The limitation is real; a supported correction is not.
3. Six rounds of intervention against the spectral envelope were aimed at a number
   whose composition had never been decomposed. Decomposing a metric before
   optimising against it is cheap; not doing so cost this project months.
4. Two of this document's own conclusions have now been withdrawn on later
   evidence — "the partial terms were never gateable" (Result 7) and the (0,1)
   doublet as N3's defect (Result 8). Both were stated with more confidence than
   the measurement behind them supported. The pattern is worth naming, because
   this path's recurring failure is not measuring too little but concluding too
   much from what was measured.
5. **A number is a property of the estimator, the target and the window
   together.** Result 11 is the third demonstration in this file: the same code on
   two tunings of one drum gives decay exponents of 0.0 and −0.70, glide floors of
   280 ¢ and 2 ¢;
   and the same code on one tuning through two windows gives −0.52 and −0.70.
   Nothing here transfers by default, including the parts of it that read like
   statements about physics.
6. The subspace estimator is measurement equipment with a measured limit of its
   own (Result 11c): at this drum's fundamental its ring time moves by 9x across
   nominally identical strikes where the fast estimator's moves by 6 %. It cannot
   be used as the reference against which the fast one is corrected there.
7. **The objective is piecewise-constant at the scale its parameters live at**
   (Result 12), so no local analysis of a fitted bank is available: no Hessian, no
   eigenspectrum, no profile likelihood, no sloppy-model reading. Every statement
   about how well-determined a fit is has to come from re-running the search and
   comparing, which is what `cmd/compare-fits` exists for and why it is expensive.
   Result 6's confident "at least two exactly flat directions, by construction" is
   the third instance of the pattern point 4 names — one of the two was three
   dimensions, and the other was never a symmetry at all.
8. **The old residual result transfers qualitatively, not numerically** (Result
   14). On the current target the error grows 8.86 → 12.57 → 17.97 → 17.75 dB
   across the four windows. Removing the unresolved band reaches 11.70 dB and an
   arbitrary static per-band correction only 9.81 dB, both against a 3.5 dB gate.
   The residual is time-varying; neither missing high-band modes nor a static
   observation filter is its principal cause.
9. **Cavity loss is not identifiable from the current fit** (Result 15). Holding
   the fitted bank and velocities fixed while sweeping λ from 0 to 80 /s moves
   the total by only 0.106, against the 6.32 objective floor. The shallow minimum
   near 60 /s is not evidence for changing the default; N19 still needs a
   radiation-versus-internal damping measurement.
10. **A fit from one short restart is mostly its seed** (Result 18b). Two seeds
    differ by 2.5–2.8 points on withheld takes, more than any fitter change tried
    here, ~~and no fitted bank has yet predicted a withheld take as well as a single
    recording of the drum does (13.13)~~. The lowest of eight now does, by 0.51 (item 19).
11. **A total is partly the search, and a fitted parameter is not a measurement**
    (Result 19). Against the model's own renders the same search ends 4 to 5
    points above the right answer on average, and three seeds agree on the true
    value of one to two parameters in fourteen. Do not read a drum's tension,
    hardness or nonlinearity off a single fit, however low its total.
12. **A search that ends well behind the others has often settled on a wrong batter
    tension** (Results 20b and 21b). In the ten searches that did, the last fourteen
    iterations took off at most 1.8 points. Neither splitting the budget into short
    searches nor racing them cures it. Running several full searches and keeping the
    lowest total does help, and on six known drums that was also the best one on
    withheld takes.
13. **The model bends too little to be compared with the recorded glide** (Result
    23). Matched to the drum's pitch and decay, it reaches a median of 9 ¢ at the
    end of the `NLIN` knob where the hardest take bends by 45. Read no `NLIN` off a
    fit to these takes. ~~Whether the coefficient or the speed of a full strike is
    too small needs a measured stick speed.~~ It is mostly the strike: item 14.
14. **A full strike carries too little: 0.045 Ns, where real ones carry 0.114 to
    0.172** (Result 24). At 10 to 12 m/s half of the matched drums bend as far as
    the hardest take. The tension coefficient is the physical one for a 12" head
    and is not scaled with the head's area, so an 8" drum gets 2.25 times too
    little. Changing either is a labelled product decision (`PLAN.md` N22).
15. **Most of the defects were in the numbers, not in the kind of model** (Result 27).
    The damping, the air spring, the missing mass of the air, the strike and the limit on
    the bend were each fitted or chosen against a snare, a bass drum, a single head or a
    late window. The common cause is a figure taken over without its conditions: write
    down the drum, its heads, its mount and the window beside every number that is quoted.
16. **The shipped drum changed with Result 28.** Results 1 to 26 describe the drum that
    shipped until v0.2.0 wherever they say "the default" or "the model".
17. **Velocities are noise only when they are searched** (Result 36b). Solved for each bank, their
    order repeats between searches; their values do not. In Result 39b one of eight fits, the worst, has an order of its own.
18. **The tail of a recording is mostly noise, and the objective scored it** (Result 37b). It
    rewarded a render that imitates it. Since Result 38 the noise is added to the render first,
    and no total from before compares with one from after.
19. **On withheld takes the fits now beat one recording**, 12.841 against 13.350, by a rule
    written beforehand (Result 39b). It takes the lowest of eight searches in each half.
20. **Read a change in the total, not in the term it was made for.** A shorter attack layer helps
    the spectrum and costs elsewhere (Result 39b), which Result 37b did not look at.
21. **The fundamental rings half as long as recorded because the searches let it radiate**
    (Result 40b). Radiation is 85 % of its decay. The model reaches the recorded ring time with the
    full air spring, which no fit used, and the objective hardly notices the difference.
22. **With the air spring held at its computed value the fundamental rings as recorded**, 0.83 s
    at the median against 0.56 s, and the total does not pay for it (Result 41b). On withheld
    takes the fits beat one recording in both halves, 11.891 against 13.350.
