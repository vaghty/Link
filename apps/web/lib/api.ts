import createClient from "openapi-fetch";
import type { paths, components } from "@api/schema";
export type Dto = components["schemas"];
export const api = createClient<paths>({
  baseUrl: "/v1",
  credentials: "same-origin",
  cache: "no-store",
});
export const intent = () => ({ "Idempotency-Key": crypto.randomUUID() });
export class Problem extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
  ) {
    super(message);
  }
}
export function unwrap<T>(result: {
  data?: T;
  error?: Dto["Problem"];
  response: Response;
}) {
  const { data, error, response } = result;
  if (data === undefined || error || !response.ok)
    throw new Problem(
      response.status,
      error?.code || "UNKNOWN",
      error?.message || "دریافت پاسخ ممکن نشد.",
    );
  return data;
}
export function message(e: unknown) {
  if (e instanceof Problem) {
    if (e.status === 401) return "برای ادامه وارد حساب خودت شو.";
    if (e.status === 403) return "به این بخش دسترسی نداری.";
    if (e.status === 404) return "این صفحه در دسترس نیست.";
    if (e.status === 429) return "کمی صبر کن و دوباره تلاش کن.";
    if (e.status === 412) return "اطلاعات تغییر کرده است. دوباره بررسی کن.";
    if (e.code === "SLOT_TAKEN")
      return "این ساعت پر شد. یک زمان دیگر انتخاب کن.";
    return e.message;
  }
  return "ارتباط برقرار نشد. اتصال اینترنت را بررسی کن.";
}
