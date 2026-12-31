"use client";

import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import * as Dialog from "@radix-ui/react-dialog";
import { ChevronUp, ChevronDown, Trash2 } from "lucide-react";
import { Button } from "@ui/button";
import { api, unwrap, Problem, message, type Dto } from "@/lib/api";
import { dateFa, dayTehran, dayOffset, numberFa } from "@/lib/format";
import { useCommand } from "@/lib/command";
import { Recovery } from "@/components/recovery";

type Question = Dto["Question"];
type Hours = Dto["Hours"];
const kinds = {
  text: "متن",
  choice: "تک‌انتخابی",
  number: "عدد",
  photo: "تصویر خصوصی",
};
const week = {
  sat: "شنبه",
  sun: "یکشنبه",
  mon: "دوشنبه",
  tue: "سه‌شنبه",
  wed: "چهارشنبه",
  thu: "پنجشنبه",
  fri: "جمعه",
};

function EditFailure({ error }: { error: unknown }) {
  if (!error) return null;
  if (error instanceof Problem && error.status === 412)
    return (
      <>
        <p role="alert" className="error">
          نسخهٔ تازه‌ای ذخیره شده است. قبل از بارگیری، تغییرهای خودت را یادداشت
          کن.
        </p>
        <Button variant="outline" onClick={() => location.reload()}>
          کنار گذاشتن تغییرها و بارگیری دوباره
        </Button>
      </>
    );
  const problem = message(error).replace(
    /(\d{4}-\d{2}-\d{2}) (\d\d:\d\d)/g,
    (_, date, hour) =>
      dateFa(date) +
      " ساعت " +
      hour.replace(/\d/g, (d: string) => numberFa(Number(d))),
  );
  return (
    <p role="alert" className="error">
      {problem}
    </p>
  );
}

function questionError(q: Question) {
  if (!q.label.trim()) return "متن سؤال را وارد کن.";
  if (q.kind === "choice") {
    const choices = q.choices?.map((v) => v.trim());
    if (!choices?.length || choices.some((v) => !v))
      return "گزینهٔ خالی را کامل کن.";
    if (new Set(choices).size !== choices.length)
      return "گزینهٔ تکراری را بردار.";
  }
  if (
    q.kind === "number" &&
    q.minimum !== undefined &&
    q.maximum !== undefined &&
    q.minimum > q.maximum
  )
    return "حداقل نباید بیشتر از حداکثر باشد.";
}

