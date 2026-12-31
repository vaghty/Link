"use client";
import { track } from "@/lib/event";
import { useState, useEffect } from "react";
import { useForm, useWatch } from "react-hook-form";
import { z } from "zod";
import { useRouter } from "next/navigation";
import { useQueryClient } from "@tanstack/react-query";
import { Button } from "@ui/button";
import { useFlow, broadcastReset } from "@/lib/store";
import { api, unwrap, message, intent, type Dto } from "@/lib/api";
import { digits, numberFa } from "@/lib/format";
const mobileSchema = z.string().regex(/^09[0-9]{9}$/);
const codeSchema = z.string().regex(/^[0-9]{5}$/);
function destination(actor: Dto["Actor"], next?: string) {
  if (next === "booking") return "/confirm";
  if (next === "owner")
    return actor.businesses?.length
      ? "/owner/page?bid=" + actor.businesses[0]
      : "/onboarding";
  if (next === "admin") return "/admin/businesses";
  if (next === "request") return "/request";
  return next &&
    /^\/(me|notifications|appointments\/\d+(\/move)?|proposals\/\d+)$/.test(
      next,
    )
    ? next
    : "/me";
}
export default function SignIn({
  next,
  onLogin,
}: {
  next?: string;
  onLogin?: (actor: Dto["Actor"]) => void;
}) {
  const login = useFlow((s) => s.login);
  const client = useQueryClient();
  const router = useRouter();
  const [challenge, setChallenge] = useState<Dto["Challenge"]>();
  const [count, tick] = useState(0);
  const [error, setError] = useState("");
  const {
    control,
    register,
    handleSubmit,
    getValues,
    resetField,
    formState: { isSubmitting },
  } = useForm<{ mobile: string; code: string }>();
  const codeValue = useWatch({ control, name: "code", defaultValue: "" });
  const [key, setKey] = useState<ReturnType<typeof intent>>();
  useEffect(() => {
    if (count > 0) {
      const t = setTimeout(() => tick(count - 1), 1000);
      return () => clearTimeout(t);
    }
  }, [count]);
  const send = async (resend = false) => {
    const mobile = digits(getValues("mobile").trim());
    if (!mobileSchema.safeParse(mobile).success) {
      setError("شماره همراه را با ۰۹ و در یازده رقم وارد کن.");
      return;
    }
    setError("");
    try {
      const header = (!resend && key) || intent();
      setKey(header);
      const data = unwrap(
        await api.POST("/otp", {
          params: { header },
          body: { mobile },
        }),
      );
      track("otp_started");
      setChallenge(data);
      tick(data.retrySeconds);
      setKey(undefined);
    } catch (e) {
      setError(message(e));
    }
  };
  const confirm = handleSubmit(async (fields) => {
    if (!challenge) return send();
    const code = digits(fields.code);
    if (!codeSchema.safeParse(code).success) {
      setError("کد پنج‌رقمی را وارد کن.");
      return;
    }
    setError("");
    try {
      const header = key || intent();
      setKey(header);
      const actor = unwrap(
        await api.POST("/verify", {
          params: { header },
          body: { challenge: challenge.challenge, code },
        }),
      );
      client.clear();
      broadcastReset();
      login(actor);
      if (onLogin) onLogin(actor);
      else router.replace(destination(actor, next));
    } catch (e) {
      setError(message(e));
    }
  });
  return (
    <form onSubmit={confirm}>
      {challenge ? (
        <>
          <label>
            کد پنج‌رقمی را وارد کن
            <span className="otp-boxes" dir="ltr">
              <span aria-hidden="true" className="grid grid-cols-5 gap-2">
                {Array.from({ length: 5 }, (_, i) => (
                  <span className="digit" key={i}>
                    {codeValue?.[i]}
                  </span>
                ))}
              </span>
              <input
                className="code"
                {...register("code", { onChange: () => setKey(undefined) })}
                type="text"
                autoComplete="one-time-code"
                inputMode="numeric"
                dir="ltr"
                maxLength={5}
              />
            </span>
          </label>
          <div className="line">
            <button
              type="button"
              disabled={isSubmitting}
              onClick={() => {
                setChallenge(undefined);
                setKey(undefined);
                resetField("code");
                setError("");
              }}
            >
              تغییر شماره
            </button>
            {count ? (
              <small>ارسال دوباره تا {numberFa(count)} ثانیه</small>
            ) : (
              <button
                type="button"
                disabled={isSubmitting}
                onClick={handleSubmit(() => {
                  setKey(undefined);
                  resetField("code");
                  return send(true);
                })}
              >
                ارسال دوباره
              </button>
            )}
          </div>
        </>
      ) : (
        <label>
          شماره همراه
          <input
            autoComplete="tel"
            type="tel"
            inputMode="tel"
            dir="ltr"
            {...register("mobile", { onChange: () => setKey(undefined) })}
          />
        </label>
      )}
      {error && (
        <p role="alert" className="error">
          {error}
        </p>
      )}
      <Button busy={isSubmitting} type="submit">
        {isSubmitting ? "در حال بررسی…" : challenge ? "تأیید کد" : "ارسال کد"}
      </Button>
    </form>
  );
}
