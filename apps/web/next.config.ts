import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // Windows 非管理员环境下 pnpm symlink 会触发 EPERM，Docker/Linux 构建时设置 NEXT_STANDALONE=1 启用
  ...(process.env.NEXT_STANDALONE === "1" ? { output: "standalone" as const } : {}),
  reactStrictMode: true,
  images: {
    unoptimized: true,
  },
};

export default nextConfig;
