import {
  expect,
  test,
  type ConsoleMessage,
  type Locator,
  type Page,
} from "@playwright/test";

// The smoke test, against the production build.
//
// It is deliberately not a screenshot test. What is worth guarding here is that
// the *chain* holds end to end — two Go runtimes come up, a committed WAV
// decodes, an extraction finds partials, and the objective scores one against
// the other — because every link in it crosses a boundary (worker, WASM, JSON)
// where a type error is silent until something is drawn wrong.
//
// The invariant checked at the end is the one this repository cares most about:
// the nine ratios must sum to the reported total. It is arithmetic that lives in
// Go precisely because doing it in JavaScript yields undefined nine times over,
// and this test is what would catch someone moving it back.

/** The one field of the SI document these tests edit. */
interface SIDocument {
  batter: { tensionNPerM: number };
}

/** The chain does real FFT work; each stage gets room rather than a guess. */
const ANALYSIS_TIMEOUT = 45_000;

function collectErrors(page: Page): string[] {
  const errors: string[] = [];

  page.on("console", (message: ConsoleMessage) => {
    if (message.type() === "error") errors.push(message.text());
  });
  page.on("pageerror", (error) => errors.push(error.message));

  return errors;
}

/** The number a stat readout leads with. */
async function stat(panel: Locator, label: string): Promise<number> {
  const text = await panel
    .locator(".stat", { has: panel.page().getByText(label, { exact: true }) })
    .locator("dd")
    .innerText();

  return Number.parseFloat(text);
}

test("the model comes up, and the objective scores it against a real take", async ({
  page,
}) => {
  const errors = collectErrors(page);

  await page.goto("./");

  // --- both runtimes are up ------------------------------------------------
  // The masthead prints the audio graph's rate once the engine has started, so
  // it doubles as the readiness signal.
  await expect(page.locator(".masthead-status")).toContainText("kHz", {
    timeout: ANALYSIS_TIMEOUT,
  });

  // --- the parameter bank --------------------------------------------------
  // Eighteen knobs from the generated table, plus the decay strip.
  await expect(page.getByRole("slider")).toHaveCount(19);

  // --- introspection: the model knows about itself -------------------------
  const modes = page.getByRole("region", { name: /Modal bank/i });
  await expect(page.locator("select[aria-label='which head']")).toContainText(
    /batter — \d+ modes/,
    { timeout: ANALYSIS_TIMEOUT },
  );
  await expect(modes.locator("tbody tr").first()).toBeVisible();

  // Selecting a mode draws its shape; the caption names the nodal structure,
  // which is the only thing the diagram actually claims.
  await modes.locator("tbody tr").nth(2).click();
  await expect(modes.locator(".mode-shape figcaption")).toContainText(
    /nodal diameter/,
  );

  // --- the model analyses itself before any reference exists ---------------
  const partials = page.getByRole("region", { name: /^Partials$/i });
  await expect(partials.locator("tbody tr").first()).toBeVisible({
    timeout: ANALYSIS_TIMEOUT,
  });

  // Without a reference nothing is charged as spurious — there is no pairing
  // to have been left out of.
  await expect(partials.locator("tbody tr td").first()).toHaveText("model");

  // --- a real committed recording decodes ----------------------------------
  await page.locator("select[aria-label='reference take']").selectOption("08");

  const picker = page.getByRole("region", { name: /Reference recording/i });
  await expect(picker).toContainText("tt08x08/lp/hd/v08.wav", {
    timeout: ANALYSIS_TIMEOUT,
  });
  await expect(picker).toContainText("48.0");

  // --- the objective scores it ---------------------------------------------
  const terms = page.getByRole("region", { name: /The nine terms/i });
  await expect(terms.locator(".term-total strong")).toBeVisible({
    timeout: ANALYSIS_TIMEOUT,
  });

  const total = Number(await terms.locator(".term-total strong").innerText());
  expect(total).toBeGreaterThan(0);

  // The invariant: weight = 1/gate, so a term over its gate *is* its additive
  // contribution, and the nine of them are the total. If this ever drifts, the
  // ratio arithmetic has escaped Go.
  const ratios = await terms
    .locator("tbody tr")
    .evaluateAll((rows) =>
      rows
        .filter((row) => !row.querySelector("strong"))
        .map((row) =>
          Number(
            row.querySelector("td:last-child")?.textContent?.replace("×", ""),
          ),
        ),
    );

  expect(ratios).toHaveLength(9);
  const sum = ratios.reduce((a, b) => a + b, 0);
  expect(sum).toBeCloseTo(total, 1);

  // --- the pairing is drawn ------------------------------------------------
  await expect(partials).toContainText(/matched/);
  await expect(
    page.getByRole("region", { name: /Spectrum, and what was matched/i }),
  ).toBeVisible();

  // --- clicking a partial traces its decay ---------------------------------
  await partials.locator("tbody tr").first().click();

  const decay = page.getByRole("region", { name: /Decay fit/i });
  await expect(decay).toContainText("tracing", { timeout: ANALYSIS_TIMEOUT });
  await expect(decay.locator("polyline").first()).toBeVisible();

  // --- the drum can still be struck ----------------------------------------
  await page.getByRole("button", { name: "STRIKE" }).click();

  // And what the panel says about the strike is about a strike: the runtime it
  // asks is never played, and the shipped contact used to report nothing.
  const strike = page.getByRole("region", {
    name: /Glide, attack and strike/i,
  });
  await expect(strike).toContainText("Peak force", {
    timeout: ANALYSIS_TIMEOUT,
  });
  expect(await stat(strike, "Peak force")).toBeGreaterThan(1);
  expect(await stat(strike, "Touches")).toBe(1);

  // --- nothing complained --------------------------------------------------
  expect(errors, `console errors:\n${errors.join("\n")}`).toEqual([]);
});

