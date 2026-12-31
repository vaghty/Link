"use client";

import { useState } from "react";
import Image from "next/image";
import { Scissors, PenTool, Clock3 } from "lucide-react";
import { toman } from "@/lib/format";

const services = [
  { name: "اصلاح مو", duration: "۴۵ دقیقه", rial: 4500000 },
  { name: "مرتب کردن ریش", duration: "۳۰ دقیقه", rial: 2000000 },
];
const designs = [
  { name: "طرح گیاهی", duration: "۹۰ دقیقه", rial: 25000000 },
  { name: "طرح هندسی", duration: "۶۰ دقیقه", rial: 18000000 },
];

function DirectSample() {
  const [service, setService] = useState(0);
  const [hour, setHour] = useState("۱۴:۰۰");
  const selected = services[service];
  return (
    <>
      <label>
        انتخاب خدمت
        <select
          value={service}
          onChange={(e) => setService(Number(e.target.value))}
        >
          {services.map(({ name }, i) => (
            <option key={name} value={i}>
              {name}
            </option>
          ))}
        </select>
      </label>
      <fieldset>
        <legend>انتخاب ساعت</legend>
        <div className="hours">
          {["۱۰:۳۰", "۱۲:۰۰", "۱۴:۰۰", "۱۶:۳۰"].map((time) => (
            <label key={time}>
              <input
                type="radio"
                name="demo-time"
                value={time}
                checked={hour === time}
                onChange={() => setHour(time)}
              />
              <bdi dir="ltr">{time}</bdi>
            </label>
          ))}
        </div>
      </fieldset>
      <output>
        <Clock3 size={18} aria-hidden /> <bdi dir="ltr">{hour}</bdi> ·{" "}
        {selected.duration} · {toman(selected.rial)}
      </output>
    </>
  );
}

function CustomSample() {
  const [design, setDesign] = useState(0);
  const selected = designs[design];
  return (
    <>
      <label>
        چه طرحی در نظر داری؟
        <select
          value={design}
          onChange={(e) => setDesign(Number(e.target.value))}
        >
          {designs.map(({ name }, i) => (
            <option key={name} value={i}>
              {name}
            </option>
          ))}
        </select>
      </label>
      <strong>پیشنهاد نمونه استودیو</strong>
      <output>
        <Clock3 size={18} aria-hidden /> <bdi dir="ltr">۱۶:۰۰</bdi> ·{" "}
        {selected.duration} · {toman(selected.rial)}
      </output>
    </>
  );
}

export default function Sample() {
  const [custom, setCustom] = useState(false);
  return (
    <section id="sample" className="examples">
      <div>
        <h2>دو راه برای گرفتن نوبت</h2>
        <div className="switcher" role="group" aria-label="انتخاب نمونه">
          <button aria-pressed={!custom} onClick={() => setCustom(false)}>
            <Scissors aria-hidden />
            آرایشگاه
          </button>
          <button aria-pressed={custom} onClick={() => setCustom(true)}>
            <PenTool aria-hidden />
            استودیو
          </button>
        </div>
        {custom ? (
          <p>
            <b>اول باید سفارش را ببینی؟</b> مشتری به سؤال‌های فرم پاسخ می‌دهد.
            بعد از بررسی، قیمت و زمان پیشنهاد بده. با تأیید مشتری نوبت قطعی
            می‌شود.
          </p>
        ) : (
          <p>
            <b>زمان و قیمت مشخص است؟</b> مشتری خدمت و ساعت آزاد را انتخاب می‌کند
            و بعد از تأیید شماره، نوبتش را ثبت می‌کند.
          </p>
        )}
      </div>
      <article>
        <div className="portrait">
          <Image
            src={custom ? "/studio.webp" : "/barber.webp"}
            fill
            alt=""
            unoptimized
          />
        </div>
        <div className="exampleBody">
          <h3>
            {custom ? "استودیو آوا" : "آرایشگاه آریا"}
            <small>نمونه</small>
          </h3>
          {custom ? <CustomSample /> : <DirectSample />}
          <small>در این نمونه نوبتی ثبت نمی‌شود.</small>
        </div>
      </article>
    </section>
  );
}
