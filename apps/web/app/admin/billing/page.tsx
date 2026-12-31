"use client";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Button } from "@ui/button";
import { api, type Dto, unwrap } from "@/lib/api";
import { numberFa, toman } from "@/lib/format";
import {
  Audit,
  Changed,
  Drawer,
  Feedback,
  List,
  Moment,
  Pager,
  Reason,
  Search,
  Status,
  integer,
  reasonOf,
  revision,
  unpack,
  useFilter,
  useSave,
} from "../shared";

const periods = { month: "ماهانه", year: "سالانه" };
const gateways = { vandar: "وندار", zarinpal: "زرین‌پال" };

export default function Billing() {
  const query = useFilter();
  const orders = useQuery({
    queryKey: ["admin", "orders", query],
    queryFn: async () =>
      unpack(await api.GET("/admin/orders", { params: { query } })),
  });
  const prices = useQuery({
    queryKey: ["admin", "tariffs"],
    queryFn: async () => unwrap(await api.GET("/tariffs")),
  });
  const rights = orders.data?.rights ?? [];
  return (
    <>
      <h1>تعرفه و سفارش‌ها</h1>
      {orders.error ? (
        <Feedback error={orders.error} retry={orders.refetch} />
      ) : !orders.data ? (
        <p role="status">در حال دریافت سفارش‌ها…</p>
      ) : (
        <>
          <section className="stack">
            <h2>تعرفه اشتراک</h2>
            {prices.error ? (
              <Feedback error={prices.error} retry={prices.refetch} />
            ) : !prices.data ? (
              <p role="status">در حال دریافت قیمت‌ها…</p>
            ) : (
              <div className="admin-price">
                {prices.data.map((p) => (
                  <div className="row justify-between" key={p.term}>
                    <div>
                      <strong>{periods[p.term]}</strong>
                      <p>{toman(p.rial)}</p>
                      {!!p.savingRial && (
                        <small>
                          {toman(p.savingRial)} کمتر از ۱۲ خرید ماهانه
                        </small>
                      )}
                    </div>
                    {(rights.includes("pricing.write") ||
                      rights.includes("audit.read")) && (
                      <Drawer
                        trigger={
                          rights.includes("pricing.write")
                            ? "ویرایش قیمت"
                            : "جزئیات"
                        }
                        title={"اشتراک " + periods[p.term]}
                      >
                        <PriceEditor current={p} rights={rights} />
                      </Drawer>
                    )}
                  </div>
                ))}
              </div>
            )}
          </section>
          <h2 className="admin-subheading">سفارش‌های اشتراک</h2>
          <Search
            label="نام مجموعه یا شناسه سفارش"
            states={["pending", "checking", "review", "paid", "failed"]}
          />
          <List
            items={orders.data.data}
            id={(o) => o.order}
            head={["سفارش", "درگاه", "مبلغ", "آخرین پیگیری", "وضعیت", "جزئیات"]}
            empty="سفارشی پیدا نشد."
            render={(o) => [
              <div key="id">
                <strong>مجموعه {numberFa(o.bid)}</strong>
                <bdi className="admin-order-id" dir="ltr">
                  {o.order}
                </bdi>
              </div>,
              o.gateway ? gateways[o.gateway] : "—",
              toman(o.rial),
              <Moment key="at" value={o.updatedAt} />,
              <Status key="state" value={o.state} />,
              <Drawer key="drawer" trigger="بررسی سفارش" title="جزئیات سفارش">
                <OrderDetails order={o} rights={rights} />
              </Drawer>,
            ]}
          />
          <Pager next={orders.data.next} />
        </>
      )}
    </>
  );
}
function PriceEditor({
  current,
  rights,
}: {
  current: Dto["Tariff"];
  rights: string[];
}) {
  const [initial] = useState(current);
  const { version, term } = initial;
  const [amount, setAmount] = useState(numberFa(initial.rial / 10));
  const rial = integer(amount) * 10;
  const valid = rial > 0 && Number.isSafeInteger(rial);
  const stale = current.version !== version;
  const { submit, busy, notice } = useSave();
  return (
    <>
      <p className="note">
        قیمت فعلی {toman(current.rial)} · نسخه {numberFa(current.version)}
      </p>
      {stale && <Changed />}
      {rights.includes("pricing.write") && (
        <form
          onSubmit={submit(term + version, async (form, key) =>
            unwrap(
              await api.PUT("/admin/prices/{term}", {
                params: {
                  path: { term },
                  header: { ...key, ...revision(version) },
                },
                body: { version, rial, reason: reasonOf(form) },
              }),
            ),
          )}
        >
          <label>
            قیمت جدید (تومان)
            <input
              inputMode="numeric"
              name="price"
              required
              value={amount}
              onChange={(e) => setAmount(e.target.value)}
            />
          </label>
          <div aria-live="polite">
            {valid ? (
              <>
                <strong>
                  از {toman(initial.rial)} به {toman(rial)}
                </strong>
                {term === "year" && (
                  <p>
                    معادل ماهانه حدود {numberFa(Math.round(rial / 120))} تومان
                  </p>
                )}
              </>
            ) : (
              <p className="error">قیمت را با عدد صحیح مثبت بنویس.</p>
            )}
          </div>
          <p>قیمت تازه فقط برای سفارش‌های جدید اعمال می‌شود.</p>
          <Reason />
          <Button
            type="submit"
            busy={busy}
            disabled={stale || !valid || rial === initial.rial}
          >
            تأیید قیمت جدید
          </Button>
          {notice}
        </form>
      )}
      {rights.includes("audit.read") && <Audit target={"tariff:" + term} />}
    </>
  );
}

function OrderDetails({
  order: o,
  rights,
}: {
  order: Dto["Order"];
  rights: string[];
}) {
  const { submit, busy, notice } = useSave();
  return (
    <>
      <bdi dir="ltr">{o.order}</bdi>
      <p>
        {o.term && periods[o.term]} · {toman(o.rial)} ·{" "}
        {o.gateway && gateways[o.gateway]}
      </p>
      <p>
        ایجاد سفارش · <Moment value={o.createdAt} />
      </p>
      <p>
        آخرین پیگیری · <Moment value={o.updatedAt} />
      </p>
      <Status value={o.state} />
      {rights.includes("billing.reconcile") &&
        ["checking", "pending", "review"].includes(o.state) && (
          <form
            onSubmit={submit(
              "check:" + o.order,
              async (form, key) =>
                unwrap(
                  await api.POST("/admin/orders/{order}/check", {
                    params: { path: { order: o.order }, header: key },
                    body: { reason: reasonOf(form) },
                  }),
                ),
              "درخواست بررسی ثبت شد. نتیجه پس از پاسخ درگاه مشخص می‌شود.",
            )}
          >
            <p>فقط وضعیت همین تلاش از درگاه استعلام می‌شود.</p>
            <Reason />
            <Button type="submit" busy={busy}>
              استعلام وضعیت
            </Button>
          </form>
        )}
      {notice}
      {rights.includes("audit.read") && <Audit target={"order:" + o.order} />}
    </>
  );
}
