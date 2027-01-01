import { useState } from "react";
import Panel, { Empty } from "./Panel";
import type { Analysis } from "../model/useAnalysis";
import "./SpectralHeatmap.css";

// Band energy per time window: the spectral envelope, as the objective aggregates
// it rather than as a spectrum.
//
// Three views. Reference and model are *magnitude* — one hue, light to dark,
// because there is no meaningful zero in "how much energy is in this band". The
// difference is *polarity* — two hues about a neutral grey, because there
// emphatically is one: grey means the model got the band right, and which way it
// is wrong is the reading.
//
// A rainbow would be wrong for either, and for the usual reason: it invents
// perceptual boundaries the data has none of, and it has no ordering a reader
// can recover without the key.

/** Sequential blue, light→dark, from the palette's own ramp. */
const SEQUENTIAL = [
  "#cde2fb",
  "#9ec5f4",
  "#6da7ec",
  "#3987e5",
  "#256abf",
  "#184f95",
  "#0d366b",
];

const DIVERGING_HIGH = [57, 135, 229]; // blue: the model has more
const DIVERGING_LOW = [208, 59, 59]; // red: the model has less
const DIVERGING_MID = [56, 56, 53];

type View = "reference" | "model" | "difference";

export interface SpectralHeatmapProps {
  analysis: Analysis | null;
}

export default function SpectralHeatmap({ analysis }: SpectralHeatmapProps) {
  const [view, setView] = useState<View>("difference");

  const model = analysis?.modelFeatures;
  const reference = analysis?.referenceFeatures;

  if (!model || model.windows.length === 0) {
    return (
      <Panel title="Spectral envelope">
        <Empty>Waiting for the first analysis.</Empty>
      </Panel>
    );
  }

  const showing = view === "reference" ? reference : model;
  const differencing = view === "difference" && reference != null;
  // The objective's own differences. Subtracting the two sides here would draw
  // an error the score does not charge wherever the recording is only noise.
  const errors = analysis?.explanation?.bandErrorsDB;

  if (!showing) {
    return (
      <Panel title="Spectral envelope">
        <Empty>Choose a reference recording.</Empty>
      </Panel>
    );
  }

  const bands = model.bandCentresHz;

  // One scale for the whole grid, so a cell's colour means the same thing in
  // every row. Per-row normalisation would make each window look equally
  // energetic, which is the opposite of what the panel is for.
  const cells = showing.windows.flatMap((window, rowIndex) =>
    window.bandDB.map((value, columnIndex) => {
      const error = errors?.[rowIndex]?.[columnIndex];
      return differencing && error !== undefined ? error : value;
    }),
  );

  const finite = cells.filter(Number.isFinite);
  const low = Math.min(...finite);
  const high = Math.max(...finite);
  const spread = differencing ? Math.max(Math.abs(low), Math.abs(high), 1) : 1;

  function colourOf(value: number): string {
    if (!Number.isFinite(value)) return "transparent";

    if (differencing) {
      const magnitude = Math.min(1, Math.abs(value) / spread);
      const pole = value >= 0 ? DIVERGING_HIGH : DIVERGING_LOW;
      const mix = (i: number) =>
        Math.round(DIVERGING_MID[i] + (pole[i] - DIVERGING_MID[i]) * magnitude);
      return `rgb(${mix(0)} ${mix(1)} ${mix(2)})`;
    }

    const position = (value - low) / (high - low || 1);
    const index = Math.min(
      SEQUENTIAL.length - 1,
      Math.max(0, Math.round(position * (SEQUENTIAL.length - 1))),
    );
    // Reversed: the darkest step is the most energy, so the grid reads as ink
    // rather than as glare on a dark surface.
    return SEQUENTIAL[SEQUENTIAL.length - 1 - index];
  }

  return (
    <Panel
      title="Spectral envelope"
      aside={
        <select
          aria-label="which view"
          value={view}
          onChange={(event) => setView(event.target.value as View)}
        >
          <option value="difference" disabled={!reference}>
            model − reference
          </option>
          <option value="reference" disabled={!reference}>
            reference
          </option>
          <option value="model">model</option>
        </select>
      }
      note={
        differencing ? (
          <>
            Band energy the model has <strong>more</strong> of in blue and{" "}
            <strong>less</strong> of in red; grey is agreement. Rows are the
            time windows the objective aggregates over, columns third-octave
            bands. Where the recording has sunk into its own noise, that noise
            is added to the model first: the recording cannot say what is below
            it.
          </>
        ) : (
          <>
            Band energy per time window — the quantity the spectral-envelope
            term is computed from, drawn as it is aggregated rather than as a
            spectrum.
          </>
        )
      }
    >
      <div className="heatmap-scroll">
        <table className="heatmap">
          <thead>
            <tr>
              <th />
              {bands.map((centre) => (
                <th key={centre} title={`${centre.toFixed(0)} Hz`}>
                  {centre >= 1000
                    ? `${(centre / 1000).toFixed(1)}k`
                    : centre.toFixed(0)}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {showing.windows.map((window, rowIndex) => (
              <tr key={window.name}>
                <th scope="row">{window.name}</th>
                {window.bandDB.map((value, columnIndex) => {
                  const error = errors?.[rowIndex]?.[columnIndex];
                  const shown =
                    differencing && error !== undefined ? error : value;

                  return (
                    <td
                      key={columnIndex}
                      style={{ background: colourOf(shown) }}
                      title={`${window.name}, ${bands[columnIndex]?.toFixed(0) ?? "?"} Hz: ${shown.toFixed(1)} dB`}
                    >
                      <span className="visually-hidden">
                        {shown.toFixed(1)}
                      </span>
                    </td>
                  );
                })}
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <p className="heatmap-key">
        {differencing ? (
          <>
            <span style={{ color: "#d03b3b" }}>−{spread.toFixed(0)} dB</span>{" "}
            model quieter · agreement ·{" "}
            <span style={{ color: "#3987e5" }}>+{spread.toFixed(0)} dB</span>{" "}
            model louder
          </>
        ) : (
          <>
            {low.toFixed(0)} dB to {high.toFixed(0)} dB, light to dark
          </>
        )}
      </p>
    </Panel>
  );
}
