#import "style.typ": code-path, correction, paper

#let revision = sys.inputs.at("revision", default: "working tree")

#show: paper.with(
  title: "Matching a Physical Drum Model to a Recording",
  subtitle: "Measured reproducibility, negative results, and a modal tom fit",
  author: "Christian-W. Budde",
  revision: revision,
  abstract-body: [
    A fitted physical instrument is only as credible as the objective that judges
    it. This work reduces a recording and a render to nine perceptually named
    quantities, measures each quantity's reproducibility on a coincident stereo
    capture, and weights it by the reciprocal of that measured gate. A term at
    its gate therefore contributes exactly one to the total. The objective's own
    disagreement is 6.32 at its median and 8.25 at its 90th percentile; totals
    below that floor are not distinguishable from another recording of the same
    event.

    One modal bank is fitted jointly to sixteen CC BY 4.0 recordings of a stated
    8-inch by 8-inch tom, with one nuisance strike velocity per take. The current
    fit scores 15.19 against a shipped-default baseline of 46.90. Its dominant
    residual is the time-varying fractional-octave spectrum: 8.86, 12.57, 17.97
    and 17.75 dB over the attack, early, body and tail windows. Restricting the
    comparison to the modal band reaches only 11.70 dB, and a fully free static
    per-band correction reaches only 9.81 dB against a 3.5 dB gate. The defect is
    therefore neither missing high-band coverage nor a static radiation filter.

    The measurements support missing pairwise damping freedom but not a physical
    sign for it. A cheaper proposed correction to the batter (1,1) mode is also
    rejected: adding only 1/s raises the total from 15.19 to 18.82. Finally, the
    objective is locally a staircase wherever partial assignment is read, so it
    has no usable Hessian at parameter resolution. These refusals are results of
    the method, not work hidden behind the successful fit.
  ],
  status-body: [
    This revision replaces every fit result and fit-derived figure associated
    with the retired `reference/tom.wav`. Current numbers come from the committed
    `reference/tt08x08/lp/hd` set, the post-window-repair objective, and the joint
    report `fits/fit-tt08x08-lp-hd-series-deep.json`, freshly re-rendered with
    `cmd/fit-physical -rescore-report`. The archived search completed 8,976
    evaluations before interruption; re-scoring contributes no search effort and
    reproduces its total before any experimental model override.
  ],
)

#set text(size: 8.8pt)
#set par(leading: 0.5em)

= The claim

Fitting a synthesiser to a recording is an optimisation problem whose objective
is the principal measuring instrument. A waveform difference is inappropriate:
phase, room response and microphone position differ even when two drums are
perceptually equivalent. A single spectral norm is easier to minimise but cannot
say whether the miss is pitch, decay, attack, coverage or observation.

The objective used here reports those quantities separately and in readable
units. Its scalar total is for ordering candidates. Adoption is decided by the
terms and by a floor measured on the target, not by the apparent precision of an
optimizer's output.

Two rules follow.

- A gate is measured by asking the objective to compare two recordings of the
  same event. It is not an aspiration selected after looking at a fit.
- A total is a property of a weight set. Reports carry a fingerprint, and totals
  produced under different fingerprints are not comparable.

= The instrument

The model has a Fourier--Bessel modal bank for each circular head, a short modal
expansion of the enclosed cylindrical air, and passive pressure coupling between
them. A Berger tension term adds amplitude-dependent pitch and mode-to-mode
coupling. The browser advances the coupled system with an implicit midpoint
solve; the uncoupled linear path uses exact second-order state transitions.

Each head mode has

$ gamma_i = d_0 + d_1 k_i + d_2 k_i^2 + d_"rad" alpha_i^2 + Delta_i, $

with $T_60 = ln(1000) / gamma_i$. The $d_1 k$ term expresses approximately
constant $Q$, the damping knob scales the law, and a decay-tilt control changes
its slope. $Delta_i$ is a labelled per-mode correction, presently used only for
the axisymmetric fundamental. The retained modal bank covers sustain; three
noise bands driven by the same contact force cover the unresolved attack and
decay at rates read from the same structural loss law. Constant-$Q$ membrane
loss is the calibrated starting point rather than a conclusion forced on every
drum @fletcher1998.

The observable is volume acceleration through a Lommel radiation integral plus
a close-field term. Strike and pickup radii, their angles, contact hardness,
head tensions, air coupling, nonlinear amount, damping and attack balance form
the product parameter bank. Geometry and quality are constants in the fit below:
geometry is stated by the source, and quality is a CPU budget rather than a
property a recording should choose.

The model is intentionally reduced. It contains neither a shell-mode bank nor a
resolved exterior acoustic field, and its cavity loss has no physical calibration.
The last omission is visible: the isolated 659.5 Hz transverse cavity pair has a
2.763 s ring time, about eleven times the head modes sharing its band. No number
in the present capture separates internal loss from radiation, so changing that
coefficient would be a product decision disguised as calibration.

