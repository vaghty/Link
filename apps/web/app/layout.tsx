import type { ReactNode } from "react";
import "@fontsource-variable/vazirmatn/index.css";
import "./style.css";
import { Providers } from "@/lib/store";

export const metadata = {
  title: "وقتی، لینک نوبت‌دهی کسب‌وکار شما",
  description: "سازماندهی نوبت‌ها، فروش خدمات، مدیریت مشتریان",
  icons: { icon: "/icon.png", apple: "/icon-192.png" },
  manifest: "/manifest.webmanifest",
  themeColor: "#2c3e50",
  viewport: {
    width: "device-width",
    initialScale: 1,
    themeColor: "#2c3e50",
  },
  appleWebApp: {
    capable: true,
    statusBarStyle: "default",
    title: "Vaghty Link",
  },
};

export default function Layout({ children }: { children: ReactNode }) {
  return (
    <html lang="fa" dir="rtl">
      <head>
        <link rel="manifest" href="/manifest.webmanifest" />
        <meta name="theme-color" content="#2c3e50" />
        <link rel="apple-touch-icon" href="/icon-192.png" />
        <meta name="apple-mobile-web-app-capable" content="yes" />
        <meta name="apple-mobile-web-app-status-bar-style" content="default" />
        <meta name="apple-mobile-web-app-title" content="Vaghty" />
        <link rel="icon" type="image/png" sizes="192x192" href="/icon-192.png" />
        <link rel="icon" type="image/png" sizes="512x512" href="/icon-512.png" />
      </head>
      <body>
        <Providers>{children}</Providers>
        <script
          dangerouslySetInnerHTML={{
            __html: `
              if ('serviceWorker' in navigator) {
                window.addEventListener('load', () => {
                  navigator.serviceWorker.register('/sw.js')
                    .then(reg => console.log('SW registered:', reg.scope))
                    .catch(err => console.log('SW registration failed:', err));
                });
              }
            `,
          }}
        />
      </body>
    </html>
  );
}
