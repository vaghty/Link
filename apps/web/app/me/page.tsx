"use client";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import Link from "next/link";
import { Frame, Interval } from "@/components/frame";
import { Recovery } from "@/components/recovery";
import { Button } from "@ui/button";
import { api, unwrap, intent, message } from "@/lib/api";
import { dateFa } from "@/lib/format";
import { useFlow, broadcastReset } from "@/lib/store";
import { useCommand } from "@/lib/command";
const states = {
  confirmed: "قطعی",
  cancelled: "لغو شده",
  done: "انجام شده",
  absent: "عدم حضور",
  pending: "در انتظار بررسی",
  offered: "پیشنهاد تازه",
  expired: "نیازمند پیشنهاد تازه",
  declined: "رد شده",
  withdrawn: "پس گرفته شده",
  booked: "نوبت قطعی",
};
export default function Me() {
  const [tab, setTab] = useState(0);
  const slug = useFlow((s) => s.draft?.studio.business.slug);
  const [error, setError] = useState<unknown>();
  const appointments = useQuery({
    queryKey: ["bookings"],
    queryFn: async () => unwrap(await api.GET("/bookings")),
    gcTime: 0,
  });
  const requests = useQuery({
    queryKey: ["requests"],
    queryFn: async () => unwrap(await api.GET("/requests")),
    enabled: tab === 1,
    gcTime: 0,
  });
  const withdraw = useCommand(async (request: number, header) =>
    unwrap(
      await api.POST("/requests/{request}/withdraw", {
        params: { path: { request }, header },
      }),
    ),
  );
  const current = tab === 1 ? requests : appointments;
  const bookings = appointments.data?.filter(
    (b) => (b.state === "confirmed") === (tab === 0),
  );
  async function logout() {
    try {
      unwrap(await api.DELETE("/session", { params: { header: intent() } }));
      broadcastReset();
      location.replace("/");
    } catch (e) {
      setError(e);
    }
  }
  return (
    <Frame title="نوبت‌های من" back="/">
      <nav className="line border-b border-slate-200">
        {["پیش رو", "درخواست‌ها", "گذشته"].map((name, i) => (
          <button
            key={i}
            className={i === tab ? "border-b-4" : "text-slate-600"}
            aria-pressed={i === tab}
            onClick={() => setTab(i)}
          >
            {name}
          </button>
        ))}
      </nav>
      {!current.data || current.error ? (
        <Recovery error={current.error} retry={current.refetch} />
      ) : tab === 1 ? (
        requests.data?.map((r) => (
          <section className="stack" key={r.request}>
            <h2>{r.businessName || "درخواست اختصاصی"}</h2>
            <p>{states[r.state]}</p>
            {r.proposal && (
              <Link href={"/proposals/" + r.proposal}>مشاهده پیشنهاد</Link>
            )}
            {["pending", "offered", "expired"].includes(r.state) && (
              <Button
                variant="outline"
                busy={withdraw.isPending}
                onClick={() => {
                  if (confirm("درخواست پس گرفته شود؟"))
                    withdraw.mutate(r.request);
                }}
              >
                پس گرفتن درخواست
              </Button>
            )}
          </section>
        ))
      ) : (
        bookings?.map((b) => (
          <section key={b.booking}>
            <div className="line">
              <h2>{b.businessName || b.title}</h2>
              <small>{states[b.state]}</small>
            </div>
            <p>
              {b.title}، {dateFa(b.start)}، <Interval {...b} />
            </p>
            <Link href={"/appointments/" + b.booking}>مشاهده جزئیات</Link>
          </section>
        ))
      )}
      {current.data && !(tab === 1 ? requests.data : bookings)?.length && (
        <>
          <p>هنوز موردی در این فهرست نیست.</p>
          {slug && <Link href={"/?studio=" + slug}>بازگشت به صفحه مجموعه</Link>}
        </>
      )}
      {appointments.data && (
        <Button variant="ghost" onClick={logout}>
          خروج از این دستگاه
        </Button>
      )}
      {!!(error || withdraw.error) && (
        <p className="error" role="alert">
          {message(error || withdraw.error)}
        </p>
      )}
    </Frame>
  );
}
