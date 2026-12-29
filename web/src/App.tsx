import { useCallback, useEffect, useRef, useState } from "react";
import { Engine } from "./model/engine";
import { useAnalysis, type Reference } from "./model/useAnalysis";
import { NEUTRAL_DECAY_AMOUNT, TOM_PARAMS } from "./model/tomParams.generated";
import type { ContactReport } from "./model/types";
import ErrorBoundary from "./components/ErrorBoundary";
import KnobBank from "./components/KnobBank";
import SIInspector from "./components/SIInspector";
import ModeTable from "./components/ModeTable";
import CavityPanel from "./components/CavityPanel";
import ReferencePicker from "./components/ReferencePicker";
import SpectrumOverlay from "./components/SpectrumOverlay";
import PartialTable from "./components/PartialTable";
import DecayFits from "./components/DecayFits";
import TermBars from "./components/TermBars";
import EnvelopeOverlay from "./components/EnvelopeOverlay";
import SpectralHeatmap from "./components/SpectralHeatmap";
import ScalarTerms from "./components/ScalarTerms";
import SweepPanel from "./components/SweepPanel";
import "./App.css";

// The demo's root. It owns exactly three things:
//
//   - the engine (two Go runtimes and an audio graph),
//   - the current drum, which lives *here* rather than in the workers because
//     both of them need to be told the same thing. That is the parameter bank,
//     or an SI document applied over it,
//   - the chosen reference recording.
//
// Everything else on the page is derived from those by useAnalysis, in the
// analysis runtime, through the code a fit runs.

/**
 * The drum both runtimes are supposed to hold. `document` is an applied SI
 * document, which has no knob positions; null means the bank describes the drum.
 */
interface Drum {
  params: Float32Array;
  decay: number;
  document: string | null;
}

function defaults(): Float32Array {
  return Float32Array.from(TOM_PARAMS, (spec) => spec.default);
}

