import { expect, test, type Page } from "@playwright/test";
import path from "node:path";

test.beforeEach(async ({ page }) => {
  test.setTimeout(240000);
  page.setDefaultTimeout(30000);
  await page.clock.setFixedTime(new Date("2027-01-03T08:00:00Z"));
  await page.setViewportSize({ width: 390, height: 844 });
});
async function login(page: Page, role: "admin" | "reader" | "ordinary") {
  const mobile = {
    admin: "09000000004",
    reader: "09000000005",
    ordinary: "09000000941",
  }[role];
  await page.goto("/verify?next=admin");
  await page.getByLabel("شماره همراه").fill(mobile);
  await page.getByRole("button", { name: "ارسال کد", exact: true }).click();
  await page.getByLabel(/کد پنج/).fill("۱۲۳۴۵");
  await page.getByRole("button", { name: "تأیید کد" }).click();
  await page.waitForURL("**/admin/businesses");
}

async function fits(page: Page) {
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBeTruthy();
  const dialog = page.getByRole("dialog");
  if (await dialog.isVisible())
    expect(
      await dialog.evaluate((el) => el.scrollWidth <= el.clientWidth),
    ).toBeTruthy();
}
async function inspect(page: Page, id: string, drawer = false) {
  await page.evaluate(() => document.fonts.ready);
  await expect(page.locator("html")).toHaveAttribute("dir", "rtl");
  for (const width of [320, 360, 390, 430, 1440]) {
    await page.setViewportSize({ width, height: width === 1440 ? 960 : 844 });
    await fits(page);
    if (process.env.CAPTURE_WEB && [390, 1440].includes(width)) {
      const name = (drawer ? "detail-" : "browser-") + width + ".png";
      await page.screenshot({
        path: path.resolve("../../docs/execution/design", id, name),
        fullPage: !drawer,
        animations: "disabled",
      });
    }
  }
  await page.setViewportSize({ width: 320, height: 844 });
  await page.evaluate(() => (document.documentElement.style.fontSize = "200%"));
  await fits(page);
  await page.evaluate(() => (document.documentElement.style.fontSize = ""));
  await page.setViewportSize({ width: 390, height: 844 });
}
const button = (page: Page, name: string) =>
  page.getByRole("button", { name, exact: true }).first();
