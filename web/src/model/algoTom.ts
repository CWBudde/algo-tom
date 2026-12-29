// The AlgoTom WASM surface, as a compile-time contract and a runtime check.
//
// One binary serves two workers (see cmd/wasm/main.go): the audio worker holds
// the live model and calls only the short methods, the analysis worker runs the
// FFT-heavy ones. Both instantiate the same module and so see the whole API;
// this file is where the shape of it is stated once.
//
// Go returns `null` for "worked" and a string for "refused, and here is why".
// That convention is the reason so many of these say `string | null` rather
// than `void`: a rejected configuration is a normal thing for a user driving a
// physical model to produce, and the reason is worth showing them.

/** A method that succeeded returns null; a failure returns its message. */
export type Refusal = string | null;

export interface AlgoTomApi {
  // --- the live model -----------------------------------------------------
  init: (sampleRateHz: number) => Refusal;
  trigger: (velocity01: number) => Refusal;
  reset: () => void;
  isActive: () => boolean;
  render: (samples: number) => Float32Array;

  // --- the parameter bank and the SI configuration ------------------------
  paramCount: () => number;
  paramSpecsJSON: () => string;
  setParam: (index: number, value01: number) => Refusal;
  param: (index: number) => number;
  setParams: (values01: Float32Array) => Refusal;
  params: () => Float32Array;
  setDecay: (amount01: number) => Refusal;
  configJSON: () => string;
  setConfigJSON: (source: string) => Refusal;
  validateJSON: (source: string) => Refusal;
  renderOffline: (seconds: number, velocity01: number) => Float32Array;

  // --- what the model knows about itself ----------------------------------
  modesJSON: () => string;
  cavityJSON: () => string;
  couplingJSON: () => string;
  contactJSON: (velocity01: number) => string;
  frequencyResponseJSON: (
    points: number,
    lowHz: number,
    highHz: number,
  ) => string;

  // --- the objective ------------------------------------------------------
  defaultOptionsJSON: () => string;
  defaultWeightsJSON: () => string;
  adoptionGatesJSON: () => string;
  decodeReference: (
    encoded: Uint8Array,
    channel: string,
  ) => DecodedReference | string | null;
  extract: (
    samples: Float32Array,
    sampleRateHz: number,
    optionsJSON: string,
  ) => string;
  distance: (
    referenceJSON: string,
    candidateJSON: string,
    weightsJSON: string,
  ) => string;
  explain: (
    referenceJSON: string,
    candidateJSON: string,
    weightsJSON: string,
  ) => string;
  overGates: (termsJSON: string, weightsJSON: string) => string;
  decayTrace: (
    samples: Float32Array,
    sampleRateHz: number,
    optionsJSON: string,
    frequencyHz: number,
  ) => string;
  spectrum: (
    samples: Float32Array,
    sampleRateHz: number,
    optionsJSON: string,
    offsetSeconds: number,
    windowSeconds: number,
  ) => string;
}

/** What decodeReference hands back — a plain JS object, not JSON. */
export interface DecodedReference {
  sampleRateHz: number;
  channels: number;
  bitDepth: number;
  channelDelaySamples: number;
  channelCorrelation: number;
  samples: Float32Array;
}

/**
 * Every method either worker may call. AlgoTomApi is only a compile-time
 * contract, so without a runtime check a stale algo_tom.wasm — it is a
 * gitignored, unhashed build artifact, and caches version it independently of
 * the hashed JS bundle — loads happily and then throws a cryptic
 * "AlgoTom.<name> is not a function" on some later user action. algo-drum has
 * been bitten by exactly this; the check is carried over rather than rederived.
 */
const REQUIRED_METHODS = [
  "init",
  "trigger",
  "reset",
  "isActive",
  "render",
  "paramCount",
  "paramSpecsJSON",
  "setParam",
  "param",
  "setParams",
  "params",
  "setDecay",
  "configJSON",
  "setConfigJSON",
  "validateJSON",
  "renderOffline",
  "modesJSON",
  "cavityJSON",
  "couplingJSON",
  "contactJSON",
  "frequencyResponseJSON",
  "defaultOptionsJSON",
  "defaultWeightsJSON",
  "adoptionGatesJSON",
  "decodeReference",
  "extract",
  "distance",
  "explain",
  "overGates",
  "decayTrace",
  "spectrum",
] as const satisfies readonly (keyof AlgoTomApi)[];

// Compile error if a method is added to AlgoTomApi but not to REQUIRED_METHODS,
// so the runtime check can never silently fall behind the type.
type AssertNever<T extends never> = T;
export type _AllMethodsListed = AssertNever<
  Exclude<keyof AlgoTomApi, (typeof REQUIRED_METHODS)[number]>
>;

export interface GoRuntime {
  importObject: WebAssembly.Imports;
  run(instance: WebAssembly.Instance): Promise<void>;
}

interface WasmScope {
  Go: new () => GoRuntime;
  AlgoTom?: AlgoTomApi;
}

function assertApi(api: AlgoTomApi | undefined): asserts api is AlgoTomApi {
  if (!api) {
    throw new Error(
      "WASM loaded but did not register the AlgoTom API — " +
        "algo_tom.wasm is not an algo-tom build.",
    );
  }

  const missing = REQUIRED_METHODS.filter(
    (name) => typeof api[name] !== "function",
  );

  if (missing.length > 0) {
    throw new Error(
      `algo_tom.wasm is out of date: missing ${missing.join(", ")}. ` +
        "Rebuild it with `bash scripts/build-wasm.sh` " +
        "(or hard-reload to bypass a cached binary).",
    );
  }
}

/**
 * loadAlgoTom brings up one Go runtime inside the calling worker and returns
 * its API, verified.
 *
 * `module` is a pre-compiled WebAssembly.Module posted from the main thread.
 * Both workers get the same one, so the binary — six megabytes of FFT and modal
 * synthesis — is fetched and compiled once for the page rather than twice.
 */
export async function loadAlgoTom(
  wasmExecUrl: string,
  module: WebAssembly.Module,
  sampleRateHz: number,
): Promise<AlgoTomApi> {
  // Side-effect import of the Go runtime, which defines `Go` on globalThis.
  // @vite-ignore keeps the bundler from resolving the runtime-computed URL.
  await import(/* @vite-ignore */ wasmExecUrl);

  const scope = globalThis as unknown as WasmScope;
  const go = new scope.Go();
  const instance = await WebAssembly.instantiate(module, go.importObject);

  void go.run(instance); // runs forever via Go's select{}

  // go.run executes Go's main synchronously up to that select{}, so the API is
  // already registered by the time it returns.
  const api = scope.AlgoTom;
  assertApi(api);

  const refusal = api.init(sampleRateHz);
  if (refusal !== null) throw new Error(`AlgoTom.init: ${String(refusal)}`);

  return api;
}