function Preview({ questions }: { questions: Question[] }) {
  return (
    <Dialog.Root>
      <Dialog.Trigger asChild>
        <Button variant="outline">پیش‌نمایش</Button>
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 bg-slate-950/30" />
        <Dialog.Content className="sheet" dir="rtl">
          <Dialog.Title>پیش‌نمایش فرم</Dialog.Title>
          <Dialog.Description>
            قیمت و زمان را بعد از بررسی برایت می‌فرستیم.
          </Dialog.Description>
          {questions.map((q) => (
            <label key={q.key}>
              {q.label || "سؤال بدون متن"} {q.unit}{" "}
              {q.required ? "" : "(اختیاری)"}
              {q.kind === "text" ? (
                <textarea />
              ) : q.kind === "choice" ? (
                <select>
                  <option>انتخاب کن</option>
                  {q.choices?.map((v, i) => (
                    <option key={i}>{v}</option>
                  ))}
                </select>
              ) : q.kind === "photo" ? (
                <small>تصویر خصوصی، JPEG یا PNG تا پنج مگابایت</small>
              ) : (
                <input type="number" min={q.minimum} max={q.maximum} />
              )}
            </label>
          ))}
          <Dialog.Close asChild>
            <Button>بازگشت به ویرایش</Button>
          </Dialog.Close>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}

function Questions({ bid, initial }: { bid: number; initial: Dto["Form"] }) {
  const [draft, set] = useState(initial);
  const { questions } = draft;
  const save = useCommand(
    async (body: Dto["Form"], headers) =>
      unwrap(
        await api.PUT("/owner/{bid}/form", {
          params: {
            path: { bid },
            header: { ...headers, "If-Match": String(body.version) },
          },
          body,
        }),
      ),
    set,
  );
  function update(changes: Partial<Dto["Form"]>) {
    save.reset();
    set({ ...draft, ...changes });
  }
  function move(index: number, delta: number) {
    const next = [...questions];
    const [item] = next.splice(index, 1);
    next.splice(index + delta, 0, item);
    update({ questions: next });
  }
  function add() {
    const item: Question = {
      key: crypto.randomUUID(),
      kind: "text",
      required: false,
      label: "",
    };
    update({ questions: [...questions, item] });
  }
  const blocked =
    questions.length === 0 || questions.some((q) => !!questionError(q));
  return (
    <>
      <fieldset disabled={save.isPending}>
        <label className="flex min-h-11 items-center gap-3">
          <input
            type="checkbox"
            checked={draft.active}
            onChange={(e) => update({ active: e.target.checked })}
          />
          درخواست اختصاصی می‌پذیرم
        </label>
        {!draft.active && (
          <p>غیرفعال کردن فرم فقط جلوی درخواست‌های تازه را می‌گیرد.</p>
        )}
        {questions.map((q, i) => {
          function patch(values: Partial<Question>) {
            update({
              questions: questions.map((row, k) =>
                i === k ? { ...row, ...values } : row,
              ),
            });
          }
          const error = questionError(q);
          return (
            <fieldset className="border-t border-slate-200 pt-2" key={q.key}>
              <legend>سؤال {numberFa(i + 1)}</legend>
              <label>
                متن سؤال
                <input
                  value={q.label}
                  onChange={(e) => patch({ label: e.target.value })}
                />
              </label>
              <label>
                نوع پاسخ
                <select
                  value={q.kind}
                  onChange={(e) => {
                    const kind = e.target.value as Question["kind"];
                    patch({
                      kind,
                      choices: kind === "choice" ? [""] : undefined,
                      unit: undefined,
                      minimum: undefined,
                      maximum: undefined,
                    });
                  }}
                >
                  {Object.entries(kinds).map(([value, label]) => (
                    <option key={value} value={value}>
                      {label}
                    </option>
                  ))}
                </select>
              </label>
              {q.kind === "choice" && (
                <label>
                  هر گزینه روی یک خط
                  <textarea
                    value={q.choices?.join("\n") || ""}
                    onChange={(e) =>
                      patch({ choices: e.target.value.split("\n") })
                    }
                  />
                </label>
              )}
              {q.kind === "number" && (
                <>
                  <label>
                    واحد اندازه‌گیری
                    <input
                      value={q.unit || ""}
                      onChange={(e) =>
                        patch({ unit: e.target.value || undefined })
                      }
                    />
                  </label>
                  <div className="grid grid-cols-2 gap-2">
                    {(["minimum", "maximum"] as const).map((bound) => (
                      <label key={bound}>
                        {bound === "minimum" ? "حداقل" : "حداکثر"}
                        <input
                          type="number"
                          value={q[bound] ?? ""}
                          onChange={(e) =>
                            patch({
                              [bound]:
                                e.target.value === ""
                                  ? undefined
                                  : e.target.valueAsNumber,
                            })
                          }
                        />
                      </label>
                    ))}
                  </div>
                </>
              )}
              {error && (
                <p role="alert" className="error">
                  {error}
                </p>
              )}
              <div className="line">
                <label className="flex min-h-11 items-center gap-3">
                  <input
                    type="checkbox"
                    checked={q.required}
                    onChange={(e) => patch({ required: e.target.checked })}
                  />
                  اجباری
                </label>
                <div className="flex gap-1">
                  <button
                    aria-label="انتقال به بالا"
                    disabled={i === 0}
                    onClick={() => move(i, -1)}
                  >
                    <ChevronUp />
                  </button>
                  <button
                    aria-label="انتقال به پایین"
                    disabled={i === questions.length - 1}
                    onClick={() => move(i, 1)}
                  >
                    <ChevronDown />
                  </button>
                  <button
                    aria-label="حذف سؤال"
                    onClick={() =>
                      update({ questions: questions.filter((_, k) => i !== k) })
                    }
                  >
                    <Trash2 size={19} />
                  </button>
                </div>
              </div>
            </fieldset>
          );
        })}
        <Button variant="ghost" className="bg-blue-50" onClick={add}>
          افزودن سؤال
        </Button>
        {!!questions.length && <Preview questions={questions} />}
      </fieldset>
      <EditFailure error={save.error} />
      {save.isSuccess && (
        <p className="note" role="status">
          فرم ذخیره شد.
        </p>
      )}
      <Button
        disabled={blocked}
        busy={save.isPending}
        onClick={() => save.mutate(draft)}
      >
        ذخیره فرم
      </Button>
    </>
  );
}

function FormEditor({ bid }: { bid: number }) {
  const query = useQuery({
    queryKey: ["owner", "form", bid],
    gcTime: 0,
    queryFn: async ({ signal }) => {
      const response = await api.GET("/owner/{bid}/form", {
        params: { path: { bid } },
        signal,
      });
      if (response.response.status === 404) {
        unwrap(
          await api.GET("/owner/{bid}", { params: { path: { bid } }, signal }),
        );
        return { version: 0, questions: [], active: false };
      }
      return unwrap(response);
    },
  });
  if (query.error || !query.data)
    return <Recovery error={query.error} retry={query.refetch} />;
  return <Questions bid={bid} initial={query.data} />;
}

function windowError(windows: string[]) {
  const sorted = [...windows].sort();
  let last = "";
  for (const range of sorted) {
    const [start, end] = range.split("-");
    if (!start || !end || end <= start)
      return "پایان هر بازه باید بعد از شروع آن باشد.";
    if (start < last) return "بازه‌های این روز هم‌پوشانی دارند.";
    last = end;
  }
}

function Windows({
  label,
  values,
  change,
}: {
  label: string;
  values: string[];
  change: (value: string[]) => void;
}) {
  const problem = windowError(values);
  return (
    <fieldset className="border-t border-slate-200 pt-3">
      <legend>{label}</legend>
      {!values.length && <p>تعطیل</p>}
      {values.map((range, i) => {
        const [start, end] = range.split("-");
        function replace(next: string) {
          change(values.map((v, index) => (index === i ? next : v)));
        }
        return (
          <div
            key={i}
            className="grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)_44px] items-end gap-2"
          >
            <label>
              از
              <input
                type="time"
                dir="ltr"
                className="min-w-0 !px-1"
                value={start}
                onChange={(e) => replace(e.target.value + "-" + end)}
              />
            </label>
            <label>
              تا
              <input
                type="time"
                dir="ltr"
                className="min-w-0 !px-1"
                value={end === "24:00" ? "00:00" : end}
                onChange={(e) =>
                  replace(
                    start +
                      "-" +
                      (e.target.value === "00:00" ? "24:00" : e.target.value),
                  )
                }
              />
            </label>
            <button
              aria-label={"حذف بازه " + numberFa(i + 1) + " " + label}
              onClick={() => change(values.filter((_, k) => k !== i))}
            >
              <Trash2 size={20} />
            </button>
          </div>
        );
      })}
      {problem && (
        <p role="alert" className="error">
          {problem}
        </p>
      )}
      <button
        className="justify-self-start"
        aria-label={"افزودن بازه " + label}
        onClick={() => change([...values, "09:00-17:00"])}
      >
        افزودن بازه
      </button>
    </fieldset>
  );
}

function Schedule({ bid, initial }: { bid: number; initial: Dto["Schedule"] }) {
  const [draft, set] = useState(initial);
  const [day, select] = useState(() => dayTehran());
  const save = useCommand(
    async (body: Dto["Schedule"], header) =>
      unwrap(
        await api.PUT("/owner/{bid}/schedule", {
          params: {
            path: { bid },
            header: { ...header, "If-Match": String(body.version) },
          },
          body,
        }),
      ),
    set,
  );
  function change(key: "weekly" | "exceptions", entry: Hours, remove = false) {
    const rest = draft[key].filter((v) => v.day !== entry.day);
    const next = (remove ? rest : [...rest, entry]).sort((a, b) =>
      a.day.localeCompare(b.day),
    );
    save.reset();
    set({ ...draft, [key]: next });
  }
  const invalid = [...draft.weekly, ...draft.exceptions].some(
    (v) => !!windowError(v.windows),
  );
  const existing = draft.exceptions.some((e) => e.day === day);
  return (
    <>
      <p>ساعت‌ها به وقت تهران هستند. پایان در ساعت ۰۰:۰۰ یعنی انتهای روز.</p>
      <fieldset disabled={save.isPending}>
        {Object.entries(week).map(([day, label]) => (
          <Windows
            key={day}
            label={label}
            values={draft.weekly.find((v) => v.day === day)?.windows || []}
            change={(windows) => change("weekly", { day, windows })}
          />
        ))}
        <h2>استثناها</h2>
        <p>
          روزهای استثنا جای برنامهٔ هفتگی همان روز را می‌گیرند. بدون بازه، روز
          تعطیل است.
        </p>
        <div className="line">
          <button onClick={() => select(dayOffset(day, -1))}>روز قبل</button>
          <strong>{dateFa(day)}</strong>
          <button onClick={() => select(dayOffset(day, 1))}>روز بعد</button>
        </div>
        <Button
          variant="outline"
          disabled={existing}
          onClick={() => change("exceptions", { day, windows: [] })}
        >
          {existing ? "استثنا ثبت شده" : "افزودن استثنا"}
        </Button>
        {draft.exceptions.map((entry) => (
          <section className="stack" key={entry.day}>
            <Windows
              label={dateFa(entry.day)}
              values={entry.windows}
              change={(windows) =>
                change("exceptions", { day: entry.day, windows })
              }
            />
            <button onClick={() => change("exceptions", entry, true)}>
              حذف استثنا
            </button>
          </section>
        ))}
      </fieldset>
      <EditFailure error={save.error} />
      {save.isSuccess && (
        <p role="status" className="note">
          ساعت کاری ذخیره شد.
        </p>
      )}
      <Button
        busy={save.isPending}
        disabled={invalid}
        onClick={() => save.mutate(draft)}
      >
        ذخیره ساعت کاری
      </Button>
    </>
  );
}
function ScheduleEditor({ bid }: { bid: number }) {
  const query = useQuery({
    queryKey: ["owner", "schedule", bid],
    gcTime: 0,
    queryFn: async ({ signal }) =>
      unwrap(
        await api.GET("/owner/{bid}/schedule", {
          params: { path: { bid } },
          signal,
        }),
      ),
  });
  if (query.error || !query.data)
    return <Recovery error={query.error} retry={query.refetch} />;
  return <Schedule bid={bid} initial={query.data} />;
}
export function Builder({
  bid,
  section,
}: {
  bid: number;
  section: string;
  id: string;
}) {
  return section === "form" ? (
    <FormEditor key={bid} bid={bid} />
  ) : (
    <ScheduleEditor key={bid} bid={bid} />
  );
}
