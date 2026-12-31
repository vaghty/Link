"use client";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { Frame } from "@/components/frame";
import { Recovery } from "@/components/recovery";
import { Button } from "@ui/button";
import { api, unwrap, message, type Dto } from "@/lib/api";
import { dateFa, timeFa } from "@/lib/format";
import { useCommand } from "@/lib/command";
const validTarget =
  /^\/(me|notifications|appointments\/\d+|proposals\/\d+|owner\/requests\/\d+|owner\/orders\/[\da-f-]{36})$/;
export default function Notifications() {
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
  async function ask() {
    try {
      const allowed =
        "Notification" in window &&
        (await Notification.requestPermission()) === "granted";
      set(
        allowed
          ? "مجوز مرورگر داده شد. ارسال پوش در نسخه آزمایشی خاموش است."
          : "اعلان مرورگر فعال نیست. پیام‌ها در این صندوق می‌مانند.",
      );
    } catch {
      set("اعلان مرورگر در دسترس نیست.");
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
      {q.data && (
        <>
          <p>
            برای دیدن یادآوری نوبت روی این دستگاه، مرورگر به مجوز اعلان نیاز
            دارد.
          </p>
          <Button variant="outline" onClick={ask}>
            بررسی مجوز اعلان
          </Button>
          <p role="status">{permission}</p>
        </>
      )}
    </Frame>
  );
}
