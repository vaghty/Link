"use client";
import { useState } from "react";
import Link from "next/link";
import { Button } from "@ui/button";
import { api, intent, unwrap, message, Problem, type Dto } from "@/lib/api";
import { useFlow } from "@/lib/store";
import { digits } from "@/lib/format";
import { useCommand } from "@/lib/command";
import SignIn from "../verify/sign-in";
type Value = string | number | File;
async function upload(file: File, bid: number) {
  if (!["image/jpeg", "image/png"].includes(file.type) || file.size > 5242880)
    throw new Problem(
      422,
      "FILE",
      "تصویر باید JPEG یا PNG و حداکثر پنج مگابایت باشد.",
    );
  const target = unwrap(
    await api.POST("/media", {
      params: { header: intent() },
      body: { bid, bytes: file.size, mime: file.type, kind: "private" },
    }),
  );
  const url = new URL(target.put);
  if (url.origin !== location.origin) throw new Error();
  const response = await fetch(url, {
    method: "PUT",
    body: file,
    headers: { "Content-Type": file.type },
  });
  if (!response.ok) throw new Error();
  unwrap(
    await api.POST("/media/{media}/finish", {
      params: { path: { media: target.media }, header: intent() },
    }),
  );
  return target.media;
}
export default function CustomForm({
  page,
  form,
}: {
  page: Dto["PublicPage"];
  form: Dto["Form"];
}) {
  const actor = useFlow((s) => s.actor);
  const [review, setReview] = useState(false);
  const [answers, setAnswers] = useState<Record<string, Value>>({});
  const [version, setVersion] = useState(form);
  const [changing, setChanging] = useState(false);
  const [warning, warn] = useState("");
  const bid = page.business.bid;
  const submit = useCommand(async (body: Dto["Submission"], header) =>
    unwrap(await api.POST("/requests", { params: { header }, body })),
  );
  async function send() {
    setChanging(true);
    warn("");
    try {
      const output: Record<string, unknown> = {};
      for (const q of version.questions) {
        const answer = answers[q.key];
        if (answer instanceof File) {
          const id = await upload(answer, bid);
          output[q.key] = id;
          setAnswers((a) => ({ ...a, [q.key]: id }));
        } else if (answer !== undefined && answer !== "")
          output[q.key] =
            q.kind === "number" ? Number(digits(String(answer))) : answer;
      }
      submit.mutate({
        answers: output,
        bid,
        sid: page.sid,
        formVersion: version.version,
      });
    } catch (e) {
      warn(message(e));
    } finally {
      setChanging(false);
    }
  }
  async function refresh() {
    try {
      const current = unwrap(
        await api.GET("/pages/{slug}", {
          params: { path: { slug: page.business.slug } },
        }),
      ).form;
      if (!current?.active) {
        warn("این فرم دیگر فعال نیست.");
        return;
      }
      const keep: Record<string, Value> = {};
      current.questions.forEach((q) => {
        if (
          version.questions.some(
            (old) =>
              old.key === q.key &&
              old.label === q.label &&
              old.kind === q.kind &&
              old.unit === q.unit,
          ) &&
          (!q.choices || q.choices.includes(String(answers[q.key])))
        )
          keep[q.key] = answers[q.key];
      });
      setVersion(current);
      setAnswers(keep);
      setReview(false);
      submit.reset();
    } catch (e) {
      warn(message(e));
    }
  }
  if (submit.isSuccess)
    return (
      <>
        <h2>در انتظار بررسی</h2>
        <p>درخواستت ارسال شد. هنوز نوبتی ثبت نشده است.</p>
        <Link href="/me">نوبت‌های من</Link>
      </>
    );
  return (
    <>
      <p>قیمت و زمان را بعد از بررسی برایت می‌فرستیم.</p>
      {!review ? (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            setReview(true);
          }}
        >
          {version.questions.map((q) => {
            const change = (v: Value) =>
              setAnswers((a) => ({ ...a, [q.key]: v }));
            const value = String(answers[q.key] ?? "");
            return (
              <label key={q.key}>
                {q.label} {q.unit} {!q.required && " (اختیاری)"}
                {q.kind === "photo" ? (
                  <>
                    <small>عکس خصوصی، JPEG یا PNG تا پنج مگابایت</small>
                    <input
                      type="file"
                      required={q.required && !answers[q.key]}
                      accept="image/jpeg,image/png"
                      onChange={(e) => change(e.target.files?.[0] || "")}
                    />
                    {answers[q.key] && (
                      <button type="button" onClick={() => change("")}>
                        حذف تصویر
                      </button>
                    )}
                  </>
                ) : q.kind === "choice" ? (
                  <select
                    value={value}
                    required={q.required}
                    onChange={(e) => change(e.target.value)}
                  >
                    <option value="">انتخاب کن</option>
                    {q.choices?.map((v) => (
                      <option key={v}>{v}</option>
                    ))}
                  </select>
                ) : q.kind === "number" ? (
                  <input
                    inputMode="numeric"
                    pattern="[0-9۰-۹٠-٩]+"
                    value={value}
                    required={q.required}
                    onChange={(e) => change(e.target.value)}
                  />
                ) : (
                  <textarea
                    value={value}
                    required={q.required}
                    onChange={(e) => change(e.target.value)}
                  />
                )}
              </label>
            );
          })}
          <Button type="submit">مرور پاسخ‌ها</Button>
        </form>
      ) : (
        <>
          <dl>
            {version.questions.map((q) => (
              <div key={q.key} className="row justify-between">
                <dt>{q.label}</dt>
                <dd>
                  {q.kind === "photo"
                    ? answers[q.key]
                      ? "تصویر خصوصی"
                      : "بدون تصویر"
                    : String(answers[q.key] ?? "—")}
                </dd>
              </div>
            ))}
          </dl>
          <Button
            variant="outline"
            disabled={changing || submit.isPending}
            onClick={() => setReview(false)}
          >
            ویرایش پاسخ‌ها
          </Button>
          {actor ? (
            <Button busy={changing || submit.isPending} onClick={send}>
              ارسال درخواست
            </Button>
          ) : (
            <SignIn onLogin={() => setReview(true)} />
          )}
          {submit.error && (
            <p role="alert" className="error">
              {message(submit.error)}
            </p>
          )}
          {submit.error instanceof Problem &&
            [409, 412].includes(submit.error.status) && (
              <Button variant="outline" onClick={refresh}>
                بررسی نسخه تازه
              </Button>
            )}
        </>
      )}
      {warning && (
        <p role="alert" className="error">
          {warning}
        </p>
      )}
    </>
  );
}
