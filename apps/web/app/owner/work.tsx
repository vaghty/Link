"use client";

import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import Image from "next/image";
import { ArrowRight, ArrowLeft, ChevronLeft } from "lucide-react";
import { Interval, Summary } from "@/components/frame";
import { Picker } from "@/components/picker";
import { Recovery } from "@/components/recovery";
import { api, Problem, message, unwrap, type Dto } from "@/lib/api";
import {
  dateFa,
  timeFa,
  numberFa,
  dayOffset,
  dayTehran,
  dayFa,
  digits,
} from "@/lib/format";
import { useCommand } from "@/lib/command";
import { Button } from "@ui/button";

type Props = { bid: number; section: string; id: string };
const statuses = {
  confirmed: "قطعی",
  cancelled: "لغو شده",
  absent: "عدم حضور",
  done: "انجام شده",
  pending: "در انتظار بررسی",
  offered: "پیشنهاد ارسال شده",
  expired: "نیازمند پیشنهاد تازه",
  declined: "رد شده",
  withdrawn: "پس گرفته شده",
  booked: "نوبت قطعی",
};
const subscriptions: Record<string, string> = {
  active: "فعال",
  expired: "پایان یافته",
  grace: "مهلت تمدید",
  suspended: "معلق",
  draft: "پیش‌نویس",
  inactive: "غیرفعال",
};

// Follow only opaque cursors from the API. Never send a session to a URL
// supplied by a response header.
function nextCursor(response: Response) {
  const next = response.headers
    .get("Link")
    ?.match(/<([^>]+)>; rel="next"/)?.[1];
  return next
    ? new URL(next, location.origin).searchParams.get("cursor") || undefined
    : undefined;
}
function useInbox(bid: number) {
  return useQuery({
    queryKey: ["owner-inbox", bid],
    queryFn: async ({ signal }) => {
      const rows: Dto["Request"][] = [];
      let cursor: string | undefined;
      do {
        const result = await api.GET("/owner/{bid}/requests", {
          params: { path: { bid }, query: { cursor } },
          signal,
        });
        rows.push(...unwrap(result));
        cursor = nextCursor(result.response);
      } while (cursor);
      return rows;
    },
    gcTime: 0,
    refetchInterval: 30000,
  });
}
function actionable(request: Dto["Request"]) {
  return request.state === "pending" || request.state === "expired";
}
function Stamp({ at }: { at?: string }) {
  return at ? (
    <small>
      {dateFa(at)}، ساعت <bdi>{timeFa(at)}</bdi>
    </small>
  ) : null;
}
function Inbox({ bid }: { bid: number }) {
  const inbox = useInbox(bid);
  const [pending, filter] = useState(true);
  if (inbox.error || !inbox.data)
    return <Recovery error={inbox.error} retry={inbox.refetch} />;
  const rows = pending ? inbox.data.filter(actionable) : inbox.data;
  return (
    <>
      <nav className="actions" aria-label="نمای درخواست‌ها">
        {[true, false].map((value) => (
          <button
            key={String(value)}
            className={"choice " + (pending === value ? "primary" : "")}
            aria-pressed={pending === value}
            onClick={() => filter(value)}
          >
            {value ? "منتظر بررسی" : "همه"}
          </button>
        ))}
      </nav>
      {!rows.length && (
        <p role="status">
          {pending
            ? "درخواستی منتظر بررسی نیست."
            : "هنوز درخواستی دریافت نکردی."}
        </p>
      )}
      <ul>
        {rows.map((row) => (
          <li key={row.request} className="row justify-between">
            <div className="grid gap-1">
              <span className="w-fit rounded-full bg-blue-50 px-3 py-1 text-sm text-blue-800">
                {statuses[row.state]}
              </span>
              <strong>درخواست {numberFa(row.request)}</strong>
              <Stamp at={row.createdAt} />
            </div>
            <Button variant={actionable(row) ? "default" : "outline"} asChild>
              <Link
                prefetch={false}
                href={`/owner/requests/${row.request}?bid=${bid}`}
              >
                {actionable(row) ? "بررسی درخواست" : "مشاهده"}
              </Link>
            </Button>
          </li>
        ))}
      </ul>
    </>
  );
}

