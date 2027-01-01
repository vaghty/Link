"use client";
import {
  createContext,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from "react";
import { createStore, useStore } from "zustand";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type { Dto } from "./api";
type Draft = {
  studio: Dto["PublicPage"];
  service: Dto["Service"];
  slot?: Dto["Slot"];
};
type Session = {
  draft?: Draft;
  actor?: Dto["Actor"];
  setDraft: (draft?: Draft) => void;
  login: (actor: Dto["Actor"]) => void;
};
function makeStore() {
  return createStore<Session>()((set) => ({
    setDraft: (draft) => set({ draft }),
    login: (actor) =>
      set((old) => ({
        actor,
        draft:
          old.actor && old.actor.user !== actor.user ? undefined : old.draft,
      })),
  }));
}
const Context = createContext<ReturnType<typeof makeStore> | null>(null);
export function useFlow<T>(select: (s: Session) => T) {
  const store = useContext(Context);
  if (!store) throw new Error("Missing flow provider");
  return useStore(store, select);
}
export function broadcastReset() {
  // A new login requires fresh consent before this device can be attached again.
  try {
    window.localStorage.removeItem("vaghty-device");
  } catch {
    /* Storage may be disabled. */
  }
  window.dispatchEvent(new Event("account-changed"));
}
export function Providers({ children }: { children: ReactNode }) {
  const [client] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: { retry: false, refetchOnWindowFocus: false },
        },
      }),
  );
  const [store] = useState(makeStore);
  const [offline, setOffline] = useState(false);
  useEffect(() => {
    function network() {
      setOffline(!navigator.onLine);
    }
    network();
    addEventListener("offline", network);
    addEventListener("online", network);
    const channel =
      "BroadcastChannel" in window
        ? new BroadcastChannel("vaghty-account")
        : undefined;
    // Send through the listening channel so this tab keeps its pending login intent.
    function notifyOtherTabs() {
      channel?.postMessage("clear");
    }
    addEventListener("account-changed", notifyOtherTabs);
    if (channel)
      channel.onmessage = () => {
        client.clear();
        location.replace("/");
      };
    function restore(e: PageTransitionEvent) {
      if (e.persisted) location.reload();
    }
    addEventListener("pageshow", restore);
    if (process.env.NODE_ENV === "production" && "serviceWorker" in navigator)
      navigator.serviceWorker.register("/sw.js").catch(() => {});
    return () => {
      channel?.close();
      removeEventListener("account-changed", notifyOtherTabs);
      removeEventListener("online", network);
      removeEventListener("offline", network);
      removeEventListener("pageshow", restore);
    };
  }, [client]);
  return (
    <Context.Provider value={store}>
      <QueryClientProvider client={client}>
        {offline && (
          <p role="alert" className="error">
            اتصال اینترنت قطع است. پس از اتصال دوباره تلاش کن.
          </p>
        )}
        {children}
      </QueryClientProvider>
    </Context.Provider>
  );
}
