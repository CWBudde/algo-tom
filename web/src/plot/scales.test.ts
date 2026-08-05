import { describe, expect, it } from "vitest";
import {
  LOG_FLOOR,
  extent,
  linearScale,
  logScale,
  logTicks,
  pad,
  polyline,
  ticks,
} from "./scales";

describe("extent", () => {
  it("ignores non-finite values", () => {
    // A dB array with a silent bin is the normal case, not the exotic one.
    expect(extent([-3, -Infinity, -1, NaN, -7])).toEqual({ min: -7, max: -1 });
  });

  it("falls back to a unit domain when nothing is finite", () => {
    expect(extent([])).toEqual({ min: 0, max: 1 });
    expect(extent([NaN, Infinity])).toEqual({ min: 0, max: 1 });
  });
});

describe("pad", () => {
  it("widens by a fraction of the span", () => {
    expect(pad({ min: 0, max: 10 }, 0.1)).toEqual({ min: -1, max: 11 });
  });

  it("gives a constant series a visible span", () => {
    // Without this a flat line maps to one pixel row and disappears.
    const padded = pad({ min: 5, max: 5 }, 0.1);
    expect(padded.max).toBeGreaterThan(padded.min);
  });
});

describe("linearScale", () => {
  it("maps the domain onto the range and back", () => {
    const scale = linearScale({ min: 0, max: 100 }, { min: 200, max: 0 });

    expect(scale(0)).toBe(200);
    expect(scale(100)).toBe(0);
    expect(scale(50)).toBe(100);
    expect(scale.invert(100)).toBeCloseTo(50, 12);
  });

  it("survives a zero-width domain", () => {
    const scale = linearScale({ min: 7, max: 7 }, { min: 0, max: 100 });
    expect(Number.isFinite(scale(7))).toBe(true);
  });
});

describe("logScale", () => {
  it("puts each decade the same distance apart", () => {
    const scale = logScale({ min: 10, max: 10000 }, { min: 0, max: 300 });

    expect(scale(10)).toBeCloseTo(0, 9);
    expect(scale(100)).toBeCloseTo(100, 9);
    expect(scale(1000)).toBeCloseTo(200, 9);
    expect(scale(10000)).toBeCloseTo(300, 9);
  });

  it("clamps a zero rather than mapping it to -Infinity", () => {
    // Every FFT has a DC bin, and it reaches this function eventually.
    const scale = logScale({ min: 10, max: 1000 }, { min: 0, max: 100 });
    expect(Number.isFinite(scale(0))).toBe(true);
    expect(scale(0)).toBe(scale(LOG_FLOOR));
  });

  it("round-trips through invert", () => {
    const scale = logScale({ min: 20, max: 20000 }, { min: 0, max: 640 });
    expect(scale.invert(scale(440))).toBeCloseTo(440, 6);
  });
});

describe("ticks", () => {
  it("chooses round steps", () => {
    expect(ticks({ min: 0, max: 100 }, 5)).toEqual([0, 20, 40, 60, 80, 100]);
  });

  it("prints an exact zero rather than float dust", () => {
    // Accumulating a step of 0.2 from -1 lands on 3e-17 without the snap.
    const values = ticks({ min: -1, max: 1 }, 10);
    expect(values).toContain(0);
    expect(values.every((v) => Math.abs(v) < 1e-9 === (v === 0))).toBe(true);
  });

  it("degrades to a single tick on an empty domain", () => {
    expect(ticks({ min: 5, max: 5 })).toEqual([5]);
  });
});

describe("logTicks", () => {
  it("marks the 1/2/5 points of each decade in range", () => {
    expect(logTicks({ min: 100, max: 1000 })).toEqual([100, 200, 500, 1000]);
  });
});

describe("polyline", () => {
  it("drops non-finite points and joins their neighbours", () => {
    const x = linearScale({ min: 0, max: 2 }, { min: 0, max: 20 });
    const y = linearScale({ min: 0, max: 1 }, { min: 10, max: 0 });

    expect(polyline([0, 1, 2], [0, NaN, 1], x, y)).toBe(
      "0.00,10.00 20.00,0.00",
    );
  });

  it("stops at the shorter of the two series", () => {
    const x = linearScale({ min: 0, max: 1 }, { min: 0, max: 10 });
    const y = linearScale({ min: 0, max: 1 }, { min: 0, max: 10 });

    expect(polyline([0, 1], [0], x, y).split(" ")).toHaveLength(1);
  });
});