function Outcome({ booking: b }: { booking: Dto["Booking"] }) {
  const update = useCommand(
    async (outcome: Dto["Outcome"]["outcome"], header) =>
      unwrap(
        await api.POST("/bookings/{booking}/outcome", {
          params: { path: { booking: b.booking }, header },
          body: { version: b.version, outcome },
        }),
      ),
  );
  return (
    <div className="stack">
      <div className="actions">
        {(["done", "absent"] as const).map((value) => (
          <Button
            key={value}
            busy={update.isPending}
            variant={value === "done" ? "default" : "outline"}
            onClick={() => {
              if (
                confirm(
                  `نتیجهٔ «${b.title}» به صورت «${statuses[value]}» ثبت شود؟`,
                )
              )
                update.mutate(value);
            }}
          >
            {statuses[value]}
          </Button>
        ))}
      </div>
      {update.error && (
        <p role="alert" className="error">
          {message(update.error)}
        </p>
      )}
    </div>
  );
}

function Agenda({ bid, today }: { bid: number; today: boolean }) {
  const [day, setDay] = useState(() => dayTehran());
  const [choose, toggle] = useState(false);
  const inbox = useInbox(bid);
  const sub = useQuery({
    queryKey: ["owner-subscription", bid],
    enabled: today,
    gcTime: 0,
    queryFn: async ({ signal }) =>
      unwrap(
        await api.GET("/owner/{bid}/subscription", {
          params: { path: { bid } },
          signal,
        }),
      ),
  });
  const bookings = useQuery({
    queryKey: ["owner-day", bid, day],
    gcTime: 0,
    refetchInterval: 30000,
    queryFn: async ({ signal }) => {
      let cursor: string | undefined;
      const items: Dto["Booking"][] = [];
      do {
        const result = await api.GET("/owner/{bid}/bookings", {
          params: { path: { bid }, query: { day, cursor } },
          signal,
        });
        items.push(...unwrap(result));
        cursor = nextCursor(result.response);
      } while (cursor);
      return { items, clock: Date.now() };
    },
  });
  const count = inbox.data?.filter(actionable).length;
  const b = bookings.data;
  const nearest = b?.items.find(
    (v) => v.state === "confirmed" && Date.parse(v.end) > b.clock,
  );
  const rows = b?.items.filter((v) => v !== nearest || !today);
  return (
    <>
      <div className="line">
        {!today && (
          <button
            aria-label="روز قبل"
            onClick={() => setDay(dayOffset(day, -1))}
          >
            <ArrowRight />
          </button>
        )}
        <h2>{dateFa(day)}</h2>
        {!today && (
          <button
            aria-label="روز بعد"
            onClick={() => setDay(dayOffset(day, 1))}
          >
            <ArrowLeft />
          </button>
        )}
        {today && (
          <Link href={`/owner/subscription?bid=${bid}`}>
            اشتراک{" "}
            {sub.data && !sub.error ? subscriptions[sub.data.status] : ""}
          </Link>
        )}
      </div>
      {!today && (
        <>
          <Button
            variant="outline"
            aria-expanded={choose}
            onClick={() => toggle(!choose)}
          >
            انتخاب روز
          </Button>
          {choose && (
            <section className="stack">
              <div className="line">
                <button onClick={() => setDay(dayOffset(day, -7))}>
                  هفتهٔ قبل
                </button>
                <button onClick={() => setDay(dayTehran())}>امروز</button>
                <button onClick={() => setDay(dayOffset(day, 7))}>
                  هفتهٔ بعد
                </button>
              </div>
              <div className="grid grid-cols-4 gap-2">
                {Array.from({ length: 7 }, (_, index) =>
                  dayOffset(day, index - ((new Date(day).getUTCDay() + 1) % 7)),
                ).map((value) => (
                  <button
                    key={value}
                    className={"choice " + (value === day ? "primary" : "")}
                    aria-label={dateFa(value)}
                    aria-pressed={value === day}
                    onClick={() => {
                      setDay(value);
                      toggle(false);
                    }}
                  >
                    <small className="text-inherit">
                      {dateFa(value).split(" ")[0]}
                    </small>
                    {dayFa(value)}
                  </button>
                ))}
              </div>
            </section>
          )}
        </>
      )}
      {bookings.error || !b ? (
        <Recovery error={bookings.error} retry={bookings.refetch} />
      ) : (
        <>
          {today && nearest && (
            <section className="stack border-y border-slate-200 py-4">
              <small>
                {Date.parse(nearest.start) > b.clock
                  ? "نوبت بعدی"
                  : "نوبت فعلی"}
              </small>
              <Link
                className="line text-slate-950"
                href={`/appointments/${nearest.booking}?bid=${bid}`}
              >
                <h2>{nearest.title}</h2>
                <Interval {...nearest} />
                <ChevronLeft aria-hidden />
              </Link>
            </section>
          )}
          {today && (
            <Link
              className="line border-b border-slate-200 pb-3 text-slate-950"
              href={`/owner/requests?bid=${bid}`}
            >
              <h2>درخواست‌های تازه</h2>
              {count !== undefined && !inbox.error && (
                <span className="rounded-full bg-blue-50 px-3 text-blue-800">
                  {numberFa(count)}
                </span>
              )}
              <ChevronLeft aria-hidden />
            </Link>
          )}
          {b.items.length === 0 && <p>برای این روز نوبتی ثبت نشده است.</p>}
          <ul>
            {rows?.map((item) => (
              <li className="border-b border-slate-200 py-2" key={item.booking}>
                <Link
                  className={
                    "line rounded-xl px-3 py-3 text-slate-950 " +
                    (item.state === "confirmed" ? "bg-blue-50" : "")
                  }
                  href={`/appointments/${item.booking}?bid=${bid}`}
                >
                  <Interval {...item} />
                  <strong>{item.title}</strong>
                  <small>{statuses[item.state]}</small>
                </Link>
                {item.state === "confirmed" &&
                  Date.parse(item.end) <= b.clock && <Outcome booking={item} />}
              </li>
            ))}
          </ul>
          {(!today || !b.items.length) && (
            <Link href={`/owner/hours?bid=${bid}`}>ویرایش ساعت کاری</Link>
          )}
        </>
      )}
      {today && (
        <Button className="mt-auto" asChild>
          <Link href={`/owner/calendar?bid=${bid}`}>برنامه امروز</Link>
        </Button>
      )}
    </>
  );
}

