import type { NextConfig } from "next";

const demo = process.env.DEMO_MODE === "true";
const apiUrl = process.env.API_URL ?? "http://localhost:8080";

const nextConfig: NextConfig = {
  // The browser calls the API at API_URL directly; only demo mode keeps it on this origin.
  env: { NEXT_PUBLIC_API_URL: demo ? "" : apiUrl },
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
      "**/pixel-art/*.svg": {
        type: "raw",
      },
    },
  },
  async headers() {
    return [{
      source: "/:path*",
      headers: [
        { key: "X-Content-Type-Options", value: "nosniff" },
        { key: "X-Frame-Options", value: "DENY" },
        { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
        { key: "Permissions-Policy", value: "camera=(), microphone=(), geolocation=()" },
      ],
    }];
  },
  async rewrites() {
    return demo
      ? [{ source: "/api/:path*", destination: "/demo-api/:path*" }]
      : [{
          // Existing verification emails use APP_URL; preserve that landing path.
          source: "/api/auth/email/verify",
          destination: `${apiUrl}/api/auth/email/verify`,
        }];
  },
};

export default nextConfig;
