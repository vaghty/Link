import { test, expect, type Page } from "@playwright/test";
import { randomUUID } from "node:crypto";
import { resolve } from "node:path";

async function capture(page: Page, id: number) {
  await page.evaluate(() => document.fonts.ready);
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
  if (process.env.CAPTURE_WEB)
    await page.screenshot({
      path: resolve(
        "../../docs/execution/design",
        String(id),
        "browser-" + page.viewportSize()?.width + ".png",
      ),
      animations: "disabled",
      fullPage: true,
    });
}
test.use({ viewport: { width: 390, height: 844 } });
test("T01 T02 T07 T11 T19 owner-only pages, draft and payment check", async ({
  page,
}) => {
  test.setTimeout(150000);
  await page.clock.setFixedTime(new Date("2027-01-03T08:00:00Z"));
  const post = (path: string, data: object) =>
    page.request.post("/v1/" + path, {
      data,
      headers: { "Idempotency-Key": randomUUID() },
    });
  const otp = await post("otp", { mobile: "09000000001" });
  expect(otp.status()).toBe(200);
  const login = await post("verify", {
    challenge: (await otp.json()).challenge,
    code: "12345",
  });
  expect(login.status()).toBe(200);
  await page.goto("/onboarding");
  await page.getByLabel("نام کسب‌وکار").fill("سالن زیبایی و آرایش تخصصی آوا");
  await page.getByLabel("زیردامنه").fill("ava");
  await page.getByLabel("صنف").selectOption("salon");
  await capture(page, 13);
  await page.getByRole("button", { name: "ادامه" }).click();
  await expect(page.locator("form").getByRole("alert")).toContainText("قبلاً");
  await expect(page.getByLabel("نام کسب‌وکار")).toHaveValue(
    "سالن زیبایی و آرایش تخصصی آوا",
  );
  const slug = "owner-" + randomUUID().slice(0, 12);
  await page.getByLabel("زیردامنه").fill(slug);
  await page.getByRole("button", { name: "ادامه" }).click();
  await expect(page.getByText("پیش‌نویس خصوصی")).toBeVisible();
  expect((await page.request.get("/v1/pages/" + slug)).status()).toBe(404);
  await page.getByRole("link", { name: "افزودن خدمت" }).click();
  await page.getByLabel("نام خدمت").fill("اصلاح مو");
  await page.getByLabel("مدت به دقیقه").fill("۴۵");
  await page.getByLabel("قیمت به تومان").fill("۴۵۰۰۰۰");
  await capture(page, 21);
  await page.getByRole("button", { name: "ذخیره تغییرات" }).click();
  await expect(page.getByRole("link", { name: /اصلاح مو/ })).toBeVisible();
  for (const [id, path, label] of [
    [14, "page", "افزودن خدمت"],
    [15, "profile", "نشانی و موقعیت پس از انتشار عمومی می‌شوند."],
    [16, "posts/new", "کپشن"],
    [24, "subscription", "انتخاب دوره"],
    [32, "orders/00000000-0000-4000-8000-000000000002", "پیگیری وضعیت"],
  ] as const) {
    await page.goto("/owner/" + path + "?bid=1");
    await page.getByText(label, { exact: true }).first().waitFor();
    await capture(page, id);
    if (id === 32)
      await expect(
        page.getByRole("button", { name: /خرید اشتراک/ }),
      ).toHaveCount(0);
  }
});
