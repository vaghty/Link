"use client";

import * as Dialog from "@radix-ui/react-dialog";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { type FormEvent, type ReactNode, useRef, useState } from "react";
import { Button } from "@ui/button";
import { api, type Dto, intent, message, Problem, unwrap } from "@/lib/api";
import { digits, numberFa, timeFa, dateFa, toman } from "@/lib/format";

export function unpack<T>(result: {
  data?: T;
  error?: Dto["Problem"];
  response: Response;
}) {
  const data = unwrap(result);
  const headers = result.response.headers;
  const rights =
    headers
      .get("X-Admin-Permissions")
      ?.split(",")
      .map((v) => v.trim()) ?? [];
  const next = headers.get("Link")?.match(/[?&]cursor=([\w-]+)/)?.[1];
  return { data, rights, next };
}

export function useFilter() {
  const params = useSearchParams();
  const q = params.get("q") || undefined,
    status = params.get("status") || undefined,
    cursor = params.get("cursor") || undefined;
  return { q, status, cursor };
}

export function Search({
  label,
  states = [],
}: {
  label: string;
  states?: string[];
}) {
  const path = usePathname(),
    router = useRouter();
  const [invalid, setInvalid] = useState(false);
  const { q, status } = useFilter();
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const value = String(form.get("q") || "").trim();
    if (
      /\d{9}/.test(digits(value).replace(/[^0-9]/g, "")) &&
      !/^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i.test(value)
    ) {
      setInvalid(true);
      return;
    }
    setInvalid(false);
    const next = new URLSearchParams();
    if (value) next.set("q", value);
    if (form.get("status")) next.set("status", String(form.get("status")));
    router.push(path + "?" + next.toString());
  }
  return (
    <form
      key={path + q + status}
      role="search"
      className="admin-toolbar"
      onSubmit={submit}
    >
      <label>
        {label}
        <input
          dir="auto"
          name="q"
          type="search"
          maxLength={120}
          defaultValue={q}
        />
      </label>
      {states.length > 0 && (
        <label>
          وضعیت
          <select name="status" defaultValue={status}>
            <option value="">همه</option>
            {states.map((s) => (
              <option key={s} value={s}>
                {labels[s]}
              </option>
            ))}
          </select>
        </label>
      )}
      <Button type="submit" variant="outline">
        جست‌وجو
      </Button>
      {invalid && (
        <p role="alert" className="error">
          از وارد کردن شماره همراه یا اطلاعات خصوصی خودداری کن.
        </p>
      )}
    </form>
  );
}

export function Pager({ next }: { next?: string }) {
  const params = useSearchParams();
  const to = (cursor?: string) => {
    const search = new URLSearchParams(params);
    if (cursor) search.set("cursor", cursor);
    else search.delete("cursor");
    return "?" + search.toString();
  };
  if (!next && !params.has("cursor")) return null;
  return (
    <div className="line">
      {params.has("cursor") && <Link href={to()}>صفحهٔ اول</Link>}
      {next && <Link href={to(next)}>صفحهٔ بعد</Link>}
    </div>
  );
}

export function Feedback({
  error,
  retry,
}: {
  error: unknown;
  retry: () => void;
}) {
  return (
    <section className="stack">
      <p className="error" role="alert">
        {message(error)}
      </p>
      {error instanceof Problem && error.status === 401 ? (
        <Link href="/verify?next=admin">ورود به مدیریت</Link>
      ) : (
        <Button variant="outline" onClick={retry}>
          تلاش دوباره
        </Button>
      )}
    </section>
  );
}

