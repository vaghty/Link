"use client";
import { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import { Button } from "@ui/button";
import { Recovery } from "@/components/recovery";
import { api, unwrap, type Dto } from "@/lib/api";
import { dateFa, timeFa, toman } from "@/lib/format";
import { useAction } from "./action";

const states: Record<string, string> = {
  active: "فعال",
  grace: "مهلت تمدید",
  expired: "منقضی شده",
  suspended: "تعلیق شده",
  unpaid: "بدون اشتراک",
  paid: "خرید تأیید شد",
  checking: "در حال بررسی",
  failed: "خرید ناموفق",
  review: "نیازمند بررسی پشتیبانی",
  pending: "در انتظار تأیید",
};
const period = { month: "ماهانه", year: "سالانه" };
function date(v: string) {
  return dateFa(v) + "، ساعت " + timeFa(v);
}
export function Commerce({
  bid,
  section,
  id,
}: {
  bid: number;
  section: string;
  id: string;
}) {
  return section === "orders" ? <Order id={id} /> : <Plans bid={bid} />;
}
function Plans({ bid }: { bid: number }) {
  const router = useRouter();
  const [selection, choose] = useState("");
  const [gateway, setGateway] = useState<Dto["NewOrder"]["gateway"]>();
  const { pending, run, feedback } = useAction();
  const tariffs = useQuery({
    queryKey: ["owner", "tariffs"],
    queryFn: async () => unwrap(await api.GET("/tariffs")),
  });
  const subscription = useQuery({
    queryKey: ["owner", bid, "subscription"],
    queryFn: async () =>
      unwrap(
        await api.GET("/owner/{bid}/subscription", {
          params: { path: { bid } },
        }),
      ),
    gcTime: 0,
  });
  const business = useQuery({
    queryKey: ["owner", bid, "business"],
    queryFn: async () =>
      unwrap(await api.GET("/owner/{bid}", { params: { path: { bid } } })),
    gcTime: 0,
  });
  const sub = subscription.data;
  if (!sub || !business.data || business.error || subscription.error)
    return (
      <Recovery
        error={business.error || subscription.error}
        retry={() => {
          void subscription.refetch();
          void business.refetch();
        }}
      />
    );
  const open = sub.orders.find((o) =>
    ["pending", "checking", "review"].includes(o.state),
  );
  const plan = tariffs.data?.find(
    (p) => selection === p.term + "/" + p.version,
  );
  const orderPath = (order: string) => "/owner/orders/" + order + "?bid=" + bid;
  return (
    <>
      <h2>
        <bdi>{business.data.slug}.vaghty.com</bdi>
      </h2>
      <p>{states[sub.status]}</p>
      {sub.end && <p>پایان دوره {date(sub.end)}</p>}
      {sub.graceEnd && <p>پایان مهلت {date(sub.graceEnd)}</p>}
      {!tariffs.data || tariffs.error ? (
        <Recovery error={tariffs.error} retry={tariffs.refetch} />
      ) : (
        <>
          <fieldset className="stack">
            <legend>انتخاب دوره</legend>
            {tariffs.data.map((p) => {
              const end = p.term === "month" ? sub.monthEnd : sub.yearEnd;
              const key = p.term + "/" + p.version;
              return (
                <label
                  key={key}
                  className="rounded-2xl border border-slate-300 p-4 has-checked:border-blue-700"
                >
                  <span className="row">
                    <input
                      type="radio"
                      name="plan"
                      checked={selection === key}
                      onChange={() => choose(key)}
                    />
                    {period[p.term]} · {toman(p.rial)}
                  </span>
                  {end && <small>پایان دوره جدید {date(end)}</small>}
                  {!!p.savingRial && (
                    <small>صرفه‌جویی سالانه {toman(p.savingRial)}</small>
                  )}
                </label>
              );
            })}
          </fieldset>
          {open ? (
            <Link className="btn primary" href={orderPath(open.order)}>
              پیگیری سفارش در انتظار
            </Link>
          ) : (
            <>
              <label>
                درگاه آزمایشی
                <select
                  value={gateway || ""}
                  onChange={(e) =>
                    setGateway(e.target.value as Dto["NewOrder"]["gateway"])
                  }
                >
                  <option disabled value="">
                    انتخاب کن
                  </option>
                  <option value="vandar">وندار</option>
                  <option value="zarinpal">زرین‌پال</option>
                </select>
              </label>
              <p>این خرید آزمایشی است و برداشتی انجام نمی‌شود.</p>
              {feedback}
              <Button
                busy={pending}
                disabled={!plan || !gateway}
                onClick={() => {
                  if (!plan || !gateway) return;
                  const body = {
                    bid,
                    term: plan.term,
                    version: plan.version,
                    gateway,
                  };
                  void run(body, async (header) => {
                    const result = await api.POST("/orders", {
                      params: { header },
                      body,
                    });
                    if (result.response.status === 412) {
                      choose("");
                      await tariffs.refetch();
                    }
                    router.push(orderPath(unwrap(result).order));
                  });
                }}
              >
                خرید اشتراک {plan && toman(plan.rial)}
              </Button>
            </>
          )}
        </>
      )}
      <h2>سوابق سفارش</h2>
      {!sub.orders.length && <p>هنوز سفارشی ثبت نشده است.</p>}
      {sub.orders.map((o) => (
        <Link
          key={o.order}
          className="row justify-between"
          href={orderPath(o.order)}
        >
          {o.term && period[o.term]} · {toman(o.rial)}
          <small>{states[o.state]}</small>
        </Link>
      ))}
    </>
  );
}
function Order({ id }: { id: string }) {
  const { run, pending, feedback } = useAction();
  const order = useQuery({
    queryKey: ["owner", "order", id],
    queryFn: async () =>
      unwrap(
        await api.GET("/orders/{order}", { params: { path: { order: id } } }),
      ),
    gcTime: 0,
  });
  const o = order.data;
  if (!o || order.error)
    return <Recovery error={order.error} retry={order.refetch} />;
  return (
    <>
      <h2>اشتراک {o.term && period[o.term]}</h2>
      <p>{toman(o.rial)}</p>
      <p>
        شماره سفارش <bdi>{o.order}</bdi>
      </p>
      <strong role="status" className="note">
        {states[o.state]}
      </strong>
      {feedback}
      {["checking", "pending"].includes(o.state) && (
        <Button
          busy={pending}
          onClick={() =>
            run(id, async (header) => {
              unwrap(
                await api.POST("/orders/{order}/check", {
                  params: { path: { order: id }, header },
                }),
              );
            })
          }
        >
          پیگیری وضعیت
        </Button>
      )}
      <Link href={"/owner/page?bid=" + o.bid}>بازگشت به صفحه من</Link>
    </>
  );
}