test("25–28 RTL admin tables, drawers, history, rule dry run and T11 price conflict", async ({
  page,
}) => {
  await login(page, "admin");
  const dialog = page.getByRole("dialog");
  const close = () => page.keyboard.press("Escape");
  const business = button(page, "بررسی صفحه");
  await business.waitFor();
  await inspect(page, "25");
  await page.getByLabel("نام یا زیردامنه").fill("ava");
  await button(page, "جست‌وجو").click();
  await page.waitForURL((url)=>url.searchParams.get("q")==="ava");
  await expect(page.getByText("استودیو آوا")).toBeVisible();
  await business.focus();
  await page.keyboard.press("Enter");
  await expect(dialog.getByText("نوبت قطعی آینده")).toBeVisible();
  await dialog.getByText("تعلیق صفحه").click();
  await expect(dialog.getByText(/نوبت‌های قطعی قبلی/)).toBeVisible();
  await inspect(page, "25", true);
  await close();
  await expect(business).toBeFocused();
  await expect(page).toHaveURL(/q=ava/);
  await page.goto("/admin/services");
  await button(page, "بررسی خدمت").waitFor();
  await page.getByText("استودیو آوا").first().waitFor();
  await inspect(page, "26");
  await button(page, "بررسی خدمت").click();
  await expect(dialog.getByLabel("قیمت (تومان)")).toBeVisible();
  await dialog.getByText("ساختار فرم اختصاصی").click();
  await expect(dialog.getByText(/شرح طرح/)).toBeVisible();
  await expect(dialog.getByText("خط ظریف")).toHaveCount(0);
  await inspect(page, "26", true);
  await close();
  await page.goto("/admin/billing");
  await expect(page.getByRole("button", { name: "ویرایش قیمت" })).toHaveCount(
    2,
    { timeout: 30000 },
  );
  await inspect(page, "27");
  await button(page, "ویرایش قیمت").click();
  const price = dialog.getByLabel("قیمت جدید (تومان)");
  await price.fill("۱٬۰۰۰٬۰۰۰");
  await dialog.getByLabel("دلیل تغییر").fill("اصلاح آزمایشی");
  await inspect(page, "27", true);
  // Reproduce concurrent operator revision while keeping shared seed prices intact.
  await page.route("**/v1/admin/prices/month", async (route) => {
    expect(route.request().postDataJSON().rial).toBe(10000000);
    expect(route.request().headers()["if-match"]).toMatch(/^"\d+"$/);
    await page.route("**/v1/tariffs", async (req) => {
      const original = await req.fetch();
      const prices = await original.json();
      prices[0].version++;
      prices[0].rial = 9800000;
      await req.fulfill({ json: prices });
    });
    await route.fulfill({
      status: 412,
      json: { code: "VERSION_CHANGED", message: "نسخه تازه", traceId: "test" },
    });
  });
  await button(page, "تأیید قیمت جدید").click();
  await expect(dialog.getByRole("alert")).toContainText("اطلاعات تغییر");
  await expect(dialog.getByText(/قیمت فعلی/)).toContainText("۹۸۰٬۰۰۰");
  await expect(price).toHaveValue("۱٬۰۰۰٬۰۰۰");
  await expect(button(page, "تأیید قیمت جدید")).toBeDisabled();
  await close();
  await button(page, "بررسی سفارش").click();
  await expect(dialog.getByText(/فعال‌سازی دستی|اعلام موفقیت/)).toHaveCount(0);
  await close();
  await page.goto("/admin/moderation");
  await button(page, "افزودن قانون").waitFor();
  await page.getByText("نظرات گزارش‌شده").waitFor();
  await inspect(page, "28");
  await button(page, "افزودن قانون").click();
  await dialog.getByLabel("عبارت").fill("کار");
  await dialog.getByLabel("نمونه آزمایش").fill("کارگاه");
  await expect(button(page, "ذخیره قانون")).toBeDisabled();
  await button(page, "آزمایش قانون").click();
  await expect(dialog.getByText("نمونه مطابقت ندارد.")).toBeVisible();
  await dialog.getByLabel("توالی").check();
  await expect(button(page, "ذخیره قانون")).toBeDisabled();
  await button(page, "آزمایش قانون").click();
  await expect(dialog.getByText("نمونه مطابقت دارد.")).toBeVisible();
  await inspect(page, "28", true);
  await close();
  await button(page, "بررسی قانون").click();
  await dialog.getByText("تاریخچه تغییرات").click();
  await expect(dialog.getByText(/تغییری ثبت نشده|کاربر/).first()).toBeVisible();
});

test("T11 read-only user denied edits and moderation", async ({ page }) => {
  await login(page, "reader");
  await button(page, "بررسی صفحه").click();
  await expect(page.getByText("تعلیق صفحه")).toHaveCount(0);
  await expect(page.getByText("اصلاح مشخصات صفحه")).toHaveCount(0);
  await page.goto("/admin/services");
  await button(page, "بررسی خدمت").click();
  await expect(button(page, "ذخیره اصلاحات")).toHaveCount(0);
  await page.goto("/admin/billing");
  await button(page, "بررسی سفارش").click();
  await expect(button(page, "ویرایش قیمت")).toHaveCount(0);
  await expect(button(page, "استعلام وضعیت")).toHaveCount(0);
  await page.goto("/admin/moderation");
  await expect(page.getByText("به این بخش دسترسی نداری.")).toBeVisible();
  await expect(button(page, "افزودن قانون")).toHaveCount(0);
});

test("ordinary user sees no admin data", async ({ page }) => {
  await login(page, "ordinary");
  for (const path of ["businesses", "services", "billing", "moderation"]) {
    await page.goto("/admin/" + path);
    await expect(page.getByText("به این بخش دسترسی نداری.")).toBeVisible();
    await expect(page.locator("table")).toHaveCount(0);
  }
});
