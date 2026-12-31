"use client";
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Button } from "@ui/button";
import { api, type Dto, intent, message, unwrap } from "@/lib/api";
import { numberFa } from "@/lib/format";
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
  reasonHeader,
  reasonOf,
  revision,
  unpack,
  useFilter,
  useSave,
} from "../shared";

const modes = { word: "واژه", sequence: "توالی" };
export default function Moderation() {
  const query = useFilter();
  const rules = useQuery({
    queryKey: ["admin", "rules", query],
    queryFn: async () =>
      unpack(await api.GET("/admin/rules", { params: { query } })),
  });
  const [cursor, setCursor] = useState<string>();
  const reports = useQuery({
    queryKey: ["admin", "reports", cursor],
    queryFn: async () =>
      unpack(
        await api.GET("/admin/reports", { params: { query: { cursor } } }),
      ),
  });
  const rights = rules.data?.rights ?? [];
  return (
    <>
      <h1>نظارت</h1>
      {rules.error ? (
        <Feedback error={rules.error} retry={rules.refetch} />
      ) : !rules.data ? (
        <p role="status">در حال دریافت قوانین…</p>
      ) : (
        <>
          <div className="line">
            <h2>قوانین محتوا</h2>
            {rights.includes("moderate") && (
              <Drawer title="قانون جدید" trigger="افزودن قانون">
                <RuleEditor rights={rights} />
              </Drawer>
            )}
          </div>
          <Search label="جست‌وجوی عبارت" />
          <List
            items={rules.data.data}
            id={(r) => r.rule}
            head={["عبارت", "نوع تطابق", "وضعیت", "نسخه", "جزئیات"]}
            render={(r) => [
              <bdi key="text">{r.text}</bdi>,
              modes[r.mode],
              <Status key="state" value={r.active ? "active" : "inactive"} />,
              numberFa(r.version),
              <Drawer key="drawer" title="جزئیات قانون" trigger="بررسی قانون">
                <RuleEditor current={r} rights={rights} />
              </Drawer>,
            ]}
          />
          <Pager next={rules.data.next} />
          <h2 className="admin-subheading">نظرات گزارش‌شده</h2>
          {reports.error ? (
            <Feedback error={reports.error} retry={reports.refetch} />
          ) : !reports.data ? (
            <p role="status">در حال دریافت گزارش‌ها…</p>
          ) : (
            <>
              <List
                items={reports.data.data}
                id={(r) => r.booking}
                empty="گزارشی ثبت نشده است."
                head={["نظر", "امتیاز", "وضعیت", "جزئیات"]}
                render={(r) => [
                  r.body || "بدون متن",
                  numberFa(r.stars) + " از ۵",
                  r.hidden ? "پنهان" : "نمایان",
                  <Drawer
                    key="report"
                    title="بررسی گزارش"
                    trigger="بررسی گزارش"
                  >
                    <Moderate current={r} rights={reports.data?.rights ?? []} />
                  </Drawer>,
                ]}
              />
              <div className="line">
                {cursor && (
                  <Button variant="ghost" onClick={() => setCursor(undefined)}>
                    گزارش‌های نخست
                  </Button>
                )}
                {reports.data.next && (
                  <Button
                    variant="ghost"
                    onClick={() => setCursor(reports.data?.next)}
                  >
                    گزارش‌های بعد
                  </Button>
                )}
              </div>
            </>
          )}
        </>
      )}
    </>
  );
}

