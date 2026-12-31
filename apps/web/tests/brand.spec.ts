import { expect, test } from "@playwright/test";
import { readFile } from "node:fs/promises";

test("01, 06 and admin use the shared logo and app icons", async ({
  page,
  request,
}) => {
  for (const name of ["logo.svg", "icon.png", "icon-192.png", "icon-512.png"]) {
    const response = await request.get("/" + name);
    expect(response.ok()).toBeTruthy();
    expect(await response.body()).toEqual(await readFile("public/" + name));
  }
  for (const url of ["/", "/verify", "/admin/businesses"]) {
    await page.goto(url);
    const marks = page.getByRole("link", { name: "وقتی", exact: true });
    await expect(marks).toHaveCount(url === "/" ? 2 : 1);
    for (const mark of await marks.all()) {
      await expect(mark).toHaveAttribute("href", "/");
      expect(
        await mark.evaluate(
          (el) => getComputedStyle(el, "::before").backgroundImage,
        ),
      ).toContain("/logo.svg");
    }
    await expect(page.locator('link[rel="icon"]')).toHaveAttribute(
      "href",
      "/icon.png",
    );
    await expect(page.locator('link[rel="apple-touch-icon"]')).toHaveAttribute(
      "href",
      "/icon-192.png",
    );
  }
});
