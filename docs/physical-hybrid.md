# Physical drum P8: the hybrid voice

> **The default drum changed on 2026-12-31**
> ([objective-validation Result 28](physical-objective-validation.md)). Where this
> document says "the default" or "shipped" without a later date, it means the drum that
> shipped until v0.2.0. The engine still renders that one, and its values are in
> `physical/earlier_drum_test.go`.

P8 corrects the microphone model and then changes the shape of the synthesizer:
the resolved low band stays modal, and everything above it becomes a stochastic
layer driven by the same contact force. This document covers the architectural
half. The corrected radiated sum is in
[`physical-calibration.md`](physical-calibration.md); the loss law and the cavity
fit are in that file and in [`physical-cavity.md`](physical-cavity.md).

## Why modal synthesis alone cannot do it

A membrane's mode count grows as the square of frequency,
\(N(f) \approx (ak)^2/4 - ak/2\), so the default 12-inch head at 1250 N/m needs 55
oscillators to reach 1 kHz, 240 for 2 kHz and **1570 for 5 kHz**. The voice
shipped with 48 per head and a top retained mode at 646 Hz — below the fourth
partial of a snare drum's fundamental, and with nothing at all where a stick
sounds like a stick.

Two consequences follow, and they point in the same direction:

- Buying bandwidth modally is a losing trade. Bandwidth grows only as
  \(\sqrt{N}\), so doubling the oscillator count buys 0.6 of an octave.
- Above roughly 1 kHz the modes are not individually resolvable anyway. They are
  dense, they decay fast, and they are heard as a broadband transient, not as
  pitch. Kirby and Sandler (DAFx-20) found 5 to 10 modes sufficient for the
  _sustain_ of a central strike precisely because the attack belongs to a
  separate object.

So the high band is modelled as filtered noise. This is cheaper than what the
voice ran before, not more expensive.

## Reclaiming the resonant head

`Head.AxisymmetricOnly` retains only the m = 0 modes, and on the resonant head
it is **bit-exact** rather than an approximation. Nothing can excite an m > 0
resonant mode:

- the strike force is added only to batter modes;
- the cavity is the only path between the heads, and it couples through the
  swept area, which is exactly zero for every m > 0 mode.

Their displacement, their contribution to the Berger strain measure and their
stored energy are therefore exactly zero for all time. Removing them changes the
rendered output not approximately but not at all, which
`TestAxisymmetricResonantHeadIsBitExact` asserts by comparing two renders sample
for sample. The resonant head goes from 48 oscillators to **4**.

Two details worth keeping in mind:

- The comparison uses `==`, not the bit patterns. The only arithmetic difference
  is that several accumulators receive fewer additions of exact zero, and
  \(x + 0\) equals \(x\) for every \(x\) — but it maps \(-0\) to \(+0\), so a
  fully silent stretch can legitimately differ in the sign of its zero.
- The filter runs **after** mode selection, not during it. `generateHeadModes`
  fills a slot budget, so skipping m > 0 candidates inside the selection loop
  would free their slots and the loop would refill them with higher-order
  axisymmetric modes — modes that do drive the cavity. That is a different
  instrument, not a cheaper one.

## Spending the reclaimed budget

`Quality.ModeLimit()` is the batter head's budget, and only the batter head's: the
resonant head runs the same selection, keeps only the modes the enclosed air can
reach, and is then truncated to its own budget, `ResonantModeLimit`. The tiers
doubled once the second full bank stopped being computed and discarded.

| Tier     | Batter | Resonant, lumped cavity | Resonant, shipped six-state cavity | Top batter mode |
| -------- | ------ | ----------------------- | ---------------------------------- | --------------- |
| Draft    | 48     | 4                       | 20                                 | 929 Hz          |
| Standard | 96     | 6                       | 24                                 | 1310 Hz         |
| High     | 160    | 8                       | 24                                 | 1662 Hz         |

The top-mode column is at the retuned 1250 N/m default; before it those were 646,
915 and 1166 Hz. Raising the tuning raises the whole mode series, so the same
budget reaches 1.44 times higher — which is where the room to move the attack
layer above the modal band came from.

The resonant column grew when P9/M2 gave the transverse cavity modes a coupling
path to the \(m = 1\) and \(m = 2\) families — the reachable set went from
\(\{0\}\) to \(\{0,1,2\}\) and the same 96-slot selection went from leaving 6
modes to leaving 28. The reachability reduction is still exact; what is new is
that the second budget then truncates it, which is not.

