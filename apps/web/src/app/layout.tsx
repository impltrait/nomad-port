import type { Metadata } from "next";
import { SiteHeader } from "@/components/site-header";
import { SafetyBanner } from "@/components/safety-banner";
import { SiteFooter } from "@/components/site-footer";
import "./globals.css";

const SITE_URL = process.env.NEXT_PUBLIC_SITE_URL || "http://localhost:3000";

export const metadata: Metadata = {
  metadataBase: new URL(SITE_URL),
  title: {
    default: "Nomad Port",
    template: "%s · Nomad Port",
  },
  description:
    "Nomad Port 面向中国互联网与数字游民群体的远程工作严选直招平台。坚持企业营业执照核验、岗前人工审帖、薪资与五险一金/EOR透明。",
  keywords: ["Nomad Port", "远程工作", "在家办公", "远程招聘", "出海远程", "数字游民"],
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
