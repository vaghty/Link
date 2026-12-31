"use client";
import { useState } from "react";
import { Frame } from "@/components/frame";
import { Button } from "@ui/button";
import * as Dialog from "@radix-ui/react-dialog";
import { motion, useReducedMotion } from "motion/react";
export default function Lab() {
  const reduced = useReducedMotion();
  const [time, setTime] = useState("۱۴:۰۰");
  return (
    <Frame title="اجزای رابط">
      <div className="actions">
        <Button>ادامه</Button>
        <Button busy>در حال ثبت</Button>
      </div>
      <div className="actions">
        <Button variant="outline">بازگشت</Button>
        <Button variant="destructive">لغو نوبت</Button>
      </div>
      <label>
        نام کسب‌وکار
        <input defaultValue="استودیو آوا" />
      </label>
      <fieldset>
        <legend>انتخاب زمان</legend>
        <div className="chips">
          {["۱۴:۰۰", "۱۵:۰۰", "پر"].map((t) => (
            <label key={t} className="choice">
              <input
                type="radio"
                name="time"
                className="sr-only"
                checked={time === t}
                onChange={() => setTime(t)}
                disabled={t === "پر"}
              />
              {t}
            </label>
          ))}
        </div>
      </fieldset>
      <p role="alert" className="error">
        این ساعت پر شد. یک زمان دیگر انتخاب کن.
      </p>
      <Dialog.Root>
        <Dialog.Trigger className="btn">انتخاب خدمت</Dialog.Trigger>
        <Dialog.Portal>
          <Dialog.Overlay className="fixed inset-0 bg-slate-950/40" />
          <Dialog.Content asChild aria-describedby={undefined}>
            <motion.div
              className="sheet"
              initial={reduced ? false : { y: 24, opacity: 0 }}
              animate={{ y: 0, opacity: 1 }}
              transition={{ duration: 0.18 }}
            >
              <Dialog.Title>انتخاب خدمت</Dialog.Title>
              <table>
                <thead>
                  <tr>
                    <th>خدمت</th>
                    <th>مدت</th>
                    <th>مبلغ</th>
                  </tr>
                </thead>
                <tbody>
                  <tr>
                    <td>اصلاح مو</td>
                    <td>۴۵ دقیقه</td>
                    <td>۴۵۰٬۰۰۰ تومان</td>
                  </tr>
                </tbody>
              </table>
              <Dialog.Close>بازگشت</Dialog.Close>
            </motion.div>
          </Dialog.Content>
        </Dialog.Portal>
      </Dialog.Root>
    </Frame>
  );
}
