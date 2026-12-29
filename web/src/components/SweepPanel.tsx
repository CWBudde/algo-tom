import { useCallback, useRef, useState } from "react";
import Panel, { Empty } from "./Panel";
import Chart from "../plot/Chart";
import { extent, linearScale, pad, plotArea, polyline } from "../plot/scales";
import type { Engine } from "../model/engine";
import type { Explanation, Terms } from "../model/types";
import type { Reference } from "../model/useAnalysis";
import { TOM_PARAMS } from "../model/tomParams.generated";
import { map, ratio } from "../model/format";
import "./SweepPanel.css";

// One knob, swept, with the objective evaluated at every stop.
//
// This is deliberately **not** a search. Running the Mayfly optimiser in a
// browser would take a core-hour and produce a fit named after nothing, and a
// fit report is only meaningful beside the recording it targeted. What a sweep
// gives instead is the thing a search cannot show at all: the *shape* of the
// objective along one axis — where it is flat, where it is noisy, and whether
// the minimum it appears to have is a minimum or a wall.
//
// That last case is worth watching for. A curve that falls monotonically into
// one end of the range is not showing a fit; it is showing that the shipped
// range excludes the optimum, which is exactly the diagnosis `fit-physical`
// prints when a free parameter pins within 1 % of a stop.

const WIDTH = 760;
const HEIGHT = 240;
const RENDER_SECONDS = 2.0;
const RENDER_VELOCITY = 1.0;

const TERM_CHOICES: { key: keyof Terms; label: string }[] = [
  { key: "total", label: "total" },
  { key: "partialFrequencyCents", label: "partial frequency" },
  { key: "partialLevelDB", label: "partial level" },
  { key: "partialDecayLogRatio", label: "partial decay" },
  { key: "spectralEnvelopeDB", label: "spectral envelope" },
  { key: "envelopeDB", label: "envelope" },
  { key: "glideCents", label: "glide" },
  { key: "attackBalanceDB", label: "attack balance" },
  { key: "unmatchedShare", label: "unmatched" },
  { key: "spuriousShare", label: "spurious" },
];

export interface SweepPanelProps {
  engine: Engine | null;
  reference: Reference | null;
  referenceFeaturesJSON: string | null;
  /** Restores the drum the sweep trampled, once it is done. */
  onRestore: () => void;
}

interface Point {
  position: number;
  engineering: number;
  /** The whole result, so another term can be read off the same sweep. */
  total: number;
  overGates: Terms;
}

function valueOf(point: Point, term: keyof Terms): number {
  return term === "total" ? point.total : point.overGates[term];
}