= The reference

The committed target is `reference/tt08x08/lp/hd/v01.wav` through `v16.wav`:
sixteen low-pitch head strikes on an 8-inch diameter, 8-inch deep tom from the
Freesound pack _Tomtom 08x08inch-multisampled_, recorded by quartertone and used
under CC BY 4.0. The complete attribution, checksums and source caveat are in
#code-path("reference/CREDITS.md"). The source states a coated Ambassador batter
head, clear Diplomat resonant head, close microphone and XY condenser pair.

The files are stereo, 48 kHz, 24-bit and 2.083 s long. The channels are
coincident to measurement resolution: thirteen takes peak at zero samples of
lag and three at one sample, with peak correlation 0.944--0.990. Mono reduction
is therefore an explicit choice, not an accidental default.

For two otherwise identical channels separated by $tau$, averaging has the
normalised magnitude

$ H(f) = abs(cos(pi f tau)). $ <comb-eq>

At the worst measured lag, $tau = 1/48000$ s, the first null is 24 kHz; the
attenuation is 0.30 dB at 4 kHz, 1.25 dB at 8 kHz and 3.01 dB at 12 kHz. This is
not the dense in-band comb produced by the retired spaced pair, but neither is it
mathematically identical to one channel.

#figure(
  table(
    columns: 4,
    align: (left, right, right, right),
    table.header([takes], [peak lag], [peak correlation], [first delay null]),
    [13], [0 samples], [0.944--0.990], [none],
    [3], [1 sample], [0.944--0.990], [24 kHz],
  ),
  caption: [The coincident-channel check behind the mono reduction.],
) <channel-table>

The files are peak-normalised and the order `v01`--`v16` is a source label, not
an independent measurement. The fit consequently gives every take its own free
strike velocity and imposes no monotonic order. Two independent searches return
velocity vectors correlated only $rho = +0.15$ with each other; crest factor and
attack balance measured directly from the recordings, not fitted velocity,
carry the source's increasing-dynamic trend.

= The measurement

== Features

The fast estimator detects partials from early and sustain FFT windows. Each
partial carries frequency, level relative to the strongest partial, and a ring
time from an exponential standing on a stationary noise floor. A ring time is
admissible only after at least 20 dB of observed fall; duration alone is not
evidence. A slower subband ESPRIT estimator is used as diagnostic equipment, not
inside the search.

Four fractional-octave spectra cover attack (0--20 ms), early (20--100 ms), body
(100--400 ms) and tail (400--2000 ms). Each is mean-removed so the term measures
spectral shape, not gain. An RMS amplitude envelope, fundamental glide and a
high-to-low attack balance complete the continuous features.

Candidate and reference partials are assigned by frequency. Frequency, level
and decay are scored over that assignment; unmatched and spurious shares price
what either side failed to produce. Spectral shape, amplitude envelope and
attack balance retain all of their samples and therefore cannot be improved by
dropping a difficult partial.

== Gates and aggregation

The reference channels are scored against one another in both directions. The
adoption gate is the hand-edited rounded 90th percentile of those disagreements,
and the weight is its reciprocal.

#figure(
  table(
    columns: 3,
    align: (left, right, left),
    table.header([term], [gate], [unit]),
    [partial frequency], [70], [cents],
    [partial level], [7], [dB],
    [partial decay], [0.55], [$abs(log_2(T_c/T_r))$],
    [spectral envelope], [3.5], [dB],
    [amplitude envelope], [1.5], [dB],
    [glide], [30], [cents],
    [attack balance], [0.9], [dB],
    [unmatched], [0.25], [share],
    [spurious], [0.25], [share],
  ),
  caption: [The shipped adoption gates, measured on this reference set.],
) <gate-table>

At those weights, inter-channel totals are 6.32 at the median and 8.25 at p90.
The scalar is the plain sum of the nine gate ratios. The three partial terms use
a trimmed RMS so one failed peak does not dominate while every missed or invented
peak remains charged through coverage.

This reproducibility measurement is the strongest result of the method. A fit at
5 would not be a more faithful drum than the second microphone; a term at 0.8 of
its gate has not moved in a sense this apparatus can distinguish.

= The joint fit

One shared draft-quality bank was fitted to all sixteen takes, with diameter and
depth fixed at 0.2032 m, asymmetry held out because the fast estimator merges the
pairs it would constrain, and one nuisance velocity per take. The archived deep
run reached 8,976 evaluations. Re-rendering its bank and velocities under the
current code reproduces a total of 15.186413 from a current shipped-default
baseline of 46.904.