`ResonantModeLimit` exists because one number was sizing two banks that are
excited by different things. The batter head is struck and heard, so its budget
buys bandwidth and belongs on a quality tier. The resonant head is only ever
driven through the air, so the span worth covering is the cavity's, which is a
property of the shell. Sharing the tier's number was accidental rather than
designed, and it showed once the cavity setting started deciding the resonant
head's size.

The default of 24 is the smallest budget that straddles both transverse cavity
resonances: the cavity's \((1,1)\) pair at 660 Hz sits between the resonant
\((1,2)\) at 472 Hz and \((1,3)\) at 685 Hz, and its \((2,1)\) pair at 1094 Hz
between \((2,4)\) at 1001 Hz and \((2,5)\) at 1213 Hz, the 23rd and 24th
oscillator of the reachable bank. Below 12 the \((1,3)\) straddle is missing and
the P9/M2 mechanism itself is 3 dB wrong; the value is measured against the
mechanism in `DefaultResonantModeLimit`'s note.

Truncating from 28 to 24 is a real change to the instrument, unlike the
reachability filter, and a small one: broadband RMS and peak at the shipped pickup
both move by less than 0.001 dB, the small-signal transfer function moves by
0.019 dB RMS over 20 Hz–4 kHz with a worst point of 1.08 dB at 1376 Hz, and the
13.1 dB modal-versus-lumped feature at 657.5 Hz that P9/M2 exists for reads
13.16 dB instead of 13.13 dB.

A lumped cavity leaves 4, 6 and 8 axisymmetric modes at the three tiers, all far
below 24, so the budget never binds on a migrated v1–v10 document and those still
render bit-identically — verified sample for sample against a `git worktree` at
the pre-P9/M2 commit, at all three tiers.

Measured on `js/wasm` under Node with 512-sample chunks, retriggering at full
velocity before every chunk so the nonlinear solve never idles:

| Configuration           | Oscillators | x real time |
| ----------------------- | ----------- | ----------- |
| before P8 (48 + 48)     | 96          | 1.48        |
| Standard, worst case    | 102         | **1.66**    |
| Standard, decaying tail | 102         | 3.90        |
| High, worst case        | 168         | 1.43        |

Standard now covers twice the mode count of the old default, plus a high band the
old default did not have at all, for slightly _less_ cost than before. Render
still allocates nothing.

Re-measured after the attack layer became three bands, since that tripled its
per-sample filtering: 1.70, 1.81 and 2.19 times real time over three runs at 102
oscillators, still with zero allocations. The 1.66 above is inside that spread and
is kept as the conservative figure. Two extra biquads and two extra one-pole
envelopes are a rounding error beside a hundred oscillators and a nonlinear solve,
which is what the measurement says as well as what the arithmetic predicts.

Those four rows predate the modal cavity and are all `ModeCount = 1`. On a second,
busier machine, so absolute figures are not comparable with the table above but
before/after pairs measured back to back on it are, with medians of five
interleaved runs of `BenchmarkNonlinearDoubleHeadActive48k`:

| Configuration              | Oscillators | host  | `js/wasm` |
| -------------------------- | ----------- | ----- | --------- |
| Standard, lumped cavity    | 102         | —     | 2.56      |
| Standard, before the split | 124         | 4.638 | 1.443     |
| Standard, with the split   | 120         | 4.750 | 1.496     |
| High, before the split     | 198         | —     | 1.035     |
| High, with the split       | 184         | —     | 1.146     |

So the split is worth 3.7 % at Standard and 10.7 % at High on `js/wasm`, which is
a real improvement and nowhere near a fix: the shipped six-state cavity still
costs 42 % of the lumped model's headroom, and scaling the 1.66 figure above by
the measured ratio puts the Standard worst case near 0.97× real time against 0.94×
before. The budget split was made for the structural reason, not this one, and the
remaining cost is the transverse cavity's own — it wants attacking as an
optimization rather than by shrinking the instrument further. Render still
allocates nothing.

> **Superseded by measurement, 2026-07-31.** The 0.97× above is a projection, and
> the nonlinear mode coupling landed before anyone collected on it. Measured
> directly at 120 oscillators with the coupling enabled at its shipped 256
> coefficients, the Standard retrigger worst case is **0.70× real time** on
> `js/wasm` (2.06× on host), against 1.40× with the coupling off. The
> fixed-point iteration count barely moved — 2.404 to 2.491 — so the cost is the
> coupling's table walk, not the physics, and it is the subject of PLAN N9.
> The two-voice figure below is stale by the same factor. Standard is currently
> below real time on `js/wasm`; Draft is the shipped answer until N9 lands.

