// TypeScript mirrors of the JSON the AlgoTom API returns.
//
// These are *views*, not a second definition of anything. Where a Go struct has
// forty fields and the demo draws six, only the six are declared — a partial
// interface over a JSON object is sound, and enumerating the rest would be a
// second table to keep in step with physical/config.go for no benefit. The one
// thing that must not be mirrored by hand is the parameter table, and that is
// why tomParams.generated.ts exists.
//
// Every field name here is a `json:` tag in the Go source, so the compiler
// catches a typo the moment a value is read, which is the whole reason for
// naming them at all.

// --- the model ------------------------------------------------------------

/** One modal-bank entry — physical.Mode. */
export interface Mode {
  azimuthalOrder: number;
  radialOrder: number;
  /** "cos" or "sin"; the degenerate pair's two orientations. */
  orientation: string;
  besselZero: number;
  wavenumberPerM: number;
  frequencyHz: number;
  angularFrequency: number;
  structuralDecayPerSecond: number;
  radiationDecayPerSecond: number;
  decayRatePerSecond: number;
  modalMassKg: number;
  strikeAccelerationPerN: number;
  pickupShape: number;
  radiationWeight: number;
}

export interface HeadModes {
  modeCount: number;
  modes?: Mode[];
}

export interface ModesReport {
  batter: HeadModes;
  resonant: HeadModes;
}

/** One cavity mode — physical.CavityMode. */
export interface CavityMode {
  azimuthalOrder: number;
  radialOrder: number;
  orientation: string;
  neumannZero: number;
  frequencyHz: number;
  angularFrequency: number;
  volumeNormM3: number;
  stiffnessPaPerM3: number;
}

export interface CavityReport {
  modeCount: number;
  volumeM3: number;
  bulkStiffnessPaPerM3: number;
  modes?: CavityMode[];
}

export interface CouplingReport {
  coefficientCount: number;
  channelCount: number;
  pumpModes: number[] | null;
  worstForceHz: number;
}

export interface ContactReport {
  pulseSamples: number;
  firstLobeSeconds: number;
  dwellSeconds: number;
  touchCount: number;
  peakForceN: number;
  impulseNS: number;
  /**
   * Samples of this strike whose coupled fixed point was abandoned and re-solved
   * without the coupling: what was heard for those was the Berger-only law.
   */
  divergedSteps: number;
}

export interface ResponsePoint {
  frequencyHz: number;
  radiatedMagnitude: number;
  radiatedPhaseRad: number;
  batterMagnitude: number;
  resonantMagnitude: number;
  cavityPressureMagnitudePa: number;
}

// --- the objective --------------------------------------------------------

/** One detected partial — match.Partial. */
export interface Partial {
  frequencyHz: number;
  levelDB: number;
  /** Zero when the decay was measured but refused by an admissibility guard. */
  t60Seconds: number;
  fitQuality: number;
  decayRangeDB: number;
}

export interface WindowFeature {
  name: string;
  bandDB: number[];
}

/** What Extract measured — match.Features. */
export interface Features {
  sampleRateHz: number;
  onsetSample: number;
  partials: Partial[];
  glideCents: number;
  /**
   * False when no partial survived the glide probes. Draw it as "not measured",
   * never as zero: zero cents is a drum that does not bend, which is a
   * different claim entirely.
   */
  glideMeasured: boolean;
  windows: WindowFeature[];
  envelopeDB: number[];
  attackBalanceDB: number;
  bandCentresHz: number[];
}

/**
 * The nine terms and their total — match.Terms.
 *
 * The keys are suffixed by *unit* while match.Weights is keyed by *term name*,
 * which is exactly the trap match.OverGates exists to close: dividing one by
 * the other in JavaScript yields undefined nine times over. Read a ratio from
 * `overGates`, never by hand.
 */
export interface Terms {
  partialFrequencyCents: number;
  partialLevelDB: number;
  partialDecayLogRatio: number;
  spectralEnvelopeDB: number;
  envelopeDB: number;
  glideCents: number;
  attackBalanceDB: number;
  unmatchedShare: number;
  spuriousShare: number;
  total: number;
}

/** match.Weights — reciprocals of the measured adoption gates. */
export interface Weights {
  partialFrequency: number;
  partialLevel: number;
  partialDecay: number;
  spectralEnvelope: number;
  envelope: number;
  glide: number;
  attackBalance: number;
  unmatched: number;
  spurious: number;
  matchToleranceCents: number;
}

/** One matched reference/candidate partial — match.Pair. */
export interface Pair {
  refIndex: number;
  candIndex: number;
  centsError: number;
  levelErrorDB: number;
  decayLogRatio: number;
}

/** match.Explanation — the working Distance throws away. */
export interface Explanation {
  terms: Terms;
  pairs: Pair[];
  unmatchedRefIndices: number[] | null;
  spuriousCandIndices: number[] | null;
  /**
   * Candidate partials outside the reference's own frequency span. They are
   * unclaimed but not charged as spurious, because nothing on the reference
   * side could have claimed them.
   */
  unclaimedOutsideBandIndices: number[] | null;
  /**
   * Model minus reference per window and band, as the score compares them: with
   * the recording's own noise added to the model. Null for a window the model
   * does not have.
   */
  bandErrorsDB: (number[] | null)[] | null;
}

/** match.Trace — one partial's decay, and the fit read off it. */
export interface Trace {
  /** The frequency actually traced: the detected partial nearest the request. */
  frequencyHz: number;
  cutoffHz: number;
  windowStartSeconds: number;
  windowEndSeconds: number;
  timesSeconds: number[];
  levelsDB: number[];
  refinementTimesSeconds: number[];
  refinementLevelsDB: number[];
  slopeDBPerSecond: number;
  interceptDB: number;
  /** The fitted stationary noise floor; only meaningful when `refined`. */
  floorDB: number;
  refined: boolean;
  /** Zero when `rejection` is set. */
  t60Seconds: number;
  fitQuality: number;
  decayRangeDB: number;
  /** Empty when accepted; otherwise names the guard that refused the fit. */
  rejection?: string;
}

/** match.SpectrumResult. */
export interface SpectrumResult {
  frequenciesHz: number[];
  magnitudeDB: number[];
  floorDB: number;
  binHz: number;
  segmentSamples: number;
  /** The width the window function actually resolves — wider than binHz. */
  resolutionHz: number;
}

/** The subset of match.Options the demo lets a user move. */
export interface Options {
  analysisSeconds: number;
  maxPartials: number;
  minFrequencyHz: number;
  maxFrequencyHz: number;
  partialFloorDB: number;
  peakProminenceDB: number;
  minSeparationHz: number;
  fftSize: number;
  decayFitStartSeconds: number;
  decayFitEndSeconds: number;
  decayFitFloorDB: number;
  [key: string]: unknown;
}
