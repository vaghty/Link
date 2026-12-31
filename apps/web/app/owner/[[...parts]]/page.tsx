import Link from "next/link";
import { notFound } from "next/navigation";
import { Frame } from "@/components/frame";
import { Work } from "../work";
import { Builder } from "../builder";
import { Settings } from "../settings";
import { Commerce } from "../commerce";

const titles: Record<string, string> = {
  today: "امروز",
  calendar: "تقویم کاری",
  requests: "صندوق درخواست‌ها",
  page: "صفحه من",
  form: "فرم‌ساز",
  hours: "برنامه هفتگی",
  services: "ویرایش خدمت",
  posts: "ویرایش پست",
  profile: "ویرایش پروفایل",
  subscription: "اشتراک",
  orders: "پیگیری خرید اشتراک",
};
export default async function Page({
  params,
  searchParams,
}: {
  params: Promise<{ parts?: string[] }>;
  searchParams: Promise<{ bid?: string }>;
}) {
  const [{ parts = [] }, { bid: raw }] = await Promise.all([
    params,
    searchParams,
  ]);
  const [section = "today", id = ""] = parts,
    bid = Number(raw || 1);
  if (
    !Object.hasOwn(titles, section) ||
    !Number.isSafeInteger(bid) ||
    bid < 1 ||
    parts.length > 2
  )
    notFound();
  const title = section === "requests" && id ? "ساخت پیشنهاد" : titles[section];
  const props = { section, id, bid };
  return (
    <Frame
      title={title}
      back={section === "page" ? "/" : "/owner/page?bid=" + bid}
    >
      <section className="stack" key={parts.join("/") + "-" + bid}>
        {["today", "calendar", "requests"].includes(section) ? (
          <Work {...props} />
        ) : ["form", "hours"].includes(section) ? (
          <Builder {...props} />
        ) : ["subscription", "orders"].includes(section) ? (
          <Commerce {...props} />
        ) : (
          <Settings {...props} source={process.env.SATELLITE_SOURCE} />
        )}
      </section>
      <nav
        aria-label="مدیریت کسب‌وکار"
        className="grid grid-cols-4 border-t border-slate-200 mt-auto py-3 text-sm"
      >
        {[
          ["today", "امروز"],
          ["calendar", "تقویم"],
          ["requests", "درخواست‌ها"],
          ["page", "صفحه من"],
        ].map(([key, text]) => (
          <Link
            key={key}
            aria-current={section === key ? "page" : undefined}
            className={section === key ? "rounded-xl bg-blue-50" : ""}
            href={"/owner" + (key === "today" ? "" : "/" + key) + "?bid=" + bid}
          >
            {text}
          </Link>
        ))}
      </nav>
    </Frame>
  );
}
