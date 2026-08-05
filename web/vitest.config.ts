import { defineConfig } from "vitest/config";

// Unit tests only, over the pure modules: the plot scales, the readout
// formatting, the knob math and the parameter table's own invariants. None of
// them need a DOM, so the default Node environment is used. Playwright specs
// live under e2e/ and are run by `test:e2e`.
export default defineConfig({
  test: {
    include: ["src/**/*.test.{ts,tsx}"],
    environment: "node",
  },
});