function Attachment({ media }: { media: string }) {
  const [show, toggle] = useState(false);
  const file = useQuery({
    queryKey: ["private-file", media],
    enabled: show,
    gcTime: 0,
    queryFn: async ({ signal }) => {
      const value = unwrap(
        await api.GET("/media/{media}", {
          params: { path: { media } },
          signal,
        }),
      );
      const target = new URL(value.url);
      if (
        target.origin !== location.origin ||
        !target.pathname.startsWith("/v1/files/")
      )
        throw new Error();
      return target.pathname;
    },
  });
  return (
    <>
      <button onClick={() => toggle(!show)} aria-expanded={show}>
        {show ? "بستن تصویر" : "مشاهده تصویر خصوصی"}
      </button>
      {show &&
        (file.error || !file.data ? (
          <Recovery error={file.error} retry={file.refetch} />
        ) : (
          <Image
            src={file.data}
            alt="تصویر مرجع درخواست"
            width={420}
            height={420}
            className="h-auto max-w-full"
            unoptimized
          />
        ))}
    </>
  );
}

function Detail({ bid, request }: { bid: number; request: number }) {
  const q = useQuery({
    queryKey: ["owner-request", bid, request],
    gcTime: 0,
    refetchInterval: 15000,
    queryFn: async ({ signal }) => {
      const value = unwrap(
        await api.GET("/requests/{request}", {
          params: { path: { request } },
          signal,
        }),
      );
      if (value.bid !== bid)
        throw new Problem(404, "NOT_FOUND", "درخواست در دسترس نیست.");
      return value;
    },
  });
  const item = q.data;
  if (q.error || !item) return <Recovery error={q.error} retry={q.refetch} />;
  return (
    <>
      <div className="line">
        <h2>درخواست {numberFa(item.request)}</h2>
        <span>{statuses[item.state]}</span>
      </div>
      <Stamp at={item.createdAt} />
      <dl>
        {item.questions?.map((field) => {
          const value = item.answers[field.key];
          return (
            <div className="row justify-between" key={field.key}>
              <dt>{field.label}</dt>
              <dd>
                {field.kind === "photo" && typeof value === "string" ? (
                  <Attachment media={value} />
                ) : typeof value === "number" ? (
                  numberFa(value) + " " + (field.unit || "")
                ) : (
                  String(value ?? "—")
                )}
              </dd>
            </div>
          );
        })}
      </dl>
      {item.reason && <p>{item.reason}</p>}
      {item.proposal && (
        <Link href={"/proposals/" + item.proposal}>مشاهده پیشنهاد</Link>
      )}
      {(actionable(item) || item.state === "offered") && (
        <Composer item={item} refresh={q.refetch} />
      )}
      <Link href={`/owner/requests?bid=${bid}`}>بازگشت به صندوق</Link>
    </>
  );
}

