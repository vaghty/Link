"use client";
import { useParams } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useState, useRef } from "react";
import { CircleCheck } from "lucide-react";
import * as Dialog from "@radix-ui/react-dialog";
import { Frame, Summary } from "@/components/frame";
import { Recovery } from "@/components/recovery";
import { Button } from "@ui/button";
import { api, unwrap, message, type Dto } from "@/lib/api";
import { numberFa } from "@/lib/format";
import { useCommand } from "@/lib/command";
function Cancel({ b }: { b: Dto["Booking"] }) {
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const back = useRef<HTMLButtonElement>(null);
  const cancel = useCommand(
    async (body: Dto["Cancel"], header) =>
      unwrap(
        await api.POST("/bookings/{booking}/cancel", {
          params: { path: { booking: b.booking }, header },
          body,
        }),
      ),
    () => setOpen(false),
  );
  return (
    <Dialog.Root open={open} onOpenChange={setOpen}>
      <Dialog.Trigger asChild>
        <Button variant="outline">لغو نوبت</Button>
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 bg-slate-950/40" />
        <Dialog.Content
          className="sheet"
          dir="rtl"
          onOpenAutoFocus={(e) => {
            e.preventDefault();
            back.current?.focus();
          }}
        >
          <Dialog.Title className="text-2xl font-extrabold">
            لغو نوبت
          </Dialog.Title>
          <Dialog.Description>این نوبت لغو شود؟</Dialog.Description>
          <Summary {...b} name={b.businessName} />
          <label>
            علت لغو (اختیاری)
            <textarea
              value={reason}
              onChange={(e) => setReason(e.target.value)}
            />
          </label>
          {cancel.error && (
            <p role="alert" className="error">
              {message(cancel.error)}
            </p>
          )}
          <div className="actions">
            <Button
              busy={cancel.isPending}
              variant="destructive"
              onClick={() =>
                cancel.mutate({
                  version: b.version,
                  reason: reason.trim() || undefined,
                })
              }
            >
              لغو نوبت
            </Button>
            <Dialog.Close asChild>
              <button className="btn" ref={back}>
                بازگشت
              </button>
            </Dialog.Close>
          </div>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
function Review({ booking }: { booking: number }) {
  const [stars, setStars] = useState(0);
  const [body, setBody] = useState("");
  const save = useCommand(async (data: Dto["ReviewInput"], header) =>
    unwrap(
      await api.PUT("/bookings/{booking}/review", {
        params: { path: { booking }, header },
        body: data,
      }),
    ),
  );
  const remove = useCommand(
    async (id: number, header) =>
      unwrap(
        await api.DELETE("/bookings/{booking}/review", {
          params: { path: { booking: id }, header },
        }),
      ),
    () => save.reset(),
  );
  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        save.mutate({ stars, body: body.trim() || undefined });
      }}
    >
      <fieldset>
        <legend>امتیاز</legend>
        <div className="grid grid-cols-5 gap-2">
          {[1, 2, 3, 4, 5].map((n) => (
            <label key={n} className="choice">
              <input
                className="sr-only"
                name="stars"
                type="radio"
                onChange={() => setStars(n)}
                checked={stars === n}
              />
              {numberFa(n)}
            </label>
          ))}
        </div>
      </fieldset>
      <label>
        نظر شما
        <textarea value={body} onChange={(e) => setBody(e.target.value)} />
      </label>
      <Button busy={save.isPending} disabled={!stars} type="submit">
        ثبت نظر
      </Button>
      <Button
        variant="outline"
        busy={remove.isPending}
        onClick={() => {
          if (confirm("نظر حذف شود؟")) remove.mutate(booking);
        }}
      >
        حذف نظر من
      </Button>
      {save.isSuccess && <p role="status">نظر ثبت شد.</p>}
      {remove.isSuccess && !save.isSuccess && <p role="status">نظر حذف شد.</p>}
      {(save.error || remove.error) && (
        <p role="alert">{message(save.error || remove.error)}</p>
      )}
    </form>
  );
}
export default function Appointment() {
  const booking = Number(useParams<{ id: string }>().id);
  const q = useQuery({
    queryKey: ["booking", booking],
    queryFn: async () =>
      unwrap(
        await api.GET("/bookings/{booking}", { params: { path: { booking } } }),
      ),
    gcTime: 0,
  });
  const b = q.data;
  if (!b || q.error)
    return (
      <Frame title="جزئیات نوبت" back="/me">
        <Recovery error={q.error} retry={q.refetch} />
      </Frame>
    );
  const title = {
    confirmed: "نوبتت ثبت شد",
    cancelled: "نوبت لغو شده",
    absent: "عدم حضور",
    done: "انجام شده",
  }[b.state];
  return (
    <Frame title="" back="/me">
      {b.state === "confirmed" && (
        <CircleCheck
          size={76}
          color="#2046ed"
          className="mx-auto"
          aria-hidden
        />
      )}
      <h1 className="text-center">{title}</h1>
      <p className="text-center">کد پیگیری {numberFa(b.booking)}</p>
      <Summary {...b} name={b.businessName} />
      {b.state === "confirmed" && (
        <>
          {b.proposal ? (
            <Link href={"/proposals/" + b.proposal}>پیشنهاد تغییر زمان</Link>
          ) : (
            <Button asChild>
              <Link href={"/appointments/" + booking + "/move"}>
                تغییر زمان
              </Link>
            </Button>
          )}
          <Cancel b={b} />
        </>
      )}
      {b.state === "done" && <Review booking={booking} />}
    </Frame>
  );
}