#figure(
  table(
    columns: 4,
    align: (left, right, right, right),
    table.header([term], [fit], [gate], [$times$ gate]),
    [partial frequency], [76.63 cents], [70], [1.09],
    [partial level], [12.53 dB], [7], [1.79],
    [partial decay], [0.620], [0.55], [1.13],
    [spectral envelope], [14.29 dB], [3.5], [4.08],
    [amplitude envelope], [3.81 dB], [1.5], [2.54],
    [glide], [25.20 cents], [30], [0.84],
    [attack balance], [2.08 dB], [0.9], [2.31],
    [unmatched], [0.199], [0.25], [0.80],
    [spurious], [0.151], [0.25], [0.61],
    [*total*], [*15.186*], [], [*15.186*],
  ),
  caption: [The current joint fit, weight fingerprint `aab79d40fd96`.],
) <fit-table>

Coverage and glide are inside their gates. Frequency and partial decay sit just
outside; level, amplitude envelope, spectral envelope and attack balance remain
material misses. The result is not a preset recommendation. Head damping lands
at normalised 0.0084, inside the lower one-percent bound criterion in two
independent runs, while decay tilt lands at 0.793 in engineering scale and does
not pin. The allowed damping range excludes the search's preferred value, and a
bank against a bound is evidence about the range rather than a calibrated bank.

= The residual and its falsification

The spectral residual increases after the strike and remains large:

#figure(
  table(
    columns: 2,
    align: (left, right),
    table.header([window], [RMS spectral error]),
    [attack, 0--20 ms], [8.86 dB],
    [early, 20--100 ms], [12.57 dB],
    [body, 100--400 ms], [17.97 dB],
    [tail, 400--2000 ms], [17.75 dB],
  ),
  caption: [Residual by the objective's own four windows, averaged over takes.],
) <residual-window-table>

Two cheaper explanations fail.

#figure(
  table(
    columns: 3,
    align: (left, right, right),
    table.header([maximum band], [bands], [mean error]),
    [12.5 kHz], [24], [14.29 dB],
    [3.2 kHz], [19], [12.19 dB],
    [2.0 kHz], [16], [11.70 dB],
    [1.6 kHz], [16], [11.70 dB],
  ),
  caption: [Re-centred band-limit sweep. Removing the unresolved upper band buys
  2.59 dB, not the 10.79 dB needed to reach the gate.],
) <band-limit-table>

#figure(
  table(
    columns: 3,
    align: (right, right, right),
    table.header([static controls], [shape degrees], [mean error]),
    [2], [1], [12.71 dB],
    [3], [2], [11.43 dB],
    [5], [4], [11.41 dB],
    [7], [6], [11.20 dB],
    [24], [23], [9.81 dB],
  ),
  caption: [Best static log-frequency correction. Twenty-four controls span every
  mean-free per-band shape; the remaining 9.81 dB is necessarily time-varying.],
) <static-eq-table>

The correction is fitted jointly across every take and window by minimising the
same mean of per-window RMS norms the objective reports. Overall gain is absent
by construction, hence one fewer identifiable shape degree than controls. Even
the fully free static limit is 2.80 times the measured spectral gate. A body or
radiation filter is physically plausible, but it cannot be the principal repair
for this residual.

= What the damping evidence permits

The high-resolution estimator resolves 29 clean close pairs on this drum. Their
ring-time ratio has median 1.39 over frequency separations of 0.1--6%, far larger
than any smooth $gamma(k)$ predicts. Synthetic controls with equal damping
return a ratio of 1.001, while a planted ratio of 1.55 is recovered as
1.549--1.551. Pairwise damping freedom is therefore a property of the recording,
not an estimator split.

The proposed mechanism does not survive. If the upper member were the cavity's
squeezing branch it should consistently decay faster; it does so in 18 of 29
pairs, no stable sign. Real head inhomogeneity can split degenerate frequencies
@worland2010, but these data do not identify the cause of their damping split.
A freely fitted per-pair vector would consequently be structureless fitted noise.

The separate proposal was to add an explicit decay correction to the batter
$(1,1)$, the lowest-wavenumber mode not already corrected. The archived bank and
all sixteen velocities were held fixed while only that rate changed:

#figure(
  table(
    columns: 3,
    align: (right, right, right),
    table.header([$Delta_(1,1)$ (/s)], [total], [amplitude envelope]),
    [0], [15.186], [3.81 dB],
    [1], [18.823], [9.12 dB],
    [2], [21.446], [13.04 dB],
    [4], [23.140], [15.54 dB],
    [8], [23.333], [15.73 dB],
    [16], [23.525], [15.67 dB],
    [32], [23.820], [15.57 dB],
  ),
  caption: [A fixed-bank discriminating experiment. Zero reproduces the archived
  fit; every positive correction makes the objective worse.],
) <mode-correction-table>

