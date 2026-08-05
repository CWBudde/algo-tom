import { useEffect, useState } from "react";
import Panel, { Empty } from "./Panel";
import Chart, { Legend } from "../plot/Chart";
import { extent, linearScale, pad, plotArea, polyline } from "../plot/scales";
import type { Engine } from "../model/engine";
import type { Trace } from "../model/types";
import type { Analysis, Reference } from "../model/useAnalysis";
import { hz, seconds } from "../model/format";

// One partial's decay, drawn the way the objective reads it.
//
// The three things on this chart that a naive log-envelope plot would not have:
//
//   - the fitted **noise floor**, drawn as a horizontal asymptote. The ring time
//     is fitted as an exponential standing on a stationary floor, not as a
//     straight line through a truncated trace, and the difference is the whole
//     reason a partial that reaches the floor early still gets an honest T60.
//   - the shaded **fit window**, so it is visible that the number came from a
//     bounded region and not from the whole file.
//   - the **rejection**, when there is one. ISO 3382 asks for ≥ 20 dB of fall
//     inside the window; a partial that does not manage it is refused, and this
//     is the only place in the demo you can see *why* a partial the spectrum
//     clearly shows is absent from the table.

const WIDTH = 1180;
const HEIGHT = 300;

export interface DecayFitsProps {
  engine: Engine | null;
  analysis: Analysis | null;
  reference: Reference | null;
  /** The frequency picked in the partial table; null selects the loudest. */
  frequencyHz: number | null;
}

interface Traces {
  model: Trace | null;
  reference: Trace | null;
  requestedHz: number;
}

export default function DecayFits({
  engine,
  analysis,
  reference,
  frequencyHz,
}: DecayFitsProps) {
  const [traces, setTraces] = useState<Traces | null>(null);

  // The frequency to trace: what the user picked, or else the loudest partial
  // the reference has — or the model's, when there is no reference.
  const target =
    frequencyHz ??
    loudest(analysis?.referenceFeatures?.partials) ??
    loudest(analysis?.modelFeatures.partials) ??
    null;

  useEffect(() => {
    if (!engine || !analysis || target === null) {
      setTraces(null);
      return;
    }

    let live = true;

    void Promise.all([
      trace(engine, analysis.modelSamples, engine.sampleRateHz, target),
      reference
        ? trace(engine, reference.samples, reference.sampleRateHz, target)
        : Promise.resolve(null),
    ])
      .then(([model, referenceTrace]) => {
        if (live) {
          setTraces({ model, reference: referenceTrace, requestedHz: target });
        }
      })
      .catch(() => {
        if (live) setTraces(null);
      });

    return () => {
      live = false;
    };
  }, [engine, analysis, reference, target]);

  const drawable = [traces?.reference, traces?.model].filter(
    (item): item is Trace => item != null && item.timesSeconds.length > 1,
  );

  return (
    <Panel
      title="Decay fit"
      wide
      aside={
        target !== null && (
          <span className="busy" style={{ color: "var(--text-muted)" }}>
            tracing {hz(target)}
          </span>
        )
      }
      note={
        <>
          The heterodyned envelope the ring time was read off, from{" "}
          <strong>match.DecayTrace</strong> — which re-runs the objective&apos;s
          own onset alignment and detection so the partial is traced in the
          neighbourhood the objective gave it, not an invented one. The dashed
          line is the fitted stationary <strong>noise floor</strong>: the decay
          is fitted as an exponential standing on it, which is why a partial
          that reaches the floor early still gets an honest T60 rather than a
          slope bent by its own truncation.
        </>
      }
    >
      {drawable.length === 0 ? (
        <Empty>
          {target === null
            ? "No partial to trace yet."
            : "Nothing decayed measurably at that frequency."}
        </Empty>
      ) : (
        <>
          <DecayChart traces={drawable} hasReference={!!traces?.reference} />

          <div className="stat-row">
            {traces?.reference && (
              <TraceStats label="Reference" trace={traces.reference} />
            )}
            {traces?.model && <TraceStats label="Model" trace={traces.model} />}
          </div>

          {[traces?.reference, traces?.model].map(
            (item, index) =>
              item?.rejection && (
                <p key={index} className="banner banner-note">
                  {index === 0 ? "Reference" : "Model"} partial at{" "}
                  {hz(item.frequencyHz)}: <strong>{item.rejection}</strong>. The
                  curve is drawn anyway — seeing why a partial was refused is
                  the point of asking — but it carries no ring time, and it is
                  absent from the partial table for exactly this reason.
                </p>
              ),
          )}

          <Legend
            items={[
              ...(traces?.reference
                ? [{ label: "reference envelope", color: "var(--reference)" }]
                : []),
              { label: "model envelope", color: "var(--model)" },
              { label: "fitted line", color: "var(--text-muted)" },
              {
                label: "fitted noise floor",
                color: "var(--text-muted)",
                dashed: true,
              },
            ]}
          />
        </>
      )}
    </Panel>
  );
}

