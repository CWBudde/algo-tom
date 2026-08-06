import type { ReactNode } from "react";
import { MARGIN, type Scale, logTicks, ticks } from "./scales";
import "./Chart.css";

// The frame every chart in this demo is drawn in: margins, axes, grid, and a
// clipped plot area. Marks are the caller's business; the furniture is not,
// because eight charts each inventing their own tick spacing is how a page
// stops reading as one instrument.
//
// Axes are recessive by construction — the grid is a low-opacity rule and the
// tick text is muted ink — so that the measured data is the only thing with
// contrast on the panel.

export interface ChartProps {
  width: number;
  height: number;
  x: Scale;
  y: Scale;
  xLabel: string;
  yLabel: string;
  /** Log axes get decade ticks and terse labels; linear axes get round steps. */
  xLog?: boolean;
  /** An accessible summary. A chart with no text alternative is a picture. */
  title: string;
  children: ReactNode;
  /** Drawn above the marks, unclipped — labels, legends, crosshairs. */
  overlay?: ReactNode;
}

function formatTick(value: number, log: boolean): string {
  if (log) {
    if (value >= 1000) return `${value / 1000}k`;
    return String(value);
  }

  const magnitude = Math.abs(value);
  if (magnitude !== 0 && (magnitude < 0.01 || magnitude >= 100000)) {
    return value.toExponential(0);
  }

  return String(Math.round(value * 1000) / 1000);
}

export default function Chart({
  width,
  height,
  x,
  y,
  xLabel,
  yLabel,
  xLog = false,
  title,
  children,
  overlay,
}: ChartProps) {
  const xTicks = xLog ? logTicks(x.domain) : ticks(x.domain, 6);
  const yTicks = ticks(y.domain, 5);

  const left = MARGIN.left;
  const right = width - MARGIN.right;
  const top = MARGIN.top;
  const bottom = height - MARGIN.bottom;

  return (
    // Sized in its own units, then capped by CSS at the container width.
    //
    // The tempting `width="100%"` is wrong here: with a viewBox, it scales the
    // whole drawing — including every tick label — by whatever ratio the panel
    // happens to be, so a 10px axis label renders at 26px inside a wide panel
    // and at 7px inside a narrow one. Natural size keeps typography at the size
    // it was chosen at, and `max-width: 100%` still shrinks it uniformly on a
    // screen too narrow to hold it.
    <div className="chart-scroll">
      <svg
        className="chart"
        width={width}
        height={height}
        viewBox={`0 0 ${width} ${height}`}
        role="img"
        aria-label={title}
      >
        <title>{title}</title>

        {yTicks.map((value) => (
          <g key={`y${value}`}>
            <line
              className="chart-grid"
              x1={left}
              x2={right}
              y1={y(value)}
              y2={y(value)}
            />
            <text
              className="chart-tick chart-tick-y"
              x={left - 6}
              y={y(value)}
              dy="0.32em"
            >
              {formatTick(value, false)}
            </text>
          </g>
        ))}

        {xTicks.map((value) => (
          <g key={`x${value}`}>
            <line
              className="chart-grid"
              x1={x(value)}
              x2={x(value)}
              y1={top}
              y2={bottom}
            />
            <text className="chart-tick" x={x(value)} y={bottom + 14}>
              {formatTick(value, xLog)}
            </text>
          </g>
        ))}

        <line
          className="chart-axis"
          x1={left}
          x2={right}
          y1={bottom}
          y2={bottom}
        />
        <line className="chart-axis" x1={left} x2={left} y1={top} y2={bottom} />

        {/* Marks are clipped so a partial outside the domain cannot draw over
          the axis labels — which happens the moment a user widens a knob. */}
        <clipPath id={`clip-${title.replace(/\W/g, "")}`}>
          <rect
            x={left}
            y={top}
            width={Math.max(right - left, 0)}
            height={Math.max(bottom - top, 0)}
          />
        </clipPath>
        <g clipPath={`url(#clip-${title.replace(/\W/g, "")})`}>{children}</g>

        {overlay}

        <text className="chart-label" x={(left + right) / 2} y={height - 2}>
          {xLabel}
        </text>
        <text
          className="chart-label"
          transform={`translate(11 ${(top + bottom) / 2}) rotate(-90)`}
        >
          {yLabel}
        </text>
      </svg>
    </div>
  );
}

/** A legend. Present whenever a chart carries two or more series, always. */
export function Legend({
  items,
}: {
  items: { label: string; color: string; dashed?: boolean }[];
}) {
  return (
    <ul className="legend">
      {items.map((item) => (
        <li key={item.label}>
          <span
            className={`legend-swatch${item.dashed ? " legend-swatch-dashed" : ""}`}
            style={{
              background: item.dashed ? "transparent" : item.color,
              borderColor: item.color,
            }}
          />
          {item.label}
        </li>
      ))}
    </ul>
  );
}
