import { useEffect, useMemo, useState } from "react";
import Panel, { Empty } from "./Panel";
import Chart, { Legend } from "../plot/Chart";
import {
  extent,
  linearScale,
  logScale,
  pad,
  plotArea,
  polyline,
} from "../plot/scales";
import type { Engine } from "../model/engine";
import type {
  CavityReport,
  CouplingReport,
  ResponsePoint,
} from "../model/types";
import { hz, si } from "../model/format";

// The air inside the shell, and what it does to the two heads.
//
// The chart is the continuous-time reference solve, not the running voice, which
// is why it can separate the two heads at all.
//
// Only two curves are drawn, and that is deliberate. The model's radiated
// observable *is* the batter branch — `RawRadiated = BatterRawRadiated`, because
// the configured pickup is on the batter side — so plotting "radiated" beside
// "batter" would put two identical polylines on screen and invite a reader to
// conclude that two independent quantities happen to agree. What is actually
// true is more interesting: the resonant head is never heard directly at all.
// Its entire audible contribution is what it does to the batter head through the
// air, which is why its own curve sits well below it and why CAV.CPL is audible.

const POINTS = 320;
const LOW_HZ = 40;
const HIGH_HZ = 4000;
const WIDTH = 900;
const HEIGHT = 250;

export interface CavityPanelProps {
  engine: Engine | null;
  revision: number;
}

export default function CavityPanel({ engine, revision }: CavityPanelProps) {
  const [cavity, setCavity] = useState<CavityReport | null>(null);
  const [coupling, setCoupling] = useState<CouplingReport | null>(null);
  const [curve, setCurve] = useState<ResponsePoint[] | null>(null);

  useEffect(() => {
    if (!engine) return;

    let live = true;

    void Promise.all([
      engine.json<CavityReport>("cavityJSON"),
      engine.json<CouplingReport>("couplingJSON"),
      engine.json<ResponsePoint[]>("frequencyResponseJSON", [
        POINTS,
        LOW_HZ,
        HIGH_HZ,
      ]),
    ])
      .then(([nextCavity, nextCoupling, nextCurve]) => {
        if (!live) return;
        setCavity(nextCavity);
        setCoupling(nextCoupling);
        setCurve(nextCurve);
      })
      .catch(() => {
        if (live) setCurve(null);
      });

    return () => {
      live = false;
    };
  }, [engine, revision]);

  const chart = useMemo(() => {
    if (!curve || curve.length === 0) return null;

    const area = plotArea(WIDTH, HEIGHT);
    const frequencies = curve.map((point) => point.frequencyHz);

    // Decibels relative to the loudest point on the batter branch, which is the
    // radiated output, so both traces share one axis with a meaning: "how far
    // below what you actually hear".
    const peak = Math.max(
      ...curve.map((point) => point.batterMagnitude),
      1e-30,
    );
    const toDB = (value: number) =>
      20 * Math.log10(Math.max(value, 1e-30) / peak);

    const batter = curve.map((point) => toDB(point.batterMagnitude));
    const resonant = curve.map((point) => toDB(point.resonantMagnitude));

    // Floored at −60 dB: below that the curve is numerical dust between modes
    // and the axis it forces makes the peaks unreadable.
    const domain = pad(
      { min: Math.max(extent(batter).min, -60), max: 2 },
      0.04,
    );

    const x = logScale({ min: LOW_HZ, max: HIGH_HZ }, area.x);
    const y = linearScale(domain, area.y);

    return { x, y, frequencies, batter, resonant };
  }, [curve]);

  return (
    <Panel
      title="Cavity and coupling"
      span={2}
      note={
        <>
          The lumped air cavity, and the two heads it couples. The pickup is on
          the batter side, so the batter curve <em>is</em> the radiated output —
          the resonant head is <strong>never heard directly</strong>, and its
          entire contribution is what it does to the batter head through the
          air. <strong>Raise CAV.CPL</strong> and watch the resonant branch
          climb and the batter peaks split. This is the offline continuous-time
          solve, not the running voice.
        </>
      }
    >
      {!chart ? (
        <Empty>No response yet.</Empty>
      ) : (
        <>
          <Chart
            width={WIDTH}
            height={HEIGHT}
            x={chart.x}
            y={chart.y}
            xLog
            xLabel="frequency (Hz)"
            yLabel="dB re peak"
            title="Continuous-time frequency response: radiated, and the batter and resonant branches separately."
          >
            <polyline
              points={polyline(
                chart.frequencies,
                chart.resonant,
                chart.x,
                chart.y,
              )}
              fill="none"
              stroke="var(--analytic)"
              strokeWidth={1.5}
              strokeOpacity={0.85}
            />
            <polyline
              points={polyline(
                chart.frequencies,
                chart.batter,
                chart.x,
                chart.y,
              )}
              fill="none"
              stroke="var(--model)"
              strokeWidth={2}
            />
          </Chart>
          <Legend
            items={[
              {
                label: "batter head — this is the radiated output",
                color: "var(--model)",
              },
              {
                label: "resonant head — never heard directly",
                color: "var(--analytic)",
              },
            ]}
          />
        </>
      )}

      <dl className="stat-row">
        <div className="stat">
          <dt>Cavity volume</dt>
          <dd>
            {si(cavity?.volumeM3 ?? NaN)} <small>m³</small>
          </dd>
        </div>
        <div className="stat">
          <dt>Bulk stiffness</dt>
          <dd>
            {si(cavity?.bulkStiffnessPaPerM3 ?? NaN)} <small>Pa/m³</small>
          </dd>
        </div>
        <div className="stat">
          <dt>Cavity modes</dt>
          <dd>{cavity?.modeCount ?? "—"}</dd>
        </div>
        <div className="stat">
          <dt>Coupling terms</dt>
          <dd>{coupling?.coefficientCount ?? "—"}</dd>
        </div>
        <div className="stat">
          <dt>Pump channels</dt>
          <dd>{coupling?.channelCount ?? "—"}</dd>
        </div>
        <div className="stat">
          <dt>Worst force</dt>
          <dd>{coupling ? hz(coupling.worstForceHz) : "—"}</dd>
        </div>
      </dl>

      {coupling && coupling.divergedSteps > 0 && (
        <p className="banner banner-refused" style={{ marginTop: 10 }}>
          {coupling.divergedSteps.toLocaleString()} samples since the last reset
          abandoned the coupled fixed point and were re-solved without the
          coupling. What you heard for those samples was the Berger-only law,
          not the coupled model. On any configuration Validate admits, this
          stays at zero.
        </p>
      )}

      {cavity?.modes && cavity.modes.length > 0 && (
        <div className="table-scroll" style={{ marginTop: 10, maxHeight: 190 }}>
          <table>
            <thead>
              <tr>
                <th>(m, n)</th>
                <th>f</th>
                <th>Neumann zero</th>
                <th>stiffness</th>
              </tr>
            </thead>
            <tbody>
              {cavity.modes.map((mode, index) => (
                <tr key={index}>
                  <td>
                    ({mode.azimuthalOrder}, {mode.radialOrder}){" "}
                    {mode.azimuthalOrder > 0 ? mode.orientation : ""}
                  </td>
                  <td className="num-strong">{hz(mode.frequencyHz)}</td>
                  <td>{mode.neumannZero.toFixed(4)}</td>
                  <td>{si(mode.stiffnessPaPerM3, 2)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </Panel>
  );
}