The smallest nonzero correction raises the total by 3.64, overwhelmingly through
the amplitude envelope while the other terms remain nearly flat. That is enough
to reject the proposed correction without spending another full search. It does
not prove the smooth law complete; it says this particular patch has the wrong
direction under the evidence available.

= Identifiability and the staircase

A central-difference sweep was built to measure the local Hessian around the deep
fit. It returned a refusal. At steps from $10^(-4)$ to $3 times 10^(-2)$ in
normalised parameters, frequency, level, partial decay, unmatched and spurious
terms do not approach step-independent curvature. Their apparent curvature
changes by factors 156--3736 and has no plateau. Spectral shape, amplitude
envelope, glide and attack balance change by factors 0.42--1.90 and do show
plateaus.

The boundary is exact: every term reading the discrete partial assignment steps,
and every term outside that cross-assignment is smooth. The five stepping terms
carry 83--95% of total apparent curvature at the coarsest step, so the roughness
is not a small correction on a smooth objective.

One exact flat direction does exist independently of this failure. Every angle
enters only relative to the tension principal axis, so rotating strike, pickup
and axis together leaves the model unchanged. In normalised coordinates it is
$(1,1,2)/sqrt(6)$. A proposed strike--pickup radius swap is not a symmetry:
contact footprint, radiation, directivity, distance and near field distinguish
the two sides.

Thus no local eigenspectrum or profile-likelihood statement is available. The
evidence about repeatability comes from independent searches, and those agree
poorly on nuisance velocities. Smoothing the assignment would define a different
objective, invalidate its measured gates, and require a new validation study; it
is not an innocuous numerical optimisation.

= Negative results and open measurements

The following are retained because they bound future work.

- Band coverage and an arbitrarily flexible static post-filter are rejected by
  @band-limit-table and @static-eq-table.
- Exterior-air added mass is an open correction. An earlier version of this paper
  ruled it out because the measured ratio of the (1,1) to the (0,1) is 1.584
  against the ideal membrane's 1.594. That drum has two heads, so the air spring
  and the air's mass can cancel in the ratio, and it does not test the mass alone.
- A cavity doublet damping sign is absent, so squeezing/sliding loss is not a
  supported interpretation of the resolved pairs.
- The subspace estimator is not ground truth near this drum's fundamental: its
  selected component moves by a factor of nine in ring time across takes where
  the fast estimator moves by 6%. It remains diagnostic equipment, not a
  candidate-side oracle.
- The shipped glide estimator misses most of the bend of the low-pitch set. Fifteen
  of sixteen takes are at or below its 40-cent readability threshold, yet read 20
  to 30 ms after the onset the hardest take bends by 140 to 210 cents. The fitted
  Berger coefficient is not a measurement of the drum's nonlinearity.
- Cavity stiffness cannot be retargeted from this capture. The physical ceiling
  saturates before satisfying the stronger modal-interleaving constraint, and a
  direct single-head / two-head capture following Fischer's protocol is still the
  discriminating measurement @fischer2014.
- Cavity loss needs a radiation-versus-internal damping measurement. A whole-drum
  decay time cannot be substituted for the isolated 660 Hz air mode.

= Scope and reproduction

The model is in #code-path("physical"), the objective in
#code-path("physical/match"), and the search in
#code-path("cmd/fit-physical"). `cmd/measure-objective` measures the gates;
`cmd/measure-tom -high-resolution` produces the estimator comparison.

The current fit and Results 2--3 are reproduced without searching by passing all
sixteen references, `-channel mono -duration 2 -quality draft`, and:

```
-rescore-report fits/fit-tt08x08-lp-hd-series-deep.json \
-residual-analysis
```

Re-scoring accepts only the archived normalised bank and velocities. It reloads
the WAV files, re-renders every take and recomputes every feature and term. It
refuses a different reference order, objective option, quality, duration,
parameter table or weight set. Reports written before weight fingerprints are
accepted only when their complete stored weights match exactly.

The mode-correction sweep adds `-mode-correction 1,1=<rate>` to the same command.
The zero-rate row is the control: it reproduces 15.186413 before the experimental
rate is interpreted.

The static-EQ analysis is part of the report rather than a notebook. Its controls
are linear over the objective's logarithmically spaced bands; iterative reweighted
least squares minimises the exact mean of window RMS values. With one control per
band it spans every static mean-free shape, making the final row a lower bound for
any static observation filter on these features.

Searches and paper compilation remain outside continuous integration because of
their duration. The Go test suite pins the portable and accelerated model paths,
the objective wrappers, the configuration migration, report re-scoring guards,
and the static-versus-time-varying residual controls. `just ci` is the local
software gate; the evidence record and the source WAVs are the measurement gate.

#show bibliography: set text(size: 8.1pt)
#bibliography("references.bib", style: "ieee", title: "References")