function DecayChart({
  traces,
  hasReference,
}: {
  traces: Trace[];
  hasReference: boolean;
}) {
  const area = plotArea(WIDTH, HEIGHT);

  const times = traces.flatMap((item) => [
    ...item.timesSeconds,
    ...item.refinementTimesSeconds,
  ]);
  const levels = traces.flatMap((item) => [
    ...item.levelsDB,
    ...item.refinementLevelsDB,
  ]);

  const x = linearScale(pad(extent(times), 0.02), area.x);
  const y = linearScale(pad(extent(levels), 0.06), area.y);

  return (
    <Chart
      width={WIDTH}
      height={HEIGHT}
      x={x}
      y={y}
      xLabel="time from onset (s)"
      yLabel="level (dB)"
      title="Heterodyned decay envelope with the fitted line, the fitted noise floor and the fit window."
    >
      {traces.map((item, index) => {
        const colour =
          hasReference && index === 0 ? "var(--reference)" : "var(--model)";

        return (
          <g key={index}>
            {/* The window the number came from. */}
            <rect
              x={x(item.windowStartSeconds)}
              y={area.y.max}
              width={Math.max(
                x(item.windowEndSeconds) - x(item.windowStartSeconds),
                0,
              )}
              height={Math.max(area.y.min - area.y.max, 0)}
              fill="rgba(255,255,255,0.032)"
            />

            {/* The full trace before truncation, faint; then the fitted part. */}
            <polyline
              points={polyline(
                item.refinementTimesSeconds,
                item.refinementLevelsDB,
                x,
                y,
              )}
              fill="none"
              stroke={colour}
              strokeWidth={1}
              strokeOpacity={0.3}
            />
            <polyline
              points={polyline(item.timesSeconds, item.levelsDB, x, y)}
              fill="none"
              stroke={colour}
              strokeWidth={1.6}
            />

            <line
              x1={x(item.windowStartSeconds)}
              y1={y(
                item.interceptDB +
                  item.slopeDBPerSecond * item.windowStartSeconds,
              )}
              x2={x(item.windowEndSeconds)}
              y2={y(
                item.interceptDB +
                  item.slopeDBPerSecond * item.windowEndSeconds,
              )}
              stroke="var(--text-secondary)"
              strokeWidth={1.4}
            />

            {item.refined && (
              <line
                x1={area.x.min}
                x2={area.x.max}
                y1={y(item.floorDB)}
                y2={y(item.floorDB)}
                stroke="var(--text-muted)"
                strokeWidth={1.2}
                strokeDasharray="4 3"
              />
            )}
          </g>
        );
      })}
    </Chart>
  );
}

function TraceStats({ label, trace: item }: { label: string; trace: Trace }) {
  return (
    <>
      <div className="stat">
        <dt>{label} T60</dt>
        <dd>{seconds(item.t60Seconds)}</dd>
      </div>
      <div className="stat">
        <dt>{label} fall</dt>
        <dd>
          {item.decayRangeDB.toFixed(1)} <small>dB</small>
        </dd>
      </div>
      <div className="stat">
        <dt>{label} R²</dt>
        <dd>{item.fitQuality.toFixed(3)}</dd>
      </div>
      <div className="stat">
        <dt>{label} band</dt>
        <dd>
          {item.cutoffHz.toFixed(0)} <small>Hz</small>
        </dd>
      </div>
    </>
  );
}

function loudest(
  partials: { frequencyHz: number; levelDB: number }[] | undefined,
) {
  if (!partials || partials.length === 0) return null;

  return partials.reduce((best, partial) =>
    partial.levelDB > best.levelDB ? partial : best,
  ).frequencyHz;
}

async function trace(
  engine: Engine,
  samples: Float32Array,
  sampleRateHz: number,
  frequencyHz: number,
): Promise<Trace | null> {
  try {
    return await engine.json<Trace>("decayTrace", [
      samples,
      sampleRateHz,
      "",
      frequencyHz,
    ]);
  } catch {
    // A frequency with no detected partial anywhere near it is a normal
    // outcome of clicking a reference-only row, not an error to surface.
    return null;
  }
}