export function List<T>({
  items,
  head,
  render,
  id,
  empty = "نتیجه‌ای پیدا نشد.",
}: {
  items: T[];
  head: string[];
  render: (row: T) => ReactNode[];
  id: (row: T) => number | string;
  empty?: string;
}) {
  if (!items.length)
    return (
      <p role="status" className="note">
        {empty}
      </p>
    );
  return (
    <table className="admin-table">
      <thead>
        <tr>
          {head.map((cell) => (
            <th key={cell} scope="col">
              {cell}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {items.map((row) => (
          <tr key={id(row)}>
            {render(row).map((value, i) => (
              <td
                key={head[i]}
                data-label={i > 0 && i < head.length - 1 ? head[i] : undefined}
              >
                {value}
              </td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  );
}

export function Drawer({
  trigger,
  title,
  children,
}: {
  trigger: string;
  title: string;
  children: ReactNode;
}) {
  return (
    <Dialog.Root>
      <Dialog.Trigger asChild>
        <Button variant="outline">{trigger}</Button>
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay className="admin-overlay" />
        <Dialog.Content
          className="admin-drawer"
          aria-describedby={undefined}
          dir="rtl"
        >
          <div className="line">
            <Dialog.Title>{title}</Dialog.Title>
            <Dialog.Close asChild>
              <Button variant="ghost">بازگشت</Button>
            </Dialog.Close>
          </div>
          {children}
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}

const labels: Record<string, string> = {
  active: "فعال",
  inactive: "غیرفعال",
  draft: "پیش‌نویس",
  grace: "مهلت تمدید",
  expired: "پایان اعتبار",
  suspended: "تعلیق",
  paid: "تأیید شد",
  failed: "ناموفق",
  checking: "در حال بررسی",
  pending: "در انتظار پرداخت",
  review: "بررسی مالی",
};
export function Status({ value }: { value: string }) {
  return (
    <span className="admin-state" data-kind={value}>
      {labels[value] ?? "نامشخص"}
    </span>
  );
}

export function integer(value: string) {
  const amount = digits(value.trim());
  if (!/^(?:\d+|\d{1,3}(?:[٬,]\d{3})+)$/.test(amount)) return 0;
  const normalized = amount.replaceAll(/[٬,]/g, "");
  const number = Number(normalized);
  return /^\d+$/.test(normalized) && Number.isSafeInteger(number) && number > 0
    ? number
    : 0;
}

export function Reason() {
  return (
    <label>
      دلیل تغییر
      <textarea name="reason" required maxLength={100} />
    </label>
  );
}
export const reasonOf = (form: FormData) =>
  String(form.get("reason") || "").trim();
export function revision(version: number) {
  return { "If-Match": '"' + version + '"' };
}

export type Intent = ReturnType<typeof intent>;
// Retry only on an explicit submit. A network error keeps the intent in
// memory so the same input can recover its original committed result.
export function useSave() {
  const client = useQueryClient();
  const last = useRef<{ signature: string; headers: Intent } | null>(null);
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState("");
  const [error, setError] = useState("");
  const active = useRef(false);
  const submit =
    (
      target: string,
      save: (form: FormData, key: Intent) => Promise<unknown>,
      success = "تغییرات ذخیره شد.",
    ) =>
    async (e: FormEvent<HTMLFormElement>) => {
      e.preventDefault();
      if (active.current) return;
      const form = new FormData(e.currentTarget);
      if (form.has("reason") && !reasonOf(form)) {
        setError("دلیل تغییر را بنویس.");
        return;
      }
      const signature = JSON.stringify([target, ...form.entries()]);
      if (last.current?.signature !== signature)
        last.current = { signature, headers: intent() };
      active.current = true;
      setBusy(true);
      setStatus("");
      setError("");
      try {
        if (!navigator.onLine) throw new TypeError();
        await save(form, last.current.headers);
        last.current = null;
        setStatus(success);
        await client.invalidateQueries({ queryKey: ["admin"] });
      } catch (e) {
        setError(message(e));
        if (e instanceof Problem && e.status === 412)
          await client.invalidateQueries({ queryKey: ["admin"] });
      } finally {
        active.current = false;
        setBusy(false);
      }
    };
  const notice = (
    <>
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
      {status && (
        <p role="status" className="note">
          {status}
        </p>
      )}
    </>
  );
  return { submit, busy, notice };
}

export const reasonHeader = (form: FormData) => ({
  "X-Change-Reason": encodeURIComponent(reasonOf(form)),
});
export function Moment({ value }: { value?: string }) {
  return value ? (
    <time dateTime={value}>
      {dateFa(value)}، {timeFa(value)}
    </time>
  ) : (
    <>—</>
  );
}
const changes: Record<string, string> = {
  post_businesses: "ساخت صفحه",
  put_owner_bid_profile: "ویرایش مشخصات",
  put_owner_bid_publication: "تغییر انتشار",
  put_admin_businesses_bid: "تغییر وضعیت صفحه",
  put_admin_businesses_bid_profile: "اصلاح مشخصات",
  put_admin_businesses_bid_services_service: "اصلاح خدمت",
  put_admin_prices_term: "تغییر قیمت",
  post_admin_orders_order_check: "پیگیری پرداخت",
  put_admin_reports_booking: "تصمیم درباره نظر",
  post_admin_rules: "افزودن قانون",
  put_admin_rules_rule: "ویرایش قانون",
  create: "ایجاد",
  put_owner_bid_services_service: "ویرایش خدمت",
  post_owner_bid_services: "ایجاد خدمت",
};
export function Audit({ target }: { target: string }) {
  const [open, setOpen] = useState(false);
  const result = useQuery({
    queryKey: ["admin", "audit", target],
    queryFn: async () =>
      unpack(
        await api.GET("/admin/audit", { params: { query: { q: target } } }),
      ),
    enabled: open,
  });
  const history = result.data?.data.filter((x) => x.target === target);
  return (
    <details onToggle={(e) => setOpen(e.currentTarget.open)}>
      <summary>تاریخچه تغییرات</summary>
      {open &&
        (result.error ? (
          <Feedback error={result.error} retry={result.refetch} />
        ) : !history ? (
          <p role="status">در حال دریافت تاریخچه…</p>
        ) : !history.length ? (
          <p>تغییری ثبت نشده است.</p>
        ) : (
          <ol>
            {history.map((row, index) => (
              <li key={index} className="row">
                <span>
                  {changes[row.action] ?? "تغییر ثبت‌شده"} · کاربر{" "}
                  {numberFa(row.actor)}
                </span>
                <small>
                  <Moment value={row.at} />
                </small>
                {row.reason && <p>{row.reason}</p>}
                {!!row.previousRial && !!row.currentRial && (
                  <p>
                    از {toman(row.previousRial)} به {toman(row.currentRial)}
                  </p>
                )}
              </li>
            ))}
          </ol>
        ))}
    </details>
  );
}
export function Changed() {
  return (
    <p className="note" role="status">
      نسخه تازه‌ای ثبت شد. برای ویرایش دوباره، جزئیات را ببند و از فهرست باز کن.
    </p>
  );
}
