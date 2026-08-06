import { useCallback } from "react";
import Knob from "./Knob";
import Panel from "./Panel";
import { NEUTRAL_DECAY_AMOUNT, TOM_PARAMS } from "../model/tomParams.generated";
import { readout } from "../model/format";
import "./KnobBank.css";

// The eighteen knobs, plus the decay strip.
//
// The positions are held by the caller and pushed to both runtimes on change.
// Nothing here debounces: a knob drag should be audible immediately, and the
// analysis chain does its own debouncing precisely so this one does not have to.

export interface KnobBankProps {
  params: Float32Array;
  decay: number;
  onParam: (index: number, value01: number) => void;
  onDecay: (amount01: number) => void;
  onReset: () => void;
  onStrike: () => void;
  /** A configuration the model refused; the previous drum is still sounding. */
  refusal: string | null;
}

export default function KnobBank({
  params,
  decay,
  onParam,
  onDecay,
  onReset,
  onStrike,
  refusal,
}: KnobBankProps) {
  const decayText = useCallback(
    (value: number) => `${(0.5 + value).toFixed(2)}×`,
    [],
  );

  return (
    <Panel
      title="The drum"
      wide
      aside={
        <span className="row">
          <button className="primary" onClick={onStrike}>
            STRIKE
          </button>
          <button onClick={onReset}>RESET</button>
        </span>
      }
      note={
        <>
          Eighteen normalized positions, mapped onto SI quantities by the same
          table the offline fitting tools use — <strong>tomparams</strong>,
          which exists so that a knob here and a fit on the command line
          describe the same instrument. Drag, scroll or arrow a knob;
          double-click or press Escape to return it to the value the model ships
          with.
        </>
      }
    >
      {refusal && (
        <p className="banner banner-refused">
          The model refused that drum, so the previous one is still sounding:{" "}
          {refusal}
        </p>
      )}

      <div className="knob-bank">
        {TOM_PARAMS.map((spec, index) => (
          <div className="knob-cell" key={spec.id}>
            <Knob
              value={params[index] ?? spec.default}
              onChange={(value) => onParam(index, value)}
              label={spec.label}
              ariaLabel={spec.name}
              defaultValue={spec.default}
              valueText={(value) => readout(spec, value)}
              showReadout={false}
              size={60}
              color="var(--model)"
            />
            <span className="knob-value">
              {readout(spec, params[index] ?? spec.default)}
            </span>
          </div>
        ))}

        {/* The decay strip is not a nineteenth parameter — it scales the loss
            law the bank already set, which is why it has its own neutral point
            rather than a default position in the table. */}
        <div className="knob-cell knob-cell-decay">
          <Knob
            value={decay}
            onChange={onDecay}
            label="DEC"
            ariaLabel="decay scale"
            defaultValue={NEUTRAL_DECAY_AMOUNT}
            valueText={decayText}
            showReadout={false}
            size={60}
            color="var(--analytic)"
          />
          <span className="knob-value">{decayText(decay)}</span>
        </div>
      </div>
    </Panel>
  );
}
