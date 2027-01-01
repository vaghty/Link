"use client";

import { useEffect, useState } from "react";

// Type augmentation for beforeinstallprompt event
interface BeforeInstallPromptEvent extends Event {
  prompt: () => Promise<void>;
  userChoice: Promise<{ outcome: "accepted" | "dismissed" }>;
}

declare global {
  interface WindowEventMap {
    beforeinstallprompt: BeforeInstallPromptEvent;
  }
}

export function PWAInstallPrompt() {
  const [deferredPrompt, setDeferredPrompt] = useState<BeforeInstallPromptEvent | null>(null);
  const [showPrompt, setShowPrompt] = useState(false);

  useEffect(() => {
    const handler = (e: Event) => {
      const promptEvent = e as BeforeInstallPromptEvent;
      promptEvent.preventDefault();
      setDeferredPrompt(promptEvent);
      setShowPrompt(true);
    };
    window.addEventListener("beforeinstallprompt", handler);
    return () => window.removeEventListener("beforeinstallprompt", handler);
  }, []);

  const handleInstall = async () => {
    if (!deferredPrompt) return;
    await deferredPrompt.prompt();
    const { outcome } = await deferredPrompt.userChoice;
    if (outcome === "accepted") {
      console.log("PWA installed");
    }
    setDeferredPrompt(null);
    setShowPrompt(false);
  };

  if (!showPrompt || !deferredPrompt) return null;

  return (
    <div className="fixed bottom-4 left-4 right-4 md:left-auto md:right-4 md:w-80 z-50">
      <div className="bg-white rounded-xl shadow-xl p-4 border border-slate-200 animate-slide-up">
        <div className="flex items-start gap-3">
          <div className="p-2 bg-blue-100 rounded-lg text-blue-600">
            <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 18h.01M8 21h8a2 2 0 002-2V5a2 2 0 00-2-2H8a2 2 0 00-2 2v14a2 2 0 002 2z" />
            </svg>
          </div>
          <div className="flex-1">
            <p className="font-medium text-slate-900">نصب وگاتی لینک</p>
            <p className="text-sm text-slate-500">برای دسترسی سریع‌تر، به صورت برنامه نصب کنید</p>
          </div>
          <button
            onClick={() => setShowPrompt(false)}
            className="text-slate-400 hover:text-slate-600"
            aria-label="بستن"
          >
            <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>
        <div className="mt-4 flex gap-2">
          <button
            onClick={handleInstall}
            className="flex-1 btn-primary py-2"
          >
            نصب
          </button>
          <button
            onClick={() => setShowPrompt(false)}
            className="flex-1 btn-outline py-2"
          >
            بعداً
          </button>
        </div>
      </div>
    </div>
  );
}

export function PushSubscriptionManager() {
  const permission = typeof Notification !== "undefined" ? Notification.permission : "default";
  const [subscribed, setSubscribed] = useState(false);

  // Check subscription on mount using a separate effect
  useEffect(() => {
    let mounted = true;
    
    async function checkSub() {
      if (!("serviceWorker" in navigator) || !("PushManager" in window)) return;
      
      const reg = await navigator.serviceWorker.ready;
      const sub = await reg.pushManager.getSubscription();
      
      if (mounted) {
        setSubscribed(!!sub);
      }
    }
    
    checkSub();
    
    return () => { mounted = false; };
  }, []);

  const subscribe = async () => {
    if (!("serviceWorker" in navigator) || !("PushManager" in window)) return;

    const reg = await navigator.serviceWorker.ready;
    const vapidKey = process.env.NEXT_PUBLIC_VAPID_KEY;
    
    if (!vapidKey) {
      console.warn("VAPID key not configured");
      return;
    }

    try {
      const sub = await reg.pushManager.subscribe({
        userVisibleOnly: true,
        applicationServerKey: urlBase64ToUint8Array(vapidKey),
      });

      await fetch("/api/push/subscribe", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(sub),
      });

      setSubscribed(true);
    } catch (err) {
      console.error("Push subscription failed:", err);
    }
  };

  const unsubscribe = async () => {
    const reg = await navigator.serviceWorker.ready;
    const sub = await reg.pushManager.getSubscription();
    if (sub) {
      await sub.unsubscribe();
      await fetch("/api/push/unsubscribe", { method: "POST" });
      setSubscribed(false);
    }
  };

  if (permission === "denied") return null;

  return (
    <div className="p-4 bg-slate-50 rounded-lg border border-slate-200">
      <h3 className="font-medium text-slate-900 mb-2">اعلان‌های فشاری</h3>
      <p className="text-sm text-slate-500 mb-4">
        اعلان‌های نوبت‌ها، یادآوری‌ها و پیام‌های مهم را دریافت کنید.
      </p>
      <button
        onClick={subscribed ? unsubscribe : subscribe}
        disabled={permission === "default"}
        className={subscribed ? "btn-outline" : "btn-primary"}
      >
        {subscribed ? "لغو اشتراک" : permission === "default" ? "اجازه بدهید" : "اشتراک"}
      </button>
    </div>
  );
}

function urlBase64ToUint8Array(base64String: string) {
  const padding = "=".repeat((4 - (base64String.length % 4)) % 4);
  const base64 = (base64String + padding).replace(/-/g, "+").replace(/_/g, "/");
  const rawData = window.atob(base64);
  const outputArray = new Uint8Array(rawData.length);
  for (let i = 0; i < rawData.length; ++i) {
    outputArray[i] = rawData.charCodeAt(i);
  }
  return outputArray;
}
