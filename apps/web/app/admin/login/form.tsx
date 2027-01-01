"use client";
import { useState, type FormEvent } from "react";
import { Button } from "@ui/button";
import { api, intent, message, Problem, unwrap } from "@/lib/api";
import { digits } from "@/lib/format";
import { broadcastReset } from "@/lib/store";

export function AdminLogin() {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (busy) return;
    const form = e.currentTarget;
    const fields = new FormData(form);
    setBusy(true);
    setError("");
    try {
      unwrap(
        await api.POST("/admin/login", {
          body: {
            login: String(fields.get("login")).trim(),
            password: String(fields.get("password")),
            totp: digits(String(fields.get("totp"))),
          },
        }),
      );
      form.reset();
      broadcastReset();
      location.replace("/admin/businesses");
    } catch (e) {
      form.querySelector<HTMLInputElement>('[name="totp"]')?.select();
      setError(
        e instanceof Problem && [401, 403, 422].includes(e.status)
          ? "اطلاعات ورود را بررسی کن."
          : message(e),
      );
    } finally {
      setBusy(false);
    }
  }
  return (
    <form className="stack w-full max-w-md mx-auto" onSubmit={submit}>
      <h1>ورود مدیر</h1>
      <p>کد شش‌رقمی را از برنامه رمزساز بگیر.</p>
      <label>
        نام کاربری
        <input
          required
          name="login"
          dir="ltr"
          autoCapitalize="none"
          autoComplete="username"
          maxLength={128}
        />
      </label>
      <label>
        گذرواژه
        <input
          required
          name="password"
          type="password"
          dir="ltr"
          autoComplete="current-password"
          minLength={12}
          maxLength={72}
        />
      </label>
      <label>
        کد شش‌رقمی
        <input
          required
          name="totp"
          inputMode="numeric"
          dir="ltr"
          autoComplete="one-time-code"
          pattern="[0-9۰-۹٠-٩]{6}"
          minLength={6}
          maxLength={6}
        />
      </label>
      {error && (
        <p role="alert" className="error">
          {error}
        </p>
      )}
      <Button type="submit" busy={busy}>
        ورود به مدیریت
      </Button>
    </form>
  );
}

export function AdminLogout({ synthetic }: { synthetic: boolean }) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  async function logout() {
    if (busy) return;
    setBusy(true);
    try {
      const response = synthetic
        ? await api.DELETE("/session", { params: { header: intent() } })
        : await api.DELETE("/admin/session");
      if (response.response.status !== 401) unwrap(response);
      broadcastReset();
      location.replace("/admin/login");
    } catch (e) {
      setError(message(e));
      setBusy(false);
    }
  }
  return (
    <>
      <Button variant="ghost" busy={busy} onClick={logout}>
        خروج از مدیریت
      </Button>
      {error && (
        <p role="alert" className="error">
          {error}
        </p>
      )}
    </>
  );
}
