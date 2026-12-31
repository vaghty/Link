"use client";
import { useRef, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { Frame, Summary } from "@/components/frame";
import { api, unwrap, intent, message, Problem } from "@/lib/api";
import { useFlow } from "@/lib/store";
import { Button } from "@ui/button";
export default function Confirm() {
  const { draft } = useFlow((s) => s);
  const key = useRef<ReturnType<typeof intent> | null>(null);
  const [busy, wait] = useState(false);
  const [error, setError] = useState<unknown>();
  const client = useQueryClient();
  const router = useRouter();
  if (!draft?.slot)
    return (
      <Frame title="مرور نهایی" back="/me">
        <p>
          اگر قبلاً ثبت کرده‌ای، نوبت‌های من را بررسی کن. برای ثبت تازه از لینک
          مجموعه وارد شو.
        </p>
      </Frame>
    );
  const { slot, service, studio } = draft;
  const path = "/services?studio=" + studio.business.slug;
  async function submit() {
    if (busy || !slot) return;
    wait(true);
    setError(undefined);
    try {
      key.current ??= intent();
      const { bid, sid, service: id, version } = service;
      const result = unwrap(
        await api.POST("/bookings", {
          params: { header: key.current },
          body: { bid, sid, service: id, version, start: slot.start },
        }),
      );
      await client.invalidateQueries();
      router.replace("/appointments/" + result.booking);
    } catch (e) {
      setError(e);
      wait(false);
    }
  }
  const conflict =
    error instanceof Problem &&
    (error.status === 409 || error.status === 412 || error.status === 401);
  return (
    <Frame title="مرور نهایی" back="/time">
      <Summary
        name={studio.business.name}
        title={service.title}
        address={studio.profile.address}
        rial={service.rial}
        {...slot}
      />
      <p className="note">برای رزرو پرداختی ندارید</p>
      {!!error && (
        <p role="alert" className="error">
          {message(error)}
        </p>
      )}
      {conflict ? (
        <Link
          href={
            error.status === 412
              ? path
              : error.status === 401
                ? "/verify?next=booking"
                : "/time"
          }
        >
          {error.status === 412
            ? "مرور خدمت تازه"
            : error.status === 401
              ? "ورود دوباره"
              : "انتخاب ساعت دیگر"}
        </Link>
      ) : (
        <div className="bottom stack">
          <Link href="/time">تغییر زمان</Link>
          <Button onClick={submit} busy={busy}>
            {busy ? "در حال ثبت" : error ? "پیگیری همین ثبت" : "ثبت نوبت"}
          </Button>
        </div>
      )}
    </Frame>
  );
}
