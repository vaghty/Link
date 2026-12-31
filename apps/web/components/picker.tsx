"use client";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { dayTehran, dayFa, dateFa, dayOffset, timeFa } from "@/lib/format";
import { api, unwrap, type Dto } from "@/lib/api";
import { Recovery } from "./recovery";
import { Interval } from "./frame";
import { Button } from "@ui/button";
type Source =
  | { booking: number }
  | { bid: number; minutes: number }
  | { slug: string; service: Dto["Service"] };
async function slots(source: Source, day: string, signal: AbortSignal) {
  if ("booking" in source)
    return unwrap(
      await api.GET("/bookings/{booking}/availability", {
        params: { path: source, query: { day } },
        signal,
      }),
    );
  if ("minutes" in source)
    return unwrap(
      await api.GET("/owner/{bid}/availability", {
        params: {
          path: { bid: source.bid },
          query: { day, minutes: source.minutes },
        },
        signal,
      }),
    );
  return unwrap(
    await api.GET("/pages/{slug}/slots", {
      params: {
        path: { slug: source.slug },
        query: {
          day,
          service: source.service.service,
          sid: source.service.sid,
        },
      },
      signal,
    }),
  );
}
export function Picker({
  source,
  onPick,
}: {
  source: Source;
  onPick: (slot: Dto["Slot"]) => void;
}) {
  const [first] = useState(() => dayTehran());
  const [from, setFrom] = useState(first);
  const [day, setDay] = useState(first);
  const [selected, select] = useState("");
  const times = useQuery({
    queryKey: ["slots", source, day],
    queryFn: ({ signal }) => slots(source, day, signal),
    gcTime: 0,
  });
  const chosen = times.data?.find((slot) => slot.start === selected);
  function change(d: string) {
    setDay(d);
    select("");
  }
  function step(offset: number) {
    const candidate = dayOffset(from, offset);
    const d = candidate < first ? first : candidate;
    setFrom(d);
    change(d);
  }
  return (
    <>
      <div className="line">
        <button disabled={from === first} onClick={() => step(-5)}>
          قبلی
        </button>
        <h2>{dateFa(day)}</h2>
        <button onClick={() => step(5)}>بعدی</button>
      </div>
      <div className="grid grid-cols-5 gap-2">
        {Array.from({ length: 5 }, (_, i) => dayOffset(from, i)).map((d) => (
          <button
            key={d}
            className={"choice " + (day === d ? "primary" : "")}
            aria-label={dateFa(d)}
            aria-pressed={day === d}
            onClick={() => change(d)}
          >
            {dayFa(d)}
          </button>
        ))}
      </div>
      {times.error || !times.data ? (
        <Recovery error={times.error} retry={times.refetch} />
      ) : times.data.length === 0 ? (
        <div className="stack">
          <p>در این روز ساعت خالی نداریم.</p>
          <Button
            variant="outline"
            onClick={() => {
              const d = dayOffset(day, 1);
              change(d);
              setFrom(d);
            }}
          >
            دیدن روز بعد
          </Button>
        </div>
      ) : (
        <fieldset>
          <legend className="mb-3">ساعت آزاد به وقت تهران</legend>
          <div className="chips">
            {times.data.map((slot) => (
              <label className="choice" key={slot.start}>
                <input
                  type="radio"
                  className="sr-only"
                  name="slot"
                  checked={slot.start === selected}
                  onChange={() => select(slot.start)}
                />
                <bdi>{timeFa(slot.start)}</bdi>
              </label>
            ))}
          </div>
        </fieldset>
      )}
      <div className="bottom stack">
        {chosen && (
          <p className="note" role="status">
            {dateFa(chosen.start)}، <Interval {...chosen} />
          </p>
        )}
        <Button
          disabled={!chosen || times.isFetching || !!times.error}
          onClick={() => chosen && onPick(chosen)}
        >
          ادامه
        </Button>
      </div>
    </>
  );
}
