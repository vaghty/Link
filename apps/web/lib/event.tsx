"use client";
import { useEffect, useRef } from "react";
type Name =
  "landing_view" | "profile_view" | "service_selected" | "otp_started";
export function track(name: Name, category?: string) {
  if (!navigator.onLine) return;
  const body = {
    event: crypto.randomUUID(),
    name,
    category:
      category && ["salon", "tattoo", "barber"].includes(category)
        ? category
        : undefined,
    device: matchMedia("(max-width:759px)").matches ? "mobile" : "desktop",
  };
  void fetch("/v1/events", {
    method: "POST",
    body: JSON.stringify(body),
    credentials: "omit",
    headers: { "Content-Type": "application/json" },
    keepalive: true,
  }).catch(() => {});
}
export function ViewEvent({
  name,
  category,
}: {
  name: Name;
  category?: string;
}) {
  const sent = useRef(false);
  useEffect(() => {
    if (!sent.current) {
      track(name, category);
      sent.current = true;
    }
  }, [name, category]);
  return null;
}
