import Panel, { Empty } from "./Panel";
import type { Analysis } from "../model/useAnalysis";
import type { ContactReport } from "../model/types";
import { db, ratio, seconds, si } from "../model/format";

// The two scalar features, and the strike that produced them.
//
// Glide and attack balance are each one number, so neither earns a chart; what
// they earn is a readout that does not lie about them.
//
// The lie in question is specific. `glideCents` is zero both when the drum did
// not bend and when no partial survived the glide probes — the late probe needs
// a partial still dominating its own passband 400 ms in — and `glideMeasured`
// is the only thing that tells the two apart. Printing "0 cents" for the second
// case would claim a measurement of a drum that does not bend, which is a
// different statement about a physical instrument, not a rounding.

export interface ScalarTermsProps {
  analysis: Analysis | null;
  contact: ContactReport | null;
}

export default function ScalarTerms({ analysis, contact }: ScalarTermsProps) {
  const model = analysis?.modelFeatures;
  const reference = analysis?.referenceFeatures;
  const gates = analysis?.overGates;

  if (!model) {
    return (
      <Panel title="Glide, attack and strike">
        <Empty>Waiting for the first analysis.</Empty>
      </Panel>
    );
  }

  return (
    <Panel
      title="Glide, attack and strike"
      span={2}
      note={
        <>
          <strong>Glide</strong> is how far the fundamental bends as the strike
          tension decays — a tom&apos;s characteristic downward sweep. It is
          reported as <em>not measured</em> rather than as zero when no partial
          survived to the late probe: zero cents is a drum that does not bend,
          which is a different claim.
        </>
      }
    >
      <dl className="stat-row">
        <div className="stat">
          <dt>Model glide</dt>
          <dd>
            {model.glideMeasured ? (
              <>
                {model.glideCents.toFixed(0)} <small>cents</small>
              </>
            ) : (
              <span style={{ fontSize: 11, color: "var(--text-muted)" }}>
                not measured
              </span>
            )}
          </dd>
        </div>

        {reference && (
          <div className="stat">
            <dt>Reference glide</dt>
            <dd>
              {reference.glideMeasured ? (
                <>
                  {reference.glideCents.toFixed(0)} <small>cents</small>
                </>
              ) : (
                <span style={{ fontSize: 11, color: "var(--text-muted)" }}>
                  not measured
                </span>
              )}
            </dd>
          </div>
        )}

        {gates && (
          <div className="stat">
            <dt>Glide over gate</dt>
            <dd>{ratio(gates.glideCents)}</dd>
          </div>
        )}

        <div className="stat">
          <dt>Model attack</dt>
          <dd>{db(model.attackBalanceDB)}</dd>
        </div>

        {reference && (
          <div className="stat">
            <dt>Reference attack</dt>
            <dd>{db(reference.attackBalanceDB)}</dd>
          </div>
        )}

        {gates && (
          <div className="stat">
            <dt>Attack over gate</dt>
            <dd>{ratio(gates.attackBalanceDB)}</dd>
          </div>
        )}
      </dl>

      {contact && (
        <>
          <p className="panel-note" style={{ marginTop: 12 }}>
            The last strike, as the contact model resolved it. A{" "}
            <strong>touch count</strong> above one is the mallet bouncing — a
            Hunt–Crossley contact can leave and re-land, and when it does the
            drum is struck more than once.
          </p>
          <dl className="stat-row">
            <div className="stat">
              <dt>Peak force</dt>
              <dd>
                {si(contact.peakForceN, 3)} <small>N</small>
              </dd>
            </div>
            <div className="stat">
              <dt>Impulse</dt>
              <dd>
                {si(contact.impulseNS, 3)} <small>N·s</small>
              </dd>
            </div>
            <div className="stat">
              <dt>Dwell</dt>
              <dd>{seconds(contact.dwellSeconds)}</dd>
            </div>
            <div className="stat">
              <dt>First lobe</dt>
              <dd>{seconds(contact.firstLobeSeconds)}</dd>
            </div>
            <div className="stat">
              <dt>Touches</dt>
              <dd>{contact.touchCount}</dd>
            </div>
          </dl>
          {contact.divergedSteps > 0 && (
            <p className="banner banner-refused" style={{ marginTop: 10 }}>
              {contact.divergedSteps.toLocaleString()} samples of this strike
              abandoned the coupled fixed point. The nonlinear mode coupling was
              suspended from there until it could return without adding energy,
              so part of what you heard was the Berger-only law. The strike is
              too hard for this drum at this sample rate.
            </p>
          )}
        </>
      )}
    </Panel>
  );
}