Do not use the decaying-tail row for this comparison. That benchmark is bimodal:
once the modes decay into subnormal range the arithmetic falls off the fast path
and the figure swings by more than the effect being measured. The retrigger worst
case is the number to trust.

The honest caveat: both Tom tracks can select the physical model, and two
simultaneous physical voices at Standard sit at about 0.8 times real time in the
worst case. That was already true before this work — 0.74 — so this is an
improvement rather than a fix, and Draft exists for it.

## The attack layer

`Attack` is three bands of noise, driven by the contact force and each decaying at
its own rate.

### Why three, and not one

It shipped as one band with one fitted 20 ms release, and it sounded like a hiss
laid over the drum rather than like the drum's own attack. Two things were wrong
with it, and both are measurable.

**The release was far too long.** A one-pole 20 ms release is a 138 ms \(T_{60}\).
The head's own loss law, extrapolated into the band the layer stands for, gives:

| Frequency | \(\gamma\) | \(\tau\) | \(T_{60}\) |
| --------- | ---------- | -------- | ---------- |
| 1 kHz     | 46.3 /s    | 21.6 ms  | 149 ms     |
| 2 kHz     | 92.1 /s    | 10.9 ms  | 75 ms      |
| 5 kHz     | 232.3 /s   | 4.3 ms   | 30 ms      |
| 8 kHz     | 376.2 /s   | 2.7 ms   | 18 ms      |

So the layer rang about twice too long at the bottom of its range and seven times
too long at the top. Broadband noise held that far past the strike does not fuse
into the attack; it is heard as a separate source, which is exactly the complaint.

**And it was one rate for the whole span.** Constant \(Q\) means the absolute
decay rate rises with frequency, so the top of this band genuinely dies several
times faster than its bottom. A single release cannot express that, and the
version that had one made 8 kHz sustain as long as 1 kHz — something no membrane
does.

### How it works now