test("a sweep evaluates the objective across a knob's range", async ({
  page,
}) => {
  const errors = collectErrors(page);

  await page.goto("./");
  await expect(page.locator(".masthead-status")).toContainText("kHz", {
    timeout: ANALYSIS_TIMEOUT,
  });

  await page.locator("select[aria-label='reference take']").selectOption("08");
  await expect(page.locator(".term-total strong")).toBeVisible({
    timeout: ANALYSIS_TIMEOUT,
  });

  const sweep = page.getByRole("region", { name: /Parameter sweep/i });

  // B.TUNE at the shortest stop count — eleven renders and eleven extractions
  // is around fifteen seconds of real work, which is the point: this is the
  // panel that costs something, and a sweep that silently did nothing would
  // still look like a sweep.
  await sweep.locator("select").first().selectOption("1");
  await sweep.locator("select").nth(2).selectOption("11");
  await sweep.getByRole("button", { name: "SWEEP" }).click();

  // The button comes back when the run is over; STOP replaces it while it runs.
  await expect(sweep.getByRole("button", { name: "SWEEP" })).toBeVisible({
    timeout: 240_000,
  });

  await expect(sweep.locator("polyline")).toBeVisible();
  await expect(sweep).toContainText("Lowest at");
  await expect(sweep.locator("circle")).toHaveCount(11);

  expect(errors, `console errors:\n${errors.join("\n")}`).toEqual([]);
});

test("a knob edit moves the drum and re-runs the analysis", async ({
  page,
}) => {
  const errors = collectErrors(page);

  await page.goto("./");
  await expect(page.locator(".masthead-status")).toContainText("kHz", {
    timeout: ANALYSIS_TIMEOUT,
  });

  const partials = page.getByRole("region", { name: /^Partials$/i });
  await expect(partials.locator("tbody tr").first()).toBeVisible({
    timeout: ANALYSIS_TIMEOUT,
  });

  const before = await partials
    .locator("tbody tr td:nth-child(3)")
    .first()
    .innerText();

  // B.TUNE, the batter head's tension. Raising it must raise the partials — if
  // the readout and the drum had drifted apart this is where it would show.
  const tension = page.getByRole("slider", { name: "batter head tension" });
  await tension.focus();
  await page.keyboard.press("End");

  await expect
    .poll(
      () => partials.locator("tbody tr td:nth-child(3)").first().innerText(),
      { timeout: ANALYSIS_TIMEOUT },
    )
    .not.toBe(before);

  expect(errors, `console errors:\n${errors.join("\n")}`).toEqual([]);
});

