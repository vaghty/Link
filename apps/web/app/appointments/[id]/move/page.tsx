"use client";
import { useParams, useRouter } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { Frame, Interval } from "@/components/frame";
import { Recovery } from "@/components/recovery";
import { Picker } from "@/components/picker";
import { Button } from "@ui/button";
import { api, unwrap, message, type Dto } from "@/lib/api";
import { dateFa, toman } from "@/lib/format";
import { useCommand } from "@/lib/command";
export default function Move() {
  const booking = Number(useParams<{ id: string }>().id);
  const router = useRouter();
  const q = useQuery({
    queryKey: ["booking", booking],
    queryFn: async () =>
      unwrap(
        await api.GET("/bookings/{booking}", { params: { path: { booking } } }),
      ),
    gcTime: 0,
  });
  const [slot, setSlot] = useState<Dto["Slot"]>();
  const change = useCommand(
    async (body: Dto["Move"], header) =>
      unwrap(
        await api.POST("/bookings/{booking}/moves", {
          params: { path: { booking }, header },
          body,
        }),
      ),
    (p) => router.replace("/proposals/" + p.proposal),
  );
  const b = q.data;
  return (
    <Frame title="تغییر زمان" back={"/appointments/" + booking}>
      {!b || q.error ? (
        <Recovery error={q.error} retry={q.refetch} />
      ) : b.state !== "confirmed" || b.proposal ? (
        <p>امکان تغییر زمان وجود ندارد.</p>
      ) : (
        <>
          <div>
            <h2>وقت فعلی</h2>
            {dateFa(b.start)}، <Interval {...b} />
          </div>
          {slot ? (
            <>
              <div>
                <h2>وقت پیشنهادی</h2>
                {dateFa(slot.start)}، <Interval {...slot} />
              </div>
              <p>مبلغ ثابت {toman(b.rial)}</p>
              <p className="note">تا پذیرش، وقت قبلی برقرار است.</p>
              {change.error && (
                <p role="alert" className="error">
                  {message(change.error)}
                </p>
              )}
              <Button variant="outline" onClick={() => setSlot(undefined)}>
                انتخاب دوباره
              </Button>
              <Button
                busy={change.isPending}
                onClick={() =>
                  change.mutate({ start: slot.start, version: b.version })
                }
              >
                ارسال پیشنهاد تغییر زمان
              </Button>
            </>
          ) : (
            <Picker source={{ booking }} onPick={setSlot} />
          )}
        </>
      )}
    </Frame>
  );
}
