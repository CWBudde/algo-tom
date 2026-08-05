import { describe, expect, it } from "vitest";
import { besselJ, modeShape } from "./bessel";

describe("besselJ", () => {
  it("matches published values", () => {
    // Abramowitz & Stegun, Table 9.1. Ten digits is well inside what the
    // trapezoid rule reaches on a smooth periodic integrand.
    expect(besselJ(0, 0)).toBeCloseTo(1, 12);
    expect(besselJ(1, 0)).toBeCloseTo(0, 12);
    expect(besselJ(0, 1)).toBeCloseTo(0.7651976866, 9);
    expect(besselJ(1, 1)).toBeCloseTo(0.4400505857, 9);
    expect(besselJ(0, 5)).toBeCloseTo(-0.1775967713, 9);
    expect(besselJ(2, 5)).toBeCloseTo(0.0465651163, 9);
    expect(besselJ(3, 10)).toBeCloseTo(0.0583793793, 9);
  });

  it("satisfies the recurrence at the orders and arguments a head reaches", () => {
    // J_{m-1}(x) + J_{m+1}(x) = (2m/x) J_m(x).
    //
    // Checked instead of a table because it is an independent statement about
    // the whole family at once, and because it bites hardest exactly where a
    // power series would have surrendered its digits to cancellation — order
    // ten at argument twenty-five is inside the range a Standard-quality bank
    // reaches.
    for (const x of [1, 5, 12.5, 25, 40]) {
      for (let m = 1; m <= 12; m++) {
        expect(
          besselJ(m - 1, x) + besselJ(m + 1, x),
          `m=${m} x=${x}`,
        ).toBeCloseTo(((2 * m) / x) * besselJ(m, x), 10);
      }
    }
  });

  it("vanishes at its own zeros", () => {
    // The boundary condition the whole modal bank is built on.
    for (const [order, zero] of [
      [0, 2.404825557695773],
      [0, 5.520078110286311],
      [1, 3.831705970207512],
      [2, 5.135622301840683],
    ] as const) {
      expect(Math.abs(besselJ(order, zero)), `J${order}(${zero})`).toBeLessThan(
        1e-10,
      );
    }
  });

  it("uses the parity identity for a negative argument", () => {
    expect(besselJ(0, -3)).toBeCloseTo(besselJ(0, 3), 12);
    expect(besselJ(1, -3)).toBeCloseTo(-besselJ(1, 3), 12);
  });
});

describe("modeShape", () => {
  it("is pinned at the rim", () => {
    // A membrane clamped at its edge; if this were not zero the picture would
    // be of something other than a drumhead.
    for (const [order, zero] of [
      [0, 2.404825557695773],
      [2, 5.135622301840683],
    ] as const) {
      for (const angle of [0, 0.7, 2.1, 4.9]) {
        expect(
          Math.abs(modeShape(order, zero, 1, angle, "cos")),
          `m=${order}`,
        ).toBeLessThan(1e-9);
      }
    }
  });

  it("ignores the azimuth for an axisymmetric mode", () => {
    const centre = modeShape(0, 2.404825557695773, 0.3, 0, "cos");
    expect(modeShape(0, 2.404825557695773, 0.3, 2.7, "sin")).toBeCloseTo(
      centre,
      12,
    );
  });

  it("puts the sin partner a quarter period from the cos one", () => {
    const zero = 5.135622301840683;
    // m=2, so the pair is offset by π/4 in azimuth, not π/2.
    expect(modeShape(2, zero, 0.5, Math.PI / 4, "sin")).toBeCloseTo(
      modeShape(2, zero, 0.5, 0, "cos"),
      12,
    );
  });

  it("has the right number of nodal diameters", () => {
    // 2m sign changes around the circle is what "m nodal diameters" means, and
    // it is the only thing the diagram is really claiming.
    const zero = 5.135622301840683;
    let changes = 0;
    let previous = modeShape(2, zero, 0.5, 0, "cos");

    for (let index = 1; index <= 720; index++) {
      const value = modeShape(2, zero, 0.5, (index * Math.PI) / 360, "cos");
      if (Math.sign(value) !== Math.sign(previous)) changes++;
      previous = value;
    }

    expect(changes).toBe(4);
  });
});
