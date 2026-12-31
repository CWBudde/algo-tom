# Physical drum P4: nonlinear hit behaviour

> **The default drum changed on 2026-12-31**
> ([objective-validation Result 28](physical-objective-validation.md)). Where this
> document says "the default" or "shipped" without a later date, it means the drum that
> shipped until v0.2.0. The engine still renders that one, and its values are in
> `physical/earlier_drum_test.go`.

P4 adds amplitude-dependent tension to both heads of `physical.DoubleHead`.
The model is still modal and allocation-free at audio rate, but loud hits now
start sharper and brighter, then glide down as their stored energy decays.
`physical.SingleHead` remains the linear P2 reference.

## Reduced Berger law

For one head, define the modal strain measure

\[
S = \int_A |\nabla w|^2\,dA
= \sum_i \Gamma_i q_i^2,
\qquad
\Gamma_i = \frac{m_i}{\mu}k_i^2.
\]

Here \(q_i\), \(m_i\), and \(k_i\) are modal displacement, mass, and
wavenumber, while \(\mu\) is head surface density. The Berger approximation
adds one spatially uniform tension shared by every mode. The unbounded
small-strain law is \(\Delta T=\beta S\), where \(\beta\) has units N/m³.

It is worth being exact about which step here is the approximation, because it
is **not** the strain. The diagonal form \(S=\sum_i\Gamma_i q_i^2\) is exact: the
mode shapes are Dirichlet Laplacian eigenfunctions, so
\(\int\nabla\varphi_i\cdot\nabla\varphi_j\,dA
= k_i^2\int\varphi_i\varphi_j\,dA\) vanishes off the diagonal and the cross
terms are identically zero. All of Berger's error lives in the _second_ moment.
Writing \(g=|\nabla w|^2\), the quartic membrane potential goes as
\(\int g^2\,dA\), while Berger uses \((\int g\,dA)^2/A\) — the projection of
\(g\) onto the constant function. That it is a projection rather than a series
truncation is why \(U_\mathrm{B}\) never exceeds the local quartic, by
Cauchy–Schwarz.

> **Corrected 2026-12-31.** This paragraph used to call the local quartic exact and
> to conclude that Berger always lies below the truth. The local quartic is a film
> that cannot move in its own plane. A real one can, and that lowers its energy: on
> the (0,1) alone to 0.82 of Berger's. See [The relaxed film](#the-relaxed-film).

The real-time model uses the smooth bounded extension

\[
\Delta T(S)=T\_{\max}\tanh\left(\frac{\beta S}{T\_{\max}}\right),
\qquad
T\_{\max}=rT_0.
\]

It has the stored potential

\[
U\_\mathrm{B}(S)=
\frac{T\_{\max}^2}{2\beta}\,
\log\cosh\left(\frac{\beta S}{T\_{\max}}\right).
\]

Near rest, \(U\_\mathrm{B}=\beta S^2/4+O(S^4)\) and
\(\Delta T=\beta S+O(S^3)\), so this is the usual quartic Berger potential.
At large displacement it approaches the configured tension cap without a
hard clip or an energy discontinuity. Mode \(i\) receives the additional
stiffness

\[
\Delta\omega_i^2=\frac{\Delta T}{\mu}k_i^2.
\]

