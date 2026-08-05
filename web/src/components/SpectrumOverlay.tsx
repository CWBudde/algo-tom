import { useMemo } from "react";
import Panel, { Empty } from "./Panel";
import Chart, { Legend } from "../plot/Chart";
import { linearScale, logScale, plotArea, polyline } from "../plot/scales";
import type { Analysis } from "../model/useAnalysis";
import { hz } from "../model/format";

// The recording and the model, on one frequency axis, with the matching drawn
// on top of them.
//
// Both spectra come from match.Spectrum, over the same window, the same taper
// and the same zero-padding the peak picker itself runs. A chart drawn from its
// own FFT would be a plausible picture of the same recording that showed
// something other than what the objective saw — and it would look right, which
// is what makes it dangerous.
//
// The tie lines are the point of the panel. Each joins a reference partial to
// the candidate partial the objective *claimed* for it, so a long diagonal is a
// pairing that cost cents, and a reference tick with no line is a partial the
// model failed to produce at all.

const WIDTH = 1180;
const HEIGHT = 340;
const LOW_HZ = 50;
const FLOOR_DB = -78;

export interface SpectrumOverlayProps {
  analysis: Analysis | null;
}

export default function SpectrumOverlay({ analysis }: SpectrumOverlayProps) {
  const chart = useMemo(() => {
    if (!analysis) return null;

    const area = plotArea(WIDTH, HEIGHT);
    const highHz = Math.min(
      6000,
      Math.max(
        analysis.modelSpectrum.frequenciesHz.at(-1) ?? 6000,
        analysis.referenceSpectrum?.frequenciesHz.at(-1) ?? 0,
      ),
    );

    const x = logScale({ min: LOW_HZ, max: highHz }, area.x);
    const y = linearScale({ min: FLOOR_DB, max: 4 }, area.y);

    // Each spectrum is referenced to its own peak. The alternative — a shared
    // absolute scale — would put the whole comparison at the mercy of the
    // recording's gain, which is arbitrary and which the objective itself does
    // not score.
    const normalise = (magnitudeDB: number[]) => {
      const peak = Math.max(...magnitudeDB.filter(Number.isFinite), FLOOR_DB);
      return magnitudeDB.map((value) => value - peak);
    };

    return {
      x,
      y,
      model: {
        frequencies: analysis.modelSpectrum.frequenciesHz,
        levels: normalise(analysis.modelSpectrum.magnitudeDB),
        partials: analysis.modelFeatures.partials,
      },
      reference: analysis.referenceSpectrum
        ? {
            frequencies: analysis.referenceSpectrum.frequenciesHz,
            levels: normalise(analysis.referenceSpectrum.magnitudeDB),
            partials: analysis.referenceFeatures?.partials ?? [],
          }
        : null,
      pairs: analysis.explanation?.pairs ?? [],
      resolutionHz: analysis.modelSpectrum.resolutionHz,
    };
  }, [analysis]);

  if (!chart) {
    return (
      <Panel title="Spectrum" wide>
        <Empty>Waiting for the first analysis.</Empty>
      </Panel>
    );
  }

  const { x, y, model, reference, pairs } = chart;
  const tickTop = y(2);

  return (
    <Panel
      title="Spectrum, and what was matched to what"
      wide
      aside={
        <span className="busy" style={{ color: "var(--text-muted)" }}>
          resolution {hz(chart.resolutionHz)}
        </span>
      }
      note={
        <>
          Both curves come from <strong>match.Spectrum</strong>, over the window
          and taper the peak picker itself runs — not from a second FFT that
          would draw a different picture of the same sound. Ticks mark detected
          partials; a line between two of them is a pairing the objective made,
          and its slant is the cents error it was charged for. A reference tick
          with no line is a partial the model did not produce.
        </>
      }
    >
      <Chart
        width={WIDTH}
        height={HEIGHT}
        x={x}
        y={y}
        xLog
        xLabel="frequency (Hz)"
        yLabel="dB re peak"
        title="Reference and model spectra with detected partials and the objective's matched pairs."
      >
        {reference && (
          <polyline
            points={polyline(reference.frequencies, reference.levels, x, y)}
            fill="none"
            stroke="var(--reference)"
            strokeWidth={1.4}
            strokeOpacity={0.85}
          />
        )}
        <polyline
          points={polyline(model.frequencies, model.levels, x, y)}
          fill="none"
          stroke="var(--model)"
          strokeWidth={1.4}
          strokeOpacity={0.85}
        />

        {/* Tie lines under the ticks, so a dense cluster still reads. */}
        {reference &&
          pairs.map((pairing) => {
            const from = reference.partials[pairing.refIndex];
            const to = model.partials[pairing.candIndex];
            if (!from || !to) return null;

            return (
              <line
                key={`${pairing.refIndex}-${pairing.candIndex}`}
                x1={x(from.frequencyHz)}
                y1={tickTop + 4}
                x2={x(to.frequencyHz)}
                y2={tickTop + 15}
                stroke="var(--text-muted)"
                strokeWidth={1}
              />
            );
          })}

        {reference?.partials.map((partial, index) => (
          <line
            key={`r${index}`}
            x1={x(partial.frequencyHz)}
            x2={x(partial.frequencyHz)}
            y1={tickTop}
            y2={tickTop + 5}
            stroke="var(--reference)"
            strokeWidth={2}
          />
        ))}
        {model.partials.map((partial, index) => (
          <line
            key={`m${index}`}
            x1={x(partial.frequencyHz)}
            x2={x(partial.frequencyHz)}
            y1={tickTop + 14}
            y2={tickTop + 19}
            stroke="var(--model)"
            strokeWidth={2}
          />
        ))}
      </Chart>

      <Legend
        items={[
          { label: "reference recording", color: "var(--reference)" },
          { label: "model", color: "var(--model)" },
        ]}
      />
    </Panel>
  );
}
