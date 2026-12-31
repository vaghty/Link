"use client";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Button } from "@ui/button";
import { api, type Dto, unwrap } from "@/lib/api";
import { numberFa } from "@/lib/format";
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
  reasonHeader,
  reasonOf,
  revision,
  unpack,
  useFilter,
  useSave,
} from "../shared";

const categories: Record<string, string> = {
  barber: "آرایشگاه",
  salon: "سالن زیبایی",
  tattoo: "استودیو تتو",
};

export default function Businesses() {
  const query = useFilter();
  const result = useQuery({
    queryKey: ["admin", "businesses", query],
    queryFn: async () =>
      unpack(await api.GET("/admin/businesses", { params: { query } })),
  });
  return (
    <>
      <h1>کسب‌وکارها</h1>
      <Search
        label="نام یا زیردامنه"
        states={["active", "draft", "grace", "expired", "suspended"]}
      />
      {result.error ? (
        <Feedback error={result.error} retry={result.refetch} />
      ) : !result.data ? (
        <p role="status">در حال دریافت صفحه‌ها…</p>
      ) : (
        <>
          <List
            items={result.data.data}
            id={(b) => b.bid}
            head={["کسب‌وکار", "صنف", "وضعیت", "پایان اشتراک", "جزئیات"]}
            render={(b) => [
              <div key="name">
                <strong>{b.name}</strong>
                <bdi dir="ltr">
                  <small>{b.slug}.vaghty.com</small>
                </bdi>
              </div>,
              categories[b.category] ?? b.category,
              <Status key="state" value={b.status} />,
              <Moment key="end" value={b.end} />,
              <Drawer key="drawer" trigger="بررسی صفحه" title={b.name}>
                <Details current={b} rights={result.data?.rights ?? []} />
              </Drawer>,
            ]}
          />
          <Pager next={result.data.next} />
        </>
      )}
    </>
  );
}
function Details({
  current,
  rights,
}: {
  current: Dto["Business"];
  rights: string[];
}) {
  const [initial] = useState(current);
  const { bid, version, profile } = initial;
  const stale = version !== current.version;
  const restore = initial.status === "suspended";
  const { submit, busy, notice } = useSave();
  return (
    <>
      <div className="line">
        <bdi dir="ltr">{current.slug}.vaghty.com</bdi>
        <Status value={current.status} />
      </div>
      <dl>
        <div className="row justify-between">
          <dt>پایان اعتبار</dt>
          <dd>
            <Moment value={current.end} />
          </dd>
        </div>
        <div className="row justify-between">
          <dt>پایان مهلت تمدید</dt>
          <dd>
            <Moment value={current.graceEnd} />
          </dd>
        </div>
        <div className="row justify-between">
          <dt>نوبت قطعی آینده</dt>
          <dd>
            {current.futureBookings === undefined
              ? "—"
              : numberFa(current.futureBookings)}
          </dd>
        </div>
      </dl>
      {current.profile?.bio && (
        <p className="admin-address">{current.profile.bio}</p>
      )}
      {current.profile?.address && (
        <p className="admin-address">{current.profile.address}</p>
      )}
      {stale && <Changed />}
      {rights.includes("business.write") && (
        <>
          {profile && (
            <details>
              <summary>اصلاح مشخصات صفحه</summary>
              <form
                onSubmit={submit("profile:" + version, async (form, key) =>
                  unwrap(
                    await api.PUT("/admin/businesses/{bid}/profile", {
                      params: {
                        path: { bid },
                        header: {
                          ...key,
                          ...revision(version),
                          ...reasonHeader(form),
                        },
                      },
                      body: {
                        version,
                        bio: String(form.get("bio")).trim() || undefined,
                        address:
                          String(form.get("address")).trim() || undefined,
                      },
                    }),
                  ),
                )}
              >
                <label>
                  معرفی
                  <textarea
                    name="bio"
                    defaultValue={profile.bio}
                    required={!!profile.bio}
                  />
                </label>
                <label>
                  نشانی
                  <textarea
                    name="address"
                    defaultValue={profile.address}
                    required={!!profile.address}
                  />
                </label>
                <Reason />
                <Button type="submit" busy={busy} disabled={stale}>
                  ذخیره اصلاحات
                </Button>
              </form>
            </details>
          )}
          <details>
            <summary>{restore ? "بازگردانی صفحه" : "تعلیق صفحه"}</summary>
            <form
              onSubmit={submit("status:" + version, async (form, key) =>
                unwrap(
                  await api.PUT("/admin/businesses/{bid}", {
                    params: {
                      path: { bid },
                      header: { ...key, ...revision(version) },
                    },
                    body: { enabled: restore, reason: reasonOf(form) },
                  }),
                ),
              )}
            >
              <p>
                {restore
                  ? "نمایش دوباره به شرایط انتشار و اعتبار اشتراک بستگی دارد."
                  : "صفحه عمومی و رزرو جدید بسته می‌شوند. نوبت‌های قطعی قبلی پابرجا می‌مانند."}
              </p>
              <Reason />
              <Button
                type="submit"
                busy={busy}
                disabled={stale || current.futureBookings === undefined}
                variant={restore ? "default" : "destructive"}
              >
                {restore ? "تأیید بازگردانی" : "تأیید تعلیق"}
              </Button>
            </form>
          </details>
        </>
      )}
      {notice}
      {rights.includes("audit.read") && <Audit target={"business:" + bid} />}
    </>
  );
}
