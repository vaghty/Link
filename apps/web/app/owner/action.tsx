"use client";
import { useRef, useState } from "react";
import { Problem, message } from "@/lib/api";
import { useQueryClient } from "@tanstack/react-query";
export function useAction() {
  const client = useQueryClient();
  const [pending, set] = useState(false);
  const [error, fail] = useState("");
  const [notice, show] = useState("");
  const key = useRef({ body: "", value: "" });
  const busy = useRef(false);
  async function run(
    body: unknown,
    action: (header: { "Idempotency-Key": string }) => Promise<void>,
  ) {
    if (busy.current) return;
    busy.current = true;
    set(true);
    fail("");
    show("");
    const fingerprint = JSON.stringify(body);
    // Preserve the original intent across an ambiguous response, in memory only.
    if (key.current.body !== fingerprint)
      key.current = { body: fingerprint, value: crypto.randomUUID() };
    try {
      await action({ "Idempotency-Key": key.current.value });
      key.current.body = "";
      await client.invalidateQueries({ queryKey: ["owner"] });
      show("تغییرات ذخیره شد.");
    } catch (e) {
      if (e instanceof Problem && e.status < 500) key.current.body = "";
      fail(message(e));
    } finally {
      busy.current = false;
      set(false);
    }
  }
  return {
    run,
    pending,
    feedback: error ? (
      <p role="alert" className="error">
        {error}
      </p>
    ) : notice ? (
      <p role="status" className="note">
        {notice}
      </p>
    ) : null,
  };
}