`Nonlinearity.BatterTensionCoefficientNPerM3` and its resonant-head
counterpart set \(\beta\). `MaximumTensionRatio` sets \(r\). The default uses
\(9.6\times10^6\) N/m³ on the batter head, \(6.4\times10^6\) N/m³ on the resonant
head, and \(r=0.15\). The coefficients were chosen by ear and agree with
\(Eh/(2(1-\nu^2)A)\) for polyester film ([Calibration status](#calibration-status)).

## What the mean-field reduction cannot do

> This section is kept as written, because it is the argument P9/M1 acted on and
> because it remains an exact description of the Berger law itself. It is no
> longer a description of the shipped instrument: the section
> [P9/M1: the coupling channels](#p9m1-the-coupling-channels) below adds the
> second moment back, and the hypothesis raised here has since been measured.

The Berger law collapses the geometric nonlinearity onto a single scalar
\(\Delta T(S)\) over the total strain measure. Every mode is therefore detuned by
the same _relative_ amount, the modal equations stay diagonal, and **no mode can
transfer energy to any other**. That is not a shortcut in this implementation;
it is the defining property of the Berger / Kirchhoff–Carrier reduction family,
and it is what makes the law cheap enough to run at audio rate with exact energy
bookkeeping.

The consequence is worth stating flatly, because nothing else in the design
record says it: **this nonlinearity contributes pitch and nothing else.** It
produces zero spectral content. A loud hit under it is a sharper copy of a quiet
hit with a glide on it, and the only two mechanisms in the whole model that can
deposit energy at a given frequency remain the contact force's spectrum and the
stochastic attack layer of [`physical-hybrid.md`](physical-hybrid.md).

A real head struck hard does more, and what it does is fixed by the parity of the
potential. The membrane's geometric nonlinearity comes from a **quartic**
potential, \(U\propto\int(|\nabla w|^2)^2\,dA\). A quartic potential is _even_ in
the modal amplitudes, so the force it produces is **cubic and odd**, and an odd
force generates only **odd** combinations:

\[
3f_a,\qquad 2f_a\pm f_b,\qquad f_a\pm f_b\pm f_c,
\]

together with the internal resonances those admit where the ratios come close to
rational, which pour energy up the mode series over the length of the tail. It
generates **no second harmonic and no simple sum or difference tone**: \(2f_i\)
and \(f_i\pm f_j\) require a _quadratic_ term in the potential, which arises for
shells, curved plates, or a structure carrying a static preload asymmetry — none
of which a flat tensioned head is. That cascade is part of why a hard hit is
_brighter_ and not merely sharper, which is exactly what Dahl 1997 measures on a
12-inch tom and which
[`physical-sound-audit.md`](physical-sound-audit.md) already cites for the
contact law. The reduced law reproduces the sharper and none of the brighter.

The parity has a direct consequence for how many modes have to be driven. The
lowest combination consumes three frequency slots, so a **single** pump mode
reaches only \(f_a\) and \(3f_a\) and nothing between them; anything else needs
at least **two** simultaneously excited modes, through \(2f_a\pm f_b\). A cubic
coupling is not a mechanism that one loud fundamental can exploit on its own.

### A hypothesis this raises for the excitation gap

[`physical-excitation-gap.md`](physical-excitation-gap.md) eliminates mode count,
microphone geometry, strike footprint, cavity coupling and tension asymmetry by
measurement, and lands on the contact force. It never considers a nonlinear
source term, and the reason is structural: **the model has none to consider.**

That leaves an untested mechanism. A cubic modal coupling deposits energy at
frequencies chosen by the mode triples, not by \(|F(f)|\) — so it does not care
that the half-sine's zero comb has driven 547 and 668 Hz to −309 dB, because it
is not driven through the excitation at all. On the face of it that is the one
known mechanism that could put resolvable content into a band the excitation has
exactly zeroed.

The parity constrains what would have to be retained for it to reach that band,
and this is a design requirement rather than a tuning preference. The (0,1) alone
cannot do it: at \(f_{01}\approx150\) Hz its only self-term is \(3f_{01}\approx
450\) Hz, which falls _below_ 476–700 Hz. Filling the gap needs at least two
distinct pump modes, through \(2f_a\pm f_b\) — so any truncation tested against
this band must retain couplings among a set of at least two simultaneously loud
low modes, and a truncation down to self-terms would be guaranteed to return
zero for reasons that have nothing to do with the coupling's strength.

This was offered as a hypothesis and not as a finding: neither the coupling
coefficients for this bank nor the level the cascade would reach at realistic
strike energies had been computed, and it might have turned out 30 dB below what
the band needs. It was worth testing because it is cheap to falsify — the
coefficients are a known integral over the retained shapes — and because, unlike
everything already eliminated, it is a source rather than a weighting. It was
tested, and it held; the section below is the result.

The cost, if it survives testing, is a known quantity rather than an open
question: nonlinear modal synthesis with the coupling terms retained runs in real
time today (Diaz, Constanzo & Sandler 2026, in
[`physical-model-research.md`](physical-model-research.md)). Full von Kármán
coupling is \(O(N^3)\) in the mode count, so at 96 oscillators it would have to be
truncated to the dominant couplings from the loudest low modes rather than
retained wholesale.

One caution on what such a change would and would not buy. The local quartic
\(\int(|\nabla w|^2)^2\,dA\) is not exact von Kármán either. Full von Kármán
condenses the in-plane displacement through an Airy stress function, giving a
quartic with an inverse-biharmonic kernel; Berger is that family's _uniform_
limit, with the in-plane stress spatially constant, and the local quartic is its
_local_ limit, with the in-plane stress following the local slope and no elastic
redistribution at all. What adopting the local quartic would claim is therefore the
**structure** of the coupling — which frequencies can be generated, and by which
mode sets — and not its magnitude.

> **Corrected 2026-12-31.** This paragraph went on to say that the truth lies
> between the two. It does not: a film held at its edge stores less than either on
> the (0,1), and its coupling terms can have the opposite sign to the local
> quartic's. See [The relaxed film](#the-relaxed-film).

## P9/M1: the coupling channels

The section above is the statement of the defect. This one is what was done about
it, and the first thing to say is that the fix does not replace the Berger law —
it **adds to** it.

> **Changed 2026-12-31.** The channels now share one `tanh` cap: \(U\) is the Berger
> potential of \(G=\sqrt{\sum_{c\ge1}\hat g_c^2}\) with
> \(T_{\max}=rT_0\sqrt A\), which is the uniform channel's own cap in the units of an
> orthonormal channel. Where this section calls the channels uncapped it describes
> the model before that. The claim below that a cap would break the discrete gradient
> was wrong: \(U\) is a function of the one scalar \(Q=G^2\), and
> \(\Delta Q=\sum_c(\hat g_c'+\hat g_c)(\hat g_c'-\hat g_c)\) exactly, so the scalar
> secant in \(Q\) is still exact. Measured, the identity holds to 2.0e-15 and the
> lossless system drifts by 2.4e-11 in a second. See
> [objective validation](physical-objective-validation.md), Result 24d.

### The channel form

Write \(g=|\nabla w|^2\) and choose an orthonormal set of channels \(\psi_c\) on
the head. Then

\[
\hat g_c=\langle g,\psi_c\rangle=q^{\mathsf T}D^c q,\qquad
D^c\_{ij}=\int\psi_c\,(\nabla\varphi_i\cdot\nabla\varphi_j)\,dA,\qquad
U=\frac{\tilde\beta}{4}\sum_c \hat g_c^2 .
\]

The uniform channel \(\psi_0=1/\sqrt A\) gives
\(D^0=\mathrm{diag}(\Gamma_i)/\sqrt A\) and \(\hat g_0=S/\sqrt A\), so
\(U_0=(\tilde\beta/4A)S^2\) is **exactly** the Berger potential with
\(\beta=\tilde\beta/A\). That is not an approximation to it: the mode gradients
are orthogonal analytically, by Green's identity, so the c = 0 coefficient is the
existing \(\Gamma_i\) and nothing else. The implementation therefore stores only
\(c\ge1\) and leaves the shipped `tanh`-capped law untouched, which is why the
cap stays exactly where it was needed — on the channel that detunes every mode
uniformly — and is not applied to channels that detune nothing uniformly.

This form was chosen over a bare quartic tensor for four reasons: \(U\) is a sum
of squares, so \(U\ge0\) **structurally** and passivity is not conditional on the
coefficients; it degenerates to today's law exactly; the vector discrete gradient
is the existing scalar one applied per channel (below); and \(D^c\) inherits the
selection rule as its sparsity pattern instead of needing one imposed on it.

`internal/physical/coupling.go` builds the channels from
\(\{1\}\cup\{\nabla\varphi_a\cdot\nabla\varphi_b:a,b\in P\}\), Gram–Schmidt
orthonormalised offline, and truncates each \(D^c\) to entries with at least one
index in \(P\) — so every retained quartic term has **at least two** pump
indices. That is the \(|P|\ge2\) requirement made structural rather than
documented.

### The selection rule, derived

With \(\varphi=J_m(kr)C(\theta)\) and

\[
R_1=k_ak_bJ'\_{m_a}J'\_{m_b},\qquad
R_2=m_am_bJ\_{m_a}J\_{m_b}/r^2,\qquad
D=m_a-m_b,\ \ \Sigma=m_a+m_b,
\]

the gradient products are, exactly,

\[
\begin{aligned}
\cos,\cos&:\ \tfrac12(R_1+R_2)\cos D\theta+\tfrac12(R_1-R_2)\cos\Sigma\theta\\
\sin,\sin&:\ \tfrac12(R_1+R_2)\cos D\theta-\tfrac12(R_1-R_2)\cos\Sigma\theta\\
\cos,\sin&:\ -\tfrac12(R_1+R_2)\sin D\theta+\tfrac12(R_1-R_2)\sin\Sigma\theta
\end{aligned}
\]

so a quartic coefficient vanishes unless the two gradient products share an
angular order **and an orientation family**. The second condition is the one that
removes most of the tensor, and it is **not** the naive
\(\pm m_i\pm m_j\pm m_k\pm m_l=0\) rule the four-index form suggests. There is no
radial selection rule at all. Measured on the shipped Standard bank with
\(|P|=4\): of the \(|P|\cdot N\) index pairs across 10 channels, **408**
coefficients are structurally non-zero — about 89 % of the candidate table is
removed by the rule alone.

An all-cosine pump set therefore admits **no** sine-orientation receiver, and no
receiver whose azimuthal order cannot be written as \(|m-p|\) or \(m+p\) against
a channel order. `TestCouplingSelectionRuleHoldsStructurallyAndNumerically`
asserts both without a tolerance for the first and against the retained table for
the second (34 unreachable modes carry no coefficient).

### Pump selection

\(P\) is the loudest few modes under a reference velocity-1 strike, ranked in
closed form by \(|a_i\hat H(\omega_i\tau)/\omega_i|\), where \(a_i\) is
`Mode.StrikeAccelerationPerN`, \(\tau\) is the velocity-1 contact window and
\(\hat H\) is the normalised half-sine transform `addContactPulse` lays down. It
is **displacement**, not energy, because the force goes as \(q^3\); and it is not
the frequency ordering. Measured on the shipped bank:

| rank | mode      | Hz    | amplitude |
| ---- | --------- | ----- | --------- |
| 0    | (0,1) cos | 150.1 | 6.64e-2   |
| 1    | (1,1) cos | 238.7 | 1.43e-2   |
| 2    | (2,1) cos | 320.0 | 4.75e-3   |
| 3    | (0,2) cos | 344.7 | 4.60e-3   |
| 4    | (2,2) cos | 524.9 | 3.73e-3   |
| 5    | (1,1) sin | 239.7 | 2.78e-3   |
| 6    | (1,2) cos | 437.3 | 2.27e-3   |

The (2,2) at 525 Hz outranks the (1,1) sin at 240 Hz, and the (1,1) sin outranks
the (1,2) cos at 437 Hz, so a frequency-ordered set would retain different modes.
The shipped `PumpCount: 4` takes the first four.

### Passivity, and why no Gonzalez projection

\(D^c\) is symmetric, so with \(\bar q=(q^{n+1}+q^n)/2\) and \(dq=q^{n+1}-q^n\),

\[
\hat g_c^{n+1}-\hat g_c^n=2\bar q^{\mathsf T}D^c\,dq \quad\text{(exact)},\qquad
\bar T_c=2\frac{U_c(\hat g_c^{n+1})-U_c(\hat g_c^n)}{\hat g_c^{n+1}-\hat g_c^n},
\qquad
\bar F_i=-\sum_c \bar T_c (D^c\bar q)_i
\]

gives \(\bar F\cdot dq=-\,\Delta U\) exactly. Because \(U\) is a sum of functions
of scalar quadratic forms, the **scalar** secant already _is_ the vector discrete
gradient — no Gonzalez projection is needed, and there is no \(0/0\) branch to
take on a 96-vector at rest. For \(c\ge1\) the potential is the uncapped quartic
\(U_c=(\tilde\beta/4)\hat g_c^2\), whose secant is closed form and
transcendental-free, \(\bar T_c=\tilde\beta(\hat g_c^{n+1}+\hat g_c^n)/2\).
Measured, the identity holds to a relative residual of **2.5e-15**
(`TestCouplingDiscreteGradientIsExact`); the lossless coupled system drifts by
**1.1e-11** over a second, and the lossy system never gains energy at any
velocity.

The coupling sits **inside** the fixed-point loop, since \(\bar T_c\) depends on
the endpoint, and the convergence test grew from 2 scalars to \(2+C\).

### Alias control

The bound \(r<1/(4\alpha^2)-1\) bounds a _uniform_ detune and says nothing here:
the coupling force is a product of three sampled modal signals. Because every
retained entry carries a pump index, the worst case is **not** \(3f_{\rm top}\);
it is bounded by \(f_{\max P}+2f_{\rm top}\), which is what `Validate` enforces
against `AliasFraction * SampleRateHz`. Note this is the bound for a receiver
that is _itself_ a pump, which admits two free indices; a free receiver only
reaches \(2f_{\max P}+f_{\rm top}\). At the shipped bank the conservative bound is
3 631 Hz and the table actually built reaches **2 709 Hz**, both against
21 600 Hz — an 8x margin, not binding at any shipped tier. It is implemented
anyway, because it bites if `Quality` rises, if `SampleRateHz` falls toward
8 kHz, or if `PumpMaxFrequencyHz` widens.

### Passive is not the same as stable at this timestep

The section above says \(U\ge0\) structurally and that passivity is therefore not
conditional on \(\tilde\beta\). That is true and it is not a stability claim about
the **discrete** scheme, and the two were run together for longer than they should
have been. `CoefficientNPerM` was validated in \([0,10^9]\) N/m on the strength of
the passivity argument alone, and values inside that range render NaN.

The discrete failure is a loss of contraction in the fixed point, not a loss of
passivity. Linearising one sweep about the current iterate,

\[
\delta \bar T_c=-\frac{\tilde\beta h^2}{2}\,G_{cb}\,\delta \bar T_b+O(h^3),
\qquad
G_{cb}=\sum_i \frac{(D^cq)_i\,(D^bq)_i}{M_i},
\]

since a change in the channel tensions moves the modal acceleration by
\(-(1/M_i)(D^bq)_i\), the midpoint solve turns that into a displacement change of
\(h^2/2\) times it, and the secant \(\bar T_c=\tilde\beta(\hat g^{n+1}_c+\hat
g^n_c)/2\) turns that back into a tension change. The iteration therefore
contracts while

\[
\tilde\beta\,h^2\,\rho(G)<2 ,
\]

and \(G\) is **quadratic in the modal state**. This is exactly the property the
Berger law does not have: its `tanh` cap is what makes its stability independent
of displacement magnitude, and the channels have no cap, because there is no
per-channel \(T_{\max}\) to cap them at and imposing one would break the discrete
gradient identity that buys the exact energy bookkeeping.

So no \(\tilde\beta\) ceiling derivable from the configuration alone can be
sufficient. Measured — bisecting the largest coefficient whose one-second
velocity-1 render stays finite, before the guard below existed:

| configuration           | last finite \(\tilde\beta\) |
| ----------------------- | --------------------------- |
| quality high, 48 kHz    | 6.98e8                      |
| pumps 8, 4096 coeffs    | 9.90e8                      |
| pumps 8, 96 kHz         | 3.16e9                      |
| shipped default, 48 kHz | 5.59e9                      |
| 44.1 kHz                | 5.71e9                      |
| quality draft           | 2.30e10                     |
| 96 kHz                  | 8.91e10                     |
| 192 kHz                 | 3.49e11                     |
| default at velocity 0.1 | 7.29e11                     |

The scaling is the derivation's. Halving the step raises the threshold about as
\(h^{-2}\); dropping the strike velocity tenfold raises it by a factor of 130
against the \(|q|^{-2}\) prediction of 100. Two rows sit **below** the \(10^9\)
that used to validate, which is how a validated document came to render 52754
non-finite samples with a peak of 3.0e9. There is also a band below the NaN, from
about 1.4e8, where the render is quietly wrong before it is loudly wrong.

Two things changed. `maxCouplingCoefficientNPerM` is now \(10^8\) — a seventh of
the worst measured row, below the quiet band as well as the loud one, and a factor
of 143 above the shipped 7.0e5. That margin is wider than `MaximumTensionRatio`'s
0.2 (0.15 since 2026-12-31) against 0.2346 on purpose: that bound is derived and exact, this one is a
bisection over a finite sweep of a quantity that is not a function of the
configuration.

And the solve defends itself, because a ceiling in `Validate` does nothing for a
`PhysicalDrum` that reaches `Render` some other way. `DoubleHead.solveNonlinearStep`
watches the fixed point's own residual: a contraction's residual falls
geometrically, so growth by more than `couplingResidualGrowth` (4) means the map is
not a contraction at this state and its iterate carries no information. The step is
then re-solved from the same pre-step state with the coupling off — nothing has
been committed at that point, so it is a clean redo rather than a rollback — which
lands on the Berger-only update whose stability is unconditional.

Growth alone turned out not to be enough. A 16 cm head hit by a 50 g stick at
10 m/s, all of it inside the validated ranges and at the shipped coefficient,
peaked at 2.2e3 against 4.7 without the coupling and held 5.6e5 J when the stick
left, where the same hit uncoupled leaves 0.2 J. Two gaps let that through:

- **A solve that ran out of iterations was committed whatever its residual.** At
  the edge of contraction the residual wanders instead of growing, so the growth
  test stays silent. Such a step now counts as diverged when its residual exceeds
  `couplingResidualLimit` (1e-6 of the tension cap). More iterations are no cure:
  with 256 in place of 8 the same steps still end unconverged. Merely slow solves
  leave at most 1.2e-7, at the coefficient ceiling on the worst tier.
- **Switching the coupling off and on again created energy.** A step solved
  without it drops the channels' potential, and the next coupled step picked it up
  at whatever displacement the head had reached. A drum at the edge switched
  thousands of times and gained each time. The coupling now stays suspended until
  its potential is no larger than when it was dropped (`couplingUsable`), which
  makes every round trip a loss or nothing.

Both are needed; either alone still fails `TestCouplingNeverCreatesEnergy`, which
requires that the energy a struck drum can give back never rises between two
samples once the stick has left.

The guard sits here rather than in `internal/drum` because that hard clamp is
per-sample and the model's own state is what goes non-finite: a NaN there poisons
the FDN reverb's delay lines and the limiter's lookahead on the way to the clamp,
and the voice never recovers. It is also the only place the _reason_ is visible.
Measured across every quality tier, sample rate and velocity at coefficients from
7.0e5 to a hundred times it, the largest residual growth a converging solve
produces is **0.126** — a contraction with room to spare, not a marginal one — so
the threshold of 4 has a factor of 30 in hand. `CouplingDivergedSteps()` reports
how often it fired; on the shipped configurations it is zero, which is what keeps
the shipped voice bit-identical. It is not zero on everything the validator admits:
the bound moves with the strike, as derived above.

### What it does, measured

The behavioural test zeroes the strike projection of every mode outside \(P\), so
the **only** path into any other mode is the cubic force. It reads modal
amplitudes rather than the radiated spectrum, deliberately: four damped sinusoids
have Lorentzian skirts that put a −37 dB floor across 476–700 Hz, and that floor
is leakage from the pumps rather than content in the band.

| band       | best non-pump mode | uncoupled | coupled | rise    |
| ---------- | ------------------ | --------- | ------- | ------- |
| 476–700 Hz | (2,2) cos, 524.9   | −76.3 dB  | −28.4   | 47.8 dB |
| 700–1000   | (2,3) cos, 725.4   | −86.4 dB  | −34.6   | 51.8 dB |

With the cavity disabled the uncoupled figure is not small but **exactly zero** —
those modes never move at all. This is the mechanism
[`physical-excitation-gap.md`](physical-excitation-gap.md) never considered
because the model had none: a mode pumped by coupling does not depend on
\(|F(f)|\) at its own frequency, so it can be excited precisely where the
half-sine's zero comb has deleted the excitation outright.

The same effect shows up as a change to a P8 measurement. Those figures are
normalised against `contactReferenceHz`, which since 2026-08-02 is the retained
(0,1) mode of the configuration under test — 150.10 Hz on this bank — rather than
the hard-coded 118 Hz of a since-deleted reference recording; see the block at
the top of [`physical-contact.md`](physical-contact.md). The Δ is what carries
the argument, and it should be said clearly that **the normaliser does not cancel
out of it**: the two columns are separate renders, each divided by its own
reference bin, so re-pointing the reference raised every Δ in that table by
5.4 dB coupled and 5.6 dB uncoupled. This paragraph previously claimed the
cancellation and was wrong.

Re-measured under the corrected reference, in
`TestHertzianContactReachesPastTheModalCeiling` the Hertzian contact's advantage
over the prescribed one at 800 Hz fell from **17.5 dB to 13.3 dB**, with 1500 Hz
(20.8 → 20.8) and 2500 Hz (28.6 → 28.3) unmoved. The prescribed side rose; the
Hertzian model did not lose ground. `docs/physical-contact.md` now carries both
states of that table, and its "What the mode coupling changed" section is where
this effect is laid out frequency by frequency.

The modal-amplitude table above is unaffected by any of this, and was left
untouched by the re-point. It lives in `TestCouplingExcitesModesTheStrikeCannotReach`,
which never touches `contactReferenceHz`: it reads peak modal displacements and
divides both the coupled and the uncoupled figure by the **same** number, the
fundamental mode's peak in the coupled render. That is the one case here where a
normaliser really does cancel out of the difference, because there is only one of
it.

### The Dahl slope

With the attack layer off and the contact duration frozen at its velocity-1 value
— so the pulse spectrum is the same shape at every dynamic — the attack centroid
above the fundamental, over the same 43 ms window P4 uses:

| velocity | uncoupled | coupled |
| -------- | --------- | ------- |
| 0.2      | 272.5 Hz  | 274.9   |
| 0.6      | 301.5     | 317.4   |
| 1.0      | 322.3     | 343.9   |

a slope of **64.7 Hz** per unit velocity uncoupled against **89.5 Hz** coupled.
Two honest caveats. This is not an isolation of the coupling: the Berger detune
raises every partial with amplitude and moves a centroid on its own, which is
where the 64.7 comes from, so the number that means something is the difference.
And Dahl's published slope is not in this repository, so the test asserts sign,
monotonicity and that the coupling steepens the slope — not a fitted match.

### Calibration status

**The tension coefficients are fitting constants, not physical values, and the
refit is now a curve rather than a scalar.**

> **Added 2026-12-30.** Fitted, but at the physical value: Berger's formula for a
> 12" PET head gives 9.07e6 N/m³ against the 9.6e6 shipped, and 6.48e6 against 6.4e6
> on the resonant head. The formula divides by the head's area and
> `tomparams.Config` does not, so the value is right at 12" only
> ([objective validation](physical-objective-validation.md), Result 24).

On the isolated P4 fixture the loud glide moved from **102.8 to 104.9 cents**
when the coupling channels were added, and the test still passes inside its
\[60,140\] window. That is a much smaller move than the ratio
\(\int g^2\,dA/(S^2/A)\) would suggest, and for a specific reason: the P4 fixture
strikes the head at its centre, where only axisymmetric modes are excited, so the
orthogonal channels see very little. On the off-centre shipped strike the
coupling is a real addition to the stiffening.

`CoefficientNPerM` ships at \(\beta A=7.0\times10^5\) N/m, which is the same
coefficient the uniform channel already carries — not a new free parameter, but
not a fitted one either.

What changes the refit is the reference. The glide these coefficients were
calibrated against came from a single hit on a recording that is now retired
(`PLAN.md` §"P10" item N8), so the nonlinearity was constrained by **one
scalar** — and one scalar cannot separate a nonlinear law from a linear tuning
offset. The licensed replacement carries **sixteen velocities**, and the measured
glide rises monotonically across them: −130 ¢ at v04, −174 at v08, −353 at v12.
That is a curve, and it is the cleanest identification signal on the path.

One caution to carry into that refit: the glide **term** in the fitting objective
is one of the terms measured to be irreproducible — see
[objective validation](physical-objective-validation.md). The monotone trend
across sixteen velocities is a stronger signal than any single glide figure, and
it should be fitted as a trend for that reason.

Refitting both \(\beta\) and \(\beta A\) against that curve is `PLAN.md` §"P10"
item N5, which now carries the coupling coefficient too. Expect little from the
coupling itself — its measured reach into 476–700 Hz is ~2 dB and already at its
useful maximum at the shipped coefficient. Until that refit lands, treat every
tension coefficient in this document as a fitting constant.

### Cost

The whole table below comes out of one command per target, both at 120
oscillators and with zero allocations throughout:

```
just bench-physical         # host, amd64
just bench-physical-wasm    # js/wasm under node
```

Measured 2026-08-02 on a 12th Gen Core i7-1255U, Go 1.26.1, node v24.12.0. Host
figures are medians of three runs of the recipe; `js/wasm` figures are medians of
four, with the observed range beside them, because the run-to-run spread there is
wide enough that a single value would be a fiction — `Active48k/408` alone ran
0.41x to 0.68x across those four.

The three cases differ only in how often the strike lands, and the hit rate is
the whole story:

- **Active**, 93.75 hits/s: a full-velocity retrigger before every 512-sample
  chunk, so the nonlinear solve never idles. The worst case, and nothing a player
  produces.
- **Musical**, 8 hits/s: a 16th-note roll at 120 bpm. **This is the rate the
  contract is written against.**
- **Steady**, 4 hits/s: one strike per 0.25 s window, so most of each window is
  decayed tail.

| coefficients  | Active host | Active wasm           | Musical host | Musical wasm          | Steady host | Steady wasm           |
| ------------- | ----------- | --------------------- | ------------ | --------------------- | ----------- | --------------------- |
| off           | 4.46x       | 1.42x (1.21–1.49)     | 5.30x        | 1.70x (1.45–1.79)     | 6.24x       | 1.89x (1.07–2.01)     |
| 64            | 3.48x       | 0.98x (0.83–1.06)     | 4.23x        | 1.26x (1.05–1.34)     | 5.26x       | 1.36x (0.85–1.49)     |
| 128           | 3.08x       | 0.91x (0.86–0.96)     | 3.71x        | 1.14x (0.92–1.24)     | 4.58x       | 1.24x (1.22–1.26)     |
| 256 (shipped) | 2.66x       | **0.69x** (0.64–0.76) | 3.09x        | **0.93x** (0.89–0.96) | 3.95x       | **1.07x** (0.99–1.15) |
| 408 (full)    | 1.89x       | 0.64x (0.41–0.68)     | 2.77x        | 0.81x (0.56–0.86)     | 3.28x       | 0.93x (0.81–0.95)     |

**At the shipped 256 the musical case is 0.93x on `js/wasm` — below real time,
but by 7 % rather than by the 30 % the worst case suggests.** "off" here means
`Nonlinearity.Coupling.Enabled = false`; the Berger tension solve stays on in
every row, which is why the off column is not free.

The mean fixed-point iteration count is reported by the same benchmarks as
`solve_iters/sample`, and it is deterministic — identical to three digits on host
and on `js/wasm`, and across every run:

| coefficients | Active | Musical | Steady |
| ------------ | ------ | ------- | ------ |
| off          | 3.616  | 2.924   | 2.484  |
| 64           | 3.965  | 3.009   | 2.557  |
| 128          | 3.958  | 3.028   | 2.580  |
| 256          | 3.961  | 3.045   | 2.590  |
| 408          | 3.962  | 3.047   | 2.596  |

Enabling the coupling at all costs 3–10 % more iterations, and every budget from
64 to 408 costs the same iterations to within 0.2 % while the render cost falls
by a factor of 2 to 2.4. **So the cost is the table walk itself and not a harder
solve** — this table is that claim's reproduction, which it previously lacked.
Nor is the walk optimised: the receiver side is still an unblocked scatter with a
per-entry branch, and the table is rebuilt per iteration rather than updated
incrementally. Making this affordable is open work, not a closed question; see
`PLAN.md` §N9.

The budget is also not currently buying much — **under the pumps-only
excitation**. Measured on the (2,2) at 524.9 Hz with the pumps driven directly
and no strike, the 476–700 Hz level runs −29.30 dB at 64 coefficients, −28.79 at
128, −28.43 at 256 and −28.53 at the full 408: a 0.9 dB spread across a sixfold
budget, and the full table is not even the loudest of them.

**That is not the same measurement as the one `config.go` quotes beside
`MaxCoefficients: 256`**, and the two must be read together. That comment
measures the _radiated spectrum of a velocity-1 hit_, where 128 coefficients cost
**4.2 dB** against the full table in the same 476–700 Hz band and 256 cost 0.9 dB.
A strike excites every mode, so the truncated table loses contributions the
pumps-only drive never asks for; the pumps-only figure is therefore a lower bound
on what truncation costs, not an estimate of it. Any case for "128 is the first
thing to try if the cost has to come down" rests on the weaker of the two
measurements, and dropping to 128 is a labelled product decision — the digests in
`TestCoupledRenderIsBitExact` are what make it visible as one — not an
optimization.

## The relaxed film

_Added 2026-12-31. Selected by `Coupling.Form: "vonKarman"`; absent, nothing changes._

The channels above keep the film where the deflection stretches it. A real film
settles. In-plane sound crosses a 12" head in 80 µs and its lowest radial resonance
is near 7.8 kHz, so for the motions that matter here the film is in in-plane
equilibrium at every instant.

### The energy is still a sum of squares

A deflection \(w\) imposes the strain \(\tfrac12\nabla w\otimes\nabla w\). With the edge
held in the plane, the energy left after the film has relaxed is the largest one that
any stress in balance can claim:

\[
U=\max\_{\mathrm{div}\,N=0}\left[\tfrac12\int N:\nabla w\otimes\nabla w\,dA
-\frac{1}{2Eh}\int\left((1+\nu)N:N-\nu(\mathrm{tr}N)^2\right)dA\right]
=\frac{Eh}{8}\sum_k\left(\int M_k:\nabla w\otimes\nabla w\,dA\right)^2,
\]

for any complete set \(M_k\) of divergence-free stresses that is orthonormal in the
second integral. So the channel form survives with

\[
D^c\_{ij}=\sqrt{1-\nu^2}\int M_c:\nabla\varphi_i\otimes\nabla\varphi_j\,dA,
\qquad \tilde\beta=\frac{Eh}{2(1-\nu^2)},
\]

and with it the structural \(U\ge0\), the scalar discrete gradient and the solver.
Only the numbers in the table change.

`airy.go` writes the stresses as Airy functions \(F=r^nP(r^2)\cos n\theta\). Two per
angular order are biharmonic and exist because the held edge pulls. The rest are
\((1-r^2)^2P_k^{(2,n)}(2r^2-1)\), whose Laplacians are Zernike polynomials, so they are
orthogonal as they stand. The channels are the stresses the pump pairs raise,
orthonormalised. They hold all the energy the pumps store together, and therefore
all the force they put on any other mode.

**The uniform stress is one of them** (\(F=r^2\)) and it is what the tension law
already carries. Its share of Berger's coefficient is \((1+\nu)/2=0.69\), not one:
Berger spreads the _strain_ evenly, a held film spreads the _stress_. The model
applies that factor itself, so `BatterTensionCoefficientNPerM3` keeps its meaning.
With `CoefficientNPerM` at zero the channels take the film's stiffness from the same
field, \(\tilde\beta=\beta A\).

Assumed: an isotropic film with \(\nu=0.38\) (DuPont's data for Mylar), an edge that
does not move in the plane, no in-plane inertia. The edge matters most. A free one
would leave 0.142 of the 0.911 below. Torin's thesis (Edinburgh 2016) takes the free
edge and gets 7 ¢ on a fundamental where the drum gave 46 and Berger 78, so real
heads are nearer to a held one.

### Against independent solutions

| Quartic term, \(Eh=R=1\) | Berger | Local quartic | Relaxed film |
| ------------------------ | -----: | ------------: | -----------: |
| (0,1)⁴                   |  1.115 |         1.225 |        0.911 |
| (0,1)³ (0,2)             |      0 |        −1.063 |       +0.569 |
| (0,1)³ (0,3)             |      0 |        −0.967 |       −0.123 |
| (0,1)² (0,2)²            |   5.05 |         12.11 |         5.56 |

- **Published.** A flat membrane held at its edge under a uniform load has a known
  answer (Hencky 1915, corrected by Fichter, NASA TP-3658, 1997). Twelve modes of
  this energy give a centre deflection of 0.6769, 0.6530 and 0.6258
  \((qa/Eh)^{1/3}a\) at \(\nu\) of 0.2, 0.3 and 0.4, against 0.6775, 0.6534 and 0.6262.
- **Computed another way.** For 14 pairs of modes up to order 4, 21 harmonics, a
  finite element solution for the film's _displacements_ gives the same energy to
  1 part in 10⁵. It bounds the energy from above and this one from below.
- The axisymmetric column repeats a separate integration of the ring equation.

What a listener gets out of the coupling therefore changes: the term that feeds the
(0,2) has half the size and the other sign, and the one that feeds the (0,3) an
eighth.

## How far a tom bends

_Added 2026-12-31._ The tension cap of 0.15 was set to put the 12" fixture at 149 ¢,
inside a range of 130 to 165 ¢ that this record called published. It is not a range
of toms. 133 ¢ is one hard hit on a 14" drum _without_ a resonant head (Gärder,
Chalmers 2005), and 165 ¢ is 10 %, which Fletcher & Bassett (1978) and Rossing (1992)
give for a **bass** drum. Toms:

| Source                          | Drum                   | Hard hit                                 |
| ------------------------------- | ---------------------- | ---------------------------------------- |
| Dahl 1997, p. 61 and Fig. 5     | 12", two heads, 110 Hz | 289 ¢ (text), ~355 at the start (figure) |
| Kirby & Sandler, DAFx-20, Fig 5 | 10", 130 Hz            | ~359 ¢ at ff, 195 at f, 122 at mp        |

The figures are read by eye. The recordings of this project, hardest take, in cents
above the late frequency:

| Set            | Late   | 20 ms |  30 |  50 | 100 | 150 |
| -------------- | ------ | ----: | --: | --: | --: | --: |
| 12" lp         | 120 Hz |   551 | 317 | 281 | 197 | 136 |
| 12" mp         | 138 Hz |   320 | 246 | 180 | 104 |  83 |
| 12" hp, centre | 177 Hz |   144 | 152 | 117 |  52 |  24 |
| 8" lp          | 240 Hz |   194 | 152 |  94 |  36 |  27 |

All of them fall fastest at the start. The slacker the head, the further it bends,
so no single target exists.

### The limit

A `tanh` that a strike reaches holds the pitch for 100 ms and lets go. It also lets
the head travel too far: the default's (0,1) reaches 10.3 mm on the isolated head,
and 6.0 without it, where Torin's laser reads about 6 mm on a very hard hit. `TensionLimit: "retainedModes"` leaves \(\Delta T=\beta S\) alone up to a limit and
holds the tension there beyond it. Its potential goes on as its own tangent, so the
discrete gradient stays exact.

The limit comes from the modes that exist. The implicit midpoint rule turns an
oscillator at \(\omega\) at \(\tfrac2h\arctan\tfrac{\omega h}2\), which is below half the
sample rate for every \(\omega\), so a tension rise cannot alias a mode at all. What
remains to be asked is that every retained mode is still heard below \(0.45f_s\):

\[
\omega_i^2+r\frac{T_0}{\mu}k_i^2\le\left(2f_s\tan(0.45\pi)\right)^2 .
\]

That gives \(r\) in the thousands for the default at 48 kHz, 153 at 8 kHz, and never
less than 15 for any bank.
The channels share it, as they share the cap. The validator holds the cubic force to
its alias band at rest and no longer at the limit. In the sweep below its highest
product stays under \(0.46f_s\) from 32 kHz up and under \(0.24f_s\) from 44.1 kHz; at
22 kHz the largest tier can fold (\(0.59f_s\)), at levels nobody has measured.

Measured over 25 random drums from the whole knob range at each tier and at eight
rates from 8 to 96 kHz, five full strikes 30 to 130 ms apart, both contact models:
the tension rises to 27 times the static one on 16 cm heads at 300 N/m, and **at most
13 % of the limit is used**. Every step was solved. Such steps need more passes than
the 8 the old solver allows (up to 9 at 48 kHz, about 20 to 40 below 22 kHz, 101 in
one case at 11 kHz), so this mode has a solver with a shortened step and a cap of 128. The
default drum averages 3.0, as before.

At 8 to 22 kHz some knob settings do not validate, because the cubic force or the
attack band does not fit below half the sample rate. That was so before.

### Old and new

Isolated head, losses 8 s⁻¹, struck at the centre, cents above rest. _Old_ is the
local quartic with the 0.15 cap, _new_ the relaxed film without a cap. The contact is
Hertzian; the impulse is stick mass times speed.

| Drum       | Impulse | Old: 20 / 30 / 50 / 100 / 150 ms | New: 20 / 30 / 50 / 100 / 150 ms |
| ---------- | ------: | -------------------------------- | -------------------------------- |
| 12" 110 Hz | 0.05 Ns | 157 / 149 / 114 / 55 / 30        | 93 / 80 / 61 / 29 / 13           |
| 12" 110 Hz | 0.10 Ns | 225 / 210 / 183 / 164 / 89       | 254 / 223 / 172 / 87 / 43        |
| 12" 110 Hz | 0.15 Ns | 228 / 214 / 194 / 193 / 151      | 364 / 328 / 259 / 136 / 67       |
| 12" 110 Hz | 0.23 Ns | 225 / 214 / 194 / 206 / 205      | 532 / 486 / 395 / 216 / 111      |
| 12" 150 Hz | 0.05 Ns | 55 / 52 / 38 / 16 / 6            | 25 / 20 / 14 / 7 / 3             |
| 12" 150 Hz | 0.10 Ns | 142 / 130 / 92 / 48 / 27         | 93 / 80 / 60 / 28 / 12           |
| 12" 150 Hz | 0.15 Ns | 191 / 175 / 150 / 96 / 51        | 156 / 137 / 106 / 50 / 24        |
| 12" 150 Hz | 0.23 Ns | 209 / 197 / 192 / 153 / 94       | 248 / 221 / 170 / 87 / 41        |
| 12" 177 Hz | 0.05 Ns | 26 / 23 / 18 / 8 / 3             | 9 / 8 / 6 / 2 / 1                |
| 12" 177 Hz | 0.10 Ns | 80 / 70 / 51 / 21 / 10           | 42 / 36 / 27 / 12 / 5            |
| 12" 177 Hz | 0.15 Ns | 133 / 121 / 84 / 45 / 23         | 80 / 72 / 53 / 25 / 11           |
| 12" 177 Hz | 0.23 Ns | 187 / 176 / 153 / 99 / 52        | 158 / 140 / 106 / 51 / 24        |
| 8" 240 Hz  | 0.05 Ns | 82 / 72 / 55 / 27 / 13           | 64 / 55 / 41 / 19 / 8            |
| 8" 240 Hz  | 0.10 Ns | 133 / 126 / 111 / 67 / 34        | 56 / 48 / 36 / 16 / 7            |
| 8" 240 Hz  | 0.15 Ns | 145 / 136 / 117 / 67 / 33        | 40 / 34 / 25 / 11 / 5            |
| 8" 240 Hz  | 0.23 Ns | 171 / 170 / 162 / 127 / 77       | 72 / 62 / 46 / 22 / 10           |

With the prescribed half-sine:

| Drum       | Impulse | Old: 20 / 30 / 50 / 100 / 150 ms | New: 20 / 30 / 50 / 100 / 150 ms |
| ---------- | ------: | -------------------------------- | -------------------------------- |
| 12" 110 Hz | 0.05 Ns | 151 / 150 / 149 / 140 / 116      | 371 / 329 / 262 / 137 / 66       |
| 12" 110 Hz | 0.10 Ns | 153 / 151 / 151 / 150 / 147      | 475 / 426 / 344 / 186 / 93       |
| 12" 110 Hz | 0.15 Ns | 153 / 151 / 151 / 151 / 150      | 454 / 410 / 330 / 180 / 89       |
| 12" 110 Hz | 0.23 Ns | 153 / 150 / 151 / 152 / 152      | 351 / 308 / 249 / 136 / 66       |
| 12" 150 Hz | 0.05 Ns | 117 / 110 / 94 / 53 / 26         | 103 / 89 / 66 / 31 / 14          |
| 12" 150 Hz | 0.10 Ns | 146 / 145 / 140 / 120 / 81       | 153 / 134 / 101 / 48 / 22        |
| 12" 150 Hz | 0.15 Ns | 149 / 149 / 148 / 141 / 121      | 139 / 120 / 91 / 43 / 20         |
| 12" 150 Hz | 0.23 Ns | 151 / 151 / 151 / 150 / 143      | 123 / 102 / 82 / 36 / 17         |
| 12" 177 Hz | 0.05 Ns | 50 / 43 / 32 / 15 / 7            | 35 / 30 / 22 / 10 / 4            |
| 12" 177 Hz | 0.10 Ns | 114 / 106 / 91 / 50 / 24         | 59 / 50 / 37 / 17 / 8            |
| 12" 177 Hz | 0.15 Ns | 139 / 136 / 127 / 91 / 51        | 56 / 46 / 35 / 16 / 7            |
| 12" 177 Hz | 0.23 Ns | 149 / 148 / 144 / 129 / 94       | 47 / 39 / 30 / 13 / 6            |
| 8" 240 Hz  | 0.05 Ns | 11 / 9 / 7 / 3 / 1               | 10 / 9 / 6 / 3 / 1               |
| 8" 240 Hz  | 0.10 Ns | 43 / 38 / 28 / 13 / 6            | 145 / 126 / 96 / 45 / 21         |
| 8" 240 Hz  | 0.15 Ns | 82 / 73 / 57 / 28 / 13           | 226 / 199 / 152 / 75 / 35        |
| 8" 240 Hz  | 0.23 Ns | 122 / 115 / 100 / 59 / 29        | 209 / 183 / 143 / 70 / 33        |

- **At 110 Hz and 0.15 Ns the new form gives 364 ¢ falling to 67 ¢ at 150 ms.** Dahl's
  drum starts near 355 and is back after about 150 ms. No number was fitted to it.
- With the Hertzian contact every 12" drum bends further the harder it is hit and
  falls fastest at the start.
- **The prescribed half-sine cannot do that once the cap is gone.** It pushes for
  5.5 ms whatever the head does, and a stiffer head has swung back against it by
  then: at 150 Hz a harder strike bends _less_ (153, 139, 123 ¢).
- At 177 Hz the hardest strike reaches 140 ¢ at 30 ms, against 152 recorded.
- The 8" drum does not come out right with the Hertzian contact (34 to 62 ¢ against
  152). A 15 g stick on that head meets it several times. That is the contact, not
  the tension.

### `NLIN` near zero

`tomparams.Config` scales the two tension coefficients with `NLIN` and leaves
`Coupling.CoefficientNPerM` alone. At `NLIN` 0.001 the drum still differs from the
linear one by −5.4 dB of its own level, and at exactly 0 the coupling switches off. In
the relaxed form with a zero `CoefficientNPerM` the coupling follows the batter
coefficient and the difference fades to −33.9 dB. The local form would need
`config.Nonlinearity.Coupling.CoefficientNPerM *= nonlinearScale` in
`tomparams.Config`, which changes the sound at every setting but `NLIN` 1. Neither is
done here.

## Discrete passivity

The update retains the P3 implicit-midpoint cavity solve and evaluates the
nonlinear force with the discrete tension

\[
\overline{\Delta T}
=

2\frac{U\_\mathrm{B}(S^{n+1})-U\_\mathrm{B}(S^n)}
{S^{n+1}-S^n}.
\]

Its limiting value is used when the two strain measures are nearly equal.
Because

\[
S^{n+1}-S^n
=2h\sum_i\Gamma_i\bar q_i\bar v_i,
\]

the work of the nonlinear modal force is exactly the change in
\(U\_\mathrm{B}\). After the finite strike pulse ends, the complete discrete
energy therefore satisfies, up to the nonlinear solve tolerance,

\[
E^{n+1}-E^n =
-h\sum_i 2d_i m_i\bar v_i^2
-h\lambda\frac{\bar p^2}{K}\leq0.
\]

The lossless update conserves linear head energy, nonlinear potential, and
cavity energy together. A fixed-point solve couples the two scalar head
tensions to the rank-one cavity pressure. It stops at a relative tension
tolerance of \(2\times10^{-12}\) and is bounded to eight iterations, so audio
work cannot become unbounded.

`DoubleHeadOutput` exposes each head's tension increase, linear head energy,
nonlinear potential, total energies, and the iteration count used by the last
sample. With nonlinearity disabled, the linear zero-cavity path still uses the
original exact state transition.

## Bounds and alias control

This section is about the configured limit. For the other one see
[The limit](#the-limit).

Both tension coefficients are validated in \([0,10^9]\) N/m³, and both render
finite at that limit — the smooth cap makes stability independent of displacement
magnitude, which is exactly the property the coupling channels lack (see
"Passive is not the same as stable at this timestep"). It is also restricted
by each enabled head's modal frequency limit \(\alpha f_s\):

\[
r < \frac{1}{4\alpha^2}-1.
\]

The membrane contribution can therefore rise by at most \(1+r\), keeping
every retained mode below \(f_s/2\). This is conservative because bending
stiffness does not scale with the tension increase. A test checks the bound
against every generated batter and resonant mode, while a raw-radiation FFT
checks that the top one percent below Nyquist remains negligible.

## Verification

The deterministic P4 suite covers:

- velocity-dependent first-mode glide: with the isolated default batter
  fixture, velocity 0.2 measures about 150.19 to 150.09 Hz, while velocity 1.0
  measures about 158.73 to 150.09 Hz — a 96.9-cent glide.

  The coefficients have now been raised twice, and the second time was forced by
  the retuning rather than chosen. A stiffer head sees a smaller _relative_
  tension excursion from the same strike, so the fourfold raise that produced
  102.8 cents at 600 N/m produced only 20.7 at 1250. Restoring an audible glide
  took another factor of two on top of that, to \(9.6\times10^6\) N/m³ on the
  batter. The cost is accuracy against the oversampled reference, which went from
  0.083 % to 0.290 % of a 1.5 % ceiling — still an order of magnitude clear, but
  no longer negligibly so, and this is the term that limits how much further the
  coefficients can go;

- attack-spectrum change: the centroid _above the fundamental_ rises from about
  360 Hz to 367 Hz between those velocities. It is measured above the fundamental
  because tension modulation shifts every partial upward rather than moving
  energy into the top of the spectrum, and a full-band centroid is dominated by
  the fundamental's level instead.

  It is also measured over a 43 ms window rather than the 171 ms it first used.
  A Hann window over 171 ms suppresses exactly the interval where the tension is
  raised and emphasises the settled middle, so once the glide grew large the
  measured centroid moved _down_ with velocity — 371.2 Hz quiet against 363.8
  loud. That was a property of the window, not of the model, and the test was
  measuring the window;

- a 48 kHz trajectory against the same nonlinear system oversampled at
  192 kHz (0.08 percent maximum displacement error in the test fixture);
- lossless nonlinear energy conservation for both the isolated head and the
  coupled two-head/cavity system;
- monotonic dissipation with configured losses, finite output at the maximum
  allowed coefficient, modal Nyquist headroom, and zero render allocations.

The Standard model was also benchmarked with a full-velocity retrigger before
every 512-sample chunk, keeping the nonlinear solve continuously active. On the
2026-07-29 development machine, at 96 total oscillators, it measured
103 ksamples/s (2.14 times real time) on Linux/amd64 and 71 ksamples/s
(1.48 times real time) on `js/wasm` under Node, with zero allocations. After P8
the same worst case measures 79.5 ksamples/s (1.66 times real time) on `js/wasm`
at 102 oscillators — a wider modal band and an added noise layer for slightly
less cost. See [`physical-hybrid.md`](physical-hybrid.md).

## The solve cost, measured

`nonlinearSolveIterations = 8` is a cap, not a cost. The fixed-point iteration
exits as soon as the tension stops moving, and at full velocity on the shipped
configuration that is a mean of **2.88** iterations. It also does not grow when
the glide is made audible: sweeping the tension coefficient over a 32-fold range
moves the mean only from 2.88 to 3.09, because a stiffer law both perturbs the
tension more and contracts faster once `tanh` begins to saturate.

This retires a planned change. P8 proposed replacing this solve with an explicit
energy-proportional detune (Avanzini et al., _JASA_ 131(1) 2012) to buy back
"6 times the voice", on the assumption that all eight iterations ran. They do
not, the real figure is about three, and it does not move — so the
discrete-gradient solve keeps its exact energy bookkeeping and nothing was traded
away for a saving that was never there.

The real limit on the tension coefficient is accuracy, not cost, and it is not
the Nyquist-bound test: that computes its bound from `MaximumTensionRatio` and
the mode wavenumbers alone, so the coefficient does not appear in it and it
cannot fail however far the coefficient is raised. What binds is the 4x
oversampled trajectory comparison, whose error grows from 0.0773 % to 0.0833 % at
the shipped fourfold coefficient against a 1.5 % ceiling, and the requirement
that the glide stay velocity-dependent: past about eight times the original
coefficient the loud hit sits on the `tanh` plateau, which flattens the glide
into a hold-then-drop and erodes exactly the expressiveness it exists for.

## Contact-model correction

The original P4 decision retained a hardness-only raised-sine force pulse
without checking its shipped duration. That was an error: HARD 0.7 produced
0.71 ms of contact and heavily excited the 300–650 Hz modes. Measurements on a
12-inch tom report approximately 8 ms for a quiet central hit and 5.5 ms for a
loud one:

- S. Dahl, [“Spectral changes in the tom-tom related to striking
  force”](https://www.speech.kth.se/qpsr/1997/1997_38_1_059-065.pdf),
  TMH-QPSR 38(1), 1997.

The corrected prescribed-force model interpolates between those measured
velocity endpoints. HARD scales the duration around the shipped stick
hardness, while the normalized pulse keeps total prescribed impulse fixed.
Coefficients are written directly into preallocated pending-force storage, so
Trigger and Render remain allocation-free. Louder strikes now shorten contact
and brighten the attack as observed, instead of velocity changing amplitude
alone.

This is still not a unilateral stick/head collision solve. A future
mass-contact model should enter only with force/displacement or multi-velocity
recordings and should use an energy-based update. The corrected prescribed
pulse is intentionally bounded and measurement-anchored rather than presented
as a complete contact simulation.
