import type { NextConfig } from "next";

const apiUrl = process.env.API_URL ?? "http://localhost:8080";

const nextConfig: NextConfig = {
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
  async rewrites() {
    return [{ source: "/api/:path*", destination: process.env.DEMO_MODE === "true" ? "/demo-api/:path*" : `${apiUrl}/api/:path*` }];
  },
};

export default nextConfig;
