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
//   - the parameter bank, which lives *here* rather than in the workers because
//     both of them need to be told the same thing,
//   - the chosen reference recording.
//
// Everything else on the page is derived from those by useAnalysis, in the
// analysis runtime, through the code a fit runs.

function defaults(): Float32Array {
  return Float32Array.from(TOM_PARAMS, (spec) => spec.default);
}

export default function App() {
  const [engine, setEngine] = useState<Engine | null>(null);
  const [fault, setFault] = useState<string | null>(null);
  const [refusal, setRefusal] = useState<string | null>(null);

  const [params, setParams] = useState<Float32Array>(defaults);
  const [decay, setDecay] = useState(NEUTRAL_DECAY_AMOUNT);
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

  const onParam = useCallback(
    (index: number, value01: number) => {
      setRefusal(null);
      setParams((previous) => {
        const next = Float32Array.from(previous);
        next[index] = value01;
        return next;
      });
      void engine?.setParam(index, value01);
      setRevision((value) => value + 1);
    },
    [engine],
  );

  const onDecay = useCallback(
    (amount: number) => {
      setRefusal(null);
      setDecay(amount);
      void engine?.setDecay(amount);
      setRevision((value) => value + 1);
    },
    [engine],
  );

  const onReset = useCallback(() => {
    const next = defaults();
    setRefusal(null);
    setParams(next);
    setDecay(NEUTRAL_DECAY_AMOUNT);
    void engine?.setParams(next);
    void engine?.setDecay(NEUTRAL_DECAY_AMOUNT);
    setRevision((value) => value + 1);
  }, [engine]);

  /** Re-push the whole bank: after a sweep, or after an applied SI document. */
  const restore = useCallback(() => {
    void engine?.setParams(params);
    void engine?.setDecay(decay);
    setRevision((value) => value + 1);
  }, [engine, params, decay]);

  const strike = useCallback(() => {
    if (!engine) return;

    // Browsers start an AudioContext suspended until a gesture; STRIKE is one.
    void engine.resume().then(() => {
      engine.strike(1.0);

      // The contact metrics describe the strike that just happened, so they are
      // read after it and not on a parameter change.
      setTimeout(() => {
        void engine
          .json<ContactReport>("contactJSON")
          .then(setContact)
          .catch(() => setContact(null));
      }, 60);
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
          params={params}
          decay={decay}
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
          onApplied={() => setRevision((value) => value + 1)}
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
