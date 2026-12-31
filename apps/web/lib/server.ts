import { notFound } from "next/navigation";
import type { Dto } from "./api";
export const origin = process.env.API_ORIGIN || "http://127.0.0.1:8080";
export const validSlug = (s: string) =>
  /^[a-z0-9][a-z0-9-]{1,28}[a-z0-9]$/.test(s);
export async function read<T>(path: string): Promise<T | null> {
  const response = await fetch(origin + "/v1" + path, {
    cache: "no-store",
    signal: AbortSignal.timeout(5000),
  }).catch(() => null);
  if (response?.status === 404) notFound();
  return response?.ok ? await response.json() : null;
}
export async function studio(slug?: string) {
  if (!slug || !validSlug(slug)) notFound();
  return read<Dto["PublicPage"]>("/pages/" + slug);
}
export type Search = {
  searchParams: Promise<{ studio?: string; next?: string }>;
};
