"use client";
import { useFlow } from "@/lib/store";
import { numberFa, toman } from "@/lib/format";
import { Frame } from "@/components/frame";
import { Picker } from "@/components/picker";
import { useRouter } from "next/navigation";
export default function Time() {
  const { draft, actor, setDraft } = useFlow((s) => s);
  const router = useRouter();
  if (!draft)
    return (
      <Frame title="انتخاب زمان" back="/">
        <p>از صفحه کسب‌وکار خدمت مورد نظر را انتخاب کن.</p>
      </Frame>
    );
  const { service, studio } = draft;
  const slug = studio.business.slug;
  return (
    <Frame title="انتخاب زمان" back={"/services?studio=" + slug}>
      <div className="line">
        <strong>{service.title}</strong>
        <small>
          {numberFa(service.minutes)} دقیقه · {toman(service.rial)}
        </small>
      </div>
      <Picker
        source={{ slug, service }}
        onPick={(slot) => {
          setDraft({ ...draft, slot });
          router.push(actor ? "/confirm" : "/verify?next=booking");
        }}
      />
    </Frame>
  );
}
