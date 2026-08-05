// Bessel functions of the first kind, integer order, for drawing mode shapes.
//
// This is the one piece of numerics in the demo that is *not* a wrapper over the
// engine, and it is worth being explicit about why that is acceptable here when
// it would not be anywhere else: nothing scored depends on it. The engine solves
// the drum; this draws a picture of one mode's shape so the (m, n) label in the
// table means something. If it were even slightly wrong the audio would be
// unaffected — which is precisely the property the spectrum and decay panels do
// not have, and why those call into Go instead.
//
// The method is Bessel's own integral,
//
//     J_m(x) = (1/π) ∫₀^π cos(m t − x sin t) dt,
//
// evaluated with the trapezoid rule. The integrand is smooth and periodic, so
// the trapezoid rule converges geometrically rather than at second order —
// a few hundred points is exact to machine precision over the range a drumhead
// mode can reach. A power series would be shorter and would lose most of its
// digits to cancellation by x ≈ 15, which is inside the range here.

/** Quadrature points. Ample for the orders and arguments a head can produce. */
const STEPS = 512;

/**
 * besselJ is J_m(x) for a non-negative integer order.
 *
 * Negative x is handled by the parity identity J_m(−x) = (−1)^m J_m(x) rather
 * than by the quadrature, which is symmetric in a way that would silently
 * return the wrong sign for odd orders.
 */
export function besselJ(order: number, x: number): number {
  if (!Number.isFinite(x)) return NaN;
  if (x < 0) return (order % 2 === 0 ? 1 : -1) * besselJ(order, -x);

  const step = Math.PI / STEPS;
  let sum = 0;

  // The integrand vanishes at neither endpoint in general, so both are included
  // at half weight — that is what makes this the trapezoid rule and not a
  // midpoint sum that would lose the geometric convergence.
  for (let index = 0; index <= STEPS; index++) {
    const t = index * step;
    const weight = index === 0 || index === STEPS ? 0.5 : 1;
    sum += weight * Math.cos(order * t - x * Math.sin(t));
  }

  return (sum * step) / Math.PI;
}

/**
 * modeShape is the transverse displacement of a circular membrane mode at a
 * point, normalized so the peak is around ±1.
 *
 * `radius01` is the fraction of the head's radius and `angleRad` the azimuth.
 * `besselZero` is the mode's own zero — the boundary condition — so the shape
 * lands on exactly zero at the rim, whatever the order.
 */
export function modeShape(
  azimuthalOrder: number,
  besselZero: number,
  radius01: number,
  angleRad: number,
  /** "sin" for the second of a degenerate pair; anything else is the cosine. */
  orientation: string,
): number {
  const radial = besselJ(azimuthalOrder, besselZero * radius01);

  if (azimuthalOrder === 0) return radial;

  return (
    radial *
    (orientation === "sin"
      ? Math.sin(azimuthalOrder * angleRad)
      : Math.cos(azimuthalOrder * angleRad))
  );
}