- **Excitation** is the contact force sample the modes see, so the layer has the
  strike's timing and size without a second trigger. It does not have the strike's
  colour. The bands are fixed filters, so force sets only their gain, and an
  earlier version of this document was wrong to say that a harder stick gives a
  brighter burst for free. See
  [How the layer follows the strike](#how-the-layer-follows-the-strike).
- **Bands** sit at 0.4, 1 and 2.5 times `Attack.CentreHz`, each a bandpass with
  `Attack.QualityFactor` defaulting to 0.7. That is 1.9 octaves wide against a
  spacing of 1.3 octaves, so the three overlap; at Q = 1 their edges would just
  meet. Broad on purpose: this stands in for a dense
  thicket of unresolved modes, so a resonant peak would be a worse lie than a
  gentle hump.
- **Envelopes** are one per band, a one-pole release charged by the contact force,
  so each burst outlasts the 5.5–8 ms contact the way a struck head's high band
  does. Their rates are **derived, not fitted**: each is the batter head's own
  structural loss law evaluated at that band's centre wavenumber, so the layer is
  an extrapolation of the mode series rather than an effect bolted beside it. At
  the default that gives 94 ms \(T_{60}\) at 1.6 kHz, 37 ms at 4 kHz and 15 ms at
  10 kHz.

  `Attack.DecayScale` is a dimensionless multiplier on all three, defaulting to 1.
  It exists only because the loss law is being read past the range it was fitted
  in.

  `DAMP`, the strip `DEC` and `D.TILT` now all reach the layer for free, because
  they are applied to the head before the rates are read off it. `D.TILT` in
  particular _does_ apply now: three bands at different rates are a shape to tilt,
  where the single band it replaced was not.

- **Placement** starts above the modal band. `Attack.CentreHz` defaults to 4 kHz,
  putting the lowest band at 1.6 kHz against a top retained mode of 1310 Hz. At
  the 3 kHz it shipped with, that band landed at 1.2 kHz — _inside_ the modal
  band, which is both a double count and the wrong texture, because that region is
  heard as pitch rather than as hiss. `TestAttackLayerStartsAboveTheModalBand`
  keeps the two halves of the voice from describing the same frequencies.

- **Level** is fitted, like the near-field scale, and measured in the 43 ms attack
  window against the strongest low partial:

  | `LevelRelative` | 1–2 kHz | 2–5 kHz | 5–10 kHz | voice peak |
  | --------------- | ------- | ------- | -------- | ---------- |
  | 0               | −45.5   | −77.7   | −94.5    | 0.435      |
  | 0.02            | −37.9   | −39.1   | −40.6    | 0.503      |
  | **0.05**        | −31.6   | −31.1   | −32.7    | 0.616      |
  | 0.1             | −26.1   | −25.0   | −26.6    | 0.803      |

  The first row is the defect this layer exists to fix: with modal synthesis alone
  there is nothing above 2 kHz within 75 dB of the fundamental. Three summed
  envelopes are about three times as loud as one for the same number, so the
  refitted default is 0.05 where the single-band version used 0.1.

  The number is fitted at 48 kHz and means the same loudness at any rate. It did
  not always: the envelope sums the force once per sample while the noise spreads
  its power up to Nyquist, so the layer grew as the square root of the rate and was
  3 dB too loud at 96 kHz. `attackRateGain` divides that out and is exactly 1 at
  48 kHz. `TestAttackLevelDoesNotDependOnTheSampleRate` holds it.

### Determinism

The noise source is xorshift64\*, one word of state, seeded from a constant and
rewound by `Reset`. This is not a detail: much of the suite compares renders
exactly, and a global random source would break those comparisons in a way that
only appears sometimes. `TestAttackLayerIsDeterministic` pins it, including that
`Reset` rewinds the sequence, so a second hit on one model matches a first hit on
a new one.

Repeated hits within one render are _not_ identical, which this document used to
claim. A strike does not rewind the sequence, only `Reset` does, so each hit draws
the next stretch of it.

### How the layer follows the strike

Two fields shape the layer's level. Both are zero by default, which is the sound
described above.

| Field              | Unit      | Meaning                                                                               |
| ------------------ | --------- | ------------------------------------------------------------------------------------- |
| `StrengthExponent` | none      | the layer gains a factor \(v^p\), with \(v\) the normalized strike velocity           |
| `TiltDBPerOctave`  | dB/octave | tilts the three bands against each other about the middle one; negative is the darker |

**Why a strength law.** A tom brightens as it is hit harder. Measured on the
seventeen head-strike series of the local reference packs (8, 10 and 12 inch, all
tunings; first 43 ms, energy relative to 60–1000 Hz, hardest quarter of the takes
minus the softest):

|                                     | 1–2 kHz | 2–5 kHz | 5–10 kHz |
| ----------------------------------- | ------- | ------- | -------- |
| committed series `tt08x08/lp/hd`    | +5.4    | +7.4    | +11.8 dB |
| median of 17 series                 | +2.8    | +4.9    | +7.4 dB  |
| series that rise                    | 14      | 16      | 16       |
| model as shipped, velocity 0.1 to 1 | −5.4    | −5.2    | −5.0 dB  |
| the same with \(p = 0.7\) [^layer]  | +7.2    | +7.5    | +7.6 dB  |

[^layer]:
    With the derived pickup weight, \(d_1 = 0.15\) m/s, `LevelRelative` 0.015,
    `TiltDBPerOctave` −6 and `QualityFactor` 1. The exponent alone sets the change.

Dahl finds the same on five toms: the spectrum above about 1 kHz falls by 25
dB/octave at _pp_ and by 16 at _ff_
([TMH-QPSR 38(1), 1997](https://www.speech.kth.se/qpsr/1997/1997_38_1_059-065.pdf),
Table 3). A layer proportional to the force falls behind instead, because the modes
grow a little faster than the force.

The reference takes are normalized to their peak, so they show the sign and not the
exponent. That comes from two sample sets whose files keep their level. Against its
own low band, the 2–5 kHz band of the first SM Drums tom gains 0.32 dB per dB and
its 5–10 kHz band 0.48, over 20 dB. Four channels of two Naked Drums toms give −0.04
to 1.2 and 0.5 to 2.2. The model gives −0.2 with \(p = 0\), +0.13 with 0.5, +0.28 with 0.7
and +0.50 with 1. One exponent moves all three bands together, where the recordings
spread by about 5 dB between them; the model does not express that.

**Overlapping strikes.** The factor is applied to the contact force on its way into
the envelopes, not to the output, so a new strike never rescales what an earlier one
left ringing. Strikes whose contacts overlap share a gain, the mean of their own
gains weighted by velocity. That is exact when they land together and never outside
the range of the two otherwise.

**Why a tilt.** In the 12-inch recordings the band energy falls by 8 to 14 dB from 1–2 to
5–10 kHz, in the SM and Naked sets by 0 to 5. The shipped layer rises by 4. First-order
band skirts limit what a tilt can do about it: past −6 dB/octave the skirt of the
lowest band is what is left at the top, and it brings that band's slower decay with
it.

### What the recordings say about the decay

Less than they seem to. The reference series ring for 146–217 ms (\(T_{60}\)) at
5–10 kHz, three times the layer. But so do strikes on the _rim_, at 180–205 ms, and
the figure does not follow the tuning or the size of the head as every head loss
does. A decay that is the same for every drum and for no drum at all belongs to the
room. Above 5 kHz these recordings bound the layer's decay from above and do not
measure it.

The rest of the gap is the loss law's, not the layer's. The resolved partials of the
committed takes ring for 190–290 ms at 2–2.8 kHz, which is \(d_1\) of 0.10 to 0.17 m/s
rather than the shipped 0.43, and the same room bounds that from above. With
\(d_1 = 0.15\) m/s the layer reaches 245 ms at 2–5 kHz (recorded 180–503) and 198 ms at
5–10 kHz without any change of its own; with a tilt of −6 dB/octave the skirt of the
lowest band makes the second figure 239 ms, already longer than any recording. So
`DecayScale` stays the only decay control, and it should not be raised to follow the
recordings.

### Termination

The layer's envelope enters `IsActive`. It has to: the voice stops calling `Tick`
the moment `IsActive` reports false, and a layer whose release outlasts the modal
energy threshold would otherwise be cut off mid-burst.

## Controls

Two additions to the physical bank, appended at indices 16 and 17:

| Control | Field                  | Range        | Default |
| ------- | ---------------------- | ------------ | ------- |
| ATK.L   | `Attack.LevelRelative` | 0–0.15       | 0.05    |
| ATK.T   | `Attack.CentreHz`      | 500 Hz–8 kHz | 4 kHz   |

App-state format version 12 widened both physical banks for them. Version 13
changes no bytes at all: `ATK.L`'s range narrowed from 0–0.3 to 0–0.15 with the
three-band refit, so a stored position has to double to keep meaning the same
level, and a position still sitting on v12's detent moves to the new default
instead — the same two-rule shape `migrateStrikeRadius` uses, and Tom 2's bank
gets it too. Versions 10 and 11 keep their own 16-slot width, so links written by
either still decode.

## Validation

The P8 suite covers:

- bit-exact equality between the full and axisymmetric-only resonant head, and
  separately that no m > 0 resonant mode ever leaves zero while the axisymmetric
  ones are excited — so a failure says which half broke;
- audible content in 1–2 kHz and 2–5 kHz with the layer on, and its absence
  below 60 dB with the layer off, so the layer cannot be quietly removed;
- each band's release matching the loss law at its own centre, and each band
  decaying strictly faster than the one below it, so the layer cannot go back to
  ringing at one flat rate;
- the lowest band sitting above the top retained mode;
- bit-identical renders from two fresh models and across `Reset`;
- the layer scaling with velocity, and keeping the voice active while it rings;
- exact silence when disabled or at zero level, with the radiated sum falling
  back to the batter term alone;
- product level within [0.70, 0.95] at velocity 1 with no compensating gain in
  the voice — the assertion that keeps `physicalTomOutputGain` deleted;
- zero render allocations, unchanged.

## What is deliberately still missing

The bands have fixed centres, and `TiltDBPerOctave` sets their relative levels once
for all strikes. A real high band changes its tilt with strike position and strength
and during the decay, and none of that is modelled. Neither does the layer know where
the microphone is: moving the pickup away weakens the modes and leaves the layer as
loud as it was, so `LevelRelative` belongs to one microphone distance. The layer is a
reduced model of unresolved modes, not a claim about them.

## The high band is not where the model's deficiency lives

It is tempting to read the sections above as saying the voice's remaining error
is above the top retained mode, in the region only this layer covers. **It is
not**, and the point has been re-measured on the current sixteen-take target:
band-limiting the spectral-envelope error to 50 Hz–2 kHz, where the model has
full modal content, moves it only from **14.29 to 11.70 dB**. The band-coverage
hypothesis is real and worth 2.59 dB; the rest is inside the modal band.

So widening the attack layer, or moving it, is not the lever. The residual is
time-varying and lies substantially in the modal band — see
[`physical-objective-validation.md`](physical-objective-validation.md) for the
current residual budget and falsification tests. N3's proposed single-mode
damping correction was itself falsified, so this bounds the attack layer without
claiming a unique repair.