test("an applied SI document is the drum that is measured, until it is reverted", async ({
  page,
}) => {
  const errors = collectErrors(page);

  await page.goto("./");
  await expect(page.locator(".masthead-status")).toContainText("kHz", {
    timeout: ANALYSIS_TIMEOUT,
  });

  const frequency = page
    .getByRole("region", { name: /^Partials$/i })
    .locator("tbody tr td:nth-child(3)")
    .first();
  await expect(frequency).toBeVisible({ timeout: ANALYSIS_TIMEOUT });
  const before = await frequency.innerText();

  const inspector = page.getByRole("region", {
    name: /The instrument, in SI/i,
  });
  const source = inspector.getByRole("textbox");
  const tension = async () =>
    (JSON.parse(await source.inputValue()) as SIDocument).batter.tensionNPerM;

  await expect(source).not.toHaveValue("");
  const shipped = await tension();

  // --- applying it moves what is measured, not only what is heard ----------
  const document = JSON.parse(await source.inputValue()) as SIDocument;
  document.batter.tensionNPerM = 2 * shipped;
  await source.fill(JSON.stringify(document));
  await inspector.getByRole("button", { name: "APPLY" }).click();
  await expect(inspector).toContainText("Applied.");

  await expect
    .poll(() => frequency.innerText(), { timeout: ANALYSIS_TIMEOUT })
    .not.toBe(before);

  // --- REVERT goes back to the knobs ---------------------------------------
  await inspector.getByRole("button", { name: "REVERT" }).click();
  await expect.poll(tension, { timeout: ANALYSIS_TIMEOUT }).toBe(shipped);
  await expect
    .poll(() => frequency.innerText(), { timeout: ANALYSIS_TIMEOUT })
    .toBe(before);
  await expect(inspector).not.toContainText("came from an applied document");

  // --- a sweep borrows the drum and gives the same one back ----------------
  await source.fill(JSON.stringify(document));
  await inspector.getByRole("button", { name: "APPLY" }).click();
  await expect(inspector).toContainText("came from an applied document");
  await page.locator("select[aria-label='reference take']").selectOption("08");
  await expect(page.locator(".term-total strong")).toBeVisible({
    timeout: ANALYSIS_TIMEOUT,
  });

  const sweep = page.getByRole("region", { name: /Parameter sweep/i });
  await sweep.getByRole("button", { name: "SWEEP" }).click();
  await sweep.getByRole("button", { name: "STOP" }).click();
  await expect(sweep.getByRole("button", { name: "SWEEP" })).toBeVisible({
    timeout: ANALYSIS_TIMEOUT,
  });
  await expect(page.locator(".masthead-status")).not.toContainText(
    "analysing",
    { timeout: ANALYSIS_TIMEOUT },
  );
  expect(await tension()).toBe(2 * shipped);

  // --- and so does moving a knob -------------------------------------------
  await page.getByRole("slider", { name: "batter head tension" }).focus();
  await page.keyboard.press("End");
  await expect(inspector).not.toContainText("came from an applied document");

  expect(errors, `console errors:\n${errors.join("\n")}`).toEqual([]);
});

test("the mobile layout contains panels and keeps dense plots pannable", async ({
  page,
}) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("./");
  await expect(page.locator(".masthead-status")).toContainText("kHz", {
    timeout: ANALYSIS_TIMEOUT,
  });

  const spectrum = page.getByRole("region", {
    name: /Spectrum, and what was matched/i,
  });
  await expect(spectrum.locator(".chart")).toBeVisible({
    timeout: ANALYSIS_TIMEOUT,
  });

  const layout = await page.evaluate(() => ({
    viewportWidth: window.innerWidth,
    documentWidth: document.documentElement.scrollWidth,
    offscreenPanels: [...document.querySelectorAll<HTMLElement>(".panel")]
      .filter((panel) => {
        const box = panel.getBoundingClientRect();
        return box.left < 0 || box.right > window.innerWidth;
      })
      .map((panel) => panel.getAttribute("aria-label")),
  }));

  expect(layout.documentWidth).toBe(layout.viewportWidth);
  expect(layout.offscreenPanels).toEqual([]);

  const plot = spectrum.locator(".chart-scroll");
  const plotWidths = await plot.evaluate((element) => ({
    client: element.clientWidth,
    scroll: element.scrollWidth,
  }));
  expect(plotWidths.scroll).toBeGreaterThan(plotWidths.client);
});
