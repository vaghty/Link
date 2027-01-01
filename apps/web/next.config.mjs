/** @type {import('next').NextConfig} */
const config = {
  ...(process.env.LINK_STANDALONE === "1" ? { output: "standalone" } : {}),
  devIndicators: false,
  poweredByHeader: false,
  experimental: { cpus: 2 },
  async rewrites() {
    return [
      {
        source: "/callbacks/:gateway(vandar|zarinpal)",
        destination:
          (process.env.API_ORIGIN || "http://127.0.0.1:8080") +
          "/callbacks/:gateway",
      },
      {
        source: "/v1/:path*",
        destination:
          (process.env.API_ORIGIN || "http://127.0.0.1:8080") + "/v1/:path*",
      },
    ];
  },
  async headers() {
    return [
      {
        source: "/:path*",
        headers: [
          { key: "Referrer-Policy", value: "no-referrer" },
          { key: "X-Content-Type-Options", value: "nosniff" },
          { key: "X-Frame-Options", value: "DENY" },
        ],
      },
    ];
  },
};
export default config;
