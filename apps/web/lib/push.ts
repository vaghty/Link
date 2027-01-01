import { api, intent, unwrap } from "./api";

export type PushConfig = {
  apiKey: string;
  appId: string;
  projectId: string;
  messagingSenderId: string;
  vapidKey: string;
};

// Keep only the opaque local device ID. The SDK manages token refresh and its own storage.
const key = "vaghty-device";
export function registeredDevice() {
  try {
    const id = localStorage.getItem(key);
    return id && /^[a-f0-9]{8}-(?:[a-f0-9]{4}-){3}[a-f0-9]{12}$/.test(id)
      ? id
      : null;
  } catch {
    return null;
  }
}
async function messaging(config: PushConfig) {
  const [firebase, sdk] = await Promise.all([
    import("firebase/app"),
    import("firebase/messaging"),
  ]);
  if (!(await sdk.isSupported())) throw new Error("unsupported");
  const { vapidKey, ...options } = config;
  const app =
    firebase.getApps().find((a) => a.name === "link") ??
    firebase.initializeApp(options, "link");
  return { sdk, client: sdk.getMessaging(app), vapidKey };
}

export async function enablePush(config: PushConfig) {
  if (Notification.permission !== "granted") throw new Error("permission required");
  // Pin this attempt to the current login before any asynchronous SDK work.
  // Logout clears the ID and must invalidate a pending registration.
  const device = registeredDevice() ?? crypto.randomUUID();
  localStorage.setItem(key, device);
  const registration = await navigator.serviceWorker.getRegistration("/");
  if (!registration?.active) throw new Error("worker unavailable");
  const { sdk, client, vapidKey } = await messaging(config);
  const token = await sdk.getToken(client, {
    vapidKey,
    serviceWorkerRegistration: registration,
  });
  if (!token || registeredDevice() !== device || Notification.permission !== "granted")
    throw new Error("registration interrupted");
  unwrap(
    await api.PUT("/devices/{device}", {
      params: { path: { device }, header: intent() },
      body: { token },
    }),
  );
}
export async function disablePush(config: PushConfig) {
  const device = registeredDevice();
  if (!device) return;
  unwrap(
    await api.DELETE("/devices/{device}", {
      params: { path: { device }, header: intent() },
    }),
  );
  if (registeredDevice() !== device) return;
  localStorage.removeItem(key);
  // Revoking on the server takes precedence even when the browser is disconnected from FCM.
  try {
    const { sdk, client } = await messaging(config);
    if (!registeredDevice()) await sdk.deleteToken(client);
  } catch {
    /* No active destination remains for this session. */
  }
}
