"use client";
import {
  enablePush,
  disablePush,
  registeredDevice,
  type PushConfig,
} from "@/lib/push";
import { useEffect, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { Frame } from "@/components/frame";
import { Recovery } from "@/components/recovery";
import { Button } from "@ui/button";
import { api, unwrap, message, type Dto } from "@/lib/api";
import { dateFa, timeFa } from "@/lib/format";
import { useCommand } from "@/lib/command";
const validTarget =
  /^\/(me|notifications|appointments\/\d+|proposals\/\d+|owner\/requests\/\d+|owner\/orders\/[a-f0-9]{8}-(?:[a-f0-9]{4}-){3}[a-f0-9]{12})$/;
export default function Inbox({ config }: { config?: PushConfig }) {
  const [busy, setBusy] = useState(false);
  const [device, setDevice] = useState(false);
  useEffect(() => {
    function refreshDevice() {
      setDevice(!!config && !!registeredDevice());
    }
    refreshDevice();
    window.addEventListener("storage", refreshDevice);
    window.addEventListener("account-changed", refreshDevice);
    return () => {
      window.removeEventListener("storage", refreshDevice);
      window.removeEventListener("account-changed", refreshDevice);
    };
  }, [config]);
  const router = useRouter();
  const [permission, set] = useState("");
  const q = useQuery({
    queryKey: ["notifications"],
    queryFn: async () => unwrap(await api.GET("/notifications")),
    gcTime: 0,
  });
  const visit = useCommand(
    async (n: Dto["Notification"], header) => {
      if (!n.seen)
        unwrap(
          await api.POST("/notifications/{event}/seen", {
            params: { path: { event: n.event }, header },
          }),
        );
      return n.target;
    },
    (target) => {
      if (validTarget.test(target)) router.push(target);
    },
  );
  async function ask(disable = false) {
    if (busy) return;
    setBusy(true);
    try {
      if (disable && config) {
        await disablePush(config);
        setDevice(false);
        set("اعلان این دستگاه غیرفعال شد.");
      } else if (
        !config ||
        !("Notification" in window) ||
        !("serviceWorker" in navigator) ||
        (await Notification.requestPermission()) !== "granted"
      ) {
        set("اعلان مرورگر فعال نیست. پیام‌ها در این صندوق می‌مانند.");
      } else {
        await enablePush(config);
        setDevice(true);
        set("اعلان این دستگاه فعال شد.");
      }
    } catch {
      set("تغییر اعلان مرورگر انجام نشد. دوباره تلاش کن.");
      if (config) setDevice(!!registeredDevice());
    } finally {
      setBusy(false);
    }
  }
  return (
    <Frame title="اعلان‌ها" back="/me">
      {!q.data || q.error ? (
        <Recovery error={q.error} retry={q.refetch} />
      ) : !q.data.length ? (
        <p>اعلان تازه‌ای نداری.</p>
      ) : (
        q.data.map((n, i) => (
          <section key={n.event}>
            {(!i || dateFa(q.data[i - 1].at) !== dateFa(n.at)) && (
              <h2>{dateFa(n.at)}</h2>
            )}
            <div className="row justify-between">
              <strong>{n.title}</strong>
              {!n.seen && <small>● خوانده‌نشده</small>}
              <bdi>{timeFa(n.at)}</bdi>
              <button
                disabled={visit.isPending}
                onClick={() => visit.mutate(n)}
              >
                مشاهده
              </button>
            </div>
          </section>
        ))
      )}
      {visit.error && <p role="alert">{message(visit.error)}</p>}
      {config && q.data && !q.error && (
        <>
          <p>
            برای دیدن یادآوری نوبت روی این دستگاه، مرورگر به مجوز اعلان نیاز
            دارد.
          </p>
          <Button variant="outline" busy={busy} onClick={() => ask()}>
            {device ? "به‌روزرسانی اعلان" : "بررسی مجوز اعلان"}
          </Button>
          {device && (
            <Button variant="ghost" busy={busy} onClick={() => ask(true)}>
              غیرفعال کردن اعلان
            </Button>
          )}
          <p role="status">{permission}</p>
        </>
      )}
    </Frame>
  );
}
