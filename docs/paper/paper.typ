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
    disagreement is 6.23 at its median and 8.16 at its 90th percentile; totals
    below that floor are not distinguishable from another recording of the same
    event.

    One modal bank is fitted jointly to sixteen CC BY 4.0 recordings of a stated
    8-inch by 8-inch tom, with its pitch held at the recorded one and the strike
    velocity of each take solved. The best of eight searches scores 12.82, where the
    shipped drum at the same size scores 27.20. Fitted to half of the takes and scored
    on the other half, the same procedure reaches 13.53. Playing one recording in
    place of the others reaches 13.35, so the fit does not yet beat a recording.

    The dominant residual is the time-varying fractional-octave spectrum: 5.95, 11.06,
    17.40 and 18.76 dB over the attack, early, body and tail windows. Restricting the
    comparison to the modal band reaches only 11.06 dB, and a fully free static
    per-band correction only 9.72 dB, against a 3.0 dB gate. The defect is therefore
    neither missing high-band coverage nor a static radiation filter.

    The measurements support missing pairwise damping freedom but not a physical
    sign for it. A cheaper proposed correction to the batter (1,1) mode is also
    rejected: adding only 1/s raises the total from 12.82 to 15.59. The objective does
    not notice a drum tuned to the wrong note, and it is locally a staircase wherever
    partial assignment is read. These refusals are results of the method, not work
    hidden behind the successful fit.
  ],
  status-body: [
    This revision replaces the joint fit and everything derived from it. The earlier fit
    described an older version of the drum, was scored with a tail window that covered a
    fifth of its stated length, and is refused by the current tools. The new one was
    chosen by rules written down before its searches started. It is committed beside
    this paper as `series-fit.json`, and re-scoring that file reproduces its total. Only
    the staircase section still rests on the earlier fit, and it says so.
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
them. The outside air is not resolved as a field, but each head carries its added
mass and loses energy to it by radiation, both computed from the head's size and
motion rather than fitted. A Berger tension term adds amplitude-dependent pitch and
mode-to-mode coupling. The browser advances the coupled system with an implicit midpoint
solve; the uncoupled linear path uses exact second-order state transitions.

Each head mode has

$ gamma_i = d_0 + d_1 k_i + d_2 k_i^2 + gamma_("rad",i) + Delta_i, $

with $T_60 = ln(1000) / gamma_i$. The $d_1 k$ term is the loss inside the film at
approximately constant $Q$, set to 0.2% of critical damping from recorded toms
above 1 kHz; the damping knob scales the film loss, and a decay-tilt control
changes its slope. $gamma_"rad"$ is the computed radiation, which dominates at the
fundamental. $Delta_i$ is a labelled per-mode correction that the current drum does
not use. The retained modal bank covers sustain; three
noise bands driven by the same contact force cover the unresolved attack and
decay at rates read from the same structural loss law. Constant-$Q$ membrane
loss is a starting point rather than a conclusion forced on every drum
@fletcher1998.

The observable is the pressure at the microphone, from the Rayleigh integral over
the vibrating head; it contains the near and the far field without a fitted
scale. Strike and pickup radii, their angles, contact hardness,
head tensions, air coupling, nonlinear amount, damping and attack balance form
the product parameter bank. Geometry and quality are constants in the fit below:
geometry is stated by the source, and quality is a CPU budget rather than a
property a recording should choose.

The model is intentionally reduced. It contains neither a shell-mode bank nor a
resolved exterior acoustic field, and its cavity loss has no physical calibration.
The shipped rate of 10/s lies between the viscothermal minimum of a smooth closed
shell, 5/s, and the 20/s that a cavity mode measured inside a tom allows; taken by
itself, a transverse cavity mode then rings for 1.38 s. No number in the present
capture separates internal loss from radiation, so choosing the rate by the fit
would be a product decision disguised as calibration.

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
an independent measurement. The fit consequently gives every take its own strike
velocity and imposes no order. Each velocity is solved on a common grid of twelve
values for every candidate bank. Solved this way, the velocities of eight independent
searches rank the takes alike, with a rank correlation of +0.86 to +0.995 between any
two searches and +0.87 to +0.91 with the source's order. Crest factor and attack
balance, measured directly from the recordings, carry the same trend. Two earlier
searches that treated the velocities as free dimensions agreed only at $rho = +0.15$,
which points to the search rather than the objective. The order repeats; the values do
not, since the softest take is solved at 0.08 in one fit and at 0.50 in another.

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
    [spectral envelope], [3.0], [dB],
    [amplitude envelope], [1.5], [dB],
    [glide], [30], [cents],
    [attack balance], [0.9], [dB],
    [unmatched], [0.25], [share],
    [spurious], [0.25], [share],
  ),
  caption: [The shipped adoption gates, measured on this reference set.],
) <gate-table>