export default function SweepPanel({
  engine,
  reference,
  referenceFeaturesJSON,
  onRestore,
}: SweepPanelProps) {
  const [index, setIndex] = useState(0);
  const [term, setTerm] = useState<keyof Terms>("total");
  const [steps, setSteps] = useState(21);
  const [points, setPoints] = useState<Point[] | null>(null);
  const [progress, setProgress] = useState<number | null>(null);
  const cancelRef = useRef(false);

  const spec = TOM_PARAMS[index];
  const runnable = engine !== null && referenceFeaturesJSON !== null;

  const run = useCallback(async () => {
    if (!engine || !referenceFeaturesJSON) return;

    cancelRef.current = false;
    setPoints(null);
    setProgress(0);

    const collected: Point[] = [];

    try {
      for (let step = 0; step < steps; step++) {
        if (cancelRef.current) break;

        const position = steps === 1 ? 0.5 : step / (steps - 1);

        // Only the analysis runtime is moved. The audio worker keeps the drum
        // the user is listening to, so a sweep does not turn the instrument
        // into a siren for the duration.
        await engine.call("setParam", [index, position]);

        const samples = await engine.renderOffline(
          RENDER_SECONDS,
          RENDER_VELOCITY,
        );
        const candidate = await engine.call("extract", [
          samples,
          engine.sampleRateHz,
          "",
        ]);

        if (typeof candidate !== "string" || !candidate.startsWith("{")) {
          continue;
        }

        const explanation = await engine.json<Explanation>("explain", [
          referenceFeaturesJSON,
          candidate,
          "",
        ]);
        const overGates = await engine.json<Terms>("overGates", [
          JSON.stringify(explanation.terms),
          "",
        ]);

        collected.push({
          position,
          engineering: map(spec, position),
          total: explanation.terms.total,
          overGates,
        });

        setProgress((step + 1) / steps);
        setPoints([...collected]);
      }
    } finally {
      setProgress(null);
      // The analysis runtime is left describing the last swept position, which
      // is not the drum anyone asked for. Putting the bank back is the caller's
      // job because the caller is the one that holds it.
      onRestore();
    }
  }, [engine, referenceFeaturesJSON, steps, index, spec, onRestore]);

  const chart = (() => {
    if (!points || points.length < 2) return null;

    const area = plotArea(WIDTH, HEIGHT);
    const xs = points.map((point) => point.engineering);
    const ys = points.map((point) => valueOf(point, term));

    return {
      x: linearScale(extent(xs), area.x),
      y: linearScale(
        pad({ min: Math.min(0, extent(ys).min), max: extent(ys).max }, 0.06),
        area.y,
      ),
      xs,
      ys,
    };
  })();

  const best = points?.reduce(
    (a, b) => (valueOf(b, term) < valueOf(a, term) ? b : a),
    points[0],
  );

  return (
    <Panel
      title="Parameter sweep"
      wide
      aside={
        progress !== null ? (
          <span className="row">
            <span className="busy">{Math.round(progress * 100)}%</span>
            <button
              onClick={() => {
                cancelRef.current = true;
              }}
            >
              STOP
            </button>
          </span>
        ) : (
          <button
            className="primary"
            disabled={!runnable}
            onClick={() => void run()}
          >
            SWEEP
          </button>
        )
      }
      note={
        <>
          One knob across its whole range, with the objective evaluated at every
          stop — <strong>not</strong> a search. What it shows that a search
          cannot is the <em>shape</em> of the objective along one axis. A curve
          that falls monotonically into one end is not a fit: it is evidence
          that the shipped range excludes the optimum, which is the same
          diagnosis <code>fit-physical</code> prints when a free parameter pins
          against a stop.
        </>
      }
    >
      <div className="row sweep-controls">
        <label>
          knob
          <select
            value={index}
            disabled={progress !== null}
            onChange={(event) => {
              setIndex(Number(event.target.value));
              setPoints(null);
            }}
          >
            {TOM_PARAMS.map((option, optionIndex) => (
              <option key={option.id} value={optionIndex}>
                {option.label} — {option.name}
              </option>
            ))}
          </select>
        </label>

        <label>
          term
          <select
            value={term}
            disabled={progress !== null}
            onChange={(event) => setTerm(event.target.value as keyof Terms)}
          >
            {TERM_CHOICES.map((choice) => (
              <option key={choice.key} value={choice.key}>
                {choice.label}
              </option>
            ))}
          </select>
        </label>

        <label>
          stops
          <select
            value={steps}
            disabled={progress !== null}
            onChange={(event) => setSteps(Number(event.target.value))}
          >
            {[11, 21, 41].map((count) => (
              <option key={count} value={count}>
                {count}
              </option>
            ))}
          </select>
        </label>
      </div>

      {!reference && (
        <p className="banner banner-note">
          A sweep scores against a recording, so choose a reference take first.
        </p>
      )}

      {!chart ? (
        <Empty>{progress !== null ? "Sweeping…" : "No sweep yet."}</Empty>
      ) : (
        <>
          <Chart
            width={WIDTH}
            height={HEIGHT}
            x={chart.x}
            y={chart.y}
            xLabel={`${spec.name}${spec.unit ? ` (${spec.unit})` : ""}`}
            yLabel={term === "total" ? "total" : "× its gate"}
            title={`The ${term === "total" ? "total" : term} term as ${spec.name} is swept across its range.`}
            overlay={
              term !== "total" ? (
                <line
                  x1={chart.x.range.min}
                  x2={chart.x.range.max}
                  y1={chart.y(1)}
                  y2={chart.y(1)}
                  stroke="var(--text-secondary)"
                  strokeWidth={1.2}
                  strokeDasharray="4 3"
                />
              ) : undefined
            }
          >
            <polyline
              points={polyline(chart.xs, chart.ys, chart.x, chart.y)}
              fill="none"
              stroke="var(--model)"
              strokeWidth={2}
            />
            {points?.map((point) => (
              <circle
                key={point.position}
                cx={chart.x(point.engineering)}
                cy={chart.y(valueOf(point, term))}
                r={point === best ? 4.5 : 2.5}
                fill={point === best ? "var(--analytic)" : "var(--model)"}
                stroke="var(--surface)"
                strokeWidth={point === best ? 2 : 0}
              />
            ))}
          </Chart>

          {best && (
            <dl className="stat-row">
              <div className="stat" style={{ minWidth: 150 }}>
                <dt>Lowest at</dt>
                <dd>
                  {best.engineering.toPrecision(4)}{" "}
                  <small>{spec.unit || "—"}</small>
                </dd>
              </div>
              <div className="stat">
                <dt>{term === "total" ? "Total" : "Over gate"}</dt>
                <dd>
                  {term === "total"
                    ? best.total.toFixed(3)
                    : ratio(valueOf(best, term))}
                </dd>
              </div>
              <div className="stat">
                <dt>Knob position</dt>
                <dd>{best.position.toFixed(3)}</dd>
              </div>
            </dl>
          )}

          {best && (best.position <= 0.01 || best.position >= 0.99) && (
            <p className="banner banner-refused">
              The lowest point is pinned against the end of the range. That is a{" "}
              <strong>bound, not a fit</strong> — read it as evidence that the
              shipped range excludes the optimum for this reference.
            </p>
          )}
        </>
      )}
    </Panel>
  );
}
