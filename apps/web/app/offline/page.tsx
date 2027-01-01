"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { Frame } from "@/components/frame";
import { WifiOff, RefreshCw } from "lucide-react";

export default function Offline() {
  const [online, setOnline] = useState(typeof navigator !== "undefined" && navigator.onLine);

  useEffect(() => {
    const handleOnline = () => setOnline(true);
    const handleOffline = () => setOnline(false);
    
    window.addEventListener("online", handleOnline);
    window.addEventListener("offline", handleOffline);
    
    return () => {
      window.removeEventListener("online", handleOnline);
      window.removeEventListener("offline", handleOffline);
    };
  }, []);

  const retry = () => {
    if (navigator.onLine) {
      window.location.reload();
    }
  };

  return (
    <Frame title="آفلاین" back="/">
      <div className="min-h-[60vh] flex flex-col items-center justify-center gap-6 p-6 text-center">
        <WifiOff className="mx-auto text-slate-300" size={80} />
        <h1 className="text-2xl font-bold text-slate-900">شما آفلاین هستید</h1>
        <p className="text-slate-500 max-w-md">
          اتصال اینترنت برقرار نیست. لطفاً اتصال خود را بررسی کنید و دوباره تلاش کنید.
        </p>

        <div className="flex gap-4">
          <button
            onClick={retry}
            disabled={!online}
            className="btn-primary px-6 py-3"
          >
            <RefreshCw className="mr-2" size={18} />
            {online ? "تلاش مجدد" : "منتظر اتصال..."}
          </button>
          <Link href="/" className="btn-outline px-6 py-3">
            بازگشت به خانه
          </Link>
        </div>

        <p className="text-sm text-slate-400">
          برخی از قابلیت‌ها (مشاهده نوبت‌های قبلی، پیش‌نویس‌ها) در حالت آفلاین در دسترس هستند.
        </p>
      </div>
    </Frame>
  );
}
