import Link from "next/link";
import { ArrowRight, Bell } from "lucide-react";
import type { ReactNode } from "react";
export function Brand() {
  return (
    <Link href="/" className="brand">
      وقتی
    </Link>
  );
}
export function Frame({
  title,
  children,
  back,
}: {
  title: string;
  children: ReactNode;
  back?: string;
}) {
  return (
    <main>
      <header>
        {back && (
          <Link href={back} aria-label="بازگشت">
            <ArrowRight />
          </Link>
        )}
        <Brand />
        <nav className="line">
          <Link href="/me" prefetch={false}>
            نوبت‌های من
          </Link>
          <Link href="/notifications" prefetch={false} aria-label="اعلان‌ها">
            <Bell size={21} />
          </Link>
        </nav>
      </header>
      {title && <h1>{title}</h1>}
      {children}
    </main>
  );
}
export function Interval({ start, end }: { start: string; end: string }) {
  return (
    <span>
      <bdi>{timeFa(start)}</bdi> تا <bdi>{timeFa(end)}</bdi>
    </span>
  );
}
import { timeFa, dateFa, toman } from "@/lib/format";
export function Summary({
  name,
  title,
  start,
  end,
  address,
  rial,
}: {
  name?: string;
  title: string;
  start: string;
  end: string;
  address?: string;
  rial: number;
}) {
  return (
    <dl>
      {Object.entries({
        مجموعه: name,
        خدمت: title,
        تاریخ: dateFa(start),
        ساعت: <Interval start={start} end={end} />,
        نشانی: address,
        مبلغ: toman(rial),
      }).map(
        ([key, value]) =>
          value && (
            <div key={key} className="row justify-between">
              <dt className="text-slate-600">{key}</dt>
              <dd className="font-bold">{value}</dd>
            </div>
          ),
      )}
    </dl>
  );
}