function RuleEditor({
  current,
  rights,
}: {
  current?: Dto["Rule"];
  rights: string[];
}) {
  const [initial] = useState(current);
  const [text, setText] = useState(initial?.text ?? "");
  const [mode, setMode] = useState<Dto["Rule"]["mode"]>(
    initial?.mode ?? "word",
  );
  const [sample, setSample] = useState("");
  const [preview, setPreview] = useState<Dto["Match"]>();
  const [testing, setTesting] = useState(false);
  const [error, setError] = useState("");
  const [created, setCreated] = useState(false);
  const { submit, busy, notice } = useSave();
  const stale = current?.version !== initial?.version;
  async function testRule() {
    setTesting(true);
    setPreview(undefined);
    setError("");
    try {
      setPreview(
        unwrap(
          await api.POST("/admin/rules/test", {
            params: { header: intent() },
            body: { text: text.trim(), mode, sample: sample.trim() },
          }),
        ),
      );
    } catch (e) {
      setError(message(e));
    } finally {
      setTesting(false);
    }
  }
  return (
    <>
      {stale && <Changed />}
      {rights.includes("moderate") && (
        <form
          onSubmit={submit("rule:" + initial?.version, async (form, key) => {
            if (!preview || testing || stale || created) return;
            const header = { ...key, ...reasonHeader(form) };
            const body = {
              text: text.trim(),
              mode,
              active: form.has("active"),
            };
            if (initial) {
              unwrap(
                await api.PUT("/admin/rules/{rule}", {
                  params: {
                    path: { rule: initial.rule },
                    header: { ...header, ...revision(initial.version) },
                  },
                  body,
                }),
              );
            } else {
              unwrap(
                await api.POST("/admin/rules", { params: { header }, body }),
              );
              setCreated(true);
            }
          })}
        >
          <fieldset
            disabled={testing || busy || created || stale}
            onChange={() => {
              setPreview(undefined);
              setError("");
            }}
          >
            <label>
              عبارت
              <input
                dir="auto"
                name="text"
                required
                maxLength={120}
                value={text}
                onChange={(e) => setText(e.target.value)}
              />
            </label>
            <fieldset>
              <legend>نوع تطابق</legend>
              <div className="admin-cols">
                {(["word", "sequence"] as const).map((m) => (
                  <label key={m} className="admin-check">
                    <input
                      name="mode"
                      type="radio"
                      checked={mode === m}
                      value={m}
                      onChange={() => setMode(m)}
                    />
                    {modes[m]}
                  </label>
                ))}
              </div>
            </fieldset>
            <label>
              نمونه آزمایش
              <input
                name="sample"
                autoComplete="off"
                dir="auto"
                value={sample}
                onChange={(e) => setSample(e.target.value)}
                required
              />
            </label>
            <small>فقط متن ساختگی بنویس. اطلاعات خصوصی را اینجا کپی نکن.</small>
          </fieldset>
          <Button
            busy={testing}
            variant="outline"
            disabled={
              !text.trim() || !sample.trim() || busy || stale || created
            }
            onClick={testRule}
          >
            آزمایش قانون
          </Button>
          {error && (
            <p className="error" role="alert">
              {error}
            </p>
          )}
          {preview && (
            <div className="note" role="status">
              <strong>
                {preview.matched ? "نمونه مطابقت دارد." : "نمونه مطابقت ندارد."}
              </strong>
              <p>{numberFa(preview.count)} برخورد در محتوای عمومی بررسی‌شده</p>
            </div>
          )}
          <label className="admin-check">
            <input
              name="active"
              type="checkbox"
              defaultChecked={initial?.active}
            />
            فعال‌سازی قانون
          </label>
          <p>قانون فعال می‌تواند محتوای مطابق را از نمایش عمومی خارج کند.</p>
          <Reason />
          <Button
            type="submit"
            busy={busy}
            disabled={!preview || testing || stale || created}
          >
            ذخیره قانون
          </Button>
          {notice}
        </form>
      )}
      {current && rights.includes("audit.read") && (
        <Audit target={"rule:" + current.rule} />
      )}
    </>
  );
}
function Moderate({
  current,
  rights,
}: {
  current: Dto["Review"];
  rights: string[];
}) {
  const [initial] = useState(current);
  const { submit, busy, notice } = useSave();
  const { booking, version, hidden } = initial;
  const stale = version !== current.version;
  return (
    <>
      <p>
        {initial.body || "بدون متن"} · {numberFa(initial.stars)} از ۵
      </p>
      {initial.reply && <p>پاسخ مجموعه · {initial.reply}</p>}
      {initial.reason && <p>علت گزارش · {initial.reason}</p>}
      <p className="note">وضعیت فعلی · {current.hidden ? "پنهان" : "نمایان"}</p>
      {stale && <Changed />}
      {rights.includes("moderate") &&
        version !== undefined &&
        hidden !== undefined && (
          <form
            onSubmit={submit("review:" + version, async (form, key) =>
              unwrap(
                await api.PUT("/admin/reports/{booking}", {
                  params: {
                    path: { booking },
                    header: { ...key, ...revision(version) },
                  },
                  body: { enabled: hidden, reason: reasonOf(form) },
                }),
              ),
            )}
          >
            <p>
              {hidden
                ? "نظر به صفحه برمی‌گردد و در امتیاز مجموعه حساب می‌شود."
                : "نظر از صفحه و محاسبه امتیاز کنار گذاشته می‌شود."}
            </p>
            <Reason />
            <Button
              type="submit"
              busy={busy}
              disabled={stale}
              variant={hidden ? "default" : "destructive"}
            >
              {hidden ? "بازگردانی نظر" : "پنهان کردن نظر"}
            </Button>
            {notice}
          </form>
        )}
      {rights.includes("audit.read") && <Audit target={"review:" + booking} />}
    </>
  );
}
