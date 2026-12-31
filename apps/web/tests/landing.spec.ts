import { expect, test, type Response } from "@playwright/test";
import { createServer } from "node:http";
import { gzipSync } from "node:zlib";

test("01 keyboard, touch and sample isolation (T01 T18)", async ({ page }) => {
  const writes: string[] = [];
  page.on("request", (request) => {
    if (request.method() === "POST" && !request.url().endsWith("/v1/events"))
      writes.push(request.url());
  });
  await page.goto("/");
  await expect(page.locator(".intro .create")).toHaveAttribute(
    "href",
    "/verify?next=owner",
  );
  for (const width of [1440, 820, 430, 390, 360, 320]) {
    await page.setViewportSize({ width, height: 740 });
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    ).toBe(true);
    await expect(page.locator(".intro .create")).toBeInViewport();
  }
  await page.locator(".poster").tap();
  await expect(page.locator(".poster canvas")).toHaveCount(0);
  await page.getByText("دیدن صفحه نمونه").tap();
  await page.getByLabel("انتخاب خدمت").selectOption("1");
  await page.getByRole("radio", { name: "۱۲:۰۰" }).focus();
  await page.keyboard.press("Space");
  await expect(page.locator("output")).toContainText("۱۲:۰۰");
  await expect(page.locator("output")).toContainText("۲۰۰٬۰۰۰ تومان");
  await page.getByRole("button", { name: "استودیو" }).tap();
  await page.getByLabel("چه طرحی در نظر داری؟").selectOption("1");
  await expect(page.locator("output")).toContainText("۱٬۸۰۰٬۰۰۰ تومان");
  await page.locator("summary").last().focus();
  await page.keyboard.press("Enter");
  await expect(page.locator("details[open]")).toContainText("هفت روز");
  await page.evaluate(() => (document.documentElement.style.fontSize = "200%"));
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
  expect(writes).toEqual([]);
});

test("01 production shell, slow prices, failure and recovery (T11 T17)", async ({
  page,
  context,
  request,
}) => {
  const port = Number(process.env.LINK_LANDING_FIXTURE_PORT);
  test.skip(!port, "Build and start with the local tariff fixture origin");
  const scripts = new Map<string, Response>();
  page.on("response", (r) => {
    if (r.request().resourceType() === "script") scripts.set(r.url(), r);
  });
  const year = { term: "year", rial: 60000000, version: 1 };
  const month = { term: "month", rial: 9900000, version: 1 };
  let tariffs = [year, month];
  let slow = true;
  const server = createServer((req, res) => {
    if (req.url !== "/v1/tariffs") {
      res.writeHead(204).end();
      return;
    }
    setTimeout(
      () =>
        res
          .writeHead(tariffs.length ? 200 : 503, {
            "Content-Type": "application/json",
          })
          .end(JSON.stringify(tariffs)),
      slow ? 2500 : 0,
    );
  });
  await new Promise<void>((resolve, reject) =>
    server.once("error", reject).listen(port, "127.0.0.1", resolve),
  );
  try {
    await page.goto("/", { waitUntil: "commit" });
    await expect(page.locator("h1")).toBeVisible();
    await expect(page.getByText("در حال دریافت تعرفه‌ها…")).toBeVisible();
    await expect(page.locator("#pricing dd")).toHaveText([
      "۹۹۰٬۰۰۰ تومان",
      "۶٬۰۰۰٬۰۰۰ تومان",
    ]);
    const url = await page.locator('link[rel="manifest"]').getAttribute("href");
    expect(await (await request.get(url!)).json()).toMatchObject({
      start_url: "/",
      display: "standalone",
      dir: "rtl",
    });
    await page.waitForFunction(() => !!navigator.serviceWorker.controller);
    let bytes = 0;
    for (const script of scripts.values())
      bytes += gzipSync(await script.body()).length;
    console.log("Initial landing JS gzip bytes", bytes);
    if (process.env.LINK_LANDING_CAPTURE) {
      for (const width of [1440, 390]) {
        await page.setViewportSize({ width, height: 900 });
        await page.evaluate(async () => {
          await document.fonts.ready;
          await Promise.all(Array.from(document.images, (img) => img.decode()));
        });
        await page.screenshot({
          fullPage: true,
          path: process.env.LINK_LANDING_CAPTURE + "/home-" + width + ".png",
        });
      }
    }
    slow = false;
    for (const invalid of [[year, year], []]) {
      tariffs = invalid;
      await page.reload();
      await expect(page.locator("#pricing")).toContainText(
        "تعرفه در دسترس نیست",
      );
      await expect(page.locator("#pricing")).not.toContainText("تومان");
    }
    tariffs = [month, year];
    await page.getByText("تلاش دوباره").click();
    await expect(page.locator("#pricing dd")).toHaveCount(2);
    await context.setOffline(true);
    await page.reload();
    await expect(page.getByText(/اتصال اینترنت قطع است/)).toBeVisible();
    await context.setOffline(false);
    await page.getByText("تلاش دوباره").click();
    await expect(page.locator("h1")).toContainText("لینک نوبت‌دهی");
  } finally {
    server.close();
  }
});
