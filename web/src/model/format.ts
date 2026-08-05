// Readout formatting, and the normalized→engineering mapping the readouts need.
//
// The mapping is a *mirror* of tomparams.Map, and the only one in this app: a
// knob shows the value in metres or newtons per metre while the engine is told
// a position in [0,1], so something on this side has to convert. That it is a
// second implementation of a Go function is a real risk, and it is answered by
// TestMapMirrorsTheGoTable in format.test.ts, which checks the mirror against
// the shipped constants the generated table carries — every spec's `shipped`
// value must come back out of `map(spec, spec.default)`.

import type { TomParamSpec } from "./tomParams.generated";

/** One step of the UI's 8-bit persistence quantisation. Mirrors tomparams.ByteStep. */
export const BYTE_STEP = 1 / 255;

/**
 * map turns a normalized knob position into its engineering value.
 *
 * The snap in the first branch is not a rounding convenience — it is the detent
 * tomparams.Map documents. Persistence quantises every scalar to one byte, so a
 * default of 0.4648 round-trips as 0.4667, and without the snap an untouched
 * parameter would drift on every save/reload. Leaving it out here would make
 * the readout disagree with the drum by that same drift, at exactly the resting
 * position where a user is most likely to be reading it.
 */
export function map(spec: TomParamSpec, value01: number): number {
  const position = clamp01(value01);

  if (Math.abs(position - spec.default) < BYTE_STEP / 2) return spec.shipped;

  // A choice's range is [0, n-1] and the value is an index, so it rounds rather
  // than interpolating: there is nothing between "Standard" and "High".
  if (spec.choices && spec.choices.length > 0) {
    return Math.round(position * (spec.choices.length - 1));
  }

  if (spec.kind === "exp") {
    // Geometric interpolation, so a knob's fractional resolution is constant
    // across a range spanning a decade or more — which every tension and every
    // stiffness here does.
    return spec.min * Math.pow(spec.max / spec.min, position);
  }

  return spec.min + (spec.max - spec.min) * position;
}

/**
 * unmap is map's inverse: an engineering value back to a knob position.
 *
 * Exact except across map's detent, which is one-way by construction — inside
 * the dead zone every position reads as `shipped`, and `unmap(shipped)` returns
 * `default`, which is the direction that matters.
 */
export function unmap(spec: TomParamSpec, value: number): number {
  if (spec.choices && spec.choices.length > 0) {
    return clamp01(value / (spec.choices.length - 1));
  }

  if (spec.kind === "exp") {
    if (value <= 0 || spec.min <= 0) return 0;
    return clamp01(Math.log(value / spec.min) / Math.log(spec.max / spec.min));
  }

  const span = spec.max - spec.min;
  if (span === 0) return 0;

  return clamp01((value - spec.min) / span);
}

export function clamp01(value: number): number {
  return Math.max(0, Math.min(1, value));
}

/**
 * readout is what goes under a knob: the engineering value, its unit, and — for
 * a discrete parameter — the name of the choice rather than a number nobody can
 * read as "medium quality".
 */
export function readout(spec: TomParamSpec, value01: number): string {
  if (spec.choices && spec.choices.length > 0) {
    const index = Math.min(
      spec.choices.length - 1,
      Math.max(0, map(spec, value01)),
    );
    return spec.choices[index];
  }

  const value = map(spec, value01);
  const digits = spec.unit === "m" && value < 0.01 ? 4 : spec.digits;

  return spec.unit
    ? `${value.toFixed(digits)} ${spec.unit}`
    : value.toFixed(digits);
}

/** hz formats a frequency with a resolution the eye can use at any decade. */
export function hz(value: number): string {
  if (!Number.isFinite(value)) return "—";
  if (value >= 1000) return `${(value / 1000).toFixed(2)} kHz`;
  if (value >= 100) return `${value.toFixed(1)} Hz`;
  return `${value.toFixed(2)} Hz`;
}

/** db formats a level, always signed, because the sign is the whole reading. */
export function db(value: number): string {
  if (!Number.isFinite(value)) return "—";
  return `${value >= 0 ? "+" : "−"}${Math.abs(value).toFixed(1)} dB`;
}

/** seconds formats a ring time in the units it is actually read in. */
export function seconds(value: number): string {
  if (!Number.isFinite(value) || value <= 0) return "—";
  if (value < 0.1) return `${(value * 1000).toFixed(0)} ms`;
  return `${value.toFixed(3)} s`;
}

/** cents formats a frequency error, signed. */
export function cents(value: number): string {
  if (!Number.isFinite(value)) return "—";
  return `${value >= 0 ? "+" : "−"}${Math.abs(value).toFixed(0)}¢`;
}

/** si formats an engineering quantity across whatever decades it spans. */
export function si(value: number, digits = 3): string {
  if (!Number.isFinite(value)) return "—";
  if (value === 0) return "0";

  const magnitude = Math.abs(value);
  if (magnitude < 1e-3 || magnitude >= 1e6) return value.toExponential(digits);

  return value.toPrecision(digits + 1);
}

/**
 * ratio formats a term's contribution over its adoption gate.
 *
 * Two decimals, because the whole reading is whether it is above or below 1.0
 * and a term at 0.98 is a different statement from one at 1.4. Below 1.0 the
 * term is inside the objective's own measured reproducibility floor and has not
 * moved in any sense that means anything.
 */
export function ratio(value: number): string {
  if (!Number.isFinite(value)) return "—";
  return `${value.toFixed(2)}×`;
}