function Composer({
  item,
  refresh,
}: {
  item: Dto["Request"];
  refresh: () => void;
}) {
  const [step, setStep] = useState<"edit" | "time" | "review" | "decline">(
    "edit",
  );
  const [title, describe] = useState("");
  const [price, charge] = useState("");
  const [duration, setDuration] = useState("");
  const [reason, setReason] = useState("");
  const [slot, choose] = useState<Dto["Slot"]>();
  const request = item.request,
    minutes = Number(duration);
  const rial = Number(price) * 10;
  const valid =
    title.trim() !== "" &&
    /^\d+$/.test(price) &&
    Number.isSafeInteger(rial) &&
    rial > 0 &&
    /^\d+$/.test(duration) &&
    minutes > 0 &&
    minutes <= 1440;
  const proposal = useCommand(async (body: Dto["Quote"], header) =>
    unwrap(
      await api.POST("/requests/{request}/quotes", {
        params: { path: { request }, header },
        body,
      }),
    ),
  );
  const decline = useCommand(async (body: Dto["Reason"], header) =>
    unwrap(
      await api.POST("/requests/{request}/decline", {
        params: { path: { request }, header },
        body,
      }),
    ),
  );
  const error = proposal.error || decline.error;
  const busy = proposal.isPending || decline.isPending;
  if (proposal.data)
    return (
      <section role="status" className="note">
        پیشنهاد ارسال شد. مهلت پاسخ <Stamp at={proposal.data.deadline} />
      </section>
    );
  if (decline.isSuccess) return <p role="status">درخواست رد شد.</p>;
  function edit() {
    proposal.reset();
    decline.reset();
    setStep("edit");
  }
  function send() {
    if (!slot || !valid) return;
    proposal.mutate(
      { title: title.trim(), start: slot.start, minutes, rial },
      {
        onError(e) {
          if (e instanceof Problem && e.code === "SLOT_TAKEN") {
            choose(undefined);
            setStep("time");
          }
          if (e instanceof Problem && e.code === "STATE_CHANGED") refresh();
        },
      },
    );
  }
  return (
    <>
      {error && (
        <p role="alert" className="error">
          {message(error)}
        </p>
      )}
      {step === "decline" ? (
        <>
          <label>
            دلیل رد درخواست
            <textarea
              value={reason}
              onChange={(e) => setReason(e.target.value)}
            />
          </label>
          <Button variant="outline" disabled={busy} onClick={edit}>
            بازگشت
          </Button>
          <Button
            variant="destructive"
            busy={busy}
            disabled={!reason.trim()}
            onClick={() =>
              decline.mutate({ reason: reason.trim() }, { onError: refresh })
            }
          >
            تأیید رد درخواست
          </Button>
        </>
      ) : step === "time" ? (
        <>
          <Button variant="outline" onClick={edit}>
            ویرایش مشخصات
          </Button>
          <Picker
            source={{ bid: item.bid, minutes }}
            onPick={(value) => {
              choose(value);
              proposal.reset();
              setStep("review");
            }}
          />
        </>
      ) : step === "review" && slot ? (
        <>
          <h2>پیش‌نمایش پیشنهاد</h2>
          <Summary title={title} rial={rial} {...slot} />
          <p>{numberFa(minutes)} دقیقه</p>
          {item.state === "offered" && (
            <p className="note">با ارسال، پیشنهاد قبلی جایگزین می‌شود.</p>
          )}
          <Button variant="outline" disabled={busy} onClick={edit}>
            ویرایش مشخصات
          </Button>
          <Button busy={busy} onClick={send}>
            ارسال پیشنهاد
          </Button>
        </>
      ) : (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (valid) setStep("time");
          }}
        >
          <h2>
            {item.state === "offered" ? "جایگزینی پیشنهاد" : "مشخصات پیشنهاد"}
          </h2>
          <label>
            شرح کار
            <textarea
              required
              value={title}
              onChange={(e) => describe(e.target.value)}
            />
          </label>
          <label>
            مبلغ نهایی به تومان
            <input
              required
              inputMode="numeric"
              value={price}
              onChange={(e) =>
                charge(digits(e.target.value).replaceAll(/[,٬]/g, ""))
              }
            />
          </label>
          <label>
            مدت به دقیقه
            <input
              required
              inputMode="numeric"
              value={duration}
              onChange={(e) => setDuration(digits(e.target.value))}
            />
          </label>
          {duration && price && !valid && (
            <small>
              شرح کار، مبلغ صحیح مثبت و مدت یک تا ۱۴۴۰ دقیقه را بررسی کن.
            </small>
          )}
          <Button type="submit" disabled={!valid}>
            انتخاب زمان و پیش‌نمایش
          </Button>
          <Button variant="ghost" onClick={() => setStep("decline")}>
            رد درخواست
          </Button>
        </form>
      )}
    </>
  );
}

export function Work({ bid, section, id }: Props) {
  if (section === "requests")
    return id ? <Detail bid={bid} request={Number(id)} /> : <Inbox bid={bid} />;
  return <Agenda bid={bid} today={section === "today"} />;
}