export default function App() {
  const [engine, setEngine] = useState<Engine | null>(null);
  const [fault, setFault] = useState<string | null>(null);
  const [refusal, setRefusal] = useState<string | null>(null);

  const [drum, setDrum] = useState<Drum>(() => ({
    params: defaults(),
    decay: NEUTRAL_DECAY_AMOUNT,
    document: null,
  }));
  // The same value, readable without a render in between: a sweep that takes
  // twenty seconds restores the drum as it is when it ends, including any knob
  // moved meanwhile, and not as it was when the sweep began.
  const drumRef = useRef(drum);
  const [revision, setRevision] = useState(0);

  const [reference, setReference] = useState<Reference | null>(null);
  const [tracing, setTracing] = useState<number | null>(null);
  const [contact, setContact] = useState<ContactReport | null>(null);

  const engineRef = useRef<Engine | null>(null);

  useEffect(() => {
    let cancelled = false;

    void Engine.start({
      onRefusal: (_name, reason) => setRefusal(reason),
      onError: (error) => setFault(error),
    })
      .then((started) => {
        if (cancelled) {
          started.dispose();
          return;
        }
        engineRef.current = started;
        setEngine(started);
      })
      .catch((error: unknown) => {
        if (!cancelled) setFault(String(error));
      });

    return () => {
      cancelled = true;
      engineRef.current?.dispose();
      engineRef.current = null;
    };
  }, []);

  const analysis = useAnalysis(engine, revision, reference);

  const changeDrum = useCallback((change: Partial<Drum>) => {
    drumRef.current = { ...drumRef.current, ...change };
    setDrum(drumRef.current);
    setRevision((value) => value + 1);
  }, []);

  /** Push the current drum to both runtimes, whichever way it is described. */
  const restore = useCallback(() => {
    const { params, decay, document } = drumRef.current;

    // The bank goes first even under a document: it is what the runtimes fall
    // back to on the next knob move, and a sweep has just been moving it.
    void engine?.setParams(params);
    void engine?.setDecay(decay);
    if (document !== null) void engine?.setConfig(document);

    setRevision((value) => value + 1);
  }, [engine]);

  // Any knob move takes the drum back to the bank: the Go side rebuilds the
  // whole configuration from the knobs, so an applied document is gone.
  const onParam = useCallback(
    (index: number, value01: number) => {
      setRefusal(null);
      const params = Float32Array.from(drumRef.current.params);
      params[index] = value01;
      void engine?.setParam(index, value01);
      changeDrum({ params, document: null });
    },
    [engine, changeDrum],
  );

  const onDecay = useCallback(
    (amount: number) => {
      setRefusal(null);
      void engine?.setDecay(amount);
      changeDrum({ decay: amount, document: null });
    },
    [engine, changeDrum],
  );

  const onReset = useCallback(() => {
    setRefusal(null);
    changeDrum({
      params: defaults(),
      decay: NEUTRAL_DECAY_AMOUNT,
      document: null,
    });
    restore();
  }, [changeDrum, restore]);

  const onRevert = useCallback(() => {
    setRefusal(null);
    changeDrum({ document: null });
    restore();
  }, [changeDrum, restore]);

  const strike = useCallback(() => {
    if (!engine) return;

    // Browsers start an AudioContext suspended until a gesture; STRIKE is one.
    void engine.resume().then(() => {
      engine.strike(1.0);

      // The metrics describe a strike, so they are asked for with one and not on
      // a parameter change. The analysis runtime strikes its own copy of the
      // drum: the one that is heard is busy being heard.
      void engine
        .json<ContactReport>("contactJSON", [1.0])
        .then(setContact)
        .catch(() => setContact(null));
    });
  }, [engine]);

  if (fault) {
    return (
      <div className="app">
        <div className="fault">
          <h1>The engine did not start.</h1>
          <pre>{fault}</pre>
          <button className="primary" onClick={() => location.reload()}>
            RELOAD
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="app">
      <header className="masthead">
        <h1>algo-tom</h1>
        <p>
          A physically modelled double-headed tom — two modal banks, a lumped
          air cavity, Berger tension and a stochastic attack layer — running
          live, beside the objective it is fitted with. Every measurement on
          this page is computed by the same Go code the offline fitting tools
          run, compiled to WebAssembly. Nothing here re-derives anything.
        </p>
        <span className="masthead-status">
          {engine
            ? `${(engine.sampleRateHz / 1000).toFixed(1)} kHz`
            : "loading…"}
          {analysis.busy ? " · analysing" : ""}
        </span>
      </header>

      {analysis.error && (
        <p className="banner banner-refused">{analysis.error}</p>
      )}

      <div className="grid">
        <KnobBank
          params={drum.params}
          decay={drum.decay}
          onParam={onParam}
          onDecay={onDecay}
          onReset={onReset}
          onStrike={strike}
          refusal={refusal}
        />

        <ReferencePicker
          engine={engine}
          reference={reference}
          onReference={setReference}
        />

        <SIInspector
          engine={engine}
          revision={revision}
          detached={drum.document !== null}
          onApplied={(document) => changeDrum({ document })}
          onRevert={onRevert}
        />

        <TermBars analysis={analysis.analysis} weights={analysis.weights} />

        <SpectrumOverlay analysis={analysis.analysis} />

        <PartialTable
          analysis={analysis.analysis}
          selected={tracing}
          onSelect={setTracing}
        />

        <DecayFits
          engine={engine}
          analysis={analysis.analysis}
          reference={reference}
          frequencyHz={tracing}
        />

        <EnvelopeOverlay
          analysis={analysis.analysis}
          envelopeOverGate={analysis.analysis?.overGates?.envelopeDB ?? null}
        />

        <SpectralHeatmap analysis={analysis.analysis} />

        <ScalarTerms analysis={analysis.analysis} contact={contact} />

        <ModeTable engine={engine} revision={revision} />

        <CavityPanel engine={engine} revision={revision} />

        <SweepPanel
          engine={engine}
          reference={reference}
          referenceFeaturesJSON={
            analysis.analysis?.referenceFeaturesJSON ?? null
          }
          onRestore={restore}
        />
      </div>
    </div>
  );
}

export function Root() {
  return (
    <ErrorBoundary>
      <App />
    </ErrorBoundary>
  );
}
