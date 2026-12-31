import type { ReactNode } from "react";
import "@fontsource-variable/vazirmatn/index.css";
import "./style.css";
import { Providers } from "@/lib/store";
export const metadata = {
  title: "وقتی، لینک نوبت‌دهی کسب‌وکار شما",
  icons: { icon: "/icon.png", apple: "/icon-192.png" },
  robots: { index: false, follow: false },
};
export const viewport = { themeColor: "#ffffff" };
export default function Layout({ children }: { children: ReactNode }) {
  return (
    <html lang="fa" dir="rtl">
      <body>
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}
