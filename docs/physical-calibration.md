# Physical drum P2 calibration

> **The default drum changed on 2026-12-31**
> ([objective-validation Result 28](physical-objective-validation.md)). Where this
> document says "the default" or "shipped" without a later date, it means the drum that
> shipped until v0.2.0. The engine still renders that one, and its values are in
> `physical/earlier_drum_test.go`.

This document records the implemented loss/radiation model, the offline
analysis workflow, and the provenance and limits of the repository's first
physical-drum reference set.

## Modal loss

For mode \(i\), with membrane wavenumber \(k_i\), the amplitude decay rate is

\[
\gamma_i =
d_0 + d_1 k_i + d_2 k_i^2 +
d_\mathrm{rad} R_i^2 +
\Delta_i.
\]

- \(d_0\), \(d_1\) and \(d_2\) are the three structural-loss parameters stored
  on `Head`.
- \(R_i\) is the mode's radiation amplitude described below.
- \(d_\mathrm{rad}\) keeps radiation loss distinct from structural loss. It is a
  fitted stand-in. `AirLoad.RadiationScale` computes the radiation loss from the
  geometry instead, and most of the axisymmetric modes' share acts on both heads
  together; see [`physical-cavity.md`](physical-cavity.md#radiation-belongs-to-the-pair).
  With it on, \(d_\mathrm{rad}\) and the \((0,1)\) correction below should be zero.
- \(\Delta_i\) is an optional correction keyed by azimuthal and radial mode
  order. It is zero unless a measured fit supplies a residual.

`Mode` exposes all five terms separately as well as their sum. A negative total
is rejected. The exact state transition uses \(\gamma_i\) directly, and the
analytic amplitude-decay target is

\[
T_{60,i} = \frac{\ln(1000)}{\gamma_i}.
\]

### Why the \(k^1\) term exists

\(d_1\) carries constant \(Q\), and nothing else in the law can. On a membrane
\(\omega \approx ck\), so the fraction of critical damping is

\[
\zeta_i = \frac{\gamma_i}{\omega_i}
\approx \frac{d_0}{ck_i} + \frac{d_1}{c} + \frac{d_2 k_i}{c},
\]

whose only frequency-independent contribution is the middle term: choosing
\(d_1 = \zeta c\) fixes \(\zeta\) across the whole mode series, while \(d_0\)
alone gives \(T_{60}\) independent of frequency and \(d_2\) alone gives
\(T_{60} \propto 1/f^2\). Measured membrane behaviour is \(T_{60} \propto 1/f\).

> **The committed reference does not show that**, and the whole choice below rests
> on it. The licensed 8" × 8" tom's ring time falls as \(T_{60} \propto f^{-0.70}\)
> over 227 Hz–2.9 kHz — between the \(f^{-1}\) this
> paragraph asserts and the \(f^{0}\) a \(d_0\)-dominant law gives. Anchored at
> 240 Hz, constant \(\zeta\) predicts 102 ms at 2.6 kHz against a measured 207 ms.
> The law is not wrong in kind; it is about twice too steep. The medium-pitch set
> that was the reference until 2026-08-01 gives an exponent near **zero** on the
> same measurement, so the two tunings of one drum disagree, and neither supports
> \(1/f\).
>
> The measurement, its mode identification, the window checks and the two
> estimator defects they exposed are
> [`physical-objective-validation.md` §Result 11a](physical-objective-validation.md),
> which supersedes §Result 10's \(f^{-0.52}\) — that was measured through the
> pre-N17 window, which truncated the low partials and flattened the slope;
> what to do about it is [P10/N3](PLAN.md), which is waiting on a fit against
> that reference. Nothing below has been changed yet, and one recording would not
> be enough to change it.

The reference set uses \(\zeta = 0.72\,\%\), so \(d_1 = 0.4303\) m/s on the
batter (\(c = 59.76\) m/s) and \(0.4644\) m/s on the resonant head
(\(c = 64.50\) m/s), with \(d_0\) reduced to a small floor. The retained band
then holds \(\zeta\) between 0.73 % and 0.80 %.

0.72 %, not the 1.1 % this was first calibrated at, and the reason is in
[the tuning section](#tuning-and-constant-q) below: \(d_1\) used to be an
absolute constant, so \(\zeta\) drifted as the tuning knob moved, and 0.72 % is
what it happened to reach at the tuning that was reported as sounding right.

**Recorded toms lose about a third of that.** Over 15 tunings in the local 8, 10
and 12 inch packs, the 611 partials above 1 kHz with a clean decay have a median
\(\zeta\) of 0.21 %, and the largest is 0.62 %. \(\zeta = 0.25\,\%\), which is
\(d_1 \approx 0.15\) m/s with \(d_0 = d_2 = 0\), is the value they support.

The batter's \((0,1)\) carries a \(\Delta = 24.6\) /s correction and the
resonant head's \(26.4\) /s, putting both near \(\zeta = 3.4\,\%\) at the
default tuning — a \(T_{60}\) of 213 ms, which is the number the correction is
actually anchored to.

**That correction is misplaced.** It was justified by the fundamental losing
energy "into the cavity and the opposite head", but the cavity is an explicit
conservative coupling and passes energy on without losing any. The number comes
from a snare drum (Skrodzka et al. 2006, 5.07 % at 224 Hz). Real toms ring at the
fundamental: 2.5 s at 116 Hz (Gärder 2005, 14-inch, on a stand) and 3.2 s at 118 and
134 Hz in the local 12-inch pack. What a two-headed drum does lose quickly is the
_other_ (0,1) branch, the one with both heads moving inward, which radiates as a
monopole. The correction damps both. With `AirLoad` on and the correction gone,
the lower branch of a 12-inch drum with \(d_1 = 0.15\) rings 2.9, 2.3, 1.2 and 1.0 s
at 118, 134, 177 and 189 Hz, where the recordings give 3.2, 3.2, 0.7–0.9 and 0.5 s,
and the upper branch 0.1–0.3 s. On the committed 8-inch set the model gives 0.75–0.96
s for the 240 Hz fundamental, against 1.1 s measured.

The default 12-inch head's lowest mode is 150.10 Hz with a 0.21 s analytic
amplitude \(T_{60}\); its highest retained mode, at 1310 Hz once the reclaimed
resonant-head budget went to the batter head, decays in about 0.11 s. These are
model targets, not claims about a commercial drum.

### What a smooth loss law cannot reach

The law is smooth in \(k\) — \(d_0 + d_1k + d_2k^2\), plus a radiation term that
is itself a smooth function of the mode's own \(ka\). That is a structural limit,
and it has now been measured rather than assumed. Fitting the best smooth power
law to a real tom's own measured \(T_{60}\)s leaves **0.677** in log-decay error,
while the fitted model already reaches **0.573**. So no choice of \(d_0\),
\(d_1\), \(d_2\) and \(d_\mathrm{rad}\) can reach the 0.25 decay gate: the model
is already past the ceiling a smooth \(\gamma(k)\) imposes, and adding terms to
the polynomial is not the way forward.

The missing freedom is **structured, not free-per-mode**. A two-headed drum
splits each head-pair mode into an in-phase and an out-of-phase member, and for
\(m = 0\) the squeezing member is heavily damped by radiation where the sliding one
is not. `AirLoad` carries that as a loss on the net flow of the pair. For \(m > 0\)
the two members radiate nearly alike and the same mechanism gives no alternation.
A fitted per-mode damping vector stays rejected.

The 0.25 gate is itself not a reachable target, for a reason that has nothing to
do with the loss law: the objective disagrees with itself by more than that when
the same hit is scored through two coincident microphones. See
[`physical-objective-validation.md`](physical-objective-validation.md).

## Tuning and constant Q

`RetuneTension` sets a head's tension and rescales \(d_1\), \(d_2\) and the
mode decay corrections by \(\sqrt{T_\mathrm{new}/T_\mathrm{old}}\), because
each of them is proportional to the wave speed:

- \(d_1\) *is* \(\zeta c\), by the argument above;
- \(d_2\) is the same statement one order out in \(k\);
- the \((0,1)\) correction stands for a coupling loss, which is a fraction of
  that mode's own \(\omega\).

\(d_0\) is a frequency-independent floor and does not move.
`RadiationLossPerSecond` also stays put, because its frequency dependence lives
in the radiation amplitude it multiplies rather than in the coefficient.

**Real toms do not hold \(\zeta\) constant.** Above 1 kHz it falls as the drum is
tuned up, from 0.245 to 0.185 % over three 8-inch tunings and from 0.31 to 0.14–0.23 %
over four 12-inch ones, close to \(1/c\). That is a fixed \(d_1\): the loss at a given
\(k\) does not grow with the tension, which fits tension storing energy without
dissipating any. What does grow is radiation, for \((0,n)\) in proportion to \(T\), and
`AirLoad` computes it. The rule that belongs with `AirLoad` is therefore to change
the tension and leave every loss coefficient alone. The evidence is thin (the pitch
of the lowest partial stands in for the tension, and three high 8-inch tunings do
not follow), and the scaling below is what ships.

Without this the tuning control is secretly a sustain control. Measured on the
coefficients the model shipped with, tuning the batter head across `B.TUNE`'s
range gave:

| \(T\) (N/m) | \(c\) (m/s) | \(\zeta\) | \((0,1)\) | \(T_{60}\) of a 300 Hz partial |
| ------------- | ------------- | ------------ | ----------- | -------------------------------- |
| 150           | 20.70         | 2.20 %       | 52.0 Hz     | 0.166 s                          |
| 600 (shipped) | 41.40         | 1.10 %       | 104.0 Hz    | 0.313 s                          |
| 1400          | 63.25         | 0.72 %       | 158.9 Hz    | 0.423 s                          |

Turning the drum up therefore made it ring half again as long as well as higher,
and the report that it "only sounds good at high `B.TUNE`" was in part a report
about that. `TestRetuningHoldsConstantQ` now pins \(\zeta\) across the whole
range, and `TestRetuningMovesPitchAndNotMuchElse` states the same property the
way a player would: four times the tension is twice the pitch and half the
\(T_{60}\), so the number of cycles the drum rings for does not change.

The default tension moved with it, from 600 N/m to 1250. (Both pitches quoted here
are those of a membrane without air. With `AirLoad.MassScale` at 1 and a rigid
cavity, 1250 N/m gives 120 Hz, inside the 98–131 Hz the Tune-Bot guide lists for a
12-inch tom, and 150 Hz takes 1950 N/m.) At 600 the 12-inch
batter head's fundamental is 104 Hz, which is a floor tom rather than a rack
tom; the drum only began to read correctly near the old ceiling of 1400. The
range is now 300–3500 N/m, or 75–251 Hz, so the usable pitch sits mid-travel
instead of against the stop.

That value is corroborated twice from outside this repository, which matters
because tension is otherwise the parameter with the least external anchoring.
Fletcher & Rossing Fig. 18.11 gives **351 N/m** for a 33 cm tom head "at the low
end of the normal playing range", and an independent derivation for a 13-inch
10-mil head gives **420 N/m**. Both are consistent with a shipped 1250 N/m at a
tuning well above the low end — a factor of three in tension is
\(\sqrt 3\) in frequency, about nine and a half semitones.
Neither is a measurement of this drum, so they bound the default rather than set
it.

## Configuration schema

The physical configuration schema is version 9. Version-1 configurations are migrated by
filling the P2 radiation and microphone defaults; version-2 linear double-head
configurations migrate with P4 nonlinearity disabled so their sound is
unchanged; version 3 migrates with full cavity coupling, preserving its
previous equations; version 4 migrates with zero tension asymmetry, preserving
its ideal circular-head modes exactly; version 5 migrates with \(d_1 = 0\) and
its decay corrections untouched, which reproduces its flat damping — including
its 2.21 s fundamental — exactly; version 6 migrates with the cavity stiffness
scale set to 1, the rigid-enclosure value it derived. That last one is the only
migration in the chain whose compatibility value is not the zero value, so it has
to be written explicitly: an absent `stiffnessScale` decodes to 0, which is the
uncoupled limit rather than the old sound. See
[`physical-cavity.md`](physical-cavity.md) for why new configurations do not use
the rigid value. Version 7 migrates onto the corrected radiated sum with the
near-field mixture at zero, which is the exact absence of that term rather than
a broken value, and onto the recalibrated output gain. It also supplies the
attack layer that versions 1 to 7 never had, switched off; until it did, no
genuine document from those versions decoded at all. Version 8 migrates onto
the multi-band attack layer; its `decaySeconds` is dropped rather than mapped,
because an absolute release has no image in a set of rates read off the loss law.

Version 8 documents keep their own tuning. Tension and the loss coefficients
quoted against it are the document's measured content, so migrating them would
retune a saved drum; only new configurations start from the retuned default.
`TestDecodeConfigMigratesVersionEightKeepsItsTuning` pins that.

## Radiation and microphone response

The observable is **volume acceleration**, because far-field pressure from a
compact source is \(p = \rho\ddot V/4\pi r\) with no further frequency
dependence. The head-point diagnostics remain the modal sum weighted by the
circular mode shape at the pickup projection; the microphone signal does not use
that mode shape at all — a near-field point shape and a far-field efficiency are
different objects, and multiplying them nulls modes arbitrarily as the microphone
moves.

### The far-field term

The Rayleigh integral of one circular mode against the observation direction is a
Lommel integral, and because \(J_m(z_{mn}) = 0\) by construction it collapses to
a closed form with nothing left over:

\[
G_{mn} =
2\pi R^2 \, z \, J_{m+1}(z) \, \frac{J_m(u)}{z^2 - u^2},
\qquad
u = \frac{\omega_{mn} R}{c}\sin\theta .
\]

Two properties carry the physics:

- at \(u = 0\) it is *exactly* the swept area \(2\pi R^2 J_1(z)/z\) for m = 0 and
  exactly zero for m > 0, so an on-axis microphone hears the axisymmetric modes
  and nothing else, which is the correct and measurable result;
- \(J_m(u) \sim (u/2)^m/m!\) for small \(u\), so multipole cancellation comes out
  of the integral instead of being approximated by a rolloff exponent.

The observation angle comes from the microphone geometry already in the
configuration, \(\sin\theta = r_\mathrm{mic}/\sqrt{r_\mathrm{mic}^2 + d^2}\).
Because a membrane carries waves far slower than air does, \(u/z\) is bounded by
\(c_\mathrm{membrane}/c_\mathrm{air}\) — about 0.12 here — so the denominator
cannot vanish for any real head. The coincidence limit \(\pi R^2 J_{m+1}(z)^2\)
is implemented anyway rather than dividing by something unchecked.

The compact approximation is good to \(ka\) of about 3, which covers the retained
band.

### The near-field term, and why it is needed

The far-field term alone is not what a tom microphone hears. Measured on the
default configuration, multipole cancellation leaves every m > 0 mode at least
23 dB down even with the microphone against the head — correct for a distant
microphone, because a 12-inch head below 600 Hz really is nearly a monopole, and
wrong for the close one a tom is actually recorded with, at \(d/a\) of about a
third.

What a close microphone picks up there is the part of the field that never
radiates. For a structural wave slower than sound that part is evanescent,
decaying as \(e^{-k d}\) with the mode's own structural wavenumber, so higher
modes fade out of it faster than low ones; its shape at the microphone is the
mode shape. Under `PickupTwoTerm`, which is the default, the weight is therefore a
**sum of two terms**, not a product:

\[
W_i = G_{mn}\,D_m(\phi)\,\frac{1}{1+d/a}
\;+\;
s_\mathrm{nf}\,2\pi R^2 e^{-z_{mn} d/R}\,\Phi_i .
\]

\(D_m(\phi) = \cos m(\phi-\phi_0)\) or \(\sin\) is the far-field azimuthal
pattern, which depends on the microphone's angle and never on its radius — the
polar dependence lives in \(u\). \(\Phi_i\) is `PickupShape`, which is the right
object here and only here. `Pickup.NearFieldScale` is \(s_\mathrm{nf}\), and it was
fitted. This document used to say that it had to be, because the effective area of an
evanescent patch could not be computed. It can: see the next section. The
exponential carries this term's whole distance
law, so the geometric spreading factor deliberately does not appear in it.

Both terms multiply the same per-mode acceleration, so the weight stays one
precomputed scalar and the per-sample cost is unchanged.

The fitted result at the shipped close-microphone geometry — 0.65 of the radius,
30 mm up — is a partial structure of (0,1) 0 dB, (1,1) −7.1 and −10.4, (0,2)
−8.5, (2,1) −9.3 and −17.5, falling to −34.5 dB at the top of the retained band.

### The derived weight, `PickupRayleigh`

A structural wave slower than sound with displacement \(w\) and wavenumber \(k_s\)
drives an evanescent field above it. The surface condition
\(\partial p/\partial z = -\rho\ddot w\) fixes its size,

\[
p = \frac{\rho\,\ddot w}{k_z}\,e^{-k_z d},
\qquad k_z = \sqrt{k_s^2 - k^2} \approx z_{mn}/R ,
\]

in phase with the acceleration, as the far field of a compact source is before its
travel time ([MIT 13.811, lecture 3](https://ocw.mit.edu/courses/2-067-advanced-structural-dynamics-and-acoustics-13-811-spring-2004/lect_3_5.pdf),
after Williams, _Fourier Acoustics_, 1999, ch. 2). In the units of \(W\) this is the
near-field term above with \(s_\mathrm{nf} = 1/z_{mn}\): a different number for every
mode. A constant scale of 1 is 7.6 dB too strong at (0,1) and 20 dB at (6,1), so it
overstates exactly the modes with many nodal diameters.

Adding the corrected near field to the far field is still not right. Between the two
lies the field of the rim, and where the two terms nearly cancel the sum misses it: at
the 0.32 pickup radius the product uses it puts (1,2) 14 dB too low. Both terms are
limits of one integral, however, and that integral costs little. It is the Rayleigh
integral in King's wavenumber form,

\[
W_{mn} = R \int_0^\infty G_{mn}(qR)\, J_m(q\,r_\mathrm{mic})\,
\frac{e^{-\gamma d}}{\gamma}\, q\, dq,
\qquad \gamma = \sqrt{q^2 - k^2},
\]

with \(G_{mn}\) the closed form above. `Pickup.Model = "rayleigh"` selects it and
ignores `NearFieldScale`. The weight keeps the magnitude of the complex pressure, since
partials are heard separately, and its sign.

It is checked against a boundary-element solution that shares only the mode shape with
it: a closed rigid cylinder of the drum's size whose top moves in one mode, in free
air, at two head sizes and twelve microphone positions (0.32, 0.65 and 0.85 of the
radius; 1, 3, 10 and 30 cm). Error of the balance relative to (0,1), over the first ten
modes and everything within 35 dB of the fundamental:

| weight                       | rms    | worst   |
| ---------------------------- | ------ | ------- |
| two terms, scale 1 (default) | 6.7 dB | 20.2 dB |
| two terms, scale \(1/z\)     | 4.2 dB | 26.8 dB |
| `PickupRayleigh`             | 1.4 dB | 3.0 dB  |

What is left is the baffle, which the integral assumes and a drum does not have. It is
worth 2 dB on (0,1) and less on the others. The closed form with \(1/z\) is worst
where its two terms cancel, at 1 cm over the 0.32 radius.

At the default geometry the partial structure becomes (0,1) 0 dB, (1,1) −11.8, (0,2)
−12.4, (2,1) −25.9, (3,1) −35.5 dB for the cosine modes, and (0,1) itself 3.3 dB
weaker. The modes with nodal diameters were loud because of the fitted scale. With
correct weights the voice has less between three and six times the fundamental than
the 12-inch recordings, a shortfall that scale had partly hidden.

Two limits. The reference recordings were probably not made at 3 cm but with an XY pair
at an unstated distance ([`reference/CREDITS.md`](../reference/CREDITS.md)), and at 30 cm
every mode with nodal diameters is more than 20 dB down in free air. And a rim standing
above the head, the room and a directional microphone are not in either calculation.

### What the efficiency factor is still for

\[
R_i =
\left(\frac{ka}{\sqrt{1+(ka)^2}}\right)^{m_i+1}
\]

remains, but only to apportion **radiation damping** across the mode series, and
there its size is wrong: 0.22 /s for the default batter's (0,1) and 0.14 /s for the
(1,1), where a boundary-element solution of the drum gives 17.4 and 1.8 /s for one
head moving alone. `AirLoad.RadiationScale` replaces it. It
is deliberately not the output weight. As an amplitude ratio against modal
velocity it already contains one factor of \(ka\), so using it beside the
volume-acceleration observable would count that factor twice — about +10 dB of
unjustified tilt across the retained band, which a refitted output gain would
have concealed. And raising it to \(m+1\) stands in for a multipole cancellation
whose true magnitude is \(1/(2^m m!)\), which is off by seven orders at the
highest retained azimuthal order.

The raw radiation sum passes through Butterworth high-pass and low-pass
biquads from `algo-dsp`. Defaults are 35 Hz and 12 kHz. `Output` exposes the
point displacement/velocity, raw radiation sum, filtered microphone output,
and mechanical energy independently so tests can localize errors.

## Offline analysis

Run a single analysis:

```bash
go run ./cmd/analyze-physical -o report.json
```

Useful flags include `-duration`, `-velocity`, `-strike-radius`,
`-pickup-radius`, `-pickup-angle`, `-pickup-distance`, `-fft-size`,
`-pitch-frame`, and `-pitch-hop`.

The report contains:

- analytic modal frequencies, separated decay terms, \(T_{60}\), and radiation
  weights;
- time-domain peak, RMS, energy, and crest factor from `algo-dsp`;
- Schroeder/IR decay metrics from `algo-dsp`;
- a Hann-windowed real FFT from `algo-fft`, spectral descriptors from
  `algo-dsp`, and interpolated modal peaks;
- a frame-wise track constrained around the lowest analytic mode. This
  analyzer intentionally renders the linear P2 `SingleHead`, so its track
  should remain essentially stationary. P4 glide verification renders
  `DoubleHead` directly; see
  [`physical-nonlinearity.md`](physical-nonlinearity.md).

`analysis.CompareSignals` supplies gain-fitted normalized waveform RMSE,
waveform correlation, and log-spectrum RMSE in dB, for regression and for
comparison against the recorded reference set below.

## Reference-set provenance

[`testdata/physical-reference-v2.json`](../testdata/physical-reference-v2.json)
is a deterministic synthetic calibration set generated by:

```bash
just gen-physical-reference
```

It is repository-authored and distributed under the repository's MIT license.
The committed file stores derived metrics, not audio.

Recording/simulation conditions:

- 48 kHz, mono, 1.5 seconds per hit;
- default 12-inch batter-head parameters;
- three normalized velocities: 0.35, 0.80, and 1.00;
- velocity-dependent stick contact from the measured 8 ms quiet endpoint to
  the 5.5 ms loud endpoint, scaled by configured hardness;
- three strike radii: center (0), offset (0.45), and near edge (0.70);
- three microphone projections/distances: center/0.10 m,
  radius 0.32/0.30 m, and radius 0.65/1.00 m;
- no room, background noise, normalization, cavity coupling, resonant head, or
  nonlinear tension modulation;
- zero P6 tension asymmetry: this version-2 fixture retains ideal circular P2
  modes, while P6 splitting has separate analytic regression tests.

Version 2 replaces the earlier synthetic fixture because version 1 encoded the
incorrect 0.25–8 ms hardness-only contact law. At the shipped hardness its
normal hit was just 0.71 ms, far outside the measured tom-stick range.

This set catches deterministic changes and anchors analytic targets. It is not
an acoustic validation recording and must not be described as one.

`just check-physical-reference` regenerates and diffs the fixture; it is part of
`just ci`. It builds with `-tags purego`, because the default FFT kernels are
chosen by CPU and round differently from one amd64 machine to the next. An arm64
host cannot reproduce the file either way.

## The recorded reference set

The synthetic fixture above is a regression anchor. Acoustic validation uses
`reference/tt08x08/lp/hd/v01`–`v16.wav`, and that set is the first one on this
path whose provenance is known:

- **Licence** CC BY 4.0, with the attribution
  [`reference/CREDITS.md`](../reference/CREDITS.md) states verbatim. It must be
  carried by any distribution of audio derived from it.
- **Instrument** an 8" × 8" tom — diameter and depth are therefore constants
  rather than fitted parameters — with a Remo coated Ambassador batter and a
  Remo clear Diplomat resonant head, so both surface densities follow from the
  manufacturer's gauges instead of being fitted.
- **Capture** 48 kHz, a **coincident** XY pair, sixteen velocities of the same
  head strike at one tuning.

Everything the two properties above buy is why P10 is possible at all: the known
geometry lets the cavity split be computed rather than fitted
([`physical-cavity.md`](physical-cavity.md)), and the coincident pair lets the
fitting objective be scored against itself. What that measurement found — the
objective's self-disagreement, the residual budget, and four refuted hypotheses —
is in [`physical-objective-validation.md`](physical-objective-validation.md).

`reference/tom.wav`, which earlier work on this path was fitted against, was
44.1 kHz, a spaced pair, of unknown provenance and unlicensed. It was deleted on
2026-08-01 ([P10/N8](PLAN.md)) and no number derived from it survives in this
document.

## Dependency compatibility

Direct analysis uses `algo-fft` v0.7.3, its latest tag at implementation time.
The latest `algo-dsp` tag remains v0.5.1 and calls the removed `NewPlanT` API,
so P2 temporarily pins the published compatibility commit
`8ea972cf5f07` (`v0.0.0-20260729115219-8ea972cf5f07`). Replace the
pseudo-version with the next compatible `algo-dsp` release tag when one is
available.
