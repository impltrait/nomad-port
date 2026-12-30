import type { Metadata } from "next";
import { SiteHeader } from "@/components/site-header";
import { SafetyBanner } from "@/components/safety-banner";
import { SiteFooter } from "@/components/site-footer";
import "./globals.css";

const SITE_URL = process.env.NEXT_PUBLIC_SITE_URL || "http://localhost:3000";

export const metadata: Metadata = {
  metadataBase: new URL(SITE_URL),
  title: {
    default: "远程集 RemoteCN — 高信噪比中国远程工作严选直招平台",
    template: "%s | 远程集 RemoteCN",
  },
  description:
    "对标 Remotive 打造的中文远程工作严选平台。聚焦国内纯远程、混合办公、海外出海异步岗位，强制透明薪资区间、五险一金/EOR合规、英语等级与外包标识，众包反假远程。",
  keywords: ["远程工作", "在家办公", "远程招聘", "出海远程", "数字游民", "RemoteCN"],
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="zh-CN">
      <body className="flex min-h-screen flex-col">
        <SafetyBanner />
        <SiteHeader />
        <main className="flex-1">{children}</main>
        <SiteFooter />
      </body>
    </html>
  );
}