At those weights, inter-channel totals are 6.23 at the median and 8.16 at p90.
The scalar is the plain sum of the nine gate ratios. The three partial terms use
a trimmed RMS so one failed peak does not dominate while every missed or invented
peak remains charged through coverage.

This reproducibility measurement is the strongest result of the method. A fit at
5 would not be a more faithful drum than the second microphone; a term at 0.8 of
its gate has not moved in a sense this apparatus can distinguish.

= The joint fit

One shared draft-quality bank was fitted to all sixteen takes, with diameter and
depth fixed at 0.2032 m and asymmetry held out because the fast estimator merges the
pairs it would constrain. The batter tension is not searched either: for every
candidate it is solved so that the model's own (0,1) sounds at the recorded pitch.
Eight searches of 2,244 candidates each differ only in their seed. The fit reported
here is the one with the lowest total among those with no take more than 100 cents
off pitch, a rule fixed before the searches started.

#figure(
  table(
    columns: 4,
    align: (left, right, right, right),
    table.header([term], [fit], [gate], [$times$ gate]),
    [partial frequency], [68.65 cents], [70], [0.98],
    [partial level], [7.51 dB], [7], [1.07],
    [partial decay], [0.716], [0.55], [1.30],
    [spectral envelope], [13.29 dB], [3.0], [4.43],
    [amplitude envelope], [3.55 dB], [1.5], [2.36],
    [glide], [11.62 cents], [30], [0.39],
    [attack balance], [0.66 dB], [0.9], [0.73],
    [unmatched], [0.200], [0.25], [0.80],
    [spurious], [0.186], [0.25], [0.75],
    [*total*], [*12.817*], [], [*12.817*],
  ),
  caption: [The joint fit, weight fingerprint `1185f9be1fcd`.],
) <fit-table>

Frequency, glide, attack balance and coverage are inside their gates, and level sits
just outside. Partial decay, amplitude envelope and above all the spectral envelope
remain material misses. The shipped drum at the same size, with its velocities solved
in the same way, scores 27.196.

The eight totals are 12.817, 12.883, 13.244, 13.597, 13.949, 14.945, 16.120 and
17.575. The first is therefore the best of eight and not a typical result. The
parameters repeat still less:

#figure(
  table(
    columns: 3,
    align: (left, right, right),
    table.header([parameter], [fit], [eight searches]),
    [batter tension, solved], [1540 N/m], [1481--1968],
    [resonant tension], [3552 N/m], [2067--4962],
    [damping], [0.25], [0.25--0.53],
    [decay tilt], [1.93], [0.72--1.97],
    [hardness], [1.00], [0.66--1.00],
    [air coupling], [0.86], [0.07--0.91],
    [nonlinear amount], [1.52], [0.48--1.52],
    [strike radius], [0.51], [0.22--0.84],
    [pickup radius], [0.59], [0.38--0.78],
  ),
  caption: [Part of the fitted bank and its range over the eight searches.],
) <parameter-table>

