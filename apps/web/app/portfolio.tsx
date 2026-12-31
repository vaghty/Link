"use client";
import { useState } from "react";
import Image from "next/image";
import * as Dialog from "@radix-ui/react-dialog";
import type { Dto } from "@/lib/api";
import { Button } from "@ui/button";
export default function Portfolio({ posts }: { posts: Dto["Post"][] }) {
  const [failed, setFailed] = useState<number[]>([]);
  const available = posts.filter((p) => !failed.includes(p.post));
  if (!posts.length) return <p>هنوز پستی منتشر نشده است.</p>;
  if (!available.length) return <p role="status">تصویرها در دسترس نیستند.</p>;
  return (
    <div className="grid grid-cols-3 gap-[3px]">
      {available.map((post) => {
        const src = "/v1/files/" + post.image;
        return (
          <Dialog.Root key={post.post}>
            <Dialog.Trigger className="relative aspect-square overflow-hidden rounded-md">
              <Image
                src={src}
                unoptimized
                onError={() => setFailed((prev) => [...prev, post.post])}
                fill
                className="object-cover"
                alt={post.caption || "دیدن پست"}
              />
            </Dialog.Trigger>
            <Dialog.Portal>
              <Dialog.Overlay className="fixed inset-0 bg-slate-950/40" />
              <Dialog.Content className="sheet" dir="rtl">
                <Dialog.Title>نمونه‌کار</Dialog.Title>
                <Image unoptimized alt="" width={480} height={480} src={src} />
                <Dialog.Description>{post.caption}</Dialog.Description>
                <Dialog.Close asChild>
                  <Button variant="outline">بازگشت</Button>
                </Dialog.Close>
              </Dialog.Content>
            </Dialog.Portal>
          </Dialog.Root>
        );
      })}
    </div>
  );
}
