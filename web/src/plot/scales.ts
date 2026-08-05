// Pure plotting arithmetic: value → pixel, and the tick choices that go with
// it. Extracted so it can be unit-tested without a DOM, the same reason
// knobMath.ts exists.
//
// Everything here is deliberately small and deliberately explicit about the
// degenerate cases, because the data driving these charts is measured: an
// extraction that found no partials gives an empty domain, a spectrum of
// digital silence is a constant, and a log axis will be handed a zero sooner or
// later. Each of those draws *something* legible rather than NaN.

export interface Extent {
  min: number;
  max: number;
}

/**
 * The chart frame's margins, and the pixel rectangle inside them.
 *
 * They live here rather than beside the Chart component because they are the
 * geometry the *scales* are built over — a caller needs them before it has a
 * chart to put them in — and because a module that exports both a component and
 * a constant loses fast refresh.
 */
export const MARGIN = { top: 10, right: 14, bottom: 32, left: 52 };

/** plotArea is the pixel rectangle the scales should be built over. */
export function plotArea(width: number, height: number) {
  return {
    x: { min: MARGIN.left, max: width - MARGIN.right },
    // Inverted: SVG y grows downward, and every quantity on these charts grows
    // upward.
    y: { min: height - MARGIN.bottom, max: MARGIN.top },
  };
}

/** A mapping from a data domain onto a pixel range. */
export interface Scale {
  (value: number): number;
  readonly domain: Extent;
  readonly range: Extent;
  /** The inverse; used to turn a click position back into a frequency. */
  invert(pixel: number): number;
}

/**
 * extent is the range of the finite values in `values`.
 *
 * Non-finite entries are skipped rather than propagated: a dB array with a
 * -Infinity for a silent bin is normal, and letting it become the minimum would
 * flatten every chart it appears in.
 */
export function extent(values: readonly number[]): Extent {
  let min = Infinity;
  let max = -Infinity;

  for (const value of values) {
    if (!Number.isFinite(value)) continue;
    if (value < min) min = value;
    if (value > max) max = value;
  }

  if (min > max) return { min: 0, max: 1 };

  return { min, max };
}

/** pad widens an extent by a fraction of its own span, for chart headroom. */
export function pad(domain: Extent, fraction: number): Extent {
  const span = domain.max - domain.min;

  // A constant series has no span to take a fraction of, so widen it by an
  // absolute amount instead. Otherwise it would map to a single pixel row and
  // the line would vanish into an axis.
  if (span === 0) {
    const amount = Math.abs(domain.min) * fraction || 1;
    return { min: domain.min - amount, max: domain.max + amount };
  }

  return {
    min: domain.min - span * fraction,
    max: domain.max + span * fraction,
  };
}

export function linearScale(domain: Extent, range: Extent): Scale {
  const span = domain.max - domain.min || 1;
  const pixels = range.max - range.min;

  return Object.assign(
    (value: number) => range.min + ((value - domain.min) / span) * pixels,
    {
      domain,
      range,
      invert: (pixel: number) =>
        domain.min + ((pixel - range.min) / (pixels || 1)) * span,
    },
  );
}

/**
 * logScale maps a positive domain logarithmically.
 *
 * A frequency axis over a drum's partials spans three decades; drawn linearly,
 * three quarters of the width would carry nothing the ear distinguishes. The
 * floor at LOG_FLOOR is what keeps a zero-hertz DC bin — which every FFT has —
 * from taking the axis to -Infinity.
 */
export const LOG_FLOOR = 1e-6;

export function logScale(domain: Extent, range: Extent): Scale {
  const low = Math.log10(Math.max(domain.min, LOG_FLOOR));
  const high = Math.log10(Math.max(domain.max, LOG_FLOOR * 10));
  const span = high - low || 1;
  const pixels = range.max - range.min;

  return Object.assign(
    (value: number) =>
      range.min +
      ((Math.log10(Math.max(value, LOG_FLOOR)) - low) / span) * pixels,
    {
      domain,
      range,
      invert: (pixel: number) =>
        Math.pow(10, low + ((pixel - range.min) / (pixels || 1)) * span),
    },
  );
}

/**
 * ticks picks at most `count` round values inside a linear domain.
 *
 * "Round" means a 1, 2 or 5 times a power of ten — the standard choice, and the
 * one that keeps a dB axis landing on -10, -20, -30 rather than -11.7.
 */
export function ticks(domain: Extent, count = 6): number[] {
  const span = domain.max - domain.min;
  if (!Number.isFinite(span) || span <= 0) return [domain.min];

  const rough = span / Math.max(count, 1);
  const magnitude = Math.pow(10, Math.floor(Math.log10(rough)));
  const normalized = rough / magnitude;

  const step =
    magnitude *
    (normalized >= 5 ? 5 : normalized >= 2 ? 2 : normalized >= 1 ? 1 : 0.5);

  const out: number[] = [];
  for (
    let value = Math.ceil(domain.min / step) * step;
    value <= domain.max + step * 1e-9;
    value += step
  ) {
    // Snap away the accumulated float error, or a "0" tick prints as 3e-17.
    out.push(Math.abs(value) < step * 1e-9 ? 0 : value);
  }

  return out;
}

/** logTicks picks the decade and half-decade marks inside a log domain. */
export function logTicks(domain: Extent): number[] {
  const low = Math.max(domain.min, LOG_FLOOR);
  const out: number[] = [];

  for (
    let decade = Math.pow(10, Math.floor(Math.log10(low)));
    decade <= domain.max;
    decade *= 10
  ) {
    for (const multiple of [1, 2, 5]) {
      const value = decade * multiple;
      if (value >= low && value <= domain.max) out.push(value);
    }
  }

  return out;
}

/**
 * polyline is an SVG points attribute over a pair of scales.
 *
 * Non-finite points are dropped rather than drawn, which is why this returns a
 * string of `<polyline>` points rather than a path: an omitted point in a
 * polyline joins its neighbours, which is the right reading of a dropped bin —
 * "nothing was measured here", not "the signal went to zero here".
 */
export function polyline(
  xs: readonly number[],
  ys: readonly number[],
  x: Scale,
  y: Scale,
): string {
  const parts: string[] = [];
  const count = Math.min(xs.length, ys.length);

  for (let index = 0; index < count; index++) {
    const xv = xs[index];
    const yv = ys[index];
    if (!Number.isFinite(xv) || !Number.isFinite(yv)) continue;
    parts.push(`${x(xv).toFixed(2)},${y(yv).toFixed(2)}`);
  }

  return parts.join(" ");
}