No value in @parameter-table is a measurement of the drum. In this fit damping lies at
the lower end of its range and hardness at the upper end, and a bank against a bound is
evidence about the range rather than a calibrated bank. The result is not a preset
recommendation.

== A wrong note goes unnoticed

No term states what note the drum sounds. In an earlier study on the same recordings,
with the tension searched freely, all eight fits ended flat, by 256 to 787 cents, and
the lowest fitted total belonged to a drum 745 cents flat. In many such fits the model's (1,1)
has settled near the recording's (0,1): most partials then find a partner, and the one
below them costs nothing. Solving the tension prevents this but does not lower the
total. In the fit above the lowest strong partial of every take is within 37 cents of
the recording. In one of the eight searches two hard strikes still read 138 and 139
cents sharp, so the pitch is reported beside every total.

== Takes the fit never saw

The same procedure was run on the eight odd takes and on the eight even ones, eight
searches each, and each chosen fit was scored on the half it had not seen.

#figure(
  table(
    columns: 2,
    align: (left, right),
    table.header([on the sixteen withheld takes], [mean total]),
    [closest fitted recording for each take], [7.981],
    [one fitted recording], [13.352],
    [*the fits*], [*13.530*],
    [the shipped drum at this size], [27.196],
  ),
  caption: [Withheld takes, pooled over both halves.],
) <withheld-table>

The fits do not beat a single recording of the drum. They do better than it on the odd
takes, 13.20 against 13.90, and worse on the even ones, 13.86 against 12.81. Their
fitted totals were 12.42 and 12.65, so little of the distance to the floor is
over-fitting. Whether the search stops short or the model cannot get closer is not
decided by this experiment.

= The residual and its falsification

The spectral residual increases after the strike and remains large:

#figure(
  table(
    columns: 2,
    align: (left, right),
    table.header([window], [RMS spectral error]),
    [attack, 0--20 ms], [5.95 dB],
    [early, 20--100 ms], [11.06 dB],
    [body, 100--400 ms], [17.40 dB],
    [tail, 400--2000 ms], [18.76 dB],
  ),
  caption: [Residual by the objective's own four windows, averaged over takes.],
) <residual-window-table>

Two cheaper explanations fail.

#figure(
  table(
    columns: 3,
    align: (left, right, right),
    table.header([maximum band], [bands], [mean error]),
    [12.5 kHz], [24], [13.29 dB],
    [3.2 kHz], [19], [11.54 dB],
    [2.0 kHz], [16], [11.06 dB],
    [1.6 kHz], [16], [11.06 dB],
  ),
  caption: [Re-centred band-limit sweep. Removing the unresolved upper band buys
  2.23 dB, not the 10.29 dB needed to reach the gate.],
) <band-limit-table>

#figure(
  table(
    columns: 3,
    align: (right, right, right),
    table.header([static controls], [shape degrees], [mean error]),
    [2], [1], [10.85 dB],
    [3], [2], [10.70 dB],
    [5], [4], [10.51 dB],
    [7], [6], [10.20 dB],
    [24], [23], [9.72 dB],
  ),
  caption: [Best static log-frequency correction. Twenty-four controls span every
  mean-free per-band shape; the remaining 9.72 dB is necessarily time-varying.],
) <static-eq-table>

The correction is fitted jointly across every take and window by minimising the
same mean of per-window RMS norms the objective reports. Overall gain is absent
by construction, hence one fewer identifiable shape degree than controls. Even
the fully free static limit is 3.24 times the measured spectral gate. A body or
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
$(1,1)$, the second-lowest mode of the head. The bank and
all sixteen velocities were held fixed while only that rate changed:

