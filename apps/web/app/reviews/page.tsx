import { read, type Search, validSlug } from "@/lib/server";
import { Frame } from "@/components/frame";
import { numberFa } from "@/lib/format";
import type { Dto } from "@/lib/api";
import { notFound } from "next/navigation";
import Link from "next/link";
export default async function Reviews({ searchParams }: Search) {
  const slug = (await searchParams).studio;
  if (!slug || !validSlug(slug)) notFound();
  const list = await read<Dto["PublicReview"][]>("/pages/" + slug + "/reviews");
  return (
    <Frame title="نظرات" back={"/?studio=" + slug}>
      {!list ? (
        <p>دریافت نظرات ممکن نشد.</p>
      ) : !list.length ? (
        <p>هنوز نظری ثبت نشده</p>
      ) : (
        list.map((r, i) => (
          <article key={i}>
            <h2>امتیاز {numberFa(r.stars)} از ۵</h2>
            <p>{r.body}</p>
            {r.reply && (
              <blockquote className="note">
                <strong>پاسخ مجموعه</strong>
                <br />
                {r.reply}
              </blockquote>
            )}
          </article>
        ))
      )}
      <Link href="/me">ثبت نظر برای نوبت انجام‌شده</Link>
    </Frame>
  );
}
