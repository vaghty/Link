"use client";
import { track } from "@/lib/event";
import { useRouter } from "next/navigation";
import { useState } from "react";
import Image from "next/image";
import { Button } from "@ui/button";
import { useFlow } from "@/lib/store";
import { numberFa, toman } from "@/lib/format";
import type { Dto } from "@/lib/api";
export default function Services({ page }: { page: Dto["PublicPage"] }) {
  const set = useFlow((s) => s.setDraft);
  const router = useRouter();
  const [selected, choose] = useState<Dto["Service"]>();
  if (!page.business.calendarOpen || !page.services.length)
    return <p>فعلاً نوبت نمی‌پذیرد</p>;
  return (
    <>
      <fieldset>
        <legend className="mb-3">{page.business.name}</legend>
        {page.services.map((service) => (
          <label
            key={service.service}
            className="row cursor-pointer has-checked:bg-blue-50 has-checked:rounded-xl has-checked:px-2"
          >
            {service.image && (
              <Image
                unoptimized
                src={"/v1/files/" + service.image}
                width={72}
                height={72}
                className="rounded-xl"
                alt=""
              />
            )}
            <span className="flex-1">
              <strong>{service.title}</strong>
              <br />
              <small>{numberFa(service.minutes)} دقیقه</small>
              <br />
              {toman(service.rial)}
            </span>
            <input
              type="radio"
              name="service"
              checked={selected?.service === service.service}
              onChange={() => choose(service)}
            />
          </label>
        ))}
      </fieldset>
      <div className="bottom stack">
        <Button
          disabled={!selected}
          onClick={() => {
            if (selected) {
              track("service_selected", page.business.category);
              set({ studio: page, service: selected });
              router.push("/time");
            }
          }}
        >
          انتخاب زمان
        </Button>
      </div>
    </>
  );
}
