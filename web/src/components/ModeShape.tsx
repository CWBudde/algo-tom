import { useMemo } from "react";
import type { Mode } from "../model/types";
import { modeShape } from "../plot/bessel";
import { hz } from "../model/format";
import "./ModeShape.css";

// The selected mode, drawn as the head sees it.
//
// A polar grid of displacement, diverging blue↔red about a neutral midpoint,
// because the quantity genuinely has a zero that means something: the nodal
// lines are where the head does not move, and they are what the (m, n) label is
// naming. A sequential ramp would render the nodes as "medium" and hide the
// only structure the picture exists to show.

const RESOLUTION = 44; // cells per axis across the head

/** Diverging pair with a neutral midpoint, per the palette. */
const POSITIVE = [57, 135, 229]; // blue
const NEGATIVE = [208, 59, 59]; // red
const NEUTRAL = [56, 56, 53];

function colour(value: number): string {
  const magnitude = Math.min(1, Math.abs(value));
  const pole = value >= 0 ? POSITIVE : NEGATIVE;

  const mix = (index: number) =>
    Math.round(NEUTRAL[index] + (pole[index] - NEUTRAL[index]) * magnitude);

  return `rgb(${mix(0)} ${mix(1)} ${mix(2)})`;
}

export default function ModeShape({ mode }: { mode: Mode }) {
  const cells = useMemo(() => {
    const out: { x: number; y: number; fill: string }[] = [];
    const step = 2 / RESOLUTION;

    // Peak normalisation over the sampled grid rather than an analytic maximum:
    // the point is that every mode uses the full colour range, so the shape is
    // legible whether its Bessel lobe peaks at 0.58 or 0.16.
    let peak = 0;
    const values: number[] = [];

    for (let row = 0; row < RESOLUTION; row++) {
      for (let column = 0; column < RESOLUTION; column++) {
        const x = -1 + (column + 0.5) * step;
        const y = -1 + (row + 0.5) * step;
        const radius = Math.hypot(x, y);

        if (radius > 1) {
          values.push(NaN);
          continue;
        }

        const value = modeShape(
          mode.azimuthalOrder,
          mode.besselZero,
          radius,
          Math.atan2(y, x),
          mode.orientation,
        );
        values.push(value);
        peak = Math.max(peak, Math.abs(value));
      }
    }

    let index = 0;
    for (let row = 0; row < RESOLUTION; row++) {
      for (let column = 0; column < RESOLUTION; column++) {
        const value = values[index++];
        if (Number.isNaN(value)) continue;

        out.push({
          x: column * step - 1,
          y: row * step - 1,
          fill: colour(peak > 0 ? value / peak : 0),
        });
      }
    }

    return { out, step };
  }, [mode]);

  const label = `(${mode.azimuthalOrder}, ${mode.radialOrder})${
    mode.azimuthalOrder > 0 ? ` ${mode.orientation}` : ""
  }`;

  return (
    <figure className="mode-shape">
      <svg
        viewBox="-1.06 -1.06 2.12 2.12"
        role="img"
        aria-label={`Displacement of mode ${label} at ${hz(mode.frequencyHz)}: ${mode.azimuthalOrder} nodal diameters and ${mode.radialOrder} nodal circles.`}
      >
        {cells.out.map((cell) => (
          <rect
            key={`${cell.x}:${cell.y}`}
            x={cell.x}
            y={cell.y}
            // A hair of overlap, or the antialiased seams between cells draw a
            // grid of dark lines the head does not have.
            width={cells.step * 1.02}
            height={cells.step * 1.02}
            fill={cell.fill}
          />
        ))}
        <circle
          cx={0}
          cy={0}
          r={1}
          fill="none"
          stroke="rgba(255,255,255,0.22)"
          strokeWidth={0.014}
        />
      </svg>
      <figcaption>
        <strong>{label}</strong>
        <span>{hz(mode.frequencyHz)}</span>
        <span>
          {mode.azimuthalOrder} nodal diameter
          {mode.azimuthalOrder === 1 ? "" : "s"}, {mode.radialOrder - 1} nodal
          circle{mode.radialOrder - 1 === 1 ? "" : "s"}
        </span>
      </figcaption>
    </figure>
  );
}
