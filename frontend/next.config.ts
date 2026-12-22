import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  cacheComponents: true,
  partialPrefetching: true,
  // build เป็น server ขนาดเล็ก (.next/standalone) สำหรับใส่ใน Docker image
  output: "standalone",
};

export default nextConfig;
