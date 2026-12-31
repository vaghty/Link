"use client";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Button } from "@ui/button";
import { api, type Dto, Problem, unwrap } from "@/lib/api";
import { numberFa, toman } from "@/lib/format";
import {
  Audit,
  Changed,
  Drawer,
  Feedback,
  List,
  Pager,
  Reason,
  Search,
  Status,
  integer,
  reasonHeader,
  revision,
  unpack,
  useFilter,
  useSave,
} from "../shared";

export default function Services() {
  const query = useFilter();
  const services = useQuery({
    queryKey: ["admin", "services", query],
    queryFn: async () =>
      unpack(await api.GET("/admin/services", { params: { query } })),
  });
  const businesses = useQuery({
    queryKey: ["admin", "businesses", {}],
    queryFn: async () => unpack(await api.GET("/admin/businesses")),
  });
  const names = new Map(businesses.data?.data.map((b) => [b.bid, b.name]));
  const studio = (s: Dto["Service"]) =>
    names.get(s.bid) ?? "مجموعه " + numberFa(s.bid);
  return (
    <>
      <h1>خدمات</h1>
      <Search label="عنوان خدمت" states={["active", "inactive"]} />
      {services.error ? (
        <Feedback error={services.error} retry={services.refetch} />
      ) : !services.data ? (
        <p role="status">در حال دریافت خدمات…</p>
      ) : (
        <>
          <List
            items={services.data.data}
            id={(s) => s.bid + "-" + s.service}
            head={["خدمت", "مجموعه", "مدت", "قیمت", "وضعیت", "جزئیات"]}
            render={(s) => [
              <strong key="title">{s.title}</strong>,
              studio(s),
              numberFa(s.minutes) + " دقیقه",
              toman(s.rial),
              <Status key="status" value={s.active ? "active" : "inactive"} />,
              <Drawer key="drawer" trigger="بررسی خدمت" title={s.title}>
                <p>{studio(s)}</p>
                <Editor current={s} rights={services.data?.rights ?? []} />
              </Drawer>,
            ]}
          />
          <Pager next={services.data.next} />
        </>
      )}
    </>
  );
}

function Editor({
  current,
  rights,
}: {
  current: Dto["Service"];
  rights: string[];
}) {
  const [initial] = useState(current);
  const { bid, service, version } = initial;
  const [price, setPrice] = useState(numberFa(initial.rial / 10));
  const [duration, setDuration] = useState(numberFa(initial.minutes));
  const rial = integer(price) * 10,
    minutes = integer(duration);
  const { submit, busy, notice } = useSave();
  const stale = current.version !== version;
  return (
    <>
      <p className="note">
        {current.title} · {numberFa(current.minutes)} دقیقه ·{" "}
        {toman(current.rial)}
      </p>
      {stale && <Changed />}
      {rights.includes("service.write") ? (
        <form
          onSubmit={submit("service:" + version, async (form, key) =>
            unwrap(
              await api.PUT("/admin/businesses/{bid}/services/{service}", {
                params: {
                  path: { bid, service },
                  header: {
                    ...key,
                    ...revision(version),
                    ...reasonHeader(form),
                  },
                },
                body: {
                  title: String(form.get("title")).trim(),
                  minutes,
                  rial,
                  active: form.has("active"),
                  description:
                    String(form.get("description")).trim() || undefined,
                  image: initial.image,
                },
              }),
            ),
          )}
        >
          <label>
            عنوان خدمت
            <input name="title" required defaultValue={initial.title} />
          </label>
          <label>
            شرح خدمت
            <textarea name="description" defaultValue={initial.description} />
          </label>
          <div className="admin-cols">
            <label>
              مدت (دقیقه)
              <input
                name="minutes"
                required
                inputMode="numeric"
                value={duration}
                onChange={(e) => setDuration(e.target.value)}
              />
            </label>
            <label>
              قیمت (تومان)
              <input
                name="toman"
                required
                inputMode="numeric"
                value={price}
                onChange={(e) => setPrice(e.target.value)}
              />
            </label>
          </div>
          {(!minutes || minutes > 1440) && (
            <p className="error">مدت را از ۱ تا ۱٬۴۴۰ دقیقه بنویس.</p>
          )}
          {(!rial || !Number.isSafeInteger(rial)) && (
            <p className="error">قیمت را با عدد صحیح مثبت بنویس.</p>
          )}
          <label className="admin-check">
            <input
              name="active"
              type="checkbox"
              defaultChecked={initial.active}
            />
            امکان رزرو خدمت
          </label>
          <p>شرایط نوبت‌های قبلی حفظ می‌شود.</p>
          <Reason />
          <Button
            type="submit"
            busy={busy}
            disabled={
              stale ||
              !rial ||
              !Number.isSafeInteger(rial) ||
              !minutes ||
              minutes > 1440
            }
          >
            ذخیره اصلاحات
          </Button>
          {notice}
        </form>
      ) : (
        <p>{current.description}</p>
      )}
      <Structure bid={bid} />
      {rights.includes("audit.read") && (
        <Audit target={"service:" + bid + ":" + service} />
      )}
    </>
  );
}
const kinds = { text: "متن", number: "عدد", choice: "انتخاب", photo: "عکس" };
function Structure({ bid }: { bid: number }) {
  const result = useQuery({
    queryKey: ["admin", "form", bid],
    queryFn: async () =>
      unwrap(
        await api.GET("/admin/businesses/{bid}/form", {
          params: { path: { bid } },
        }),
      ),
  });
  if (result.error instanceof Problem && result.error.status === 404)
    return <p>فرم فعالی وجود ندارد.</p>;
  if (result.error)
    return <Feedback error={result.error} retry={result.refetch} />;
  if (!result.data) return <p role="status">در حال دریافت ساختار فرم…</p>;
  return (
    <details>
      <summary>ساختار فرم اختصاصی</summary>
      <ol>
        {result.data.questions.map((q) => (
          <li key={q.key} className="row">
            {q.label} · {kinds[q.kind]} · {q.required ? "الزامی" : "اختیاری"}
            {q.choices && <small>{q.choices.join("، ")}</small>}
          </li>
        ))}
      </ol>
    </details>
  );
}
