// Cache only immutable Next assets. A navigation failure never replays an action.
const cacheName = "vaghty-shell-v1";
self.addEventListener("activate", (event) =>
  event.waitUntil(
    (async () => {
      for (const name of await caches.keys())
        if (name.startsWith("vaghty-shell-") && name !== cacheName)
          await caches.delete(name);
      await self.clients.claim();
    })(),
  ),
);
self.addEventListener("fetch", (event) => {
  const request = event.request,
    url = new URL(request.url);
  if (
    request.method !== "GET" ||
    url.origin !== self.location.origin ||
    url.pathname.startsWith("/v1/")
  )
    return;
  if (request.mode === "navigate") {
    event.respondWith(
      fetch(request).catch(
        () =>
          new Response(
            '<!doctype html><html lang="fa" dir="rtl"><meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>وقتی</title><body style="font:18px/2 Tahoma,sans-serif;padding:2rem"><h1>وقتی</h1><p>اتصال اینترنت قطع است. پس از اتصال، وضعیت نوبت یا سفارش را بررسی کن.</p><a href="">تلاش دوباره</a></body></html>',
            {
              headers: {
                "Content-Type": "text/html;charset=utf-8",
                "Cache-Control": "no-store",
              },
              status: 503,
            },
          ),
      ),
    );
    return;
  }
  if (
    /^\/_next\/static\/(chunks|media|css)\/[^?]*[.-]?[a-f0-9]{8,}[^?]*\.(woff2|css|js)$/.test(
      url.pathname,
    )
  ) {
    event.respondWith(
      (async () => {
        const cache = await caches.open(cacheName),
          hit = await cache.match(request);
        if (hit) return hit;
        const response = await fetch(request);
        if (
          response.ok &&
          response.headers.get("Cache-Control")?.includes("immutable")
        )
          await cache.put(request, response.clone());
        return response;
      })(),
    );
  }
});

// Accept data-only FCM messages. The inbox rechecks the current session before
// disclosing anything. A delayed message must not identify the previous user.
const internalTarget =
  /^\/(me|notifications|appointments\/\d+|proposals\/\d+|owner\/requests\/\d+|owner\/orders\/[a-f0-9]{8}-(?:[a-f0-9]{4}-){3}[a-f0-9]{12})$/;
self.addEventListener("push", (event) => {
  let data;
  try {
    data = event.data?.json()?.data;
  } catch {
    return;
  }
  if (typeof data?.event !== "string" || !/^[a-f0-9]{8}-(?:[a-f0-9]{4}-){3}[a-f0-9]{12}$/.test(data.event))
    return;
  const path =
    typeof data.path === "string" && internalTarget.test(data.path)
      ? data.path
      : "/notifications";
  event.waitUntil(
    self.registration.showNotification("وقتی", {
      body: "اعلان تازه داری. برای مشاهده وارد حساب خودت شو.",
      dir: "rtl",
      lang: "fa",
      tag: data.event,
      data: { path },
      icon: "/icon-192.png",
    }),
  );
});
self.addEventListener("notificationclick", (event) => {
  event.notification.close();
  const path = event.notification.data?.path;
  event.waitUntil(
    self.clients.openWindow(
      typeof path === "string" && internalTarget.test(path)
        ? path
        : "/notifications",
    ),
  );
});
