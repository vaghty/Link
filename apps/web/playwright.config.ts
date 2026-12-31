import { defineConfig } from "@playwright/test";
export default defineConfig({
  testDir: "./tests",
  testMatch: "**/*.spec.ts",
  workers: 1,
  retries: 0,
  timeout: 45000,
  use: {
    baseURL: `http://localhost:${process.env.LINK_E2E_PORT ?? "3000"}`,
    locale: "fa-IR",
    timezoneId: "Asia/Tehran",
    hasTouch: true,
    reducedMotion: "reduce",
    launchOptions: { executablePath: process.env.CHROMIUM_PATH },
  },
});
