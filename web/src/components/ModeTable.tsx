import { useEffect, useState } from "react";
import Panel, { Empty } from "./Panel";
import ModeShape from "./ModeShape";
import type { Engine } from "../model/engine";
import type { ModesReport, Mode } from "../model/types";
import { hz, seconds, si } from "../model/format";

// The two modal banks, and the shape of whichever mode is selected.
//
// Table and diagram sit together because neither is much use alone: (2,1)cos is
// a label until you can see that it is the mode with two nodal diameters, and
// the diagram is decoration until you can read the frequency and the decay rate
// it belongs to.
//
// T60 is derived here rather than read: the bank carries a decay *rate* in
// nepers per second, which is what the solve uses, and the ear reads ring time.
// The conversion is exact — 60 dB is 6.9078 nepers — so this is a change of
// unit, not a second measurement.
const NEPERS_PER_60DB = 6.907755278982137;

export interface ModeTableProps {
  engine: Engine | null;
  revision: number;
}

type Head = "batter" | "resonant";

export default function ModeTable({ engine, revision }: ModeTableProps) {
  const [report, setReport] = useState<ModesReport | null>(null);
  const [head, setHead] = useState<Head>("batter");
  const [selected, setSelected] = useState(0);

  useEffect(() => {
    if (!engine) return;

    void engine
      .json<ModesReport>("modesJSON")
      .then(setReport)
      .catch(() => setReport(null));
  }, [engine, revision]);

  const modes = report?.[head].modes ?? [];
  const mode: Mode | undefined = modes[Math.min(selected, modes.length - 1)];

  return (
    <Panel
      title="Modal bank"
      span={2}
      aside={
        <select
          value={head}
          aria-label="which head"
          onChange={(event) => {
            setHead(event.target.value as Head);
            setSelected(0);
          }}
        >
          <option value="batter">
            batter — {report?.batter.modeCount ?? 0} modes
          </option>
          <option value="resonant">
            resonant — {report?.resonant.modeCount ?? 0} modes
          </option>
        </select>
      }
      note={
        <>
          Every mode the head is solved with: its Bessel order{" "}
          <strong>(m, n)</strong>, the frequency it rings at, how fast it
          decays, and how strongly the strike drives it and the pickup hears it.
          A mode with a strike amplitude near zero is present in the solve and
          inaudible in the result — the strike landed on one of its nodes.
        </>
      }
    >
      {modes.length === 0 ? (
        <Empty>No modes yet.</Empty>
      ) : (
        <div className="mode-layout">
          <div className="table-scroll">
            <table>
              <thead>
                <tr>
                  <th>(m, n)</th>
                  <th>f</th>
                  <th>T60</th>
                  <th>strike</th>
                  <th>pickup</th>
                  <th>mass</th>
                </tr>
              </thead>
              <tbody>
                {modes.map((entry, index) => (
                  <tr
                    key={`${entry.azimuthalOrder}-${entry.radialOrder}-${entry.orientation}-${index}`}
                    role="button"
                    tabIndex={0}
                    className={index === selected ? "selected" : undefined}
                    onClick={() => setSelected(index)}
                    onKeyDown={(event) => {
                      if (event.key === "Enter" || event.key === " ") {
                        event.preventDefault();
                        setSelected(index);
                      }
                    }}
                  >
                    <td>
                      ({entry.azimuthalOrder}, {entry.radialOrder}){" "}
                      {entry.azimuthalOrder > 0 ? entry.orientation : ""}
                    </td>
                    <td className="num-strong">{hz(entry.frequencyHz)}</td>
                    <td>
                      {seconds(NEPERS_PER_60DB / entry.decayRatePerSecond)}
                    </td>
                    <td>{si(entry.strikeAccelerationPerN, 2)}</td>
                    <td>{entry.pickupShape.toFixed(3)}</td>
                    <td>{si(entry.modalMassKg, 2)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {mode && <ModeShape mode={mode} />}
        </div>
      )}
    </Panel>
  );
}
