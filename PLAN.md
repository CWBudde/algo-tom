# algo-tom — the physical Tom backlog

This is the forward backlog for the model, its fitting objective and the tooling
that measures both. It came out of
[algo-drum's PLAN.md](https://github.com/cwbudde/algo-drum/blob/main/PLAN.md) on
2026-08-06, when the model was extracted into this repository, and it is kept
here rather than there because a backlog belongs beside the code it plans.

Items are numbered as they were — **P**n for the build phases, **N**n for the
objective work, **S**n for the sound-correction pass — and those numbers are
cited from code comments and from `docs/`, so they are stable identifiers rather
than an ordering. Paths were rewritten for this repository's layout
(`internal/physical/` → `physical/`); anything still naming `internal/drum`,
`web/src/` or `cmd/gen-voiceparams` means algo-drum and says so.

**Read [docs/physical-objective-validation.md](docs/physical-objective-validation.md)
before quoting any number below.** It is the evidence record, it carries the
results that have been superseded as well as the ones that stand, and several
items here were written before it existed.

---

## Physical drum synthesis path

A double-headed physical tom, selectable per Tom track, running beside the
procedural voices rather than replacing them. Modal banks per head, a lumped +
modal cavity between them, a Berger tension nonlinearity, a Rayleigh/Lommel
radiation weight and a stochastic attack layer above the modal ceiling.

**This section is the forward backlog.** The phases that built the model are
closed; what they established lives in `docs/physical-*.md`, and each phase below
points at the document that holds its evidence. Numbers are not repeated here —
if a figure appears in both places, the document is the one to trust.

Research record and primary sources:
[`docs/physical-model-research.md`](docs/physical-model-research.md).

### Where it stands

| Phase                                           | What it settled                                                                                                                                                                                                                                               | Record                                                                                                       |
| ----------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| **P0–P2** contracts, modal bank, loss/radiation | Parameter structs, quality tiers, allocation-free `Render`, Fourier–Bessel modes, exact state transitions, the frequency-dependent loss law and the radiation weight.                                                                                         | [`physical-calibration.md`](docs/physical-calibration.md)                                                    |
| **P3** resonant head + cavity                   | Passive rank-one pressure coupling, validated against an offline frequency-domain solve.                                                                                                                                                                      | [`physical-cavity.md`](docs/physical-cavity.md)                                                              |
| **P4** nonlinear hit behaviour                  | Bounded Berger potential, discrete-gradient passivity, anti-alias bound, measured glide.                                                                                                                                                                      | [`physical-nonlinearity.md`](docs/physical-nonlinearity.md)                                                  |
| **P5** product integration                      | Generated control bank, A/B against the procedural path, versioned persistence and share links.                                                                                                                                                               | [`physical-product-integration.md`](docs/physical-product-integration.md)                                    |
| **P6** real-instrument departures               | Deterministic degenerate splitting and a rotated tension axis. Shell/edge/vent corrections were **refused** for want of a measurement, and the acceptance gate written down.                                                                                  | [`physical-real-instrument-departures.md`](docs/physical-real-instrument-departures.md)                      |
| **P8** sound correction (S1–S10)                | The voice stopped sounding like a ringing sine: the `d₁k` loss term and constant Q, the damped (0,1), the fitted cavity split, the corrected radiated sum, the audible glide, the hybrid attack layer, and the retune that made tuning stop changing sustain. | [`physical-tom-review.md`](docs/physical-tom-review.md), [`physical-hybrid.md`](docs/physical-hybrid.md)     |
| **P9** model-structure gaps (M1–M7)             | Nonlinear mode-to-mode coupling (M1) and a modal cavity (M2) — the latter being **the first externally checkable prediction this model made and had come true**, a rigid-cylinder air mode confirmed against sound speed, radius, depth and head tension.     | [`physical-nonlinearity.md`](docs/physical-nonlinearity.md), [`physical-cavity.md`](docs/physical-cavity.md) |
| **P10** the objective itself                    | The instrument used to judge P8 and P9 **cannot resolve most of what it reports**. Gates re-derived from measured reproducibility; the reference replaced with a licensed one of known geometry.                                                              | [`physical-objective-validation.md`](docs/physical-objective-validation.md)                                  |

Two things from that history are worth restating because they constrain
everything after them:

- **Six rounds of intervention concluded "the model is the ceiling" from evidence
  that could not support it.** Every partial-based conclusion drawn before
  2026-08-01 is withdrawn rather than adjusted. Decomposing a metric before
  optimising against it is cheap; not doing so cost this project months.
- **Four separate defects were found in tests that passed _because_ of the defect
  they were meant to guard.** When a physical correction lands and a test fails,
  the test is the first suspect, not the last.

### Open work (P10)

**Corrected 2026-12-31, after a review against the literature (objective-validation
Result 27).** Much of what this file calls settled was not: the bend range N22 was
decided by is not about toms, the air spring was fitted to a misread snare, the ring
time of the fundamental is a snare's, and the air has no mass in this model. The work
that follows is N22 to N30 and needs no recording. N10 is closed, N14 and N19 are
narrower than they were. **N22 to N28, N31 and N32 are done** (Results
28, 29, 32 and 33), and so is N33. N29 is closed by a decision: the pitch term
stays optional, after two studies without a verdict (Results 34 and 35). N34 is done
(Result 36), and so are N35 to N39 (Results 37 to 41). N30
is open.

**As of 2026-12-30**, corrected the next day: N14 and N19 wait for a recording. N19's
630 Hz peak was mostly a stiffness choice in this repository's own model and is gone. The
tail window the archived fits were scored through was a fifth of its declared length
(objective-validation Result 16), so re-score them before comparing their totals.

What was done since 2026-12-29, all of it in the same document: withheld takes
(Result 18), fits to drums whose parameters are known (Result 19), and two ways of
spending the search budget, neither of which helps (Results 20 and 21). Running
several full searches and keeping the lowest total does. The tension nonlinearity
could not be calibrated from the committed takes: that was N21.

Reconciled 2026-08-06. The remaining work is measurement-bound: N10 needs
repeated hits at one dynamic, N14 needs the single-head/two-head capture, and
N19 needs a radiation-versus-internal cavity-loss measurement. The executable
and documentation work possible from the committed reference is closed below;
optional optimization ideas remain as history, not unchecked work.

**Read the recording-independent group's own history before adding to it.** Six
of its items were taken on 2026-08-02 and **five of the six turned out to be
about something other than what they said** — N8a's re-point moved the Δ columns
it was assumed to leave alone and by doing so revealed the document had been
understating its central claim by 5–6 dB; N9's premise that the walk is unblocked
was already stale and its cheap-looking option rests on the weaker of two
measurements that disagree by an order of magnitude; N11's prescribed test was
implied by one that already ships; and N12's zero-loss defect was the one door
into the hang that the product cannot open, while a single knob opens a 21.5 s
one; and N18 undercounted its own stale anchor by four, mis-stated the arithmetic
it was correcting, and had the wrong reason for the one defect it called
independent. Only N13 was what it claimed to be. The pattern is not carelessness in the
writing — it is that an item written from reading the code, without measuring,
records a hypothesis. **Measure the item before implementing it**, and expect the
measurement to re-scope it.

- [x] **N1: derive the adoption gates from measured reproducibility.** _Done
      2026-08-01._ Each gate is now the p90 of the objective's disagreement with
      itself over the sixteen velocities of the coincident reference pair, scored
      both ways round, and each weight is `1/gate` — a rule `AdoptionGates()` and
      `TestWeightsAreReciprocalGates` now make structural rather than aspirational.

      Three findings came out of it. The **spectral envelope was the only gate that
          was ever right** (measured floor 3.65 dB against a gate of 4). The **partial
          terms were never gateable** — nothing can beat 113 cents or a 1.26 log-ratio
          — so their gates are now honest and, as quality statements, useless. And
          **attack balance was the most reproducible term in the objective while
          carrying the smallest weight**, `1/6` against a 0.26 dB median; it is now
          `1/1.2`.

          The arithmetic that matters: at the old weights the objective's
          self-disagreement totalled **12.89** while the best fit ever recorded scored
          **10.38** — below its own noise floor. At the measured weights the floor is
          **4.32 median / 6.46 at p90** and no term contributes more than 0.79 at its
          median. **No total recorded before this change is comparable to any total
          after it.**

          Not done here, and left to N2 because it needs the repaired estimators: RMS
          aggregation is still used where the terms are outlier- rather than
          noise-dominated.

          **Superseded, and the numbers below are stale.** N2 found that the estimator
          these gates were measured through was silently collapsing three of the
          sixteen takes to a one-partial table, and re-measured them: five of the nine
          moved, all tighter. The reciprocal-gate rule and two of the three findings
          stand; "the partial terms were never gateable" is withdrawn, and the numbers
          are superseded by N2's. This item is left in place because N2's separation of
          the two causes is measured against it.

- [x] **N2: repair the partial and decay estimators.** _Done 2026-08-01._ Evidence
      and every number below:
      [`physical-objective-validation.md`](docs/physical-objective-validation.md)
      §Result 5 and §Result 7.

      Subband ESPRIT with a stabilisation sweep exists beside the fast estimator
          (`physical/match/esprit.go`, its dense complex linear algebra in
          `linalg.go`, exposed by `measure-tom -high-resolution`). It is measurement
          equipment — no fit calls it and `Distance` does not know it exists. The
          partial-by-partial comparison this item gated everything on was run across
          all sixteen velocities, and produced:

  - **A defect worse than either this item named, now fixed.** The decay fit was
    admitted on a sample count with no bound on the time it spans, so a 6.1 ms
    fragment on `v10` was fitted at −4034 dB/s and extrapolated back to a level of
    **+137 dB**, putting every genuine partial below the relative floor. Three of
    sixteen takes were reduced to one or two partials and the fundamental was
    reported as 2349.6 Hz. All sixteen now yield sixteen. The guard is that no
    fitted decay may be faster than the envelope filter's own fastest pole.
  - **The gates re-measured, by repository code.** `cmd/measure-objective` now runs
    the campaign through the real `match.Distance`, rather than the standalone
    reimplementation Result 1 relied on, and refuses a non-coincident pair instead
    of trusting the operator. Five of the nine gates moved, every one of them
    **tighter**: frequency 113 → 80 ¢, level 17.85 → 7 dB, decay 1.262 → 0.6,
    unmatched 0.880 → 0.3, spurious 0.346 → 0.3. The target got harder, as this
    item required.
  - **The two causes separated by measurement.** Re-running with the trimming
    disabled shows the estimator repair fixed level, decay, unmatched and
    spurious — those four were measuring the collapsed takes and nothing else —
    and the trimming fixed frequency, which the repair did not touch. Two
    defects, neither substituting for the other.
  - **RMS replaced by a trimmed RMS** in the three partial terms: the smallest
    80 % of squared errors, nothing discarded below five pairs. This is aimed at
    the estimator's tail, not at letting a model off — Unmatched, Spurious and
    SpectralEnvelope are untrimmed, so anything a candidate fails to produce or
    invents is still charged in full.
  - **The decay term's confidence weighting is gone rather than replaced.** R²
    does not discriminate (median |ΔT60| 40 % at R² ≥ 0.95, 55 % below). Its
    replacement candidate, `DecayRangeDB`, was implemented, measured on the same
    153 pairs, and does not discriminate either — it is not even monotone. An
    unmeasured confidence is worse than none, because it reads as a guard. The
    field is still reported; the term weights by nothing.
  - **Karjalainen et al. (2002) implemented** — `decayFloorFit`, the explicit
    exponential-plus-noise-floor model, Levenberg-Marquardt from the log-linear
    estimate over the whole window. It is exact where truncation reads **+930 %**
    long, on an ordinary configuration. On the licensed reference it changes
    nothing measurable: 53 of 108 pairings move closer to the subspace estimate,
    which is a coin flip. It is kept because it is right where the old one is
    wrong and removes a threshold whose correctness depended on the signal — not
    because it improved this reference, and it did not.
  - **ESTER is unusable here** — its criterion is not unimodal on this signal and
    its argmax picks order 1 for a band holding four partials. Implemented,
    reported, not used.

    Two predictions this item made were **refuted by the measurements it asked
    for**, and both are load-bearing for what comes next:

  - The ring-time disagreement between the two estimators (median +27 %, fast
    longer in 63 % of pairs) is **not an estimator defect**. Both recover a known
    answer to within 3 % in the exact close-neighbour configuration the drum
    imposes, and the Karjalainen model — the last remaining candidate repair —
    moved it by nothing. What remains is that the reference's partials are not
    single exponentials, which is a property of the drum. Three independent
    measurements now say so. **Do not spend another round trying to fix it in
    code.**
  - "The partial terms were never gateable" was true of the collapsed
    measurement and is **withdrawn**. 80 cents and 7 dB are wide, but they are
    thresholds a model can be held to.

    Left deliberately undone: **the merged pairs are not resolved in the fast
    estimator**, and `ASYM` was still being fitted against a target with the
    asymmetry averaged out (it no longer is — N15 pinned it). `MinSeparationHz` is not the whole of it — an FFT peak picker
    over an 800 ms Hann window cannot separate 4 Hz at 213 Hz whatever the guard
    is set to — so this is not a threshold change but a second estimator in the
    fit loop, at seconds per candidate against milliseconds. It was carried to
    **N15**, which closed it by pinning `ASYM`; the merging itself is still
    unfixed, and is now the only part of this that remains open.

- [x] **N3: fix the damping distribution — the one real model defect.**
      _Re-scoped 2026-08-01; the item as previously written named the wrong mode
      and prescribed a fix that cannot reach it._ Evidence:
      [`physical-objective-validation.md`](docs/physical-objective-validation.md)
      §Results 8, 9 and 13. _Closed on measurement 2026-08-06: the pairwise
      freedom is real but has no supported sign or mechanism, and the only
      specific correction proposed here makes the objective decisively worse._

      What was wrong with it. The instance — "a mode at 186 Hz with T60 1.81 s,
          the longest-ringing thing the model produces" — is the **batter head's
          (1,1)**, seen at the fitted config where DAMP and D.TILT scale the k¹ term
          down by ~2.6×. It is not a doublet member and not axisymmetric: every m > 0
          mode has a swept area of exactly zero, so it has no path to the cavity
          compliance at all, only to a transverse mode at 907 Hz. The prescribed fix,
          "damp the coupled (0,1) doublet specifically", therefore moves it by
          nothing — and the (0,1) is already the most heavily damped mode in the bank,
          its correction more than twice its structural rate.

          Nor is 186 Hz an accident of the fit. γ is monotone in k with exactly one
          exception, the (0,1) correction, so **the longest-ringing mode is forced to
          be the lowest-wavenumber mode the correction table does not name** — the
          (1,1), at every tuning and every value of DAMP and D.TILT, both of which
          scale the whole law. `TestTheLongestRingingModeIsTheLowestUncorrectedOne`
          pins this so the next round cannot re-derive it from scratch.

          **The sign-pattern check this item demanded has been run**, using the
          subspace estimator to resolve the pairs the fast one merges. Fourteen
          two-member pairs:

  - **The pairwise structure is real and large.** Within a resolved pair the ring
    times differ by a median factor of **1.55** (min 1.11, max 7.25) across a
    1–6 % frequency split, where any smooth γ(k) gives 1.00. No smooth loss law
    can express this. That half of the conjecture is confirmed, and it is the
    strongest single piece of evidence this path has for what the model lacks.
  - **The predicted sign is absent.** A cavity doublet's squeezing member is the
    upper branch and should always be the more damped one; the upper member
    decays faster in **6 of 13** pairs. On this evidence the alternation is not
    the in-phase/out-of-phase signature, so **do not implement squeezing/sliding
    damping as the fix** — that is what the check was for.
  - Bounding the conclusion: every resolved pair sits between 300 Hz and 2.7 kHz.
    No pair was resolved at the (0,1), so this is silent about the fundamental
    specifically. What it establishes is that the missing freedom spans the whole
    retained band rather than only m = 0, which is a **larger** gap than this item
    described and points away from the cavity as its cause.
  - **Re-measured on the low-pitch reference, 2026-08-01** (§Result 11d): 29 clean
    pairs, median ratio **1.39** (1.04–4.86), upper member faster in 18 of 29.
    Both halves survive the change of drum — the split is large, the sign is not
    there. Pairs are now resolved near the fundamental as well, but §Result 11c
    disqualifies the subspace estimator there, so they are excluded rather than
    read as the doublet appearing.

    So the threads are now:

  - ~~**Find what the pairwise splitting actually is.**~~ **Answered 2026-08-01;
    it is the drum.** Evidence: [`physical-objective-validation.md`](docs/physical-objective-validation.md)
    §Result 9. Pairs were synthesised at the frequencies and splits the resolved
    pairs actually had, with the upper member 0/3/6 dB down, and **both members
    given identical damping**: the estimator reports a mean ratio of **1.001**,
    worst 1.003, against the measured 1.55. Given a true 1.55 it returns
    1.549–1.551 across every cell, so it is not merely insensitive. Where the
    split is too narrow it **merges** rather than splitting — the conservative
    failure, and the one that keeps the control valid. Both directions are pinned
    by `TestEqualDampingIsNotSplitByTheEstimator` and
    `TestARealDampingSplitIsRecoveredAtItsMeasuredSize`.

    So the model is missing a real per-pair damping freedom. Real heads split
    degenerate pairs through thickness and tension inhomogeneity (Worland, JASA
    2010), which splits **frequency** — `ASYM` models that — but the measurement
    says the two members also **decay** differently, which `ASYM` does not touch.
    A per-pair damping split with no predicted sign is what the evidence supports,
    and it is now measurement-backed rather than conjectural. What remains open is
    the mechanism, not the phenomenon.

  - **The (1,1) is a separate problem** and the reachable lever for it is the
    shape of γ(k), not the cavity. Fitting a smooth power law to the reference's
    own T60s leaves 0.677 and the model already achieves 0.573, so a smooth law
    is not it either. A second correction-table entry is the cheap experiment and
    is honest only if it is labelled as fitted.

    **Re-aimed 2026-08-01, before that experiment was run.** Evidence:
    [`physical-objective-validation.md`](docs/physical-objective-validation.md)
    §Result 10, and **re-measured post-N17 as §Result 11a — use that one**. The
    committed reference's ring time was measured across all sixteen takes and it
    falls as **T60 ∝ f^-0.70** (f^-0.52 through the old truncating window), between
    the f^-1 the loss law is calibrated to and the f^0 a d0-dominant law gives.
    Anchored at 240 Hz, constant ζ predicts 102 ms at 2.6 kHz against a measured
    207 ms: the law is not wrong in kind, it is about twice too steep.
    The medium-pitch set that was the reference until this date gives an exponent
    near **zero** on the same measurement, so two tunings of one drum disagree
    and neither supports 1/f. That disagreement is a caution, not a result: do
    not re-calibrate a shipped law on one recording.

    So Result 8's structure — "the lowest uncorrected mode is forced to ring
    longest" — is a consequence of the law's **slope**, and the slope is already
    a product knob: `D.TILT` scales d₁ and d₂ and leaves d₀ alone, over a 0–3
    range whose zero is the flat law and whose 1 is the calibrated constant-Q
    one. An f^-0.70 target puts the answer between the ends rather than at
    either, which is what makes it useful: the fit should land `D.TILT` well
    below 1 and not at its stop, and a bank that pins it at 0 is reporting an
    artefact rather than this drum. A correction entry at the (1,1) would be
    patching one mode of a law whose slope is the thing the reference disagrees
    with. **Run the fit before the entry** — the first ever made against this
    reference — and read it for where `D.TILT` lands.

  - **N17 gated that fit and is now done** (2026-08-01): the windows are 2.0 s /
    1.60 s and a partial can no longer be credited with a ring time its window
    did not show. Its consequence is also discharged — `measure-objective` was
    re-run through the repaired estimator and the gates re-edited from it (see
    N17), so a total from this objective can now be read against a measured floor
    of **6.32 median / 8.25 p90** (first recorded as 6.54 / 7.86, from a run that predated the gate edit — the per-term p90s were current, the totals were not). Result 10's −0.52 has been re-measured too, and the guess was
    right in direction and larger than expected in size: **−0.70**, Result 11a.

    **Nothing further gates the fit.** N3's remaining content is: run
    `just fit-physical-series reference/tt08x08/lp/hd`, read where `D.TILT`
    lands, and only then decide about a correction entry.

    **First reading, from an interrupted joint fit (2026-08-01, 5 000 of ~12 400
    evaluations, total 39.882 → 15.835).** `D.TILT` landed at **0.892 and did not
    pin** — the predicted answer, between the stops. But two things beside it say
    the shape is still the problem, and they are worth having before the next
    round:

    - **`DAMP` pinned at its lower stop (0.25 of 0.25–4).** The search wants less
      loss than the shipped range offers. Whether the *range* is wrong is a
      product decision, not a fit result; `-loss-scale` exists to test it without
      moving the knob.
    **Second reading, from a deeper run of the same search (2026-08-02, 8 976
    evaluations, total 39.882 → 15.186; `fits/fit-tt08x08-lp-hd-series-deep.json`).**
    It agrees with the first on both of the things that matter and on nothing
    else. **`D.TILT` landed at 0.793 and again did not pin** — the predicted
    answer, between the stops, in two independent searches. **`DAMP` came back at
    normalized 0.0084, on its lower stop again**, which turns an accident into a
    result: the shipped range excludes the value this drum wants, and that is now
    a range question rather than a fit question. `AIR` landed at 0.237, i.e. the
    search wants *less* cavity coupling than the default 1 — worth noting beside
    N4, which wants more cavity *stiffness*, though the two are different fields
    and the reading is confounded. The fitted bank's slowest partial is 385.5 Hz
    at T60 1.82 s, against the reference's own 357 Hz component at 2.49 s — so
    the model is not failing to produce a long low partial, it is producing one at
    the wrong frequency.

    **What the two runs do not agree on is anything read off the per-take
    velocities** (ρ = +0.15 between them), which is why `cmd/compare-fits` exists
    and why nothing may be inferred from that vector.

    **Done through the committed tool, 2026-08-03**, and it reproduces the
    hand-parsed figure exactly: ρ = +0.150 between the runs, −0.053 and −0.065
    against the file index. `fits/fit-tt08x08-lp-hd-series.json` is the first
    run's report, `-inspect`-ed out of its checkpoint. Two defects had to be
    fixed to get there, and both were in the reading tools rather than in
    anything measured:

    - **`-inspect` could not read either of this repository's checkpoints.**
      `baselineDriftTolerance` was added for `-hessian` and gated on it alone,
      so the one reading a finished run is owed — turning a checkpoint into a
      report — was refused across the very drift the tolerance was measured from.
      `-inspect` mixes nothing, exactly as `-hessian` mixes nothing, so it now
      shares the tolerance and discloses the drift the same way. A resume still
      refuses on the last bit.
    - **`cmd/compare-fits` diagnosed that drift as an options difference**, in a
      warning that printed "39.882034 vs 39.882034" — two numbers equal at every
      digit it showed — and sent the reader looking for a flag nobody passed. It
      now separates a build drift from a different measurement and says which it
      has.

    The drift itself is real and is **not** the layout round's doing: measured
    three ways, `d0a9bb6` (before that round) and `HEAD` agree bit-for-bit in all
    nine baseline terms, and both differ from the deep report's stored baseline by
    the same relative 5.6e-12. It was left behind earlier, by one of the rounds
    that preceded it.

    - **The fitted bank's own decay law is far too flat: slope −0.21 against the
      reference's −0.70.** 0.84 s at 233 Hz against a measured 1.09 s, and 0.51 s
      at 2.6 kHz against a measured 0.21 s — too short at the fundamental and
      **two and a half times too long at the top**. So the model is not uniformly
      under-damped, and `-loss-scale` is the wrong lever: scaling every rate down
      would fix the fundamental and make the top end worse. The reachable lever is
      `D.TILT`, which the search left at 0.892 while `DAMP` sat on its stop —
      i.e. it chose to lengthen everything rather than to steepen. That is a
      statement about what the *whole* objective rewards, since spectrum, envelope
      and attack carried 9.7 of the 15.8 total and the three partial terms were
      already at their floors.

  - **The instrument for that experiment exists**, so it is not what the next
    round is spent on: `cmd/fit-physical -mode-correction m,n=perSecond` adds an
    entry to both heads' correction tables, replacing rather than appending — the
    configuration rejects two rates for one mode. It is deliberately shaped like
    `-loss-scale`: not a knob, recorded in the report, and part of the checkpoint
    fingerprint. It is the quieter of the two fingerprint hazards, because unlike
    `-search-blind` it does not change the width of a position vector — a resume
    across it would read every stored point correctly and score it against a
    different drum, and nothing in the report would look wrong. The rate given is
    the **effective** one, applied after DAMP and D.TILT, which do scale the
    table's own entries; a value measured this way has to be divided by that
    product before it could become a default.
  - **Before fitting any per-mode damping vector**, the standing rule still
    applies and has now been shown to earn its keep: check the structure first.
    It cost one afternoon and it refuted the mechanism this item was going to
    spend a round implementing.

    **The cheap `(1,1)` experiment is done, and rejects the correction.**
    `cmd/fit-physical -rescore-report` reconstructs the archived bank and all
    sixteen velocities, reloads and re-renders the references, and recomputes
    every feature. Its zero-rate control reproduces the deep fit at
    **15.186413**. Adding only 1 /s to `(1,1)` raises the total to **18.823**;
    2, 4, 8, 16 and 32 /s score 21.446, 23.140, 23.333, 23.525 and 23.820.
    The change is overwhelmingly the amplitude-envelope term, 3.81 → 9.12 dB
    at the smallest rate, while the other terms barely move. No full re-fit is
    earned by a perturbation whose first step has the wrong sign.

    That closes the actionable item without pretending the broader observation
    went away. The reference still demonstrates per-pair damping freedom. A
    structureless vector with no predicted sign remains fitted noise, so it is
    recorded as a model limitation rather than shipped as a correction table.

- [x] **N15: decide what to do about `ASYM` and the merged pairs.** _Split out of
      N2 and closed the same day, 2026-08-01._ The fast estimator merges 15–24 of ~160 matched partials
      into single peaks, recurring at 304, 351, 586–613 and 851 Hz, so `ASYM` is
      fitted against a target with the asymmetry averaged out of it. This is not a
      guard setting: an FFT peak picker over an 800 ms Hann window cannot separate
      4 Hz at 213 Hz at any value of `MinSeparationHz`.

      Three options, and the choice is a real one:

  - Put the subspace estimator in the fit loop. Correct, and costs seconds per
    candidate against milliseconds — a fit is ~90 000 evaluations.
  - Run it on the reference only. **Rejected as written**: reference and candidate
    would then be measured by different instruments, and the partial terms would
    be scoring the difference between two estimators as if it were the model's
    error. N2 measured that difference at a median 43 % on ring time.
  - Pin `ASYM` and stop fitting it. Cheapest, and honest — a parameter the
    objective cannot see should not be reported as fitted. It stays a user knob.

    **Unblocked 2026-08-01, and the answer is the third option.** N3's first
    thread resolved the way that decides this: the two members of a resolved
    pair differ in **damping** (a real 1.55, Result 9), and `ASYM` splits only
    **frequency**. So `ASYM` is not the parameter that would represent what was
    measured, and repairing the target it is fitted against would not make it
    the right one. Pin it, stop fitting it, keep it as a user knob — and record
    in the same change that the objective cannot see it, so that a later round
    does not re-add it to the search as an oversight.

    Putting the subspace estimator in the fit loop remains the correct fix for
    the merging itself, and remains unaffordable at seconds per candidate
    against ~90 000 evaluations. That is a separate question from `ASYM`, and it
    should not be reopened on `ASYM`'s account.

    **Implemented.** `cmd/fit-physical` now holds a named list of parameters the
    objective is measured to be blind to (`blindParameters`) out of the search,
    at their defaults; `ASYM` is its only member, and the list carries both
    measurements rather than the conclusion alone. A report marks such a
    parameter `blind` as well as `fixed`, so a reader can tell a value the
    caller pinned from one that carries no information about the reference.
    `-search-blind` puts them back for the deliberate experiment of re-testing
    the claim, and is part of the checkpoint fingerprint because it changes the
    width of the search space. Five tests pin it, including that the list has
    exactly one member — so a later addition has to be a deliberate edit with a
    measurement behind it.

- [x] **N17: re-size the analysis and decay windows for the new reference.**
      _Opened and closed 2026-08-01._ **Done:** `analysisSeconds` 1.2 → 2.0,
      `decayFitEndSeconds` 0.60 → 1.60, the `tail` spectral window 1.2 → 2.0 so it
      still ends where the analysis does, and `cmd/fit-physical -duration` now
      *defaults from* `match.DefaultOptions().AnalysisSeconds` and refuses a value
      below it, because the two being separate literals is how they drifted 0.4 s
      apart in the first place.

      The window end was measured rather than chosen. Re-extracting all sixteen
      takes at five window ends and matching partial-to-partial by frequency
      within 0.5 %, the median |log2 T60 ratio| below 1 kHz between successive
      ends is **18.9 % → 8.1 % → 4.1 % → 1.4 %** at 0.60, 0.90, 1.20, 1.60,
      1.90 s. 1.60 is where it converges; above 1 kHz it was settled at 1 %
      throughout, confirming this was a low-band problem specifically.

      Three things came out of it that were not in the item as written:

  - **The guard's criterion is the *fall*, not the duration.** "No fitted T60 may
    exceed the analysed span" — the rule this item asked for — is wrong, and
    measuring it is what showed that: twelve of this reference's partials
    legitimately ring longer than the 2.08 s file, and they are fine, because
    they fell 37 dB while the window was open. What shipped instead is
    `slowestSupportedT60`: a partial must fall at least 20 dB inside its fit
    window, so **T60 may not exceed three times the window**. 20 dB is ISO 3382's
    own floor — it defines T20 and T30 precisely because a 60 dB fall is rarely
    observed, and sanctions nothing shorter. The guard is *decisive* at the old
    window (max T60 10.39 s → 1.51 s, the ~358 Hz runaway gone) and *inert* at
    the new one (nothing rejected, output bit-identical to the pre-guard run) —
    which is the right shape: the guard states the standard, the window is what
    lets the reference meet it.
  - **A long window is not free, and the fix is per partial.** The refinement
    (`decayFloorFit`) was fitted over the whole window. Its model is one
    exponential plus a **stationary** floor, and past the point a partial has
    fallen below its own floor its band holds a neighbour's *decaying* skirt,
    which the model can only absorb by bending the first exponential towards it.
    Two partials 27.7 Hz apart, the lower ringing 0.21 s and the longer-lived
    upper one 0.64 s: at a 0.60 s window the lower reads T60 0.240 s at its true
    level; at 1.60 s it reads **0.443 s at −21.5 dB**. The level is the worse
    error — it is the fitted line extrapolated back to the strike. The refinement
    is now bounded per partial at twice the span the partial stood above its own
    floor: one span of decay to fit, one of floor to identify the floor, nothing
    beyond. Without this, widening the window would have been a net regression.
  - **It repaired half of a defect N2 documents, by accident.** The fast
    estimator's merged degenerate split was biased 5–6 % in ring time because it
    was fitted over a beating envelope; the beat's later lobes now fall outside
    the bound, and the bias is 1.2 %. The defect N2 is actually about is
    untouched — the pair is still merged and the 30 %-shorter member still lost
    entirely — so `TestFFTEstimatorMergesADegenerateSplit` records the change
    rather than celebrating it. An accurate ring time for the survivor makes it
    look more trustworthy than it is.

    Fixture fallout worth knowing, since it will recur the next time a window
    moves: a *noiseless* synthetic exponential is a degenerate input to a
    floor-fitting estimator — the floor parameter has nothing to identify it, so
    the fit degrades the further the window runs. Synthetic hits are now
    `testHitSeconds` long (derived from `AnalysisSeconds`, plus margin for the
    zero-phase filter's edge transient, which rings at *both* ends) and carry a
    `testNoiseFloorDB` = −120 dB floor relative to peak. Relative, not absolute,
    or `TestExtractIsGainInvariant` measures the fixture's noise instead of the
    extractor.

    **The gates are re-measured and re-edited, and doing it found the one defect
    the N17 work could not see.** `cmd/measure-objective` re-run on the sixteen
    lp/hd takes through the post-N17 estimator came back *worse than pre-N17 on
    every term that reads the partial table*: glide 2.3 ¢ → 286 ¢, level 6.76 →
    11.23 dB, unmatched 0.280 → 0.434, and partial decay 0.589 → 0.745 — the term
    the widening was for. Only spectral envelope and attack balance were
    unmoved, and they are exactly the two terms that do not read that table.

    The cause was the per-partial refinement bound, not the widening. The bound
    had no lower limit, so a fast partial got a refinement window two of its own
    spans wide — 105 points for a 26 ms partial — and the three-parameter fit
    could then trade a steep slope against a low floor for free. On v16's right
    channel a 2511.8 Hz component came back at T60 45 ms with an intercept of
    +31.4 dB against its own observed peak of −41.2 dB, became the loudest thing
    in the table, and pushed a sixteen-partial table down to two, both above
    2 kHz, on a drum whose fundamental is 240 Hz. Across the set, both channels
    named the ~240 Hz fundamental as loudest on 15 of 16 takes before N17 and on
    7 of 16 after it. `measureGlide` picks its partial off that table, which is
    the whole path from a decay-window bound to a 120× glide regression.

    `minimumRefinementSpanSeconds` = 0.8 s is the repair, and the constant's
    comment carries the sweep it was chosen from. Post-repair every term is at or
    better than pre-N17 except glide, which recovers to 23.4 ¢ and probably
    cannot return to 2.3 ¢ — that number belonged to a level table that no longer
    exists. Gates now: decay 0.6 → **0.55**, glide 10 → **30**, unmatched and
    spurious 0.3 → **0.25**; frequency 70, level 7, spectrum 3.5, envelope 1.5
    and attack 0.9 unchanged. The floor is **6.32 median / 8.25 p90** under those gates; the 6.54 / 7.86 recorded first came from a run made minutes before the edit and is withdrawn.
    _2026-12-29: spectrum 3.5 → **3.0** after the tail-window repair; the floor is
    now **6.23 / 8.16** (validation Result 16)._

    **The transferable lesson, and the reason this is written out at length:** an
    estimator change justified by a *stability* measurement must be checked
    against a *reproducibility* one before it ships. N17's window study measured
    how much a ring time moves when the window moves, and by that measure the
    bound was an improvement. The two-microphone floor measures something the
    stability study structurally cannot — whether the estimator says the same
    thing about the same event twice — and by that measure the bound was a
    regression large enough to break a different term entirely.

    **Next:** N16's Results 2–10 re-measured against these gates, then N3's fit.
    Results 5, 8 and 10 are now done — objective-validation Result 11.

<details><summary>The item as originally written</summary>

**N17's original open wording (historical):**
      _Opened 2026-08-01, when the reference became `tt08x08/lp/hd`._ Evidence:
      [`physical-objective-validation.md`](docs/physical-objective-validation.md)
      §Result 10. `match.Options` ships `analysisSeconds` 1.2 and
      `decayFitEndSeconds` 0.6. Those were sized against the medium-pitch set —
      1.25 s files whose fundamental rang for 0.28 s — and the set that replaced
      it is 2.08 s files whose fundamental rings for 0.686 s.

      Measured on the new reference, at the shipped window:

  - **70 of 256 partials (27.3 %) are assigned a ring time longer than the 0.6 s
    window they were fitted in**, and the estimate below 1 kHz moves by 19 % when
    the window is extended to 0.9 s and 26 % at 1.3 s — in the same direction,
    so this is the window failing to span the decay rather than noise. Above
    1 kHz it is settled at 1 %, so this is a low-band problem specifically, which
    is exactly the band N3 is about.
  - **11 partials (4.3 %) are assigned a ring time longer than the 2.08 s file**,
    up to 10.4 s, all of them the same ~358 Hz component across takes at R² 0.12–
    0.66. A ring time longer than the recording is not a measurement. N2's guard
    does not catch it: that one bounds a fit against the envelope filter's
    fastest pole, which is the opposite failure. **A second guard is wanted — no
    fitted T60 may exceed the analysed span** — and it should report rather than
    clamp, because a partial that cannot be measured is not the same thing as one
    that decays slowly.

    Three things follow, and the order matters:

  - The windows are not free parameters to be tuned until a number improves.
    Widening `analysisSeconds` toward the 2.08 s the files hold is bounded by
    what the *model* is rendered for (`-duration`, 1.2 s) — both sides must move
    together or the candidate is scored over a window it was never rendered
    across.
  - **Every measured gate is a property of the estimator, and these gates were
    measured through the current windows.** `cmd/measure-objective` has to be
    re-run on the new reference after any window change, exactly as N1 and N2
    each re-ran it. The lp/hd gates now in `DefaultWeights` were measured at the
    shipped windows and are correct for them and nothing else.
  - **N3's fit waits on this**, and Result 10's own slope carries the same
    caveat: truncation shortens long decays, so the true exponent is if anything
    steeper than −0.52.

</details>

- [x] **N4: recompute the cavity stiffness against a known-geometry drum.**
      `Cavity.StiffnessScale` ships at 0.083, a factor of twelve below its physical
      ceiling of 1 — and there is **no factor of twelve to explain**: all four
      candidate mechanisms are eliminated in
      [`physical-cavity.md`](docs/physical-cavity.md), and 0.083 was fitted to a
      doublet ratio of 1.16 **measured on a snare**, which is a leakier enclosure
      than a tom. The ceiling was right and the target was wrong.

      The licensed 8" × 8" reference unblocks this: known geometry, stated head
          gauges, so the split is computable rather than fitted. Four costs are known
          and none is small — the parameter **saturates rather than lands** (s = 1 gives
          1.841 exact / 1.830 rendered, re-measured 2026-08-01, still 2.7 % below Bork &
          Meyer's 1.891, so shipping it ships a pinned parameter); the **interleaving
          constraint is unmet and is the stronger one**; the **glide gets diluted**, so
          retarget it and the Berger coefficients together or neither; and M2's
          confirmation is a weak-coupling result that degrades as s rises. **Retarget
          all the way or not at all** — the intermediate values are the worst, and three
          tests encode the snare target and must be re-quoted with it.

      **Closed without retargeting, 2026-08-06.** The known geometry is enough to
      show that the candidate lands on the physical ceiling while still missing
      the stronger interleaving constraint; it is not enough to choose a valid
      intermediate value. The joint fit independently asks for less effective
      air coupling, not more. The shipped 0.083 remains explicitly historical
      rather than newly validated, and N14 is the capture that can reopen this
      as a measured calibration instead of a saturated extrapolation.

- [x] **N5: refit jointly across all sixteen velocities.** `tt08x08/lp/hd`, mono —
      safe here because the pair is coincident. Pin what is now known (diameter,
      depth, both surface densities from the stated Remo gauges) and fit the rest
      against the whole velocity curve rather than one hit.

      **Completed and read twice.** The first joint run reached 15.835 after
      5,002 evaluations; the independent deeper run reached **15.186 after
      8,976**, and `cmd/compare-fits` records what agrees and what does not.
      `D.TILT` lands inside its range in both, `DAMP` presses the lower stop in
      both, and the fitted velocity vectors agree only at ρ = +0.15. The fit is
      evidence about this target and the parameter range, not a preset to ship.

      **Partly reinstated 2026-12-29.** The next paragraph read the glide's sign
      backwards and missed its trend. Measured directly, pitch falls by 13 ¢ on
      the softest take to 45 ¢ on the hardest, near-monotone in file order
      (objective-validation Result 17). The shipped glide term still sees too
      little of that curve to identify `BERGER` inside a joint fit, so the last
      sentence below stands; the calibration against the curve itself is N21.

      **The Berger justification below is withdrawn for this set, 2026-08-01.**
      Objective-validation Result 11e: on `lp/hd` the glide is +18 ¢ median, all
      sixteen takes positive, three unmeasurable, fifteen of sixteen at or below
      the 40 ¢ readability threshold, and with no trend against velocity. The
      curve quoted below is `mp/hd`'s. What is left of the case for a joint fit is
      the narrower one — one bank against sixteen takes so that contact stiffness
      and nonlinearity cannot trade against a single assumed strike, and sixteen
      independent measurements of the file-order claim — which is worth having but
      is not an identification signal for `BERGER`. Do not read whatever `BERGER`
      lands on as a measurement of tension nonlinearity.

      This is what finally constrains the Berger nonlinearity, including
          `CoefficientNPerM` — which ships at the same coefficient the uniform channel
          already carries, so it is not a new free parameter but not a fitted one
          either. The measured glide rises monotonically with strike velocity (−130 ¢ at
          v04, −174 at v08, −353 at v12), which is the cleanest identification signal on
          the path. Expect little from the mode-coupling term itself: its measured reach
          into the target band is ~2 dB and already at its useful maximum.

          This also closes P6's one unmet clause — a documented preset fitted *with
          provenance*, which was impossible while the recording had none.

          Practical constraint: the analysis window is 1.2 s and the MP files are
          1.25 s; the higher tunings are shorter and need the tail window shortened
          before they can be used. Superseded for the current reference by N17,
          which sizes both windows against the 2.08 s low-pitch files.

      **The joint fit exists as of 2026-08-01; what remains of this item is
      running it and reading the result.** `cmd/fit-physical -reference` is
      repeatable, and every take given is scored by one shared parameter bank.
      The search space grows by one dimension per take — `len(free) + N`, one
      strike velocity each — the objective is the **mean** of the per-take
      distances, and the report carries a `takes[]` entry per file with that
      take's velocity, terms and features beside the one bank they were all
      fitted from. `just fit-physical-series <directory>` is the recipe; it reads
      the geometry off the path exactly as `fit-physical` does and names the
      output after the series. One model serves every take inside an evaluation
      — `Reset` between strikes rather than a fresh `NewDoubleHead`, which is
      bit-exact against a fresh one and has to be, since the checkpoint
      fingerprint carries the baseline cost. Cost: sixteen renders and sixteen
      extractions per candidate, so roughly sixteen times a single-file run.

      The aggregate is the plain mean, deliberately. A trimmed or median
      aggregate across takes would discard whichever hits the model fits worst,
      which is exactly the evidence this item exists to use; the trimming that
      *is* justified happens one level down inside `Distance`, over partials,
      on a measured argument. `TestJointAggregateIsTheMeanOfTheTakes` pins it.

      **The velocity labelling is measured, not assumed** — added because the
      order may be wrong. The takes are named v01…v16 in what the pack calls
      increasing strike order and were played by hand, so that ordering is a
      claim rather than data. Nothing in the fit reads it: each take carries its
      own free velocity, no take is constrained to be struck harder than the one
      before it, and the takes never see each other.
      `TestJointCostIgnoresTheOrderTheTakesWereGivenIn` pins that as a bit-exact
      invariance under reversing the list. The fitted velocities are therefore an
      *independent* read on the labelling, and the summary prints them against
      the file order and counts the steps where the two disagree. It reports a
      count and does not re-order anything: a genuinely non-monotone series and a
      mislabelled one are indistinguishable from here, and renaming files to
      improve a number is the opposite of a measurement.

      **The numbers below are stated against the file order and inherit its
      uncertainty.** The +0.64 dB/step attack-balance trend and the soft-half /
      hard-half glide split both bin the takes by index. That the trend is
      R² = 0.78 rather than 0.98 is consistent with a labelling that is roughly
      but not exactly right. The first joint fit's velocities are what settles
      it, and re-deriving both against the fitted order — rather than the file
      order — is part of reading its result.

      **Geometry is pinned as of 2026-08-01, and no longer part of this item.**
      `cmd/fit-physical` gained `-set`, which freezes a parameter at a value in its
      own unit rather than at a normalized position — `drum.ParamSpec.Unmap` is the
      inverse of the curve `Map` applies, so the caller states 0.2032 m and the
      model receives 0.2032 m. `just fit-physical` reads `<diameter>x<depth>` off
      the reference path and passes both, so pointing it at another pack moves the
      geometry with it and a recording outside `reference/<WxH>/` leaves them free
      and says so. This matters more than it sounds: `SIZE` and `DEPTH` default to
      0.3048 m and 0.20 m, so every fit against this 8" × 8" reference up to now
      was free to answer it with a 12" head on a 20 cm shell — and did, without
      anything in the report marking it as odd. Two of eighteen parameters are now
      constants the recording cannot argue with.

      **"The head gauges are still fitted" was wrong, and correcting it re-scopes
      the remaining half of this paragraph, 2026-08-03.** They are not fitted and
      never were: the search has eighteen parameters and not one of them is a
      surface density. Both are plain constants — `config.go:504` and `:553`,
      0.35 and 0.25 kg/m², round numbers with no derivation recorded beside them.
      So this is not a pinning that narrows the search, because nothing here is
      loose. It is an edit to two shipped defaults, which moves both render digests
      and `testdata/physical-reference-v2.json`. Another item written from reading
      the code rather than measuring it; the tally in this section's preamble
      stands at one more.

      What the stated gauges give, at 1390 kg/m² for biaxially-oriented PET and
      before any allowance for the Ambassador's coating, which
      [`reference/CREDITS.md`](reference/CREDITS.md) already says is unaccounted
      for: **batter 10 mil → 0.3531** against the shipped 0.35, **resonant 7.5 mil
      → 0.2648** against the shipped 0.25. A part in a hundred and six in a
      hundred.

      **And the frequencies cannot see either of them.** `modes.go:289` has
      ω² = (T/σ)k² + (B/σ)k⁴, so σ enters the low modes only as T/σ — and T is
      `B.TUNE`/`R.TUNE`, free over a range wide enough to divide any 6 % out
      exactly. The −7.5 and −49.8 cents the two corrections are worth at fixed
      tension are therefore not a prediction of anything; the fit absorbs them and
      reports a different tension. The degeneracy breaks only where the bending
      term matters, which at the shipped B is above about j ≈ 11, the upper part
      of the bank.

      So what the gauges actually constrain is the **modal mass** (`modes.go:315`,
      ∝ σ), i.e. how hard a given strike drives the head — which is the level and
      attack-balance side of the objective, and those are two of the three worst
      terms in both series fits (level ×1.61 and ×1.79, attack ×2.90 and ×2.31).
      That is a better argument for making the edit than "the gauges are known"
      was, and it is still an argument for spending the digest-and-fixture cost
      **once**, together with anything else that needs it, rather than twice.

      **What the sixteen takes determine, measured 2026-08-01** — with the base
      rule repaired (see below), on `tt08x08/lp/hd`, `cmd/measure-tom -channel
      mono`:

  - **Batter tuning is nailed.** f0 = **239.66 Hz, total spread 11.6 cents across
    all sixteen hits**. With the diameter now pinned, that is a direct read on
    `B.TUNE` and should be seeded or pinned rather than searched — a search that
    lands 50 cents off is landing outside the instrument's own repeatability.
  - **The contact model has a clean velocity signature.** Attack balance runs
    −11.6 dB at v01 to −4.1 dB at v16, **+0.64 dB per step at R² = 0.78**, a 10 dB
    swing. That is the observable for `HARD`, `ATK.L`, `ATK.T` and the strike
    velocity map, and it is monotone enough to fit against directly. It is also
    the term whose reproducibility floor is tightest (0.81 dB p90), so the swing
    is twelve times the noise.
  - **The Berger nonlinearity is visible in the glide series.** Per-hit glide runs
    a median **13.7 ¢ over the soft half against 37.3 ¢ over the hard half**, a
    factor of 2.7. This is the identification signal the item is built on, and it
    survives on this reference where the previous one could not measure glide at
    all. Three of sixteen takes still return no reading.
  - **The higher mode ratios do not survive the take-to-take comparison.** Only
    three components appear in twelve or more of the sixteen takes: f/f0 1.000,
    1.068 and 1.495. The fast estimator retains a different set of partials on
    each hit, so there is no stable ratio table to pin `R.TUNE` or the cavity
    coupling against — the fundamental is the only frequency the series agrees
    on. Repairing that is N17 and N2, and it is the blocker on pre-deriving
    anything beyond `B.TUNE` from frequencies.

      **A measurement defect found and fixed on the way.** `cmd/measure-tom`
      defaulted `-base-window-db` to 30 while `match` picks the fundamental for its
      own glide term at 20, with a written argument for 20 that this violated. At
      30, `v04` and `v05` handed the note to peaks 24.6 and 26.0 dB down — 199.5
      and 159.7 Hz against the 239 Hz the other fourteen agree on — and every
      base-keyed quantity followed. The repeatability summary read **SD 182 cents,
      spread 709** for a drum stable to **SD 2.9 cents**. Two misidentifications,
      reported as a property of the instrument. The default is now 20 and the two
      tools ask the same question the same way; anything quoting the old spread
      figure is quoting an artefact.

- [x] **N6: measure identifiability before trusting any fitted bank.** _Done
      2026-08-02 — and the answer is a refusal, which is the result rather than a
      failure to obtain one._ `-hessian <scope>` / `-hessian-o <path>` on
      `cmd/fit-physical` (`identify.go` for the mode, `hessian.go` for the
      numerics — one file would have been 1768 lines against the 1500-line
      `revive` limit). Scope takes parameter labels, `block` (the 5×5), `free`
      (14) or `all` (30), and reuses `-inspect`'s flags, bank, takes, evaluator
      and reconstructed `Fingerprint` exactly.

      **The objective is not twice-differentiable at the resolution its
      parameters live at, so there is no Hessian to take.** All five components
      of the {HIT.A, MIC.A, AXIS, HIT.R, MIC.R} block report `unavailable`
      against `fits/fit-tt08x08-lp-hd-series-deep.checkpoint` (total 15.186413),
      reproduced bit-identically across three runs:

      | | 1e-4 | 3e-4 | 1e-3 | 3e-3 | 1e-2 | 3e-2 |
      | --- | --- | --- | --- | --- | --- | --- |
      | HIT.A | 4.881e+06 | 5.430e+05 | 1.355e+05 | 5.692e+04 | 1.050e+04 | 1197 |
      | MIC.A | 3.184e+06 | 9.401e+05 | 2.267e+05 | 2.619e+04 | 4949 | 1295 |
      | AXIS | 1.697e+06 | 5.858e+05 | 2.168e+05 | 2.927e+04 | 6427 | 1205 |
      | HIT.R | 2695 | 1013 | 2.142e+04 | 1.174e+04 | 2729 | 819.3 |
      | MIC.R | −75.29 | 3.538e+05 | 8.100e+04 | 1.306e+04 | 2996 | 874.1 |

      No consecutive pair agrees within a factor of 2.4, so this is not the 33 %
      plateau threshold being strict — nothing below ~60 % would admit a plateau.
      The diagnostic is `value × h²`, which runs 0.049 → 1.08 while `h²` moves by
      10⁵: for curvature the numerator would scale as `h²`, and it does not. The
      second difference is measuring **finite jumps in the cost** — a partial
      entering or leaving the matched set — at every scale down to 1e-4 of a
      normalized parameter. `hessian`, `eigenvalues` and `eigenvectors` are
      `null` in the artifact and `reducedDimension` is 0. **Any sloppy-spectrum
      claim taken from a Hessian of this objective would be an artefact of `h`**,
      which retires the Gutenkunst framing this item opened with.

      **Both predictions were still answered, by directional second differences
      that never touch a matrix** — a direction needs one stencil, not a matrix:

      | | 1e-4 | 3e-4 | 1e-3 | 3e-3 | 1e-2 | 3e-2 |
      | --- | --- | --- | --- | --- | --- | --- |
      | ROT | −2.799e-3 | 9.542e-4 | 4.059e-05 | −5.802e-06 | 7.458e-07 | 1.871e-09 |
      | ROT.PIN | 1.698e+06 | 1.228e+06 | 2.065e+05 | 5.129e+04 | 8582 | 1333 |
      | R.SWAP | 2224 | 3.521e+05 | 1.021e+05 | 1.756e+04 | 3729 | 564.2 |
      | R.BOTH | 1910 | 3.520e+05 | 1.018e+05 | 1.755e+04 | 3899 | 917 |

      - **The angle correction is borne out decisively.** (1,1,2)/√6 is flat to
        6.07e8–7.13e11 below the AXIS-pinned control at *every* step; the
        numerator is ~1e-11 on a cost of 15.186413, i.e. pure rounding. Both
        halves of the discriminating test hold — exactly flat with AXIS free,
        soft with AXIS pinned. Testing against (1,1,1) would have reported a
        self-inflicted failure, exactly as this item warned.
      - **The radius correction is half borne out and half not measurable.**
        R.SWAP stands 7.95e5–3.02e11 above the floor, so it is definitively **not
        flat** — the correction's claim. But R.SWAP and R.BOTH agree to three
        significant figures at three of six steps (3.521e5/3.520e5,
        1.021e5/1.018e5, 1.756e4/1.755e4): both rows are the same staircase, and
        nothing here shows the exchange direction is *softer* than its partner.
        The verdict string says so rather than claiming the soft half.
      - **"Overlap of the smallest eigenvector with (1,1,2)/√6" is not a usable
        test**, and was this item's own proposed check. Unavailable here; on the
        synthetic probe where a Hessian *can* be assembled it returns 0.13 with
        dᵀHd = 1671, because each coordinate stencil carries its own jumps and
        nine of them do not cancel. The direct stencil gives 8.6e-7 there and
        1.9e-9 at the real optimum. Verdicts use the direct measurement.

      **A fourth silent-garbage route, sharper than the three below.**
      `drum.ParamSpec.Map` returns `Shipped` verbatim within half a persistence
      byte of `Default` — a ±0.196 % detent. A parameter sitting on its default
      gives a **bit-identical** cost over any step below ~2e-3 (measured
      identical at 1e-5, 1e-4, 3e-4, 1e-3; first movement at 2e-3). A plateau
      detector treating a run of zeros as agreement picks a step inside the
      detent and reports a flat spectrum for everything — the most confident
      wrong answer available. `agree` now refuses exact zeros.

      **Two corrections to this item's own numbers.** A joint evaluation
      measures **11.75 s** (109 evaluations in 1281 s), not ~2.1 s: the 5×5 took
      21 minutes, not "under two minutes", and 14×14 / 30×30 become ~77 min and
      ~5.9 h rather than 14 min and 63 min. Neither was run, and on this evidence
      neither would yield a differentiable spectrum. And `-inspect`'s path could
      not be reused as-is: `loadStore` refuses the deep checkpoint because
      `b276eb8`'s `powerDecibels` refactor moved the baseline from
      39.882034409395786 to 39.882034409620715 (relative 5.64e-12,
      deterministic). `-hessian` alone tolerates drift below 1e-9 relative — it
      re-measures everything at a stored *position* and mixes nothing, unlike a
      resume — and records a `baselineDrift` block. **Side effect worth its own
      line: that checkpoint can no longer be resumed by any build.**

      Profile likelihood does not follow from here. It was the successor item on
      the assumption that a spectrum would separate structural from practical
      non-identifiability; with no differentiable spectrum, the open question is
      instead whether the objective's staircase can be smoothed at all → **N20**.

      _Original item, kept because its corrections are what made the measurement
      checkable:_ The
      converged fits show the textbook sloppy-model signature (Gutenkunst et al.,
      PLoS Comput. Biol. 3(10):e189, 2007) and there is no Jacobian, Hessian or
      Fisher-information code in the repository. A central-difference Hessian at the
      optimum is ~600 evaluations against the 88 584 a fit already spends; its
      eigenspectrum says how many parameter combinations the data constrains. Follow
      with profile likelihood (Raue et al., Bioinformatics 25(15), 2009) to separate
      structurally from practically non-identifiable.

      **One flat direction is provable without running anything**: each mode's
          observed amplitude goes as Φ(r_strike)·Φ(r_mic), symmetric under exchange, and
          for axisymmetric modes the angles enter only as a difference. So (HIT.R,
          MIC.R) is identifiable at best up to a swap and (HIT.A, MIC.A) only through
          Δθ — four parameters carrying at least two exactly flat directions, by
          construction.

      **Both halves of that paragraph are wrong against the code, checked
      2026-08-02, and correcting them is what makes the measurement checkable.**

  - **The angle symmetry is three-dimensional, not two.** Every angle in the
    model enters through exactly two expressions, `Strike.AngleRad −
    PrincipalAxisAngleRad` and `Pickup.AngleRad − PrincipalAxisAngleRad` (three
    sites in `modes.go`, and no others). `AXIS` is a **free** fit parameter, so
    rotating HIT.A, MIC.A and AXIS together leaves the render invariant to
    rounding — an exact symmetry of the shipped model at the shipped `ASYM`.
    In normalized coordinates the direction is **(1,1,2)/√6**, not (1,1,1),
    because AXIS spans ±90° against the other two's ±180°; a tool that tests
    against (1,1,1) will report a failed prediction that is its own. With AXIS
    *pinned* the common rotation is broken by the 0.4 % split, weakly — which
    gives a two-condition discriminating test: exactly flat with AXIS free, soft
    with AXIS pinned. A tool reporting zero in both is broken.
  - **The (HIT.R, MIC.R) swap is not an exact symmetry.** The Φ(r_s)·Φ(r_m)
    argument is about an idealised amplitude and this model departs from it: the
    strike side carries a contact footprint the pickup side has not, and the
    pickup side carries azimuthal directivity, a radiating moment, a distance
    gain and a near-field term the strike side has not. The swap predicts a
    **degenerate pair of minima** — a discrete symmetry, which produces no zero
    eigenvalue even when exact — and, through the near-product structure, a
    **soft** direction. Expect a small eigenvalue, not a flat one, and do not let
    the tool claim otherwise.
  - **"~600 evaluations" matches no scope here.** A central-difference Hessian
    over `D` parameters is `2D² + 1`. At the measured ~2.1 s per joint
    evaluation: the full space (14 free + 16 velocities, `D = 30`) is **1 801
    evaluations, ~63 min serial**; the free-parameter block alone (`D = 14`) is
    **393, ~14 min**; the {HIT.A, MIC.A, AXIS, HIT.R, MIC.R} block is **51,
    under two minutes**. That last one is the smallest defensible measurement and
    the only one whose answer is known in advance, so it is where this starts.
  - **Three ways this silently produces garbage**, all of which the tool has to
    refuse rather than repair: `cost` returns `+Inf` for a rejected
    configuration, so a stencil point can be undefined — mark it and drop that
    row and column, never substitute; `apply` clamps to [0,1], so a component at
    a bound has a one-sided stencil masquerading as two-sided, and `DAMP` sits on
    its stop in **both** recorded fits, so this is live; and the step size must be
    swept for a plateau and reported, because the objective is deterministic but
    *piecewise* — bin quantization, peak picking, partial matching and
    `slowestSupportedT60` admissibility all step, and no averaging removes that.

- [x] **N7: rewrite the paper against the new reference.** _Completed
      2026-08-06._ `docs/paper/` used to describe a fit to a recording of unknown
      provenance under an objective now known not to resolve most of what it
      reports. Do **not** patch numbers into it. The rewrite must:
  - remove every result derived from the old recording rather than annotating it,
    including the figures drawn from those runs;
  - state the reference's licence and provenance, which it can now do;
  - report the reproducibility measurement as a **first-class result** — it is the
    strongest methodological finding on the path and belongs in the method chapter,
    not a footnote;
  - carry the recorded negative results, which are worth more than the fits they
    replace;
  - re-derive `<comb-eq>` and the channel table against a coincident pair, where
    the comb argument no longer applies.

    N2 and N5 supplied those prerequisites. The paper is now a shorter current
    evidence record: the CC BY reference and coincident-channel derivation,
    measured gates and floor, the 16-take fit, Results 13–14, the staircase
    refusal, and the negative results. All fit-derived figures and results from
    the deleted recording were removed rather than annotated. The Typst source
    and generated PDF compile under Typst 0.15.

- [x] **N8: retire `reference/tom.wav`.** _Done 2026-08-01 — the file is deleted.
      Not done the way this item asked, and the difference matters._ Unknown
      provenance, unlicensed, 44.1 kHz, spaced pair; it could not be committed and
      no test ever depended on it, so the build, `just test` and `just ci` were
      unaffected by its removal. Every fit and render measured against it —
      `fits/` and `renders/` in full, 24 reports with their checkpoints, logs and
      audio — was deleted with it, as was the stale committed `paper-figures`
      binary. Every remaining mention in code, docs and the justfile now reads as
      a dated historical note rather than as a live path.

      This item wanted the deletion to land in the same change that re-derived
      what depended on it. It did not, so those things are **orphaned now** and
      are tracked where the re-derivation lives:

  - `testdata/physical-fit-tom.json` and the **Measured tom** preset in
    `web/src/algo/physicalTomPresets.ts` (**in algo-drum**) — a bank fitted to a recording nobody
    can obtain, that missed all three adoption gates even when it was current →
    N5;
  - the figures and totals in `docs/paper/` → N7;
  - `contactReferenceHz` = 118 Hz, this recording's fundamental rather than the
    model's 150.08 Hz, still normalising every dB figure in
    [`physical-contact.md`](docs/physical-contact.md) →
    **N8a** below.

- [x] **N8a: re-point `contactReferenceHz` at the model's own fundamental.**
      _Done 2026-08-02._ It is no longer a constant: `contactReferenceHz` is now
      a function of the configuration under test, reading the retained (0,1) out
      of `generateHeadModes` — through the same selection path the renderer
      walks, so a bank that stops containing the (0,1) fails loudly instead of
      being normalised by a frequency it does not carry. 150.10 Hz on the
      default. Every table in [`physical-contact.md`](docs/physical-contact.md)
      and the derived figures in
      [`physical-nonlinearity.md`](docs/physical-nonlinearity.md) were re-derived
      by running the test and reading its own log, never by adding an offset.

      Three things came out of it that the item did not anticipate:

  - **The document was understating its own central claim by 5–6 dB.** Every Δ
    rose by a flat **5.4 dB coupled / 5.6 dB uncoupled** — 800 Hz goes +7.9 →
    **+13.3**, 1.5 kHz +15.5 → **+20.8**, 2.5 kHz +22.9 → **+28.3**. The old
    comment's prediction of 13.2 was right to 0.1 dB. The reason the Δ moves at
    all is that prescribed and Hertzian are *separate renders* each normalised
    by its own bin, so the normaliser never cancelled —
    `physical-nonlinearity.md` explicitly claimed that it did, and that claim is
    withdrawn.
  - **The rendered fundamental is not the derived one.** The bank's (0,1) is at
    150.10 Hz and the render's fundamental is at **154 Hz**, attributed by
    elimination — disabling Berger leaves it at 154, disabling the mode coupling
    leaves it at 154, removing the resonant head moves it to 160. It is the
    cavity air load. So the bin still reads a flank rather than a peak, 2.1 dB
    down on the prescribed render and 1.3 dB on the Hertzian, and about 0.8 dB
    of each Δ is that offset. Against the old bin sitting 13.6 dB down a
    *different* partial's skirt this is the improvement, and
    `TestContactReferenceIsARenderedPartial` now states the residual rather than
    leaving it to be rediscovered. A render-derived reference was rejected: it
    would differ between the two columns and reintroduce the non-cancellation
    defect in a worse form.
  - **The fundamental is not the strongest partial below 400 Hz** — the (2,1) at
    320 Hz is, on the prescribed render, and the (1,1) at 238 Hz on the
    Hertzian. The check searches 100–200 Hz for that reason.

    Left deliberately undone, and all of it the same disease: `contact_test.go`
    still holds *local* `fundamental = 118.0` constants that normalise the
    analytic force-pulse spectrum rather than a render, so their tables did not
    move; `reference/CREDITS.md` and this item's own prose above still describe
    the constant as 118 Hz; and
    [`physical-objective-validation.md`](docs/physical-objective-validation.md)
    §Result 1 still divides `MinSeparationHz = 15` by 118 Hz to call it 207
    cents, where the current reference drum's fundamental is 240 Hz and the same
    guard is **105** cents (this line said 108, which is the figure for 233 Hz).
    → **N18**, done 2026-08-02.

- [x] **N9: make the nonlinear mode coupling affordable on `js/wasm`.** The
      retrigger worst case at 120 oscillators went 1.40× → **0.70× real time**
      (4.39× → 2.06× on host), zero allocations throughout. The fixed-point
      iteration count barely moved (2.404 → 2.491), so this is the table walk
      itself. Independent of any recording.

      **Two clauses of that paragraph are stale and one number in it is not the
      one the shipped default was chosen on.** "Three separate index arrays, no
      blocking by channel or receiver, rebuilt per iteration" was written before
      `coupling.go` gained the `runs` partition: entries are now sorted
      `(channel, row, column)` and grouped, so the walk *does* block by channel
      and by row, and the row's displacement and inverse mass hoist out of the
      inner loop. What is still unblocked is the **receiver** side —
      `accel[column]` remains a scatter with a per-entry branch — and the
      per-iteration rebuild is still real. And "128 coefficients costs 0.4 dB"
      is the **pumps-only** measurement
      ([`physical-nonlinearity.md`](docs/physical-nonlinearity.md) §Cost:
      −28.79 dB at 128 against −28.43 at 256). `config.go`'s own comment on
      `MaxCoefficients: 256` says **4.2 dB**, measured on the radiated spectrum
      of a velocity-1 hit, and neither place says which excitation it used. The
      case for "128 is the first thing to try" rests on the weaker of the two.

      Ordered subtasks:

  - [x] **N9a: pin the coupled path.** _Done 2026-08-02._ The
    order-preserving/output-changing distinction the rest of this item depends on
    was **unenforceable**, and nobody had noticed: `testdata/physical-reference-v2.json`
    is generated through `NewSingleHead`, which carries no coupling code at all,
    and both existing render digests are taken with the coupling absent — one
    zeroes `Nonlinearity.Coupling`, the other decodes a v10 document that
    `inertNonlinearCoupling` switches off. The two coupling tests that look like
    they would catch a bit change (`TestCouplingDiscreteGradientIsExact`,
    `TestCouplingLosslessEnergyIsConserved`) are tolerance tests and pass through
    one. `TestCoupledRenderIsBitExact` now carries two digests, at the shipped
    256 coefficients and at the full 408-entry table, with the retained counts
    asserted so the second cannot silently become a duplicate of the first.
  - [x] **N9b: commit the measurement.** _Done 2026-08-02._ `scripts/bench-wasm.sh`
    plus `just bench-physical` and `just bench-physical-wasm`; neither joins
    `just ci`. The reason the `js/wasm` column had never had a committed
    reproduction is specific: `wasm_exec.js` caps argv+environ at 4096 bytes and
    `go_js_wasm_exec` forwards the whole environment, so a developer shell fails
    with *"total length of command line and environment variables exceeds
    limit"* where a bare one does not. **The `env -i` set this item named was not
    sufficient**: `go test` locates the wasm exec wrapper by *name* on `PATH`, and
    `GOROOT/lib/wasm` is not on a normal `PATH`, so with exactly
    `PATH HOME GOOS GOARCH GOCACHE GOMODCACHE` the run fails earlier with
    `exec format error`. The script prepends the wrapper's directory. And the
    figure reproduces but its precision does not: four runs on one machine gave
    **0.4386, 0.4888, 0.7130 and 0.7660** against the documented 0.70×, with
    `BenchmarkDoubleHeadRender48k` spreading 0.78×–1.94× over the same runs. That
    spread is the argument for keeping both recipes out of `ci`.

  - [x] **N9c: finish the benchmark set.** _Done 2026-08-02, and this item's own
    premise was stale when it was written._ It said
    `BenchmarkDoubleHeadRender48k` renders `b.N × 512` samples from one trigger so
    its `x_realtime` grows without bound (1.046 / 1.710 / 2.042 at 20x/200x/1000x).
    Commit `7949164` had already fixed that with `retriggerEvery = 256`, **one
    commit before PLAN.md recorded it**, and for a better-documented reason: an
    undamped strike decays into the subnormal range after ~15 s and every multiply
    takes a microcode assist. What the metric does now is grow and then
    **saturate** — 2.7–4.0 at 20x, 5.4–6.6 at 200x, 5.8–6.6 at 1000x, four repeats
    each — by the opposite mechanism, since at 20x the whole window sits in the
    first 0.21 s where the contact pulse, the attack layer and the solve transient
    are all live, and settled ring is cheaper. The verdict survives and the
    diagnosis does not.

    Added: `BenchmarkNonlinearDoubleHeadMusical48k` (8 hits/s, derived from the
    tempo and subdivision rather than a sample count), `…Steady48k` (a fixed
    0.25 s window), and `…Active48k` re-expressed as 93.75 hits/s — the same
    schedule it always had. All three render exactly one hit period per iteration,
    which is what makes them benchtime-independent, sweep `MaxCoefficients` over
    {off, 64, 128, 256, 408} with `b.Run`, and report mean solve iterations per
    sample.

    **The solve-iteration claim is now measured rather than asserted**: enabling
    the coupling costs 3–10 % more iterations, and 64 → 408 coefficients costs the
    same iterations to within 0.2 % while render cost falls 2–2.4×. The cost is
    the table walk.

    Also closed: §Cost's 0.9 dB and `config.go`'s 4.2 dB are different
    excitations — pumps-only against the radiated spectrum of a velocity-1 hit —
    and the document now says so and cross-references, since a strike excites
    every mode and the pumps-only figure is a lower bound on truncation cost
    rather than an estimate of it.

  - [x] **N9d: the order-preserving optimizations**, each verified against N9a's
    digest. **Closed without implementation because it is no longer required by
    the contract** — the retake at the end of N9e
    puts the shipped configuration at 1.15× on `js/wasm` at musical hit rates,
    so the 7 % shortfall this item existed to close is gone. The list below
    stands as optimization worth having, not as work the target demands, and the
    two conditions it inherits (a fresh baseline, a quiet machine) are now
    satisfied by that retake. Ranked by expected payoff against a measured budget of ~7.7 ns per
    entry visit for a loop doing ~4 flops — i.e. the cost is overhead, not
    arithmetic: power-of-two padding so the `int32`-sourced gathers lose their
    bounds checks; peeling the diagonal, which is already at `run.first` under
    the existing sort and so removes the per-entry branch without moving a single
    addition; a per-slot inverse-mass column kept in the same position of the
    same expression; and interleaving column and value into one packed slice.
    **Ruled out, and worth recording so they are not re-proposed:** fusing the two
    table walks is impossible — the chain inside one iteration is `solveMidpoint`
    → `channelValuesAt` → `advanceChannelTensions` → the *next* iteration's
    `accumulateCouplingForces`, so the force walk cannot start until the channel
    walk has finished, and factoring `tension` out to share a traversal
    re-associates. A CSC transpose or any entry permutation changes the order
    `accel[j]` receives its contributions. Go emits no wasm SIMD, so the AVX2
    precedent beside `midpoint.go` cannot be followed here.
  - [x] **N9e: the target has been read, and the shipped configuration misses
    it.** _Measured 2026-08-02._ The contract is **≥ 1.0× at musical hit rates**.
    At 8 hits/s on `js/wasm` the shipped 256-coefficient configuration runs at
    **0.93× real time** (0.89–0.96 over four runs, below 1.0 in all four). It
    misses, but by about 7 % rather than the ~30 % the 93.75-hits/s retrigger
    stress case implies — so this was worth measuring before optimizing, and the
    answer is neither of the two that were expected.

    Host and `js/wasm`, median of three and of four runs, by `MaxCoefficients`.
    **Superseded — see the retake at the end of this item; every figure below is
    stale and the shortfall it reports no longer exists:**

    | coefficients | Active host | Active wasm | Musical host | Musical wasm | Steady wasm |
    | ------------ | ----------- | ----------- | ------------ | ------------ | ----------- |
    | off          | 4.46×       | 1.42×       | 5.30×        | 1.70×        | 1.89×       |
    | 64           | 3.48×       | 0.98×       | 4.23×        | 1.26×        | 1.36×       |
    | 128          | 3.08×       | 0.91×       | 3.71×        | **1.14×**    | 1.24×       |
    | 256 (shipped)| 2.66×       | 0.69×       | 3.09×        | **0.93×**    | 1.07×       |
    | 408 (full)   | 1.89×       | 0.64×       | 2.77×        | 0.81×        | 0.93×       |

    Two ways to close 7 %, and **this is a decision, not a measurement**:
    N9d's order-preserving work, plausibly worth 20–35 %; or `MaxCoefficients`
    256 → 128, which clears it at 1.14× and is a **labelled product decision**
    about the sound, not an optimization. N9a's digest is what makes it visible
    that it is one. The case for 128 still rests on the weaker of the two
    truncation measurements — see N9c.

    **Decided 2026-08-02 in favour of N9d.** The sound does not change; the
    coefficient count stays at 256. N9e closes here and the work moves to N9d.

    **Two conditions N9d inherits, neither of them optional.** First, *the
    baseline in this table is stale and must be retaken* — `b276eb8` landed a
    `logCosh` memoization and `9028068`/`476807a` restructured the coupling
    walk and split `double_head_solve.go` out, all after these numbers. Second,
    *no N9d number may be taken on a loaded machine*. A re-run at load average
    23 (an unrelated `qemu-aarch64-static` workload at 577 % CPU beside a
    `fit-physical` run) reported 0.2653× at 256 — a 3.5× error, on a benchmark
    this repository already documents as memory-bandwidth rather than core
    bound. One ratio does survive contention, because it is internal to a single
    run: `solve_iters/sample` is 2.923 with coupling off against 3.045 at 256,
    while time rises 62 %. **The solve is not getting harder; the table walk is
    the cost**, which is where N9d has to bite, and it confirms §Cost's claim
    from a second direction.

    One candidate is already disqualified on paper: folding `inverseMass[column]`
    into a precomputed per-slot value would kill the gather in
    `accumulateCouplingForces`, but it regroups the multiply from
    `(tension·value)·barRow·inverseMass` to `tension·barRow·(value·inverseMass)`
    and so fails `TestCoupledRenderIsBitExact` by construction. Under N9d's
    order-preserving constraint that is not a trade to make.

    Note also that N9's own headline is now stale on the host side: it says
    2.06× host / 0.70× wasm at 256, where §Cost measures **2.66× / 0.69×**. The
    host figure improved ~29 %, almost certainly from `35bb690`/`7949164`; the
    wasm figure did not move.

    ### The retake — the shortfall is gone, and N9d's motivation with it

    _Measured 2026-08-02 at `a173faa`, Go 1.26.1 linux/amd64 on a 12th Gen
    i7-1255U, Node v24.12.0, load average 1.1–1.6 throughout. Host is the median
    of three, `js/wasm` the median of four, both from single `-count` runs of the
    three nonlinear benchmarks; all five coefficient budgets come out of one
    command as sub-benchmarks._

    | coefficients  | Active host | Active wasm | Musical host | Musical wasm | Steady host | Steady wasm |
    | ------------- | ----------- | ----------- | ------------ | ------------ | ----------- | ----------- |
    | off           | 5.405×      | 1.74×       | 6.441×       | 2.20×        | 7.547×      | 2.48×       |
    | 64            | 4.139×      | 1.26×       | 5.331×       | 1.58×        | 6.315×      | 1.89×       |
    | 128           | 3.674×      | 1.10×       | 4.694×       | 1.41×        | 5.260×      | 1.63×       |
    | 256 (shipped) | 3.046×      | 0.92×       | 3.861×       | **1.15×**    | 4.530×      | 1.36×       |
    | 408 (full)    | 2.566×      | 0.76×       | 3.246×       | 0.97×        | 3.748×      | 1.12×       |

    **The contract is met.** It is ≥ 1.0× at musical hit rates, and the shipped
    256-coefficient configuration on `js/wasm` now runs at **1.15×** — 1.137,
    1.142, 1.152 and 1.162 across the four runs, above 1.0 in all four, where the
    stale table had 0.93× and below 1.0 in all four. That is **+24 %**, squarely
    inside the 20–35 % N9d was projected to be worth, and it arrived without N9d:
    `b276eb8`'s `logCosh` memoization and `9028068`/`476807a`'s coupling-walk
    restructuring are the three commits N9e already flagged the table as
    predating. The host side moved too — Musical 3.09× → 3.861× (+25 %), Active
    2.66× → 3.046× (+14 %).

    **One confound, stated rather than hidden.** No toolchain version was
    recorded with the original table, so the improvement cannot be attributed to
    the three commits alone — a Go release between the two measurements would sit
    inside the same delta. What is not in doubt is the _level_: 1.15× at 256 on
    the shipped target, measured on a quiet machine, is the number N9d would have
    had to reach.

    **What this leaves.** N9d becomes optimization without a deadline rather than
    work the contract requires, and `MaxCoefficients` 256 → 128 is now doubly
    unnecessary — it was already a labelled product decision about the sound, and
    the performance argument that motivated it has evaporated. Two figures are
    still under 1.0 and neither is the contract: Active wasm at 256 is 0.92× (up
    from 0.69×, +33 %), and Active is the 93.75-hits/s retrigger stress case; and
    the full 408-coefficient bank at musical rates is 0.97×, which is a statement
    about a configuration that does not ship.

    **`solve_iters/sample` reproduces the earlier run to three digits** — Musical
    2.923 with coupling off against 3.046 at 256, where the pre-restructuring run
    reported 2.923 and 3.045. So §Cost's claim survives the restructuring
    unchanged: the solve is not getting harder as coefficients are added, the
    table walk is the cost. That is still where N9d would have to bite if it is
    picked up.

    **No edits to `double_head_solve.go` were made for this.** It is a
    measurement and nothing follows from it automatically; the coefficient count
    stays at 256 and no digest moves.

    **A trap this retake hit, since fixed.** `just bench-physical-wasm` spliced
    `{{ ARGS }}` into `bash` as text, which bash then re-parsed, so a `-bench`
    pattern containing `(A|B)` — an ordinary Go benchmark regex — died with a
    shell syntax error before a single iteration ran. The wasm column here was
    taken by calling `bash scripts/bench-wasm.sh` directly. The recipe now
    carries `[positional-arguments]` and passes `"$@"`, so the arguments reach
    the script as a vector and no metacharacter in a caller's pattern is seen by
    the shell.

- [x] **N10: jitter mode frequencies per trigger** by a fraction of a percent so
      repeated hits are not identical (Cook, PhISEM, ICMC 1996). The static
      degenerate split from P6's `TensionAsymmetry` is a different mechanism and
      stays. Blocked on repeated hits at one dynamic: the licensed pack's sixteen
      velocities are single takes, so this needs a repeated-hit capture or a
      different pack. Confound to watch — a frequency spread that tracks take peak
      level is the Berger nonlinearity, not jitter.

      **Capture and analysis path completed 2026-08-07; evidence still absent.**
      `cmd/measure-tom -jitter-manifest` now requires three named groups of at
      least twelve coincident-stereo hits, measures both channels through the
      shipped extractor, removes the within-group level slope and each hit's
      common modal shift, and subtracts the same-hit stereo estimator variance.
      It reports a fixed-seed bootstrap interval and makes the decision itself:
      median physical residual SD at least 1 cent, lower 95 % bound above zero,
      and raw residual at least twice the estimator SD. Synthetic controls reject
      pure level-dependent detuning and recover planted independent mode jitter
      in the presence of channel error and an outlier mode. The exact 36-hit
      protocol and manifest are in
      [`physical-measurement-protocol.md`](docs/physical-measurement-protocol.md).
      No configuration field, RNG or render change lands before a real capture
      passes those gates; if it fails them, N10 closes with no model change.

      **First evidence 2026-12-31, against it (objective-validation Result 25).**
      Thirty machine hits on a 12" tom: each mode varies by a median of 0.27 cents
      on its own, against the 1 cent asked for, and all of them together by 2.2.
      One strength and one microphone, so the gates above are not met either way.
      Recommended: do not build it. If repeated hits should differ, vary the
      strike's strength and place.

      **Closed 2026-12-31, not built.** The smallest change of pitch heard in tones
      this short is 4.5 to 22 cents (Result 27c), so neither the measured 0.27 nor
      this item's own threshold of 1 cent would be audible. The capture above is no
      longer worth making for this purpose.

      **Do not record against a build older than 2026-12-29.** Until then the
      tool's bootstrap interval had zero width at 4, 8 and 16 modes, its SD read
      11–16 % low, a spaced pair was accepted, and one channel misreading its base
      cost the whole hit: on `tt10x08/hp/hd` that was 4 of 16 takes, and fixing it
      took the modes that pair in ten or more takes from 3 to 6.

- [x] **N11: assert the damping shape across the modal bands, rendered.** _Done
      2026-08-02._ The analytic half was deliberately **not** built:
      `TestDefaultDampingHoldsConstantQ` already holds every retained mode's ζ
      inside a factor of 1.5, which fixes any band statistic of γ arithmetically.
      What was unasserted is the claim about the *audio*.

      Measured on the shipped default at 48 kHz, third-octave bands:

  | band | T60 | band | T60 |
  | ---- | --- | ---- | --- |
  | 250.0 Hz | 0.661 s | 630.0 Hz | 0.743 s |
  | 315.0 Hz | 0.428 s | 793.7 Hz | 0.426 s |
  | 396.9 Hz | 0.366 s | 1000.0 Hz | 0.119 s |
  | 500.0 Hz | 0.291 s | 1259.9 Hz | 0.107 s |

  **Slope −0.917** against the −1 constant ζ predicts, inside a tolerance of
  **0.251** that is computed from the shipped ζ window over the measured span
  plus the estimator's measured floor, and from nothing else. Widening it would
  mean widening the shipped calibration, in the open.

  Three things this found that the item did not predict:

  - **The estimator had to be calibrated, and the first calibration was too
    easy.** A single biquad bandpass falls at 6 dB/octave, leaving the 238 Hz
    fundamental only ~15 dB down at 1.26 kHz — so once a high band's own modes
    had died it reported the *fundamental's* ring time, and the shipped bank
    measured slope **+0.004**. Four cascaded sections fix it. The floor test
    missed it because it fed each band only that band's own tone, and the
    confound is out-of-band energy: **a floor test with no interferer cannot
    measure leakage.**
  - **Monotonicity is not assertable, and the enclosed air is why.** The 630 Hz
    band rings 0.743 s between neighbours at 0.291 and 0.426. Disabling the
    cavity drops it to **0.225 s** and takes the whole-span slope to −1.115 —
    the render tracks the head loss law *more* closely without the cavity than
    with it. Disabling the resonant head instead makes it far worse, 1.494 s,
    since the air is then driven by one head and damped by one. → **N19**.
  - **The first diagnosis was wrong and is recorded as such.** Doublet beating
    stretching a Schroeder integral — the mechanism objective-validation
    Result 8 flags for the fast estimator — is refuted: with the tension
    asymmetry removed the band still reads 0.764 s.

  Two controls, since a shape measurement that cannot reject a flat law asserts
  nothing. A uniformly damped bank at the same radiation-weighted mean rate
  measures **+0.150**, on the far side of −1 by more than four tolerances. The
  attack layer is not the source of the trend (−0.828 without it) but is **not
  neutral** to the measurement either: 0.089 is 180× the estimator floor, so
  that control asserts agreement against the shape budget — what a mechanism
  inside the instrument may move — rather than against the floor, which is what
  only an artefact would stay inside.

**N12: two model-internal soundness gaps.** Both found while fixing a validated
config that could render NaN. **Split into N12a and N12b on 2026-08-02**, after
the first gap was measured and turned out to be a bigger and different problem
than the item described. The number is kept because things point at it.

- [x] **N12a: the voice never releases.** _Done 2026-08-02._ Measured over the
      product-reachable knob space, one knob at a time at the ring-maximising
      strip position, rendering until `IsActive()` goes false:

  | knob | release | knob | release |
  | ---- | ------- | ---- | ------- |
  | defaults | 1.527 s | `DAMP` 0 | 4.572 s |
  | `D.TILT` 0 | **> 120 s** | `B.TUNE` 0 | 3.314 s |
  | `DAMP` 0 + `D.TILT` 0 | **> 120 s** | `ATK.T` 0 | 3.274 s |
  | | | `AIR` 0 | 1.155 s (shortest) |

  `scaleHeadLosses` multiplies `d₁`, `d₂` **and every `ModeDecayCorrections`
  entry** by `DAMP × D.TILT`, so a zero tilt deletes the whole
  frequency-dependent half of the loss law and the measured (0,1) correction with
  it, leaving only the flat `d₀` and radiation terms.

  `TestTheVoiceReleasesAtEveryKnobPosition` holds that sweep. It is a **separate
  test rather than an entry in `newTestVoices()`**, and that is the honest
  framing rather than the convenient one: `TestVoicesVelocityScalesPeak` asserts
  a peak linear in velocity to within 2 %, which the Berger nonlinearity exists
  to violate, so enrolling the physical voice there would either fail for a
  correct reason or force the nonlinearity off for the test.

  What landed: a release bound with a raised-cosine fade in `DoubleHead` and
  `SingleHead`, gating the radiated output and `IsActive` and **nothing else** —
  the state update still runs in full past the deadline, so `d.energy` and every
  raw component are unchanged and the conservation and passivity tests still
  measure the model. A `Trigger` re-arms rather than extends, so a roll never
  trips it. The fade sits **inside** the deadline, so `ReleaseBoundSeconds` is
  the whole claim and its exact zero lands on the last sample before the voice
  is declared over. `testdata/physical-reference-v2.json` is byte-identical,
  which is the standing proof of inertness.

  **The item was wrong about its own last piece.** It asked for a negative-total-
  rate check in `Validate`, "which costs nothing". `buildMode` already rejects
  one, `GenerateModes` is the only way to reach a model, and
  `TestModeCorrectionCannotMakeDecayNegative` already pins it. Adding it to
  `Validate` would double bank generation on every knob edit to restate a
  guarantee that already holds.

- [x] **N12b: the unmeasured level ceilings.** _Done 2026-08-02, in two commits:
      plumbing with no behaviour change, then the tightening._
      `attack.levelRelative` goes 1 000 → **0.15** and `pickup.outputGain`
      100 → **0.48**.

  `attack.levelRelative`'s ceiling is the level at which the attack layer **on
  its own** reaches 0 dBFS at the shipped gain and velocity 1 — above it every
  setting is guaranteed to clip whatever the modal bank does. Measured at
  **0.1461**, rounded up to 0.15, which is *also exactly the `ATK.L` knob's own
  maximum*. The two were arrived at independently, so the tightening costs the
  product nothing; they now sit on top of each other and the knob-reach test is
  what notices if either moves.

  The measurement is **by difference**, because the new ceiling forbids the
  obvious method: turning the level up until the layer dominates would leave the
  range being measured. The layer is a pure addition to the radiated sum and
  feeds nothing back into the modal state, so rendering with and without it and
  subtracting isolates it exactly. Its linearity is asserted rather than assumed
  — 6.8467 per unit at both probe levels.

  `pickup.outputGain`'s ceiling is **100 × the calibrated gain**, the factor
  taken from `migrateV7Config`'s record that the pre-v8 gain ran "roughly two
  orders of magnitude hot". It is written as a multiplication and pinned to the
  calibrated value by test, so a recalibration carries the ceiling with it.

  Two things the plumbing found the moment it landed:

  - **Six of the 120 endpoints were already being skipped, silently.**
    `sampleRateHz` at its floor, the batter radius at its floor, the batter
    tension or bending stiffness at its ceiling, and either head's
    `frequencyLimitFraction` at its ceiling all move the top of the bank far
    enough that the nonlinearity crosses the anti-alias bound. Validate is right
    to reject them; the point is that those six were not covered by the render
    check and nothing said so. The count is now asserted.
  - **Nothing stated that the product's knobs land inside the validated
    region.** `TestTheProductCannotBuildAConfigItsOwnValidatorRejects` states it
    directly rather than by comparing two tables — stronger, and it needs no
    exported bounds. It holds today, and it is the precondition for tightening
    any ceiling, since a tightening that crossed a knob's reach would surface as
    a knob that stops working part-way along its travel with no indication why.

  Also measured, because "unmeasured" was being read as "fine": the
  product-reachable level. Worst case **+9.05 dBFS**, with `B.TUNE` at its lower
  stop — a slacker head is louder. That is before the 0.5 mix headroom, the
  reverb and the −1 dBFS limiter, so it is absorbed; an order of magnitude, which
  the old ceilings permitted, would not have been.

- [x] **N13: citation debt.** _Done 2026-08-02._ All three keys added, each
      verified against a primary source rather than reconstructed:

  - **`kirby2021`** — Kirby & Sandler, JASA **150**(1):202–214 (2021),
    doi:10.1121/10.0005509, confirmed against the DOI and PubMed 34340487. Cited
    in "What the model is not", on the sentence arguing that a hard hit is
    brighter and not merely sharper — the one place the paper claims strike
    intensity changes the *modes* rather than the level, and the paragraph
    admitting the model reproduces only part of it. It is distinct from the
    existing `kirby2020`, which is the DAFx-20 paper and stays where it was.
  - **`bork1983`** — verified by reading Fletcher & Rossing's own chapter-18
    reference list: PTB report, Project 5267, Braunschweig, **unpublished**. The
    `note` says so and carries what §18.4 relays — the 32 cm tom's (0,1) doublet
    at 101 and 191 Hz, the (1,1) at 179 Hz between the branches, 160 cents on a
    hard blow. Cited beside `@fletcher1998` so the relay chain is visible.
  - **`garder2005`** — resolved, not left open: Anders Gärder, _Physical
    Modeling of Percussion Instruments_, Master's Thesis 2005:23, Applied
    Acoustics, Chalmers, Göteborg. §C.4.3 read directly. This was the real debt —
    the paper said "Rose and Gärder each report about 8%" with **no citation
    marker at all**. The sentence was also loose and is now split: Rose is
    relayed by Fletcher & Rossing, Gärder is his own source.

    Both literature gaps are recorded in the paper's provenance discussion as
    **open**, tied to the table rows they undermine — contact duration is a
    stick figure with no felt-mallet measurement found for any drum, and
    `d_rad = 1.5` 1/s is a division with no published radiation-versus-internal
    split behind it, only a total that answers to the constant-Q measurement.
    Nothing plausible was inserted in their place, and the paragraph says why.

    Also corrected while there: the paper described the coupling table walk as
    "three separate index arrays with no blocking by channel or by receiver",
    which the `runs` partition had already made false. See N9.

    One thing found and deliberately **not** written into the bibliography:
    [`physical-cavity.md`](docs/physical-cavity.md) attributes "+28.5 % on a 14"
    tom and +37.2 % on a 15"" to Gärder, and those percentages **are not in the
    thesis** — they are this repository's own arithmetic over his spectra. The
    `note` records only what he printed. → **N18**.

- [x] **N18: three attribution and staleness defects, found while closing N8a
      and N13.** _Done 2026-08-02._ None is large; all three are the kind that
      survive by being nobody's item.

      Three things this item got wrong about itself, in the pattern the
      recording-independent group's header warns about:

  - **The stale anchor had six live copies in `contact_test.go`, not two.**
    Besides the two named `fundamental = 118.0` constants there were four bare
    `118` literals — three in `TestHertzianContactShallowsAndMovesTheComb`, which
    is the very test the third bullet re-derives a document from, and one in
    `contactSpectrumAtSubsteps`. All six now go through
    `contactReferenceHz(t, contactDrum())`.
  - **105 cents, not 108.** `1200·log2(255/240) = 105.0`; 108 is the figure for
    233 Hz. The correction does not touch the argument, which is why it is worth
    stating: the bullet was right that the claim survives being halved.
  - **The third defect was not independent of the normalisation after all.** The
    figures do come from the analytic pulse, but that pulse was normalised at
    118 Hz too, so re-deriving the table had to wait on the first bullet's
    re-point and then moved by two different constants — **+7.9 dB prescribed,
    +5.8 dB Hertzian**, each column being normalised by its own bin. What was
    genuinely independent is the notch _frequency_: **808 Hz against the
    documented 465**, which no normaliser can explain.

      Two things found and left, both reported rather than fixed: the substep
      convergence table in `physical-contact.md` no longer reproduces either
      (7.12 ms dwell against a documented 7.46, and −27.0 dB at 1500 Hz against
      −26.4, neither of which the 5.8 dB re-point accounts for) and only two of
      its five rows are covered by a shipped test, so it is now marked as a dated
      record; and `TestPrescribedContactExcitationBandwidth`'s 504 Hz bound is
      down to 0.8 dB of margin (−20.8 against a pinned −20) after the re-point.

      `physical/feasibility_scratch_test.go` was **deleted** rather than
      re-pointed. Its `referenceHz`/`referenceDB` are the deleted recording's
      seven partials and their levels, which cannot be re-derived; it is skipped
      unless `PHYSICAL_PROBE` is set, asserts nothing, and its own comment calls
      it "a scratch probe, not a test of anything". The question it asked — can
      the mode set reach the target's partials — is now answered properly against
      a drum of known geometry (Result 10's 239.9/378.8 Hz, ratio 1.579 against
      the ideal 1.594) and by `cmd/fit-physical` through the real objective.

  - [`physical-cavity.md`](docs/physical-cavity.md) presents "+28.5 % / +37.2 %"
    as Gärder's measurements. They are computed here from his spectra. Re-word to
    say so, as `physical-tom-review.md` already does about its own derived
    percentages. A computed number attributed to a source as a measured one is
    the same class of error as quoting a total across two weight sets.
  - [`physical-objective-validation.md`](docs/physical-objective-validation.md)
    §Result 1 divides `MinSeparationHz = 15` by **118 Hz** — the deleted
    recording's fundamental — to call it 207 cents. Against the current
    reference's 240 Hz the same guard is 108 cents, so the argument that it is an
    unusable resolution limit is stated at roughly twice its true size.
    `reference/CREDITS.md` and `contact_test.go`'s remaining local
    `fundamental = 118.0` constants carry the same stale anchor; the latter
    normalise an analytic force-pulse spectrum rather than a render, so their
    tables did not move under N8a, but the number means nothing now.
  - [`physical-contact.md`](docs/physical-contact.md) says the gap's two zeros go
    to **−26.4 and −28.6 dB** and that the worst dip is **−51.2 dB at 465 Hz**,
    while `TestHertzianContactShallowsAndMovesTheComb` currently logs −27.5 /
    −24.9 and −55.8 dB at **808 Hz**. This is independent of N8a's
    renormalisation — those figures come from the analytic pulse — so it is a
    genuine drift between the document and the test that backs it, and the
    document is the one to re-derive.

- [ ] **N19: the cavity is the least-damped element in 630–800 Hz.** _Narrowed
      2026-12-31:_ the loss lies between 5 /s, the viscothermal minimum, and about 25,
      measured inside a tom with the heads' share included (Result 27c). Read the band
      again after N23, which removes most of the peak. **Read 2026-12-31: the peak is gone**
      (Result 28a). What is left open is the loss itself, now 10 /s inside that bracket. _Found by
      N11, 2026-08-02._ On the shipped default the 630 Hz third-octave band rings
      **0.743 s** where its neighbours at 500 and 794 Hz ring 0.291 s and 0.426 s.
      Disabling the cavity drops it to **0.225 s** and takes the whole-span decay
      slope from −0.917 to −1.115 — the render tracks the head loss law *more*
      closely without the enclosed air than with it. Disabling the resonant head
      instead makes it far worse, **1.494 s**, because the air is then driven by
      one head and damped by one.

      So in that region the audible ring time is set by the cavity rather than by
      the loss law the whole damping calibration is about, and
      `cavity.lossPerSecond` is a free field with a validated range of
      `[0, 10 000]` and **no measurement behind its default**. Every other
      element's damping has been argued for; this one has not.

      Two things to settle before touching it, and in this order. Whether the
      figure is even right: `TestTheRenderedDampingIsNotMonotoneAndTheCavityIsWhy`
      measures a band, not a mode, so the first job is to identify *which* cavity
      mode carries it and at what rate. And whether a real drum does this — a
      shell cavity with two heads on it is not an undamped Helmholtz resonator,
      and [`physical-cavity.md`](docs/physical-cavity.md) is where the answer
      would have to come from. Do not tune the number to flatten the band: the
      band is evidence, and N11's tolerance does not move to accommodate a fix.

      **First half done 2026-08-02, and the mechanism is named.**
      `TestTheCavityIsUnderdampedAgainstTheHeadLossLaw` pins it. The carrier is
      the cavity's **(1,1) transverse pair at 659.52 Hz**, inside the 630 Hz
      band (562.2–707.2 Hz). The cavity's second-order sections are
      `(s² + γs + ω²)` — `frequency_response.go`, and the matching
      `2/dt + γ + …` diagonal in `solveCavityMidpoint` — so `LossPerSecond = 5`
      is the coefficient of `s` and the envelope decays at **2.5 /s**: T60
      **2.763 s**, equivalent ζ **6.03e-4**.

      Against that, all **15** head modes sharing the band ring between 0.180 and
      0.254 s, at the calibrated `targetZeta = 0.0072`. So the cavity is out by
      **10.9×** on T60 against the slowest head in the band, and **11.9×** in ζ
      against the law itself — two ratios of different quantities, both logged,
      neither a correction of the other. That also explains the ablation
      arithmetic N11 recorded without accounting for: 0.225 s without the air,
      2.763 s for the air alone, 0.743 s coupled.

      The test asserts the *disagreement* and deliberately not a target — ζ below
      the head window's own lower edge, and a T60 ratio of at least 4× rather
      than the measured 10.9, since the claim worth pinning is the order of
      magnitude. **Nothing here says what the cavity's loss should be.** That is
      the open half, and it is the one that needs `physical-cavity.md` and a real
      drum: a factor of eleven is large enough that the candidate explanations
      are different in kind — an unmodelled radiation path out of the shell, a
      vent, or simply a field nobody ever calibrated because nothing audible
      depended on it until the band measurement existed.

      **Second half worked 2026-08-02, and it does not close.** The default stays
      at 5, `docs/physical-cavity.md` gains the section saying why, and the
      paper's provenance table gains the row it never had — λ is neither derived,
      measured nor fitted, and a taxonomy that omitted it made the model look
      better argued than it is.

      **The bound that looked like it would settle this does not bind, and that
      is the useful part.** Fletcher & Rossing §18.4 Table 18.8's 0.8–1.05 s
      overall T60 for a mounted 32 cm tom appears to cap any internal mode at
      λ ≥ 13.2–17.3. It does not, twice over: the rendered 630 Hz band already
      rings **0.743 s**, inside the published range rather than above it, because
      the cavity mode is driven and damped through the two-head coupling and its
      isolated 2.763 s is not the audible number; and a whole-instrument T60 is a
      low-frequency quantity that a third-octave band at 660 Hz cannot be
      compared against in either direction. **Two hours of arithmetic that
      produced a refusal is still the answer** — the next person will otherwise
      reach for the same table.

      **What survives is a shape argument needing no new measurement.** Across
      the shipped bank's third octaves band T60 runs 0.661 s at 250 Hz to 0.107 s
      at 1260 Hz — except 630 Hz at 0.743 s, longer than *every other band
      including the lowest*. Band decay falls with frequency in every real
      membranophone and in this model's own loss law, so the inversion is the
      finding, and it says the cavity is out of step with the instrument it sits
      inside without needing a target value for λ.

      **Withdrawn 2026-12-29.** Twelve of the fifteen local head-strike tunings
      invert somewhere, the fitted set among them. Most of the model's own peak
      comes from applying the (0,1)'s fitted stiffness scale to the transverse
      modes: at full stiffness on those alone the band reads 0.315 s. And λ = 5
      is about the viscothermal minimum for a smooth closed shell of this size.
      [`physical-cavity.md`](docs/physical-cavity.md) has the numbers.

      **The mechanism cannot be chosen from what is in the repository**, and the
      reason is sharper than "unmeasured": all of `physical-cavity.md`'s existing
      arithmetic is about **stiffness**, and a leak's compliance is a different
      question from its dissipation. The vent table shows a 10 mm port diverting
      4.6 % of the *flow* at the (0,1) — a port that diverts flow also radiates,
      and the loss it adds is not the fraction it diverts. `physical-tom-review.md`'s
      "do not model a vent resonance" is a statement about a *resonance*, not
      about a loss, and the two have been conflated here before. Head
      transmission is partly modelled already, as the coupling that turns 2.763 s
      into 0.743 s; shell-wall radiation is deliberately absent.

      So the item narrows rather than closes: **what would settle it is the
      radiation-versus-internal damping split `physical-tom-review.md` already
      lists as missing.** Changing λ is a labelled product decision — four
      committed render digests regenerate and
      `TestTheCavityIsUnderdampedAgainstTheHeadLossLaw` fails by design at
      roughly λ ≥ 13.6, which is what it is for.

      One hazard recorded while in view: **no migration has ever touched
      `Cavity.LossPerSecond`**, so a persisted document omitting the field decodes
      to 0 — the lossless limit, not the shipped 5. Nothing known writes one, and
      nothing checks that either.

      **Persistence hazard fixed 2026-08-06.** Decoding now distinguishes an
      absent `lossPerSecond` from an explicit zero: absence receives the shipped
      default 5, while zero remains the valid lossless choice. A regression test
      pins both sides. The physical calibration half of N19 remains open.

      **The current fit was asked before a new capture, 2026-08-07, and it cannot
      answer.** `cmd/fit-physical -cavity-loss` now provides a reportable
      engineering override, including the explicit zero-loss control, and
      `-rescore-report` was used to hold the archived bank and all sixteen
      velocities fixed while sweeping λ = 0, 5, 10, 15, 20, 30, 40, 60 and
      80 /s. The total spans only **15.104–15.209**; the shallow minimum at 60
      improves the shipped 5 by **0.083**, against this reference set's 6.32
      measured objective floor. Decay is unchanged to three decimal places and
      envelope moves by 0.007 dB; almost all of the movement is a sub-gate glide
      change. So no full refit and no retune are earned. Result 15 in
      [`physical-objective-validation.md`](docs/physical-objective-validation.md)
      carries the table. The unchecked item is now irreducibly the physical
      radiation-versus-internal damping measurement, not another fit experiment.

- [x] **N20: can the objective's staircase be smoothed?** _Opened by N6, which
      measured it rather than assuming it._ The fitting objective is deterministic
      but piecewise-constant at the scale its own parameters live at: a
      second difference at `h = 1e-4` of a normalized parameter is measuring a
      partial entering or leaving the matched set, not curvature. That is why N6
      has no eigenspectrum, and it is a property of the objective, not of the
      differentiation.

      It also bears on the search, which is the reason this is worth an item.
      `cmd/fit-physical` runs a derivative-free optimizer, so it does not
      *fail* on a staircase — but every claim about how well-determined a fitted
      bank is currently rests on the two independent runs of `compare-fits`
      rather than on anything local, and a staircase is a sufficient explanation
      for why those two runs agree so poorly on the velocities (ρ = +0.15).

      What would have to be established, in order. **Which term steps**: the nine
      distance terms do not all quantize alike, and `unmatched`/`spurious` are
      integer-valued by construction while `freq`/`level` are not. A per-term
      version of N6's sweep would say whether the staircase is one term or all of
      them. **Whether it is removable**: partial matching is a discrete
      assignment and `slowestSupportedT60` is an admissibility test, so some of
      it is structural — a soft-assignment or a continuous admissibility weight
      would be a change to what the objective *means*, and would invalidate every
      committed total under the current weights. **Whether it should be**: a
      smoothed objective is a different objective, and this repository's own rule
      is that a total is a property of a weight set. Do not smooth anything
      before N6's sweep has been re-run per term.

      **Step 1 done 2026-08-02, and it answers step 2's question as well.**
      `cmd/fit-physical -hessian-terms` decomposes the sweep into the nine terms
      over their adoption gates. It costs **nothing** — `match.Distance` returns
      all nine on every call and `evaluator.cost` keeps one, so the decomposed run
      is the same 109 evaluations, and its total column reproduces the committed
      scalar sweep **entry for entry**, which is checked rather than assumed.

      The prediction was stated before running and held in full. Median absolute
      curvature over the five components, coarsest step against finest; a genuine
      curvature is h-independent and gives ≈ 1, a staircase ≈ 4e3 — that is
      (3e-2/1e-4)² divided by the 22× the numerator itself grows over the range:

      | terms | read the matching? | plateaus | ratio |
      | ----- | ------------------ | -------: | ----: |
      | `freq`, `level`, `decay`, `unmatched`, `spurious` | yes | **0/5** each | 156 – 3 736 |
      | `spectrum`, `envelope`, `glide`, `attack` | no | 3/5 – **5/5** | 0.42 – 1.90 |

      **The line falls on `matchPartials`'s reference-to-candidate assignment and
      on nothing else.** Not on the terms' own arithmetic: `decay` and `envelope`
      are both decay measurements and land on opposite sides. **And the staircase
      is where the weight is** — at h = 3e-2 the five matching terms carry 83–95 %
      of the summed absolute curvature at every component, so this is not a large
      smooth objective with a small rough correction.

      So step 2's answer is that this is **one mechanism, not nine**: a single
      discrete assignment shared by five terms. That is the good news and the bad
      news together — there is one place to change, and changing it changes what
      those five terms *mean*. Two qualifications, since the smooth column is
      smooth in a particular way: `glide` still reads its fundamental off the
      partial table, so it is free of the *cross*-assignment rather than of peak
      picking; and the smooth terms' plateaus sit at the small-h end and break at
      the large one (`glide` is −1.243 at 1e-4, 3e-4 and 1e-3, then 20.31 at
      3e-3), which is the opposite failure and why three of four score 3/5.

      **Step 3 decided 2026-08-06: do not smooth the shipped objective.** A soft
      assignment changes the meaning of five terms at once, so it is a separately
      named and versioned objective needing new reproducibility gates, not a
      numerical cleanup to apply under the old fingerprint. Nothing has been
      smoothed, no weight has moved, and no committed total has changed. Evidence:
      [physical-objective-validation.md](docs/physical-objective-validation.md)
      §12a.

- [ ] **N14: the doublet pair, by physical capture.** _Narrowed 2026-12-31:_ the stiffness
      scale no longer waits for it, because published tuning series settle that (Result
      27a, N23). What is left is one tom of known geometry with all three frequencies.
      The one measurement the
      sample pack cannot supply. Ten centre hits with the resonant head removed, ten
      with it refitted, batter tuning untouched; Fischer's protocol on a tom.
      Capture **three** frequencies, not two — `f_single`, `f_lower`, `f_upper` —
      because [`physical-cavity.md`](docs/physical-cavity.md) reads Fischer's
      186 → 215 as `f_upper/f_lower` while its own interlacing argument says the
      lower branch is pinned and cannot carry the shift. `T = σc²` must be applied to
      the **uncoupled** fundamental or the air spring is baked into the tension.
      Postponed by the user 2026-08-01 for noise reasons; N4 now supplies most of
      what this was for, so it is no longer blocking.

      **Independent numerical check for N14 (offline, optional).** The existing analytical
      and frequency-domain baselines remain the first comparisons. Before fitting a capture,
      predict the same triplet from the measured dimensions, head masses/tensions and air
      properties using only two membranes and the cavity. Check convergence and the uncoupled
      limit. Compare the released reduced model and an independent reduced solve against all
      three measured frequencies within capture repeatability, without fitting the two coupled
      frequencies separately. Stop if the reduced model agrees. Only if a repeatable residual
      survives and points to spatial pressure coupling, try a converged 2D-heads/3D-air reference
      solve targeting that residual; no shell, room or realtime work is implied. This does not
      reopen the rejected full-model remedies or make N14 a release blocker.

- [x] **N16: re-measure the objective-validation results on the reference the fit
      now aims at.** The reference moved from `tt08x08/mp/hd` to `tt08x08/lp/hd` on
      2026-08-01, chosen on the sound.
      [`physical-objective-validation.md`](docs/physical-objective-validation.md)
      Result 1 has been redone on the new set and the shipped gates come from it;
      **Results 2 onward have not**. They remain true statements about the
      medium-pitch drum, with working reproduction commands, and each needs
      re-running before it can be quoted as a property of the current target.

      This is not bookkeeping. The one result already redone refuted a standing
      assumption of that document — that the reproducibility floor is a property of
      the estimator rather than of the estimator and the recording together. Same
      code, different drum, and the glide floor moved from 280.1 ¢ to 2.3 ¢, because
      the medium-pitch fundamental dies before the glide estimator's late probe and
      the low-pitch one does not. Anything in Results 2–10 that was read as a
      statement about the estimator is now suspect in the same way, and the two
      candidates worth doing first are the residual budget and Result 10's decay-shape
      finding, which
      [`physical-calibration.md`](docs/physical-calibration.md) currently cites as
      the reason to doubt the constant-\(\zeta\) loss law.

      **Results 5, 8 and 10 are now done**, on 2026-08-01, as objective-validation
      **Result 11** — one `cmd/measure-tom -channel mono -high-resolution` run over
      `reference/tt08x08/lp/hd/v*.wav` at the post-N17 defaults. What it changes:

      - The decay exponent is **f^-0.70**, not the f^-0.52 the truncating window
        gave. Constant \(\zeta\) is now too steep by 2.0x rather than 3.3x. The
        fundamental reads 1.076 s (SD 3.1 %) against 0.686 s — the old window was
        cutting 36 % off the partial the whole fit is anchored to. `D.TILT` should
        land clearly below 1 and clearly above 0, which is what N3 waits to read.
      - Result 8 holds on this set: **29 clean pairs, median ring-time ratio 1.39**
        between members 0.1–6 % apart, and the cavity's predicted sign still absent
        (upper member faster in 18 of 29). The missing pairwise damping freedom is
        confirmed on the drum the fit aims at.
      - Result 5's fast-versus-subspace disagreement **widened** (median 41 % →
        63 %), against the prediction that it would narrow — but the drum changed
        too, so the prediction is untested rather than refuted. §5c did not merely
        fail again, it **inverted**: the partials the fast estimator is most
        confident about are the ones it agrees with the subspace one about least.
      - New, and it bounds the estimator work N2 opens: at this drum's fundamental
        the **subspace estimator is not ground truth**. Its ring time moves by 9x
        across nominally identical strikes where the fast one moves by 6 %, because
        the low band is a cluster and it resolves a different member each take.
      - New, and it costs something: **the glide is gone on this set** — all
        sixteen takes positive, median +18 ¢, three unmeasurable, no velocity
        trend, fifteen of sixteen at or below the 40 ¢ readability threshold.
        Result 4's velocity-glide curve is a property of `mp/hd`. A fit against
        `lp/hd` does not constrain `BERGER` in either direction, and **N5's joint
        velocity-series fit loses its stated justification** — still worth doing,
        no longer worth doing for that reason.
      - Two partials-per-take facts worth carrying: 4.7 % of partials are assigned
        a ring time longer than the 2.08 s file, and **all of them are the same
        357–360 Hz component** in twelve of sixteen takes, now at R² 0.95–0.99. It
        is not a failed fit, and it is not an unmeasured one either: every one of
        the twelve falls **35–40 dB inside the window**, so the T60 is a T35–T40
        extrapolation with more evidence behind it than most partials here have.
        `slowestSupportedT60`'s criterion — the fall, not the duration — admits
        them deliberately. The 286–360 Hz band is left out of the **power-law fit**
        only. Whether the model should be asked to reproduce the component at all
        is open and is a question about the target, not the estimator.

      **Completed 2026-08-06.** Result 6 is Result 12. Results 2 and 3 are now
      Result 14, produced by committed `cmd/fit-physical -residual-analysis`
      tooling rather than another one-off calculation. On the current target the
      four windows are **8.86 / 12.57 / 17.97 / 17.75 dB**; restricting to the
      modal band reaches **11.70 dB of 14.29**, and a fully free 24-control static
      EQ reaches only **9.81 dB** against the 3.5 dB gate. Both qualitative
      conclusions survive, with current numbers and a reproduction path.

      **Result 10's original write-up follows**, kept because its window study is
      what established N17. Re-measured on
      `lp/hd` the ring time falls as f^-0.52; on `mp/hd` the same code gave an
      exponent near **zero**. The conclusion that survives the move is only the
      negative one — neither tuning supports the 1/f the loss law is calibrated to —
      and the positive number is a property of the drum and the tuning together, as
      the glide floor was. It also exposed a defect the medium-pitch set hid, now
      **N17**: 27 % of this reference's partials are fitted over a window shorter
      than their own ring time. Redo the rest of Results 2–10 *after* N17, not
      before, or they are measured through a window that is about to move.

      A second consequence to watch when the refit happens: the glide gate is now
      **30 cents** rather than 290, so a term that could previously not influence a
      total can now dominate one. Result 11e is the caution against reading much
      into it either way — on this set the whole glide measurement spans about one
      gate. No fit has been run under these weights.

- [x] **N21: calibrate the tension nonlinearity against the measured glide.** _Done
      2026-12-30; it cannot be done from these takes._ Evidence:
      [`physical-objective-validation.md`](docs/physical-objective-validation.md)
      Result 23.

      Opened because Result 17 measured a clean glide curve, 13 ¢ on the softest
      take to 45 ¢ on the hardest. Twenty-two random drums were matched to the
      recording's pitch and decay and struck as hard as the model allows. None
      reached 45 ¢ at `NLIN` 2, the end of the knob; the sixteen free of beating
      have a median of 9 ¢. Result 17's reader is now committed as
      `scripts/glide-curve`, with a test against its table. No default changed.

- [x] **N22: let a full strike bend the pitch as far as a real one does.** _Found by
      N21, 2026-12-30._ Either the tension coefficients or the 3 m/s of a full strike
      are too small. Raising either closes the gap (Result 23c), for half of the
      drums at 16 times the coefficients of the knob's end, or at 4 times the speed
      with `NLIN` at 1. The takes cannot say which, because nobody measured the stick. Both
      change the shipped sound, so this is a labelled product decision, better made
      with a measured stick speed.

      **Measured 2026-12-30 (Result 24), decision open.** Published strokes carry
      2.5 to 3.8 times the impulse of the model's full strike. The tension
      coefficient is right for a 12" head and lacks its 1/area at other sizes.
      Proposed: a full strike of 10 m/s and the coefficient scaled with the area,
      or 12 m/s without the scaling. Either needs about 14 dB less output gain, new
      render digests and a new calibration fixture, and changes quiet playing too,
      because the velocity control scales with the full strike.

      **Tried the same day on `feat/full-strike-10` (Result 24c):** at 10 m/s the 12"
      default bends by 324 cents against 130 to 165 published, because the mode
      coupling is unbounded. Bound it first.

      **Bounded 2026-12-31 (Result 24d):** 192 cents with the tension limit at 0.20,
      149 at 0.15. **Decided for 0.15**, and the failing tests are settled (Result
      24e). Open: the render digests and the fixture, which need an amd64 runner,
      and a check of algo-drum against the new defaults.

      **Reopened 2026-12-31 (Result 27).** That range is not about toms. A hard hit bends
      a 12" tom by 150 to 450 cents at 20 ms, depending on its tuning, and falls fastest
      at the start, where the limit makes the model hold and then drop. The limit goes
      with N26, the strength of a full strike with N25.
      _Done 2026-12-31, Result 28._ The limit is out of reach and a full strike is
      a forte stroke. On seven recorded toms the bend has the recorded shape and 0.6 to
      1.6 times its size.

_Found by the literature review, 2026-12-31. Evidence for all of them:
[`physical-objective-validation.md`](docs/physical-objective-validation.md) Result 27.
N23 to N27 change the shipped sound and belong in one release, because each moves the
numbers the others are set by._

- [x] **N23: a realistic air spring and the mass of the air.** `StiffnessScale` 0.083
      was fitted to a misread snare; published tom tunings want at least 0.5, and 1 if
      the air has mass. Done when published single-headed drums come out from their
      (1,1) alone and the 12" default still sits at its pitch. Two-headed toms may stay
      2 to 4 % low; nothing explains that yet.
      _Done 2026-12-31, Result 28._ Eight single-headed drums within 34 cents.
- [x] **N24: losses from radiation and film, not from a snare table.** The two heads
      radiate through their common volume flow, the (0,1) correction goes, and ζ drops to
      what the recordings show. Done when the 8" set's 1.1 s fundamental comes out
      without a correction entry.
      _Done 2026-12-31, Result 28._ 0.93 s for the 8", and within a factor of 1.5 on
      all seven recorded toms.
- [x] **N25: the measured strike.** Pulse of 6.6 to 4.25 ms at 0.30 R, a rebound, and
      a full strike of about 0.23 Ns.
      _Done 2026-12-31, Result 28._ Left over: a contact that reacts to the head,
      without which a soft stroke puts up to 13 % too much energy into it.
- [x] **N26: mode coupling with a fixed edge, and a tension limit that is only a safety
      net.** The bound comes from the highest retained mode instead of 0.45 of the rate.
      Done when the bend follows the curves of Result 27b in size and in time.
      _Done 2026-12-31, Result 28._ In time it does. In size it is
      too small at high tunings and too large on a very slack head.
- [x] **N27: what the microphone hears.** The near-field term gets its missing 1/z, and
      the attack layer gets brighter with strength as the recordings do.
      _Done 2026-12-31, Result 28._
- [x] **N28: keep the search off the wrong mode.** Most withheld-take fits put the
      second mode on the recording's fundamental (Result 26).
      _Done 2026-12-31, Result 29b._ On the new drum all eight free fits are flat. With
      `-anchor-pitch` the (0,1) is right in all eight, at no lower total, and it is the
      recommended way for takes that share a pitch. Two of the eight have another tone below
      it, from the attack noise or a slack resonant head; the anchor cannot see that.
- [x] **N29: a pitch term in the objective.** The frequency term reads 52 cents between
      two channels of one hit and 94 for random partials, and partials below the
      reference cost nothing. A new objective version with new gates, so old totals stop
      being comparable; needs a decision.
      (2026-12-31) — partial: measured without building it (Result 31b). A term on the pitch
      can be read reliably and would also catch the low tones the anchor misses; one on
      partials that are too low does not help.
      (2026-12-31) — partial: built as `fit-physical -pitch-term`, off by default, at a gate
      of 25 cents, and tried in forty searches (Result 34b). By its rules the study cannot
      tell: too few anchored fits were off without the term. Counted by single strokes, which
      nobody had planned, it takes the wrong ones from 67 of 256 to none at no cost in score.
      It does not replace `-anchor-pitch`.
      (2027-01-01) — partial: asked again by single strokes with new seeds (Result 35b), and
      again the study cannot tell: three of sixteen anchored fits had a stroke off, and the
      rule wanted five. The score does not differ.
      _Decided 2027-01-01:_ the term stays an option and off by default, and the nine terms,
      their gates and all old totals stay as they are. Two studies gave no verdict, and a
      third on this drum is not planned. Another drum would be a reason to ask again.
- [ ] **N30: a listening test.** First one listener, sixteen blind ABX trials per change,
      twelve right to call it audible; then twenty listeners for the changes that are.
      (2026-12-31) — partial: `scripts/listening-test` runs the first part, by the rules of
      Result 30a. The first listener was right in 16 of 16 for all five changes (Result
      30b). Remaining: the twenty.
- [x] **N31: time the new drum in the browser.** Result 28b could not.
      _Done 2026-12-31, Result 32._ A fast roll runs at 0.90 of v0.1.0's speed, an
      estimated 1.04 times real time on the i7-1255U of N9e, where the contract is 1.0. A
      first reading of 0.85 had timed twice the coupling terms that ship.
- [x] **N32: give the new drum some room in the browser.** _Done 2026-12-31, Result 33._ The
      solver starts from where the last three samples point. It needs 12 % fewer iterations
      for the same solution and runs at 0.98 of v0.1.0's speed again.
- [x] **N33: let the pitch check of a report look at every take.** It judged the median, and
      strokes that are too low and too high cancel: one fit of Result 34b has 15 of 16 off
      and no warning. Done when that report is flagged and the ones with every stroke in
      place are not.
      _Done 2027-01-01._ A fit is off when at least half of its takes are, and a single
      take that is off, fitted or withheld, gets a warning of its own. Scored again, that
      fit reads "off on 7 of 8 takes" and one with every stroke in place reads nothing.
- [x] **N34: the paper's series fit, for the drum as it is now.** The one in `docs/paper/` is
      from before Results 16 and 28, and its report is refused by today's `-rescore-report`.
      Done when a fit made by the rules of Result 36a replaces it, the paper's conclusions
      are tested on that fit, and the paper's own command reproduces the total from the
      repository alone.
      _Done 2027-01-01._ 24 searches (Result 36b). The fit is seed 24 at 12.817, in tune on
      every take, and committed as `docs/paper/series-fit.json`; the paper's command gives
      that total from a fresh clone. The three tested conclusions stand. On withheld takes
      it scores 13.530, one recording 13.352. The staircase section still rests on the
      earlier fit and says so.
- [x] **N35: find where the spectrum goes wrong as the drum rings.** The spectral envelope is
      the largest error of the N34 fit and grows from 6 dB at the attack to 19 dB in the tail.
      Done when the eight joint fits are read band by band by the rules of Result 37a, and
      either a cause is named that one change could test or the reading says there is none.
      _Done 2027-01-01_ (Result 37b). The fault is in all eight fits alike. Most of the tail
      of a recording is noise, and the objective rewards a render for imitating it: a shorter
      attack layer scores worse in eight of eight fits, and better in seven once the noise is
      added to the render. The change to test is the objective's, and it is a decision.
- [x] **N36: compare a render with a recording above the recording's noise.** Done when the
      objective has the change of Result 38a, its four conditions have been measured and have
      decided the default, and the fits of Result 36 are scored again.
      _Done 2027-01-01_ (Result 38). The first version failed two conditions and the second
      holds all four, so it is the default, under the fingerprint `674d8bdd44c6`. The old fits
      keep their order and now score 12.964 on withheld takes, one recording 13.350.
- [x] **N37: the series fit under the new objective.** The 24 searches of Result 36 again, rules
      first. Done when the attack layer, the tests of the residual and the comparison with one
      recording have been read from fits that were searched with the noise added. Takes about
      7.5 hours on 80 cores.
      _Done 2027-01-02_ (Result 39b). On withheld takes the fits score 12.841 and one recording
      13.350, the first time they beat it by a rule written beforehand. The fit itself is no
      better than the last one, 13.059 against 12.144. The attack layer did not get shorter, and
      a ring time of its own would help three of eight fits and not the best two. Filter, band
      limit and added loss fail as before.
- [x] **N38: why the fundamental rings half as long as recorded.** The (0,1) rings 0.45 to 0.71 s
      in the sixteen joint fits of Results 36 and 39 and 1.08 s in the recordings, and its band
      holds the largest error they share. The shipped drum rings 0.93 s at this tuning. Done
      when the loss that shortens it is named from the finished fits, one loss at a time, or
      shown to be the price of another term. No search is needed for that.
      _Done 2027-01-02_ (Result 40). It is radiation, 85 % of the decay of that mode, and the
      constant is not at fault: with AIR at 1 and a resonant head near the batter the model
      rings for up to 1.29 s. No fit went there, and the objective hardly rewards it: slowing
      only this mode to 1.0 s moves the decay term by 0.06 at most.
- [x] **N39: the series fit with the full air spring.** AIR held at 1, which is the computed value,
      and the searches of Result 39 again, rules first. Done when it is known whether the (0,1)
      then rings as recorded and what that does to the total and to the withheld takes. Takes
      about 7 hours on 80 cores.
      _Done 2027-01-02_ (Result 41). It does: 0.83 s at the median, 0.56 s before. The joint
      totals do not separate the two studies, 13.64 against 14.65 at the median, and the lowest
      is 11.524. On withheld takes the fits score 11.891 and one recording 13.350. AIR at 1 is
      proposed for every later fit.

**Exit.** The objective's gates are traceable to measured reproducibility under
repaired estimators; a fit exists against the licensed reference with at least one
test depending on a measured number; the long-ringing spurious mode is either
fixed with a measured improvement or closed by the measurement that rejected the
fix; and the paper reports that state rather than the previous one.

**Status, 2026-08-02, second pass.** Done: N1, N2, N8, N8a, N9a, N9b, N9c, N11,
N6, N12a, N12b, N13, N15, N17, N18. Open and unblocked by any recording:
**N9d** — N9e was decided in its favour on 2026-08-02, but the baseline retake
later the same day found the musical-rate shortfall already closed (1.15× on
`js/wasm` at 256), so N9d is optimization worth having rather than work the
contract requires, and the labelled 256 → 128 product decision is doubly
unnecessary — plus **N19** and **N20**. Open and waiting on a reading of a fit that
already exists: N3, N5. Open and blocked: N7 (on N5), N10 and N14 (on captures
that do not exist), N16 §2–§3 (on tooling that was never committed). N4 is a
decision rather than a measurement, and the one thing it wanted the licensed
reference for — the drum's own doublet split — §Result 11c disqualifies the
subspace estimator from supplying.

**The pattern held, and it is the most useful thing this pass produced.** Of the
seven items taken across the two passes, **six were about something other than
what they said**: N8a's normalisation made its own document's claim stronger
rather than weaker; N9's bit-exactness discipline was unenforceable; N9c's
central defect had already been fixed a commit before it was written down; N11's
analytic half was redundant and its rendered half was defeated by a filter skirt
until the estimator was calibrated against the right confound; N12a's hazard was
a product-reachable 65-second tail rather than the validator gap it described,
and its "costs nothing" rider was already implemented; N12b's plumbing was
load-bearing rather than tidying, and found six endpoints that had silently
stopped being tested. Only N13 was what it claimed to be.

The rule that follows is stronger than "measure the item before implementing
it", which the first pass wrote. It is: **an item written from reading code
records a hypothesis about a measurement nobody made, and the measurement's
first job is to re-scope the item.** Budget for the re-scoping, not for the
implementation.

### Closed on evidence — do not re-open

Each was proposed, tested and refuted. Recorded so the work is not repeated;
detail and citations in
[`physical-objective-validation.md`](docs/physical-objective-validation.md) and
[`physical-model-research.md`](docs/physical-model-research.md).

- **Exterior air loading to harmonicise the mode ratios.** Rejected in P8, argued
  back in P9 on the model's (1,1)/(0,1) being pinned at 1.588 against a recording's
  1.802, and re-closed 2026-08-01 on far better evidence: the licensed drum's
  geometry is **known**, so fixing the fundamental predicts every other mode with no
  free parameter, and the measured ratio is **1.584 against 1.594 ideal** — an
  11-cent match, ~200 cents from the air-loaded ~1.78. The 1.802 belongs to that
  drum's two-head tuning, a mechanism the model already has.
- **A tom vent (Helmholtz) resonance.** A first-principles estimate puts a 12"×9"
  tom near 30 Hz, far below the (0,1), and no measurement of one was found.
- **Bounding a ring time against the length of the recording.** Proposed twice and
  refuted twice, the second time on 2026-08-01 after Result 11a's "4.7 % of
  partials ring longer than the file" was read as a defect. It is not one. All
  twelve fall 35–40 dB inside the window, which is a T35–T40 — about twice the
  evidence ISO 3382 asks for, and more than most partials in this reference have.
  `slowestSupportedT60` already carries the right criterion: **evidence is the
  fall, not the duration.** The treatment was implemented as a probe and scored
  through `cmd/measure-objective`; the only term that moved was partial decay, and
  it moved **worse** (p90 0.535 → 0.537). A long ring time in a short file is the
  ordinary arithmetic of a decay measurement, not a fabrication. If the 358 Hz
  component should be kept out of a fit, that is a decision about what belongs in
  a **target** — it is loud, it is not at a predicted mode frequency, and a fit
  will spend budget on it — and must be argued as one, not smuggled in as an
  estimator bound.
- **The spectral-envelope residual as a band-coverage artifact.** Band-limiting to
  50 Hz–2 kHz, where the model has full modal content, buys **2 dB of 11**.
- **A fitted static body/radiation post-filter.** The topology is physically
  correct (Bank, ICMC 2007) and the falsification test still fails: 9.34 dB at five
  free parameters against a 3–4 dB criterion, and **7.81 dB with a fully free
  per-band EQ** — the absolute limit of any static filter. Worth keeping because it
  forecloses the dishonest version, where a 26–40-coefficient filter against 24
  bands drives the term to zero by construction and teaches nothing.
- **A more sophisticated formulation.** A survey of FDTD and 3-D air fields,
  waveguide meshes, the Functional Transformation Method, FEM/BEM, port-Hamiltonian
  formulations, mass-interaction and differentiable/learned synthesis found **none
  that targets the defect surviving measurement**. FDTD is dead on cost and on
  fittability; FTM _is_ this model's modal expansion for a separable circular
  membrane; a 3-D air field changes nothing about the coupling stiffness, because
  non-uniform cavity modes have zero net volume; and differentiable modal synthesis
  upgrades the **search**, which is not the ceiling — two independent runs already
  agree term for term.
- **A per-mode damping vector fitted freely.** Not refuted but pre-empted: see N3's
  sign-pattern check. A structureless result is fitted noise, and it will score
  well.

### Gated and deferred

- **P7 — snare research extension.** Gated behind a tom that sounds like a tom.
  Starting it now would build on an uncalibrated foundation and make it impossible
  to attribute a bad snare sound to its own model rather than the inherited one.
  When it starts: a clearly labelled reduced snare-contact model driven by the
  resonant head first; 1-D snare strings with distributed unilateral membrane
  contact and an energy-conserving update as a separate prototype; and any full
  2-D-heads-plus-3-D-air FDTD kept as a quality/reference path until measured WASM
  performance proves it can meet the real-time contract. The reduced musical model
  and the high-fidelity research model must have separate names, tests and
  performance expectations.
- **Extract a generic modal bank to `algo-dsp`** — only after this implementation
  has proven the API.
- **Use `algo-pde` for offline frequency-domain reference work**, not for
  audio-rate evolution. Resolve its GitHub/module-path mismatch before taking a
  direct dependency.

### Physical-path success criteria

1. Existing procedural renders and old persisted/share states are bit-for-bit
   unchanged when the physical path is not selected.
2. Physical parameters have units, bounds, documented provenance, and one
   generated Go/TypeScript description.
3. Analytic mode tests, energy/passivity tests, reference comparisons, fuzzing,
   and zero-allocation rendering all gate CI.
4. The shipped quality tier meets the measured 48 kHz WASM budget with headroom
   in the production Worker/AudioWorklet pipeline.
5. Claims distinguish analytic prediction, reduced physical approximation,
   empirical calibration, and full numerical simulation.
6. **It sounds like the instrument.** Per-mode decay, the radiated tonal balance,
   and the attack transient are each checked against a cited measurement rather
   than only against the model's own analytic targets, and no compensating output
   gain, EQ or envelope stands between the physics and the mix. P8 exists because
   criteria 1–5 were all met while criterion 6 was not.
7. **The instrument that judges criterion 6 is itself measured.** P10 exists
   because criterion 6 was assessed for months by a metric whose reproducibility
   had never been established. Any gate quoted anywhere on this path must be
   traceable to a measured floor.
