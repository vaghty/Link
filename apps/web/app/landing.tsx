import { Suspense } from "react";
import Link from "next/link";
import {
  ArrowLeft,
  ArrowUp,
  CalendarDays,
  ChevronDown,
  Eye,
  RefreshCw,
  UserRound,
  CalendarCheck,
  CalendarRange,
} from "lucide-react";
import { Brand } from "@/components/frame";
import { ViewEvent } from "@/lib/event";
import type { Dto } from "@/lib/api";
import { origin } from "@/lib/server";
import { toman } from "@/lib/format";
import Hero from "./hero";
import Sample from "./sample";
import "./landing.css";

function CreateLink({ label }: { label: string }) {
  return (
    <Link className="btn create" href="/verify?next=owner">
      {label}
      <ArrowLeft aria-hidden />
    </Link>
  );
}

const questions = [
  [
    "چطور لینک نوبت‌دهی بسازم؟",
    "شماره موبایلت را تأیید کن و نام کسب‌وکار، شناسه لینک و صنف را وارد کن. بعد نشانی و ساعت‌های کاری را مشخص کن و خدمت یا فرم درخواست بساز. با خرید اشتراک می‌توانی صفحه‌ات را منتشر کنی.",
  ],
  [
    "می‌توانم هر دو روش نوبت‌دهی را فعال کنم؟",
    "بله. برای خدماتی که قیمت و مدت مشخص دارند، رزرو مستقیم را فعال کن. برای کارهایی که نیاز به بررسی دارند، در همان صفحه درخواست اختصاصی بگیر.",
  ],
  [
    "چطور نوبت را لغو کنم یا تغییر بدهم؟",
    "مشتری از «نوبت‌های من» و صاحب کسب‌وکار از تقویم کاری می‌تواند پیش از شروع، نوبت را لغو کند یا زمان تازه‌ای پیشنهاد بدهد. تا وقتی طرف مقابل پیشنهاد را نپذیرد، زمان قبلی محفوظ است.",
  ],
  [
    "عکس‌های درخواست اختصاصی کجا نمایش داده می‌شوند؟",
    "عکس‌های پیوست درخواست خصوصی‌اند. مشتری و کسب‌وکاری که درخواست را دریافت کرده به آن‌ها دسترسی دارند. این عکس‌ها در صفحه عمومی یا بین نمونه‌کارها نمایش داده نمی‌شوند.",
  ],
  [
    "اگر اشتراکم تمام شود، چه اتفاقی می‌افتد؟",
    "تا هفت روز صفحه و نوبت‌دهی فعال می‌مانند. اگر تمدید نکنی، بعد از این مهلت صفحه عمومی و رزرو جدید بسته می‌شوند. نوبت‌های قطعی قبلی همچنان معتبرند.",
  ],
];

async function currentPrices() {
  try {
    const response = await fetch(origin + "/v1/tariffs", {
      cache: "no-store",
      signal: AbortSignal.timeout(5000),
    });
    if (!response.ok) return null;
    const tariffs: Dto["Tariff"][] = await response.json();
    if (!Array.isArray(tariffs) || tariffs.length !== 2) return null;
    const month = tariffs.find((t) => t.term === "month");
    const year = tariffs.find((t) => t.term === "year");
    if (!month || !year) return null;
    return { month: toman(month.rial), year: toman(year.rial) };
  } catch {
    // Never substitute an old amount for a missing or malformed tariff.
    return null;
  }
}

async function Prices() {
  const prices = await currentPrices();
  return prices ? (
    <dl>
      <div>
        <dt>
          <CalendarDays aria-hidden />
          ماهانه
        </dt>
        <dd>{prices.month}</dd>
      </div>
      <div>
        <dt>
          <CalendarRange aria-hidden />
          سالانه
        </dt>
        <dd>{prices.year}</dd>
      </div>
    </dl>
  ) : (
    <div role="status">
      <p>تعرفه در دسترس نیست. همچنان می‌توانی پیش‌نویس بسازی.</p>
      <form action="/#pricing" method="get">
        <button type="submit" className="justify-self-start">
          <RefreshCw size={18} aria-hidden />
          تلاش دوباره
        </button>
      </form>
    </div>
  );
}

export default function Landing() {
  return (
    <main className="home" id="top">
      <ViewEvent name="landing_view" />
      <header>
        <Brand />
        <nav aria-label="بخش‌های صفحه">
          <a href="#sample">روش‌های نوبت‌دهی</a>
          <a href="#pricing">تعرفه‌ها</a>
          <a href="#faq">سؤالات متداول</a>
        </nav>
        <div>
          <Link href="/me" prefetch={false}>
            <CalendarDays size={19} aria-hidden />
            نوبت‌های من
          </Link>
          <Link href="/verify">
            <UserRound size={19} aria-hidden />
            ورود
          </Link>
        </div>
      </header>
      <div className="sky">
        <section className="intro">
          <div>
            <h1>
              <span>
                لینک نوبت‌دهی
                <svg viewBox="0 0 300 20" aria-hidden>
                  <path
                    d="M2 17Q62 0 168 7T298 7"
                    stroke="currentColor"
                    strokeWidth="5"
                    strokeLinecap="round"
                    fill="none"
                  />
                </svg>
              </span>
              <br />
              کسب‌وکار شما
            </h1>
            <p>نمونه‌کارت را نشان بده، زمان خالی‌ات را به اشتراک بگذار.</p>
            <div className="launch">
              <CreateLink label="ساخت لینک" />
              <a href="#sample" className="btn">
                <Eye size={22} aria-hidden />
                دیدن صفحه نمونه
              </a>
            </div>
          </div>
          <Hero />
        </section>
      </div>
      <Sample />
      <section id="pricing" className="split">
        <div>
          <h2>هزینه اشتراک کسب‌وکار</h2>
          <p>
            ساخت پیش‌نویس رایگان است. برای انتشار صفحه، اشتراک ماهانه یا سالانه
            بخر. تا هفت روز پس از پایان اشتراک فرصت تمدید داری.
          </p>
          <strong>
            <CalendarCheck size={21} aria-hidden />
            مشتری برای رزرو پولی نمی‌پردازد.
          </strong>
        </div>
        <div className="rates">
          <Suspense fallback={<p role="status">در حال دریافت تعرفه‌ها…</p>}>
            <Prices />
          </Suspense>
        </div>
      </section>
      <section id="faq" className="split">
        <h2>سؤالات متداول</h2>
        <div>
          {questions.map(([title, answer]) => (
            <details key={title}>
              <summary>
                {title}
                <ChevronDown size={21} aria-hidden />
              </summary>
              <p>{answer}</p>
            </details>
          ))}
        </div>
      </section>
      <section className="closing">
        <div>
          <h2>لینک خودت را بساز</h2>
          <p>با یک پیش‌نویس رایگان شروع کن و قبل از انتشار، صفحه‌ات را ببین.</p>
        </div>
        <CreateLink label="ساخت لینک" />
      </section>
      <footer>
        <Brand />
        <a href="#top">
          بازگشت به بالا
          <ArrowUp size={18} aria-hidden />
        </a>
      </footer>
    </main>
  );
}
