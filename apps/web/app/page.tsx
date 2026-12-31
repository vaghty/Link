import { ViewEvent } from "@/lib/event";
import Link from "next/link";
import { headers } from "next/headers";
import { notFound } from "next/navigation";
import { Frame } from "@/components/frame";
import { Button } from "@ui/button";
import { studio, read, validSlug, type Search } from "@/lib/server";
import type { Dto } from "@/lib/api";
import { numberFa } from "@/lib/format";
import { MapPin, Star } from "lucide-react";
import Image from "next/image";
import Portfolio from "./portfolio";
import Landing from "./landing";

async function Profile({ slug }: { slug: string }) {
  if (!validSlug(slug)) notFound();
  const [page, posts] = await Promise.all([
    studio(slug),
    read<Dto["Post"][]>("/pages/" + slug + "/posts"),
  ]);
  if (!page)
    return (
      <Frame title="دریافت صفحه ممکن نشد">
        <a href={"/?studio=" + slug}>تلاش دوباره</a>
      </Frame>
    );
  const { business, profile, services, form } = page;
  const url = "?studio=" + slug;
  const ready = business.calendarOpen && services.length > 0,
    custom = business.calendarOpen && form?.active;
  const category: Record<string, string> = {
    salon: "سالن زیبایی",
    barber: "آرایشگاه",
    tattoo: "استودیو تتو",
  };
  return (
    <Frame title="">
      <ViewEvent name="profile_view" category={business.category} />
      <div className="flex gap-4 items-center">
        {profile.avatar ? (
          <Image
            src={"/v1/files/" + profile.avatar}
            unoptimized
            className="rounded-full"
            width={80}
            height={80}
            alt=""
          />
        ) : (
          <span
            className="size-20 shrink-0 grid place-items-center text-4xl font-black bg-slate-900 text-white rounded-full"
            aria-hidden="true"
          >
            {business.name[0]}
          </span>
        )}
        <div>
          <h1>{business.name}</h1>
          <p>{category[business.category] ?? business.category}</p>
          {page.count && page.rating ? (
            <Link href={"/reviews" + url}>
              <Star size={18} fill="currentColor" />
              {numberFa(page.rating)} ({numberFa(page.count)} نظر)
            </Link>
          ) : (
            <small>هنوز نظری ثبت نشده</small>
          )}
        </div>
      </div>
      {profile.bio && <p>{profile.bio}</p>}
      {profile.address && (
        <Link className="self-start" href={"/location" + url}>
          <MapPin size={20} />
          {profile.address}
        </Link>
      )}
      <div className="actions">
        {ready && (
          <Button asChild>
            <Link href={"/services" + url}>گرفتن نوبت</Link>
          </Button>
        )}
        {custom && (
          <Button asChild variant={ready ? "outline" : "default"}>
            <Link href={"/request" + url}>درخواست اختصاصی</Link>
          </Button>
        )}
        {!ready && !custom && <p className="note">فعلاً نوبت نمی‌پذیرد</p>}
      </div>
      <nav className="line border-b border-slate-200">
        <strong className="text-blue-700 border-b-2 py-3">پست‌ها</strong>
        {ready && <Link href={"/services" + url}>سرویس‌های من</Link>}
        <Link href={"/reviews" + url}>نظرات</Link>
      </nav>
      {posts ? <Portfolio posts={posts} /> : <p>دریافت پست‌ها ممکن نشد.</p>}
    </Frame>
  );
}
export default async function Home({ searchParams }: Search) {
  const { studio: slug } = await searchParams;
  const host = (await headers()).get("host")?.split(":")[0] || "";
  const base = process.env.PUBLIC_BASE_DOMAIN || "vaghty.com";
  if (!["localhost", "127.0.0.1", base, "app." + base].includes(host)) {
    if (!host.endsWith("." + base)) notFound();
    return <Profile slug={host.slice(0, -base.length - 1)} />;
  }
  if (slug) return <Profile slug={slug} />;
  return <Landing />;
}
