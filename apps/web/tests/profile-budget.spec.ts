import { expect, test, type Response } from "@playwright/test";
import { gzipSync } from "node:zlib";

test("02 initial profile JavaScript stays within 180 KiB gzip", async ({
  page,
}) => {
  test.skip(process.env.LINK_PRODUCTION_BUILD !== "1", "Requires next build");
  // Observe actual cold navigation, including injected scripts. A modern browser
  // skips Next's nomodule fallback even though it appears in the HTML.
  const chunks = new Map<string, Response>();
  page.on("response", (response) => {
    if (response.request().resourceType() === "script")
      chunks.set(response.url(), response);
  });
  await page.goto("/?studio=ava");
  await expect(
    page.getByRole("heading", { name: /استودیو آوا/ }).first(),
  ).toBeVisible();
  await page.waitForFunction(() => !!navigator.serviceWorker.controller);
  const initial = [...chunks.values()];
  expect(initial.length).toBeGreaterThan(0);
  let bytes = 0;
  for (const response of initial) {
    expect(new URL(response.url()).origin).toBe(new URL(page.url()).origin);
    expect(response.ok()).toBeTruthy();
    expect(response.headers()["content-type"]).toContain("javascript");
    bytes += gzipSync(await response.body()).length;
  }
  console.log(`Profile JS: ${bytes} gzip bytes in ${initial.length} scripts`);
  expect(bytes).toBeLessThanOrEqual(180 * 1024);
});
