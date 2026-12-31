"use client";
import { Suspense, type ReactNode } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { Brand } from "@/components/frame";
import "./style.css";

const tabs = [
  ["/admin/businesses", "کسب‌وکارها"],
  ["/admin/services", "خدمات"],
  ["/admin/billing", "اشتراک‌ها"],
  ["/admin/moderation", "نظارت"],
];
export default function AdminLayout({ children }: { children: ReactNode }) {
  const path = usePathname();
  return (
    <main className="admin">
      <header>
        <Brand />
        <nav aria-label="مدیریت وقتی">
          {tabs.map(([href, title]) => (
            <Link
              key={href}
              href={href}
              prefetch={false}
              aria-current={href === path ? "page" : undefined}
            >
              {title}
            </Link>
          ))}
        </nav>
      </header>
      <section className="admin-content">
        <Suspense fallback={<p role="status">در حال دریافت اطلاعات…</p>}>
          {children}
        </Suspense>
      </section>
    </main>
  );
}
