import Panel, { Empty } from "./Panel";
import type { Analysis } from "../model/useAnalysis";
import { cents, db, hz, seconds } from "../model/format";

// The pairing, partial by partial.
//
// This is match.Explain's table, printed. Its value over the chart above is that
// it separates the three ways a candidate partial can fail to be scored, which
// look identical on a spectrum and mean quite different things:
//
//   - matched, but at a cost in cents / dB / decay ratio,
//   - present in the reference and *missing* from the model — charged as
//     unmatched,
//   - present in the model and absent from the reference — charged as spurious,
//   - present in the model and outside the reference's own frequency span, and
//     therefore charged as nothing at all, because nothing could have claimed it.
//
// That last row type is the one worth showing. It is not a free pass the
// objective is granting; it is the objective declining to judge a region it has
// no evidence about.

export interface PartialTableProps {
  analysis: Analysis | null;
  onSelect: (frequencyHz: number) => void;
  selected: number | null;
}

export default function PartialTable({
  analysis,
  onSelect,
  selected,
}: PartialTableProps) {
  const explanation = analysis?.explanation;
  const reference = analysis?.referenceFeatures;
  const model = analysis?.modelFeatures;

  if (!analysis || !model) {
    return (
      <Panel title="Partials" wide>
        <Empty>Waiting for the first analysis.</Empty>
      </Panel>
    );
  }

  const matchedCand = new Set(explanation?.pairs.map((p) => p.candIndex) ?? []);
  const outsideBand = new Set(explanation?.unclaimedOutsideBandIndices ?? []);

  return (
    <Panel
      title="Partials"
      wide
      aside={
        explanation && (
          <span className="busy" style={{ color: "var(--text-muted)" }}>
            {explanation.pairs.length} matched ·{" "}
            {explanation.unmatchedRefIndices?.length ?? 0} missing ·{" "}
            {explanation.spuriousCandIndices?.length ?? 0} spurious ·{" "}
            {explanation.unclaimedOutsideBandIndices?.length ?? 0} unjudged
          </span>
        )
      }
      note={
        <>
          Click a row to trace its decay below. A <strong>T60 of —</strong>{" "}
          means the decay was measured and then refused: the partial did not
          fall far enough inside the fit window for the ring time to be evidence
          rather than an extrapolation. <strong>Unjudged</strong> rows are model
          partials outside the reference&apos;s own frequency span — the
          objective charges nothing for them because nothing on the reference
          side could have claimed them.
        </>
      }
    >
      <div className="table-scroll" style={{ maxHeight: 400 }}>
        <table>
          <thead>
            <tr>
              <th>state</th>
              <th>ref f</th>
              <th>model f</th>
              <th>Δ cents</th>
              <th>ref level</th>
              <th>Δ level</th>
              <th>ref T60</th>
              <th>model T60</th>
              <th>ln ratio</th>
              <th>fit R²</th>
            </tr>
          </thead>
          <tbody>
            {explanation?.pairs.map((pairing) => {
              const from = reference?.partials[pairing.refIndex];
              const to = model.partials[pairing.candIndex];
              if (!from || !to) return null;

              return (
                <tr
                  key={`p${pairing.refIndex}-${pairing.candIndex}`}
                  role="button"
                  tabIndex={0}
                  className={
                    selected === from.frequencyHz ? "selected" : undefined
                  }
                  onClick={() => onSelect(from.frequencyHz)}
                  onKeyDown={(event) => {
                    if (event.key === "Enter" || event.key === " ") {
                      event.preventDefault();
                      onSelect(from.frequencyHz);
                    }
                  }}
                >
                  <td>matched</td>
                  <td className="num-strong">{hz(from.frequencyHz)}</td>
                  <td>{hz(to.frequencyHz)}</td>
                  <td className="num-strong">{cents(pairing.centsError)}</td>
                  <td>{db(from.levelDB)}</td>
                  <td className="num-strong">{db(pairing.levelErrorDB)}</td>
                  <td>{seconds(from.t60Seconds)}</td>
                  <td>{seconds(to.t60Seconds)}</td>
                  <td>{pairing.decayLogRatio.toFixed(3)}</td>
                  <td>{from.fitQuality.toFixed(3)}</td>
                </tr>
              );
            })}

            {explanation?.unmatchedRefIndices?.map((index) => {
              const partial = reference?.partials[index];
              if (!partial) return null;

              return (
                <tr
                  key={`u${index}`}
                  role="button"
                  tabIndex={0}
                  className={
                    selected === partial.frequencyHz ? "selected" : undefined
                  }
                  onClick={() => onSelect(partial.frequencyHz)}
                  onKeyDown={(event) => {
                    if (event.key === "Enter" || event.key === " ") {
                      event.preventDefault();
                      onSelect(partial.frequencyHz);
                    }
                  }}
                >
                  <td style={{ color: "var(--critical)" }}>missing</td>
                  <td className="num-strong">{hz(partial.frequencyHz)}</td>
                  <td>—</td>
                  <td>—</td>
                  <td>{db(partial.levelDB)}</td>
                  <td>—</td>
                  <td>{seconds(partial.t60Seconds)}</td>
                  <td>—</td>
                  <td>—</td>
                  <td>{partial.fitQuality.toFixed(3)}</td>
                </tr>
              );
            })}

            {model.partials.map((partial, index) => {
              if (matchedCand.has(index)) return null;
              const unjudged = outsideBand.has(index);

              return (
                <tr
                  key={`s${index}`}
                  role="button"
                  tabIndex={0}
                  className={
                    selected === partial.frequencyHz ? "selected" : undefined
                  }
                  onClick={() => onSelect(partial.frequencyHz)}
                  onKeyDown={(event) => {
                    if (event.key === "Enter" || event.key === " ") {
                      event.preventDefault();
                      onSelect(partial.frequencyHz);
                    }
                  }}
                >
                  {/* Without a reference there is no pairing to be outside of,
                      so calling these "spurious" would charge them for failing
                      a comparison that was never made. */}
                  <td
                    style={{
                      color:
                        !explanation || unjudged
                          ? "var(--text-muted)"
                          : "var(--warning)",
                    }}
                  >
                    {!explanation
                      ? "model"
                      : unjudged
                        ? "unjudged"
                        : "spurious"}
                  </td>
                  <td>—</td>
                  <td className="num-strong">{hz(partial.frequencyHz)}</td>
                  <td>—</td>
                  <td>—</td>
                  <td>—</td>
                  <td>—</td>
                  <td>{seconds(partial.t60Seconds)}</td>
                  <td>—</td>
                  <td>{partial.fitQuality.toFixed(3)}</td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>

      {!explanation && (
        <p className="panel-note" style={{ marginTop: 8, marginBottom: 0 }}>
          Only the model&apos;s own partials are listed — choose a reference
          recording above and the pairing appears.
        </p>
      )}
    </Panel>
  );
}
