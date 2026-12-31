import { expect, test, type Page } from "@playwright/test";
import { randomUUID } from "node:crypto";
import path from "node:path";

test.use({ viewport: { width: 390, height: 844 } });

async function evidence(page: Page, id: string) {
  await page.evaluate(() => document.fonts.ready);
  await expect(page.locator("html")).toHaveAttribute("dir", "rtl");
  for (const width of [320, 360, 430, 1440, 390]) {
    await page.setViewportSize({ width, height: 844 });
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth),
      "horizontal overflow " + id + " at " + width,
    ).toBeLessThanOrEqual(width);
  }
  if (!process.env.CAPTURE_WEB) return;
  await page.evaluate(() => window.scrollTo(0, 0));
  await page.screenshot({
    path: path.resolve("../../docs/execution/design", id, "browser-390.png"),
    fullPage: true,
    animations: "disabled",
    // Even the synthetic answers are hidden in stored evidence.
    mask: [page.locator("dl dd")],
    maskColor: "#e2e8f0",
    style: "nextjs-portal{display:none!important}",
  });
}

test("T03 T07 T08 T14 T26 owner agenda, proposal recovery and editors", async ({
  page,
}) => {
  test.setTimeout(180000);
  page.setDefaultTimeout(20000);
  await page.clock.setFixedTime(new Date("2027-01-03T08:00:00Z"));
  const response = await page.request.post("/v1/otp", {
    headers: { "Idempotency-Key": randomUUID() },
    data: { mobile: "09000000001" },
  });
  expect(response.ok(), "owner OTP " + response.status()).toBeTruthy();
  const { challenge } = await response.json();
  const login = await page.request.post("/v1/verify", {
    headers: { "Idempotency-Key": randomUUID() },
    data: { challenge, code: "12345" },
  });
  expect(login.ok(), "owner login " + login.status()).toBeTruthy();
  const button = (name: string) =>
    page.getByRole("button", { name, exact: true });
  await page.goto("/owner?bid=1");
  await page.getByText("نوبت بعدی").waitFor();
  await page.getByRole("link", { name: "اشتراک فعال" }).waitFor();
  await evidence(page, "17");
  await page.getByRole("link", { name: "برنامه امروز" }).click();
  await page
    .getByRole("link", { name: /اصلاح مو/ })
    .first()
    .waitFor();
  await button("انتخاب روز").click();
  await evidence(page, "18");
  await button("روز بعد").click();
  await page.getByText("برای این روز نوبتی ثبت نشده است.").waitFor();
  await page.getByRole("link", { name: "درخواست‌ها", exact: true }).click();
  await button("همه").tap();
  const row = page.getByText("درخواست ۱", { exact: true }).locator("../..");
  await row.waitFor();
  await expect(page.locator("img,dd")).toHaveCount(0);
  await evidence(page, "19");
  await row.getByRole("link").tap();
  await page.getByLabel("شرح کار").fill("طراحی و اجرای طرح خطی");
  await page.getByLabel("مبلغ نهایی به تومان").fill("۱٬۵۰۰٬۰۰۰");
  await page.getByLabel("مدت به دقیقه").fill("۴۵");
  let attempts = 0;
  await page.route("**/requests/1/quotes", async (route) => {
    attempts++;
    expect(route.request().postDataJSON()).toMatchObject({
      minutes: 45,
      rial: 15000000,
    });
    await route.fulfill({
      status: 409,
      json: { code: "SLOT_TAKEN", message: "تداخل" },
    });
  });
  await button("انتخاب زمان و پیش‌نمایش").tap();
  await page.locator(".chips label").first().tap();
  await button("ادامه").click();
  await button("ارسال پیشنهاد").waitFor();
  expect(attempts).toBe(0);
  await evidence(page, "20");
  await button("ارسال پیشنهاد").click();
  await page.getByText(/این ساعت پر شد/).waitFor();
  expect(attempts).toBe(1);
  await button("ویرایش مشخصات").tap();
  await expect(page.getByLabel("مبلغ نهایی به تومان")).toHaveValue("1500000");
  await expect(page.getByLabel("شرح کار")).toHaveValue("طراحی و اجرای طرح خطی");

  await page.goto("/owner/form?bid=1");
  await button("افزودن سؤال").click();
  await expect(button("ذخیره فرم")).toBeDisabled();
  const q = page.getByLabel("متن سؤال", { exact: true });
  await q.last().fill("اندازه طرح را انتخاب کن");
  await page.getByLabel("نوع پاسخ").last().selectOption("choice");
  await expect(button("ذخیره فرم")).toBeDisabled();
  await page.getByLabel("هر گزینه روی یک خط").fill("کوچک\nبزرگ");
  await expect(button("ذخیره فرم")).toBeEnabled();
  await button("انتقال به بالا").last().focus();
  await page.keyboard.press("Enter");
  await expect(q.first()).toHaveValue("اندازه طرح را انتخاب کن");
  await evidence(page, "22");
  await button("پیش‌نمایش").click();
  await expect(page.getByRole("dialog")).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(button("پیش‌نمایش")).toBeFocused();

  await page.goto("/owner/hours?bid=1");
  await button("افزودن بازه شنبه").waitFor();
  await evidence(page, "23");
  await button("افزودن بازه شنبه").tap();
  await page.getByText(/هم‌پوشانی دارند/).waitFor();
  await expect(button("ذخیره ساعت کاری")).toBeDisabled();
  await button("حذف بازه ۲ شنبه").tap();
  await page.locator("input[type=time]").first().fill("18:00");
  await page.getByText(/پایان هر بازه/).waitFor();
  await expect(button("ذخیره ساعت کاری")).toBeDisabled();
  await page.locator("input[type=time]").first().fill("09:00");
  await expect(button("ذخیره ساعت کاری")).toBeEnabled();
  const remove = button("حذف استثنا");
  const count = await remove.count();
  await button("افزودن استثنا").click();
  await expect(remove).toHaveCount(count + 1);
});
