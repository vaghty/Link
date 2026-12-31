import { expect, test } from "@playwright/test";

test("02 installed shell metadata and offline navigation recovery", async ({
  page,
  context,
  request,
}) => {
  test.skip(process.env.LINK_PRODUCTION_BUILD !== "1", "Requires next build");
  await page.goto("/?studio=ava");
  const manifestURL = await page
    .locator('link[rel="manifest"]')
    .getAttribute("href");
  expect(manifestURL).toBeTruthy();
  const manifest = await (await request.get(manifestURL!)).json();
  expect(manifest).toMatchObject({
    start_url: "/",
    lang: "fa",
    dir: "rtl",
    display: "standalone",
  });
  for (const size of [192, 512]) {
    const src = manifest.icons.find(
      (icon: { sizes: string }) => icon.sizes === `${size}x${size}`,
    ).src;
    expect(
      await page.evaluate(async (url: string) => {
        const icon = new Image();
        icon.src = url;
        await icon.decode();
        return [icon.naturalWidth, icon.naturalHeight];
      }, src),
    ).toEqual([size, size]);
  }
  await page.waitForFunction(() => !!navigator.serviceWorker.controller);
  await context.setOffline(true);
  await page.reload();
  await expect(page.getByText(/اتصال اینترنت قطع است/)).toBeVisible();
  await expect(page.getByText(/استودیو آوا/)).toHaveCount(0);
  await context.setOffline(false);
  await page.getByRole("link", { name: "تلاش دوباره" }).click();
  await expect(
    page.getByRole("heading", { name: /استودیو آوا/ }).first(),
  ).toBeVisible();
});