#figure(
  table(
    columns: 3,
    align: (right, right, right),
    table.header([$Delta_(1,1)$ (/s)], [total], [amplitude envelope]),
    [0], [12.817], [3.55 dB],
    [1], [15.593], [6.05 dB],
    [2], [16.820], [7.43 dB],
    [4], [17.764], [9.08 dB],
    [8], [17.566], [8.42 dB],
    [16], [18.488], [9.64 dB],
    [32], [19.339], [9.95 dB],
  ),
  caption: [A fixed-bank discriminating experiment. Zero reproduces the
  fit; every positive correction makes the objective worse.],
) <mode-correction-table>

The smallest nonzero correction raises the total by 2.78, of which the amplitude
envelope contributes 1.67 and the glide 0.65. That is enough
to reject the proposed correction without spending another full search. It does
not prove the smooth law complete; it says this particular patch has the wrong
direction under the evidence available.

= Identifiability and the staircase

This section was measured on an earlier fit of an earlier version of the drum and
was not repeated on the fit above, whose solved velocities the sweep does not
support. It describes how the objective reads partials, which has not changed since;
its factors and shares belong to that fit.

A central-difference sweep was built to measure the local Hessian around it. It
returned a refusal. At steps from $10^(-4)$ to $3 times 10^(-2)$ in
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
on the order of the takes but on few parameters of the bank. Smoothing the assignment would define a different
objective, invalidate its measured gates, and require a new validation study; it
is not an innocuous numerical optimisation.

= Negative results and open measurements

The following are retained because they bound future work.

- Band coverage and an arbitrarily flexible static post-filter are rejected by
  @band-limit-table and @static-eq-table.
- Exterior-air added mass is no longer open. An earlier version of this paper ruled
  it out because the measured ratio of the (1,1) to the (0,1) is 1.584 against the
  ideal membrane's 1.594. On a drum with two heads the air spring and the air's
  mass can cancel in that ratio. The model now carries the mass, and eight published
  single-headed drums come out within 34 cents from their (1,1) alone.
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
- Cavity stiffness is that of the enclosed air. With the air's mass in the model that
  is the best value on two published tuning series, but neither confirms it, and a
  direct single-head / two-head capture following Fischer's protocol is still the
  discriminating measurement @fischer2014.
- Cavity loss needs a radiation-versus-internal damping measurement. A whole-drum
  decay time cannot be substituted for that of an isolated air mode.

= Scope and reproduction

The model is in #code-path("physical"), the objective in
#code-path("physical/match"), and the search in
#code-path("cmd/fit-physical"). `cmd/measure-objective` measures the gates;
`cmd/measure-tom -high-resolution` produces the estimator comparison.

The fit and its residual tables are reproduced from the repository alone, without
searching:

```
refs=(); for n in $(seq -w 1 16); do
  refs+=(-reference reference/tt08x08/lp/hd/v$n.wav)
done
go run ./cmd/fit-physical "${refs[@]}" \
  -channel mono -duration 2 -quality draft \
  -reference-noise=false -rescore-report docs/paper/series-fit.json \
  -residual-analysis -o rescored.json
```

The digits are those of an amd64 machine; other processors differ slightly.
`-reference-noise=false` scores as this paper does. Since it was written the objective
adds the noise of a recording to the render before it compares their spectra, because
most bands of a recording end in noise and a render has none. Every total here is from
before that change and compares with no newer one. The baseline this command prints, 23.828, is the shipped drum at its own 12 inches and
struck at full velocity, not the 27.196 quoted above for this tom's size.
`scripts/study-withheld.sh` repeats the searches, with `ARMS=anchored`,
`FOLDS="all 1 2"`, `ITERATIONS=60`, `NOISE=false` and seeds 17 to 24.

Re-scoring accepts only the archived normalised bank and velocities. It reloads
the WAV files, re-renders every take and recomputes every feature and term. It
refuses a different reference order, objective option, quality, duration,
parameter table or weight set. Reports written before weight fingerprints are
accepted only when their complete stored weights match exactly.

The mode-correction sweep adds `-mode-correction 1,1=<rate>` to the same command.
The zero-rate row is the control: it reproduces 12.816736 before the experimental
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
