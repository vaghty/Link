"use client";
import { useRouter } from "next/navigation";
import Link from "next/link";
import { useForm, useWatch } from "react-hook-form";
import { Frame } from "@/components/frame";
import { Button } from "@ui/button";
import { api, unwrap, type Dto } from "@/lib/api";
import { useAction } from "../owner/action";
import { useFlow } from "@/lib/store";
export default function Onboarding() {
  const { register, handleSubmit, control } = useForm<Dto["NewBusiness"]>();
  const { run, pending, feedback } = useAction();
  const router = useRouter();
  const actor = useFlow((s) => s.actor);
  return (
    <Frame title="ساخت کسب‌وکار" back="/">
      <form
        onSubmit={handleSubmit((body) =>
          run(body, async (header) => {
            const business = unwrap(
              await api.POST("/businesses", { params: { header }, body }),
            );
            router.replace("/owner/page?bid=" + business.bid);
          }),
        )}
      >
        <label>
          نام کسب‌وکار
          <input
            required
            maxLength={100}
            placeholder="استودیو آوا"
            {...register("name")}
          />
        </label>
        <label>
          زیردامنه
          <input
            dir="ltr"
            required
            minLength={3}
            maxLength={30}
            pattern="[a-z0-9][a-z0-9\-]{1,28}[a-z0-9]"
            placeholder="ava"
            {...register("slug")}
          />
        </label>
        <bdi dir="ltr">
          {useWatch({ control, name: "slug" }) || "ava"}.vaghty.com
        </bdi>
        <label>
          صنف
          <select required {...register("category")}>
            <option value="">انتخاب کن</option>
            <option value="salon">سالن زیبایی</option>
            <option value="barber">آرایشگاه</option>
            <option value="tattoo">استودیو تتو</option>
          </select>
        </label>
        <p>تا زمان انتشار، فقط خودت پیش‌نویس را می‌بینی.</p>
        {feedback}
        <Button type="submit" busy={pending}>
          {pending ? "در حال ساخت" : "ادامه"}
        </Button>
      </form>
      {!actor && <Link href="/verify?next=owner">ورود مالک</Link>}
      {actor?.businesses?.map((b) => (
        <Link key={b} href={"/owner/page?bid=" + b}>
          مدیریت صفحه {b.toLocaleString("fa-IR")}
        </Link>
      ))}
    </Frame>
  );
}
