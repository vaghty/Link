import { test, expect, type Page } from "@playwright/test";
import { mkdir } from "node:fs/promises";
import path from "node:path";
test.use({ viewport: { width: 390, height: 844 } });
test.beforeEach(async ({ page }) => {
  page.setDefaultTimeout(20000);
  await page.clock.setFixedTime(new Date("2027-01-03T08:00:00Z"));
});
async function evidence(page: Page, id: string) {
  await page.evaluate(async () => {
    await document.fonts.ready;
    await Promise.all(
      [...document.images]
        .filter(
          (i) =>
            i.loading !== "lazy" || i.getBoundingClientRect().top < innerHeight,
        )
        .map((i) => i.decode().catch(() => {})),
    );
  });
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBeTruthy();
  if (process.env.CAPTURE_WEB) {
    const dir = path.resolve("../../docs/execution/design", id);
    await mkdir(dir, { recursive: true });
    await page.screenshot({
      path: path.join(dir, "browser-" + page.viewportSize()?.width + ".png"),
      fullPage: true,
      animations: "disabled",
      caret: "initial",
    });
  }
}
async function login(page: Page, mobile = "۰۹۰۰۰۰۰۰۰۰۲") {
  await page.getByLabel("شماره همراه").fill(mobile);
  await page.getByRole("button", { name: "ارسال کد", exact: true }).click();
  await page.getByLabel(/کد پنج/).waitFor();
  await evidence(page, "06");
  await page.getByLabel(/کد پنج/).fill("۱۲۳۴۵");
  await page.getByRole("button", { name: "تأیید کد", exact: true }).click();
}
test("T04 T06 T17 T18 explicit booking, network retry and T10 cancellation", async ({
  page,
  context,
}) => {
  test.setTimeout(180000);
  const keys: string[] = [];
  page.on("request", (r) => {
    if (r.method() === "POST" && r.url().endsWith("/v1/bookings"))
      keys.push(r.headers()["idempotency-key"]);
  });
  await page.goto("/?studio=ava");
  await page.getByRole("link", { name: "گرفتن نوبت" }).click();
  await page
    .getByRole("radio", { name: /اصلاح مو/ })
    .first()
    .check();
  await evidence(page, "03");
  await page.getByRole("button", { name: "انتخاب زمان" }).click();
  await page.locator(".chips label").first().tap();
  await evidence(page, "05");
  await page.getByRole("button", { name: "ادامه", exact: true }).click();
  await login(page);
  await page.getByText("برای رزرو پرداختی ندارید").waitFor();
  await evidence(page, "07");
  expect(keys).toHaveLength(0);
  await expect(page.locator('input[autocomplete^="cc-"]')).toHaveCount(0);
  await context.setOffline(true);
  await page.getByRole("button", { name: "ثبت نوبت" }).click();
  await page.getByRole("button", { name: "پیگیری همین ثبت" }).waitFor();
  await context.setOffline(false);
  expect(keys).toHaveLength(1);
  await page.getByRole("button", { name: "پیگیری همین ثبت" }).click();
  await page.getByRole("heading", { name: "نوبتت ثبت شد" }).waitFor();
  expect(keys).toHaveLength(2);
  expect(keys[1]).toBe(keys[0]);
  await evidence(page, "08");
  await page.getByRole("button", { name: "لغو نوبت" }).click();
  const dialog = page.getByRole("dialog");
  await expect(dialog.getByRole("button", { name: "بازگشت" })).toBeFocused();
  await evidence(page, "30");
  await dialog.getByRole("button", { name: "لغو نوبت" }).click();
  await page.getByRole("heading", { name: "نوبت لغو شده" }).waitFor();
  await expect(page.getByRole("link", { name: "تغییر زمان" })).toHaveCount(0);
  await page.getByRole("link", { name: "نوبت‌های من" }).click();
  await page.getByRole("button", { name: "خروج از این دستگاه" }).waitFor();
  await evidence(page, "11");
  await page.getByRole("button", { name: "خروج از این دستگاه" }).click();
  await page.waitForURL("/");
  await page.goto("/me");
  await page.getByText("ورود با شماره همراه").waitFor();
});
test("T04 T14 request requires explicit submission and keeps private answers off URLs", async ({
  page,
}) => {
  test.setTimeout(90000);
  await page.goto("/request?studio=ava");
  const field = page.getByLabel(/شرح طرح/);
  await field.waitFor();
  await evidence(page, "09");
  await field.fill("آزمون فرم");
  await page.getByRole("button", { name: "مرور پاسخ‌ها" }).click();
  await login(page, "۰۹۰۰۰۰۰۰۰۰۳");
  await page.getByRole("button", { name: "ارسال درخواست" }).waitFor();
  expect(decodeURIComponent(page.url())).not.toContain("آزمون");
  await page.getByRole("button", { name: "ارسال درخواست" }).click();
  await page.getByRole("heading", { name: "در انتظار بررسی" }).waitFor();
  expect(await page.evaluate(() => JSON.stringify(localStorage))).not.toContain(
    "آزمون",
  );
});
test("T26 keyboard, touch and narrow RTL at fixed time", async ({ page }) => {
  test.setTimeout(180000);
  for (const [id, url, title] of [
    ["01", "/", "لینک نوبت‌دهی"],
    ["02", "/?studio=ava", "استودیو آوا"],
    ["04", "/location?studio=ava", "نشانی"],
    ["31", "/reviews?studio=ava", "نظرات"],
    ["00", "/components", "اجزای رابط"],
  ]) {
    await page.goto(url);
    await page
      .getByRole("heading", { name: new RegExp(title) })
      .first()
      .waitFor();
    await expect(page.locator("html")).toHaveAttribute("dir", "rtl");
    for (const width of [320, 360, 390, 430, 1440]) {
      await page.setViewportSize({ width, height: 844 });
      if (width === 390) await evidence(page, id);
      else
        expect(
          await page.evaluate(
            () => document.documentElement.scrollWidth <= innerWidth,
          ),
        ).toBeTruthy();
    }
    await page.evaluate(
      () => (document.documentElement.style.fontSize = "200%"),
    );
    await page.setViewportSize({ width: 320, height: 844 });
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    ).toBeTruthy();
  }
  await page.getByRole("button", { name: "انتخاب خدمت" }).focus();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("dialog")).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("button", { name: "انتخاب خدمت" })).toBeFocused();
});
test("T09 T13 appointment move preview, proposal and denied browser permission", async ({
  page,
  context,
}) => {
  test.setTimeout(120000);
  await page.goto("/verify");
  await login(page, "۰۹۰۰۰۰۰۰۰۰۲");
  await page.getByRole("button", { name: "خروج از این دستگاه" }).waitFor();
  await page.locator('a[href="/appointments/1"]').click();
  await page.getByRole("link", { name: "تغییر زمان" }).click();
  await page.locator(".chips label").first().tap();
  await page.getByRole("button", { name: "ادامه", exact: true }).click();
  await page.getByText("تا پذیرش، وقت قبلی برقرار است.").waitFor();
  await evidence(page, "29");
  await page.goto("/proposals/1");
  await page.getByRole("button", { name: "رد پیشنهاد" }).waitFor();
  await evidence(page, "10");
  await context.grantPermissions([]);
  await page.goto("/notifications");
  await page.getByRole("button", { name: "بررسی مجوز اعلان" }).click();
  await expect(page.getByRole("status")).toContainText("اعلان مرورگر");
  await evidence(page, "12");
});
