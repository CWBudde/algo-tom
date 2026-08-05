import { describe, expect, it } from "vitest";
import { TOM_PARAMS, TOM_PARAM_COUNT } from "./tomParams.generated";
import {
  BYTE_STEP,
  cents,
  db,
  hz,
  map,
  ratio,
  readout,
  seconds,
  unmap,
} from "./format";

describe("the generated table", () => {
  it("has the length its own constant claims", () => {
    // The index is a WASM command address; a table and a count that disagree
    // would address the wrong knob rather than fail.
    expect(TOM_PARAMS).toHaveLength(TOM_PARAM_COUNT);
  });

  it("gives every parameter a usable range", () => {
    for (const spec of TOM_PARAMS) {
      expect(spec.max, spec.id).toBeGreaterThan(spec.min);
      expect(spec.default, spec.id).toBeGreaterThanOrEqual(0);
      expect(spec.default, spec.id).toBeLessThanOrEqual(1);
      if (spec.kind === "exp") expect(spec.min, spec.id).toBeGreaterThan(0);
    }
  });

  it("uses stable, namespaced ids", () => {
    const ids = new Set(TOM_PARAMS.map((spec) => spec.id));
    expect(ids.size).toBe(TOM_PARAMS.length);
    for (const spec of TOM_PARAMS) {
      expect(spec.id, spec.id).toMatch(/^physicalTom\./);
    }
  });
});

describe("map", () => {
  // This is the load-bearing test in this file. `map` is a second
  // implementation of tomparams.Map, in another language, and the generated
  // table is the only place the two meet: every spec carries both the shipped
  // engineering constant and the normalized position Go derived for it. If the
  // mirror has drifted, a knob at rest would read a different number than the
  // drum it is describing.
  it("returns each spec's shipped value at its default position", () => {
    for (const spec of TOM_PARAMS) {
      expect(map(spec, spec.default), spec.id).toBeCloseTo(spec.shipped, 9);
    }
  });

  it("holds the shipped value across the whole detent", () => {
    // tomparams.Map returns Shipped verbatim within half a persistence byte of
    // Default. Without it an untouched parameter drifts on every save/reload —
    // 0.4648 round-trips through one byte as 0.4667 — and the readout would
    // disagree with the drum at the exact position a user rests the knob at.
    for (const spec of TOM_PARAMS) {
      for (const offset of [-BYTE_STEP / 2.01, 0, BYTE_STEP / 2.01]) {
        expect(map(spec, spec.default + offset), spec.id).toBe(spec.shipped);
      }
    }
  });

  it("hits the endpoints exactly", () => {
    for (const spec of TOM_PARAMS) {
      if (Math.abs(spec.default) >= BYTE_STEP / 2) {
        expect(map(spec, 0), spec.id).toBeCloseTo(spec.min, 9);
      }
      if (Math.abs(spec.default - 1) >= BYTE_STEP / 2) {
        expect(map(spec, 1), spec.id).toBeCloseTo(spec.max, 9);
      }
    }
  });

  it("clamps out-of-range positions rather than extrapolating", () => {
    const spec = TOM_PARAMS[0];
    expect(map(spec, -1)).toBeCloseTo(spec.min, 12);
    expect(map(spec, 2)).toBeCloseTo(spec.max, 12);
  });

  it("is geometric on an exp spec", () => {
    const spec = TOM_PARAMS.find((s) => s.kind === "exp" && !s.choices);
    if (!spec) throw new Error("the table has no exp parameter to check");

    // The defining property: equal position steps are equal *ratios*.
    expect(map(spec, 0.5) / map(spec, 0.25)).toBeCloseTo(
      map(spec, 0.75) / map(spec, 0.5),
      9,
    );
  });

  it("rounds a choice to an index rather than interpolating", () => {
    const spec = TOM_PARAMS.find((s) => s.choices && s.choices.length > 1);
    if (!spec?.choices) throw new Error("the table has no choice parameter");

    // There is nothing between "Standard" and "High".
    for (const position of [0, 0.2, 0.4, 0.6, 0.8, 1]) {
      expect(Number.isInteger(map(spec, position)), spec.id).toBe(true);
    }
  });
});

describe("unmap", () => {
  it("inverts map for every continuous spec", () => {
    for (const spec of TOM_PARAMS) {
      if (spec.choices) continue; // a choice quantises; it cannot round-trip

      for (const position of [0, 0.13, 0.5, spec.default, 0.87, 1]) {
        // Inside the detent every position reads as `shipped`, so the inverse
        // is `default` and not the position asked for. That is the documented
        // one-way direction, not a defect.
        if (
          Math.abs(position - spec.default) < BYTE_STEP / 2 &&
          position !== spec.default
        ) {
          continue;
        }

        expect(unmap(spec, map(spec, position)), spec.id).toBeCloseTo(
          position,
          9,
        );
      }
    }
  });

  it("returns a position, never a wild number, for nonsense input", () => {
    for (const spec of TOM_PARAMS) {
      expect(unmap(spec, -5), spec.id).toBeGreaterThanOrEqual(0);
      expect(unmap(spec, 1e12), spec.id).toBeLessThanOrEqual(1);
    }
  });
});

describe("readout", () => {
  it("names a choice instead of printing its index", () => {
    const spec = TOM_PARAMS.find((s) => s.choices && s.choices.length > 1);
    if (!spec?.choices) throw new Error("the table has no choice parameter");

    expect(readout(spec, 0)).toBe(spec.choices[0]);
    expect(readout(spec, 1)).toBe(spec.choices[spec.choices.length - 1]);
  });

  it("carries the unit for a continuous parameter", () => {
    const spec = TOM_PARAMS.find((s) => !s.choices && s.unit !== "");
    if (!spec) throw new Error("the table has no united parameter");

    expect(readout(spec, spec.default)).toContain(spec.unit);
  });
});

describe("units", () => {
  it("keeps a frequency readable at every decade", () => {
    expect(hz(87.31)).toBe("87.31 Hz");
    expect(hz(440)).toBe("440.0 Hz");
    expect(hz(3520)).toBe("3.52 kHz");
    expect(hz(NaN)).toBe("—");
  });

  it("always signs a level and a cents error", () => {
    expect(db(3.21)).toBe("+3.2 dB");
    expect(db(-3.21)).toBe("−3.2 dB");
    expect(db(0)).toBe("+0.0 dB");
    expect(cents(12.4)).toBe("+12¢");
  });

  it("reads a ring time in the unit it is heard in", () => {
    expect(seconds(0.043)).toBe("43 ms");
    expect(seconds(0.686)).toBe("0.686 s");
    // A rejected decay is reported as zero by the Go side. Printing "0.000 s"
    // would claim a measurement that was explicitly refused.
    expect(seconds(0)).toBe("—");
  });

  it("marks a ratio as a multiple of its gate", () => {
    expect(ratio(0.96)).toBe("0.96×");
    expect(ratio(20.9)).toBe("20.90×");
  });
});
