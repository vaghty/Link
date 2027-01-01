import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { runInNewContext } from "node:vm";

test("push keeps private data off the lock screen and never opens external URLs", async () => {
  const handlers = {};
  let shown, opened;
  const self = {
    addEventListener: (name, handler) => (handlers[name] = handler),
    registration: {
      showNotification: async (title, options) => {
        shown = { title, ...options };
      },
    },
    clients: {
      openWindow: async (path) => {
        opened = path;
      },
    },
  };
  runInNewContext(
    readFileSync(new URL("../public/sw.js", import.meta.url), "utf8"),
    { self },
  );
  for (const path of [
    "https://example.invalid",
    "//other",
    "/notifications?answer=x",
    "/appointments/42",
  ]) {
    let pending;
    const waitUntil = (p) => (pending = p);
    handlers.push({
      data: {
        json: () => ({
          data: {
            path,
            event: "00000000-0000-4000-8000-000000000004",
            title: "private answer",
          },
        }),
      },
      waitUntil,
    });
    await pending;
    assert(!JSON.stringify(shown).includes("private answer"));
    handlers.notificationclick({
      notification: { ...shown, close() {} },
      waitUntil,
    });
    await pending;
    assert.equal(opened, path === "/appointments/42" ? path : "/notifications");
  }
});
