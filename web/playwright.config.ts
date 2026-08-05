import { existsSync } from "node:fs";
import { defineConfig, devices } from "@playwright/test";

// The dev container ships a Chromium under PLAYWRIGHT_BROWSERS_PATH whose
// revision may not match the pinned @playwright/test. When that binary is
// present, drive it directly; in CI (where `playwright install chromium`
// provisions the matching build) fall back to Playwright's managed browser.
const LOCAL_CHROMIUM = "/opt/pw-browsers/chromium";
const executablePath = existsSync(LOCAL_CHROMIUM) ? LOCAL_CHROMIUM : undefined;

const PORT = 4173;
const BASE_URL = `http://localhost:${PORT}/algo-tom/`;

export default defineConfig({
  testDir: "./e2e",
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  workers: 1,
  reporter: "list",
  // Generous: the smoke test renders two seconds of a modal drum offline and
  // then runs a full feature extraction on it, inside a WASM runtime, in a
  // headless browser. That is seconds of honest work, not a hang.
  timeout: 120_000,
  use: {
    baseURL: BASE_URL,
    trace: "on-first-retry",
    launchOptions: {
      executablePath,
      // Let the AudioContext start without a user gesture so the audio path is
      // exercised rather than parked in "suspended".
      args: ["--autoplay-policy=no-user-gesture-required"],
    },
  },
  projects: [
    {
      name: "chromium",
      use: { ...devices["Desktop Chrome"], executablePath },
    },
  ],
  // Build the WASM binary + a production bundle, then serve it with `vite
  // preview`. Worker and worklet bundling differ dev vs prod, so the smoke test
  // deliberately runs against the built output.
  //
  // The rebuild is unconditional: both workers check REQUIRED_METHODS at load
  // and refuse to start against a .wasm older than the bundle, so a "build only
  // if missing" shortcut would make every machine with a stale artifact fail
  // the suite with a rebuild-me error instead of running it.
  webServer: {
    command:
      "sh -c 'bash ../scripts/build-wasm.sh && bunx vite build && bunx vite preview --port 4173 --strictPort'",
    url: BASE_URL,
    reuseExistingServer: !process.env.CI,
    timeout: 300_000,
  },
});
