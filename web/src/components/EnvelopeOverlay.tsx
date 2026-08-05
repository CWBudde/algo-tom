import { useMemo } from "react";
import Panel, { Empty } from "./Panel";
import Chart, { Legend } from "../plot/Chart";
import { extent, linearScale, pad, plotArea, polyline } from "../plot/scales";
import type { Analysis } from "../model/useAnalysis";
import { ratio } from "../model/format";

// The overall amplitude envelope, reference against model.
//
// Worth a panel of its own because on the reference set this is where the
// residual actually lives: with the partial terms inside or near their gates,
// the envelope term routinely sits at twenty times its own. The chart says why
// in one look — a modal bank plus a stochastic attack layer produces a decay
// that is close to a single exponential, and a struck drum's is not.

const WIDTH = 460;
const HEIGHT = 200;

export interface EnvelopeOverlayProps {
  analysis: Analysis | null;
  /** The envelope term over its gate, for the headline. */
  envelopeOverGate: number | null;
}

export default function EnvelopeOverlay({
  analysis,
  envelopeOverGate,
}: EnvelopeOverlayProps) {
  const chart = useMemo(() => {
    if (!analysis) return null;

    const model = analysis.modelFeatures.envelopeDB;
    const referenceEnvelope = analysis.referenceFeatures?.envelopeDB ?? null;
    if (model.length === 0) return null;

    // The frame hop is an Options field the demo does not move, so the x axis is
    // frame index expressed as a fraction of the analysis window. Labelling it
    // in seconds would mean re-deriving the hop here, and a wrong hop would put
    // a correct measurement on a wrong axis.
    const timeOf = (count: number) => (index: number) =>
      index / (count - 1 || 1);

    const area = plotArea(WIDTH, HEIGHT);
    const levels = [...model, ...(referenceEnvelope ?? [])];

    const x = linearScale({ min: 0, max: 1 }, area.x);
    const y = linearScale(pad(extent(levels), 0.05), area.y);

    return {
      x,
      y,
      model: { xs: model.map((_, i) => timeOf(model.length)(i)), ys: model },
      reference: referenceEnvelope
        ? {
            xs: referenceEnvelope.map((_, i) =>
              timeOf(referenceEnvelope.length)(i),
            ),
            ys: referenceEnvelope,
          }
        : null,
    };
  }, [analysis]);

  return (
    <Panel
      title="Amplitude envelope"
      aside={
        envelopeOverGate !== null && (
          <span className="busy" style={{ color: "var(--text-muted)" }}>
            {ratio(envelopeOverGate)} gate
          </span>
        )
      }
      note={
        <>
          The whole sound&apos;s decay, not one partial&apos;s. On the reference
          set this is where the residual lives: a modal bank with a stochastic
          attack layer decays close to a single exponential, and a struck drum
          does not.
        </>
      }
    >
      {!chart ? (
        <Empty>Waiting for the first analysis.</Empty>
      ) : (
        <>
          <Chart
            width={WIDTH}
            height={HEIGHT}
            x={chart.x}
            y={chart.y}
            xLabel="fraction of the analysis window"
            yLabel="level (dB)"
            title="Amplitude envelope of the reference and the model."
          >
            {chart.reference && (
              <polyline
                points={polyline(
                  chart.reference.xs,
                  chart.reference.ys,
                  chart.x,
                  chart.y,
                )}
                fill="none"
                stroke="var(--reference)"
                strokeWidth={1.6}
              />
            )}
            <polyline
              points={polyline(
                chart.model.xs,
                chart.model.ys,
                chart.x,
                chart.y,
              )}
              fill="none"
              stroke="var(--model)"
              strokeWidth={1.6}
            />
          </Chart>
          <Legend
            items={[
              ...(chart.reference
                ? [{ label: "reference", color: "var(--reference)" }]
                : []),
              { label: "model", color: "var(--model)" },
            ]}
          />
        </>
      )}
    </Panel>
  );
}
