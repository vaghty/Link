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
