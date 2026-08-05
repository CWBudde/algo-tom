import { useEffect, useRef, useState } from "react";
import type { Engine } from "./engine";
import type {
  Explanation,
  Features,
  SpectrumResult,
  Terms,
  Weights,
} from "./types";

// The analysis pipeline: render the model offline, extract from it, extract
// from the reference, and score one against the other — every step in the
// analysis runtime, every step the code a fit runs.
//
// It re-runs on any parameter edit, which is a second of work, so it is
// debounced: a knob drag emits a value per pointer move and running the whole
// chain on each would queue hundreds of extractions behind a user who has
// already stopped dragging. The trailing edge is what gets measured.
//
// Cancellation is by ignoring a reply. There is no way to interrupt a
// synchronous WASM call, and the run token below is the honest version of
// "cancelled": the work finishes in the worker and its answer is dropped.

/** How long the parameters must hold still before the chain runs. */
const DEBOUNCE_MS = 260;

/** How much of the model to render for analysis. */
const RENDER_SECONDS = 2.0;
const RENDER_VELOCITY = 1.0;

/** The window the spectrum panel draws, inside the sustain. */
const SPECTRUM_OFFSET_SECONDS = 0.05;
const SPECTRUM_WINDOW_SECONDS = 0.4;

export interface Reference {
  /** What to call it on screen — a filename, or a picked take. */
  name: string;
  samples: Float32Array;
  sampleRateHz: number;
  channels: number;
  bitDepth: number;
  /**
   * Inter-channel lag in samples. Non-zero means a spaced pair, where the two
   * channels differ by an arrival time; the objective's own floor measurement
   * refuses those outright, and it is worth showing.
   */
  channelDelaySamples: number;
  channelCorrelation: number;
}

export interface Analysis {
  /** The rendered model, kept so the decay panel can trace a partial in it. */
  modelSamples: Float32Array;
  modelFeatures: Features;
  modelFeaturesJSON: string;
  modelSpectrum: SpectrumResult;

  referenceFeatures: Features | null;
  referenceFeaturesJSON: string | null;
  referenceSpectrum: SpectrumResult | null;

  /** Null until there is a reference to score against. */
  explanation: Explanation | null;
  /** Each term over its own adoption gate; the plain sum is `terms.total`. */
  overGates: Terms | null;
}

export interface AnalysisState {
  analysis: Analysis | null;
  weights: Weights | null;
  busy: boolean;
  error: string | null;
}

/**
 * useAnalysis owns everything derived from the current drum and the current
 * reference. `revision` is bumped by the caller on any parameter edit — the
 * bank lives in the workers, not here, so a version counter is what there is to
 * depend on.
 */
export function useAnalysis(
  engine: Engine | null,
  revision: number,
  reference: Reference | null,
): AnalysisState {
  const [state, setState] = useState<AnalysisState>({
    analysis: null,
    weights: null,
    busy: false,
    error: null,
  });

  // Monotonic run token. Only the newest run may write state; an older one that
  // finishes late is a stale answer to a question nobody is asking any more.
  const runRef = useRef(0);

  useEffect(() => {
    if (!engine) return;

    const run = ++runRef.current;
    const timer = setTimeout(() => {
      setState((previous) => ({ ...previous, busy: true, error: null }));

      void analyse(engine, reference)
        .then((analysis) => {
          if (runRef.current !== run) return;
          // Functional, so the weight set fetched by the other effect is not
          // wiped by whichever of the two happens to land second.
          setState((previous) => ({
            ...previous,
            analysis,
            busy: false,
            error: null,
          }));
        })
        .catch((error: unknown) => {
          if (runRef.current !== run) return;
          setState((previous) => ({
            ...previous,
            busy: false,
            error: String(error),
          }));
        });
    }, DEBOUNCE_MS);

    return () => clearTimeout(timer);
  }, [engine, revision, reference]);

  // The weight set is fixed for the session — it is a property of the
  // repository's measured adoption gates, not of anything on screen — so it is
  // fetched once rather than on every run.
  useEffect(() => {
    if (!engine) return;

    void engine
      .json<Weights>("defaultWeightsJSON")
      .then((weights) => {
        setState((previous) => ({ ...previous, weights }));
      })
      .catch(() => {
        /* the panels that need it render an empty state */
      });
  }, [engine]);

  return state;
}

async function analyse(
  engine: Engine,
  reference: Reference | null,
): Promise<Analysis> {
  const modelSamples = await engine.renderOffline(
    RENDER_SECONDS,
    RENDER_VELOCITY,
  );

  const modelFeaturesJSON = await extract(
    engine,
    modelSamples,
    engine.sampleRateHz,
  );
  const modelSpectrum = await spectrum(
    engine,
    modelSamples,
    engine.sampleRateHz,
  );

  const analysis: Analysis = {
    modelSamples,
    modelFeatures: JSON.parse(modelFeaturesJSON) as Features,
    modelFeaturesJSON,
    modelSpectrum,
    referenceFeatures: null,
    referenceFeaturesJSON: null,
    referenceSpectrum: null,
    explanation: null,
    overGates: null,
  };

  if (!reference) return analysis;

  const referenceFeaturesJSON = await extract(
    engine,
    reference.samples,
    reference.sampleRateHz,
  );

  analysis.referenceFeaturesJSON = referenceFeaturesJSON;
  analysis.referenceFeatures = JSON.parse(referenceFeaturesJSON) as Features;
  analysis.referenceSpectrum = await spectrum(
    engine,
    reference.samples,
    reference.sampleRateHz,
  );

  const explanation = await engine.json<Explanation>("explain", [
    referenceFeaturesJSON,
    modelFeaturesJSON,
    "",
  ]);
  analysis.explanation = explanation;

  // The ratios are computed in Go, not here. Terms is keyed by unit and Weights
  // by term name, so the obvious object-wise division in JavaScript yields
  // undefined nine times over — see match.OverGates.
  analysis.overGates = await engine.json<Terms>("overGates", [
    JSON.stringify(explanation.terms),
    "",
  ]);

  return analysis;
}

async function extract(
  engine: Engine,
  samples: Float32Array,
  sampleRateHz: number,
): Promise<string> {
  const source = await engine.call("extract", [samples, sampleRateHz, ""]);

  if (typeof source !== "string" || !source.startsWith("{")) {
    throw new Error(`extraction failed: ${String(source)}`);
  }

  return source;
}

function spectrum(
  engine: Engine,
  samples: Float32Array,
  sampleRateHz: number,
): Promise<SpectrumResult> {
  return engine.json<SpectrumResult>("spectrum", [
    samples,
    sampleRateHz,
    "",
    SPECTRUM_OFFSET_SECONDS,
    SPECTRUM_WINDOW_SECONDS,
  ]);
}
