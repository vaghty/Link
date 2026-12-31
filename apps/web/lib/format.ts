const zone = "Asia/Tehran";
const dayFormatter = new Intl.DateTimeFormat("en-CA", {
  timeZone: zone,
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});
const dateFormatter = new Intl.DateTimeFormat("fa-IR", {
  timeZone: zone,
  dateStyle: "full",
});
const hourFormatter = new Intl.DateTimeFormat("fa-IR", {
  timeZone: zone,
  hourCycle: "h23",
  hour: "2-digit",
  minute: "2-digit",
});
const numberFormatter = new Intl.NumberFormat("fa-IR");
const dayNumber = new Intl.DateTimeFormat("fa-IR", {
  timeZone: zone,
  day: "numeric",
});
// ICU locale defaults differ across browser and server releases.
export function dateFa(iso: string) {
  const parts = Object.fromEntries(
    dateFormatter
      .formatToParts(new Date(iso))
      .map(({ type, value }) => [type, value]),
  );
  return [parts.weekday, parts.day, parts.month, parts.year].join(" ");
}
export const timeFa = (iso: string) => hourFormatter.format(new Date(iso));
export const dayFa = (iso: string) => dayNumber.format(new Date(iso));
export const dayTehran = (instant = new Date()) => dayFormatter.format(instant);
export const numberFa = (value: number) => numberFormatter.format(value);
export const digits = (value: string) =>
  value.replace(/[۰-۹٠-٩]/g, (d) => String(d.charCodeAt(0) & 15));
// Contract prices are integral IRR, multiples of ten. Never round user costs.
export function toman(rial: number) {
  if (!Number.isSafeInteger(rial) || rial <= 0 || rial % 10 !== 0)
    throw new Error("مبلغ نامعتبر");
  return numberFa(rial / 10) + " تومان";
}
export function dayOffset(day: string, offset: number) {
  const d = new Date(day + "T12:00:00Z");
  d.setUTCDate(d.getUTCDate() + offset);
  return d.toISOString().slice(0, 10);
}
