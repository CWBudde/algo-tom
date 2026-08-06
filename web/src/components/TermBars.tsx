import Panel, { Empty } from "./Panel";
import type { Analysis } from "../model/useAnalysis";
import type { Terms, Weights } from "../model/types";
import { ratio } from "../model/format";
import "./TermBars.css";

// The nine terms, each over its own adoption gate.
//
// This is the panel the whole repository's measurement discipline points at, so
// it is worth being precise about what is drawn. Every weight in the objective
// is the reciprocal of a *measured* gate — how far the objective disagrees with
// itself when the same drum is recorded twice by a coincident pair — so a term
// divided by its gate is exactly its additive contribution, and the nine ratios
// sum to the total. The reference line at 1.0 is therefore not a target or a
// pass mark: it is the level at which a term has moved by as much as a second
// microphone at the same point in space would have moved it. Below it, nothing
// has happened in any sense that means anything.
//
// The arithmetic is done in Go by match.OverGates and not here, because Terms is
// keyed by unit and Weights by term name, and the obvious object-wise division
// in JavaScript yields undefined nine times over and a chart of blanks.

const WIDTH = 880;
const ROW = 24;
const LABEL_WIDTH = 168;
const VALUE_WIDTH = 62;

/** The nine, in the order they are reported. `total` is not one of them. */
const TERMS: { key: keyof Terms; label: string; unit: string }[] = [
  { key: "partialFrequencyCents", label: "partial frequency", unit: "cents" },
  { key: "partialLevelDB", label: "partial level", unit: "dB" },
  { key: "partialDecayLogRatio", label: "partial decay", unit: "ln ratio" },
  { key: "spectralEnvelopeDB", label: "spectral envelope", unit: "dB" },
  { key: "envelopeDB", label: "envelope", unit: "dB" },
  { key: "glideCents", label: "glide", unit: "cents" },
  { key: "attackBalanceDB", label: "attack balance", unit: "dB" },
  { key: "unmatchedShare", label: "unmatched", unit: "share" },
  { key: "spuriousShare", label: "spurious", unit: "share" },
];

/** The weight-set key each term's gate is stored under. */
const GATE_KEY: Record<string, keyof Weights> = {
  partialFrequencyCents: "partialFrequency",
  partialLevelDB: "partialLevel",
  partialDecayLogRatio: "partialDecay",
  spectralEnvelopeDB: "spectralEnvelope",
  envelopeDB: "envelope",
  glideCents: "glide",
  attackBalanceDB: "attackBalance",
  unmatchedShare: "unmatched",
  spuriousShare: "spurious",
};

export interface TermBarsProps {
  analysis: Analysis | null;
  weights: Weights | null;
}

export default function TermBars({ analysis, weights }: TermBarsProps) {
  const gates = analysis?.overGates;
  const raw = analysis?.explanation?.terms;

  if (!gates || !raw) {
    return (
      <Panel title="The nine terms" wide>
        <Empty>Choose a reference recording to score against.</Empty>
      </Panel>
    );
  }

  const values = TERMS.map((term) => gates[term.key]);
  const ceiling = Math.max(2, ...values.filter(Number.isFinite));

  const plotLeft = LABEL_WIDTH;
  const plotRight = WIDTH - VALUE_WIDTH;
  const scale = (value: number) =>
    plotLeft + (Math.max(value, 0) / ceiling) * (plotRight - plotLeft);

  const height = TERMS.length * ROW + 26;

  return (
    <Panel
      title="The nine terms"
      wide
      aside={
        <span className="term-total">
          total <strong>{raw.total.toFixed(3)}</strong>
        </span>
      }
      note={
        <>
          Each term divided by its own measured adoption gate, so the nine bars
          sum to the total. The line at <strong>1.0</strong> is not a pass mark
          — it is the level at which a term has moved by as much as{" "}
          <em>a second microphone at the same point in space</em> would have
          moved it. A bar shorter than that is inside the objective&apos;s own
          measured noise and has not moved in any sense that means anything.
          Because the weights are reciprocals of one particular gate set, a
          total is a property of that set: two totals scored under different
          weights are not comparable.
        </>
      }
    >
      <div className="term-bars-scroll">
        <svg
          className="term-bars"
          width={WIDTH}
          height={height}
          viewBox={`0 0 ${WIDTH} ${height}`}
          role="img"
          aria-label={`Nine objective terms over their adoption gates, totalling ${raw.total.toFixed(3)}.`}
        >
          {/* The reference line, drawn first so bars sit over it. */}
          <line
            x1={scale(1)}
            x2={scale(1)}
            y1={4}
            y2={TERMS.length * ROW + 4}
            stroke="var(--text-secondary)"
            strokeWidth={1.5}
          />
          <text
            className="term-gate-label"
            x={scale(1)}
            y={TERMS.length * ROW + 18}
          >
            1.0 — the objective&apos;s own reproducibility floor
          </text>

          {TERMS.map((term, index) => {
            const value = gates[term.key];
            const y = index * ROW + 6;
            const inside = value <= 1;

            return (
              <g key={term.key}>
                <title>
                  {`${term.label}: ${raw[term.key].toFixed(4)} ${term.unit}, gate ${(1 / (weights?.[GATE_KEY[term.key]] ?? NaN)).toPrecision(3)} ${term.unit}`}
                </title>

                <text className="term-label" x={plotLeft - 8} y={y + 11}>
                  {term.label}
                </text>

                <rect
                  x={plotLeft}
                  y={y + 2}
                  width={Math.max(scale(value) - plotLeft, 1.5)}
                  height={ROW - 10}
                  rx={3}
                  fill={inside ? "var(--text-muted)" : "var(--model)"}
                />

                <text
                  className={`term-value${inside ? " term-value-inside" : ""}`}
                  x={WIDTH - 6}
                  y={y + 11}
                >
                  {ratio(value)}
                </text>
              </g>
            );
          })}
        </svg>
      </div>

      <div className="table-scroll" style={{ marginTop: 6, maxHeight: 260 }}>
        <table>
          <thead>
            <tr>
              <th>term</th>
              <th>measured</th>
              <th>gate</th>
              <th>over gate</th>
            </tr>
          </thead>
          <tbody>
            {TERMS.map((term) => {
              const weight = weights?.[GATE_KEY[term.key]];
              const gate = weight ? 1 / weight : NaN;

              return (
                <tr key={term.key}>
                  <td>{term.label}</td>
                  <td className="num-strong">
                    {raw[term.key].toPrecision(4)} {term.unit}
                  </td>
                  <td>
                    {Number.isFinite(gate) ? gate.toPrecision(3) : "—"}{" "}
                    {term.unit}
                  </td>
                  <td className="num-strong">{ratio(gates[term.key])}</td>
                </tr>
              );
            })}
            <tr>
              <td>
                <strong>total</strong>
              </td>
              <td colSpan={2} />
              <td className="num-strong">{raw.total.toFixed(3)}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </Panel>
  );
}
