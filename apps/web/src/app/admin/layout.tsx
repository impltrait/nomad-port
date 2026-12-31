"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useEffect, useState } from "react";
import { Briefcase, Building2, Lock, Settings, ShieldAlert } from "lucide-react";
import { API_BASE, clientHeaders } from "@/lib/api";

export default function AdminLayout({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const [watermarkText, setWatermarkText] = useState("Nomad Port 内部审核水印");
  const [authorized, setAuthorized] = useState<boolean | null>(null);
  const [userRole, setUserRole] = useState<string>("");

  useEffect(() => {
    const token = localStorage.getItem("remotecn_token");
    if (!token) {
      setAuthorized(false);
      return;
    }
    fetch(`${API_BASE}/api/v1/auth/me`, { headers: clientHeaders(token) })
      .then((r) => (r.ok ? r.json() : null))
      .then((d) => {
        const role = d?.data?.role;
        if (role === "admin" || role === "reviewer") {
          setAuthorized(true);
          setUserRole(role);
          if (d?.data?.email) {
            setWatermarkText(`Nomad Port 审核安全水印 · ${d.data.email}`);
          }
        } else {
          setAuthorized(false);
        }
      })
      .catch(() => setAuthorized(false));
  }, []);

  if (authorized === null) {
    return (
      <div className="mx-auto max-w-4xl px-4 py-16 text-center text-xs text-slate-400">
        正在校验审核后台权限...
      </div>
    );
  }

  if (!authorized) {
    return (
      <div className="mx-auto max-w-md px-4 py-16 text-center">
        <div className="rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
          <Lock className="mx-auto h-8 w-8 text-slate-400" />
          <h1 className="mt-3 text-base font-bold text-slate-900">无权限访问</h1>
          <p className="mt-1 text-xs text-slate-500">
            该区域仅限平台授权审核员与管理员访问。
          </p>
          <Link
            href="/"
            className="mt-5 inline-flex rounded-lg bg-emerald-600 px-4 py-2 text-xs font-semibold text-white hover:bg-emerald-700"
          >
            返回岗位大厅
          </Link>
        </div>
      </div>
    );
  }

  const tabs = [
    { href: "/admin/reviews/companies", label: "企业 KYB 审核", icon: Building2 },
    { href: "/admin/reviews/jobs", label: "岗位预审与审计追踪", icon: Briefcase },
    ...(userRole === "admin"
      ? [{ href: "/admin/settings", label: "系统配置与权限", icon: Settings }]
      : []),
  ];

  return (
    <div className="relative mx-auto max-w-6xl px-4 py-6">
      {/* 审核页面防泄密安全水印 */}
      <div
        aria-hidden="true"
        className="pointer-events-none fixed inset-0 z-30 grid grid-cols-3 place-items-center overflow-hidden opacity-[0.045] select-none"
      >
        {Array.from({ length: 9 }).map((_, idx) => (
          <span key={idx} className="-rotate-24 whitespace-nowrap text-sm font-bold tracking-widest text-slate-900">
            {watermarkText}
          </span>
        ))}
      </div>

      <div className="relative z-10 mb-6 flex flex-col gap-4 rounded-2xl border border-slate-800 bg-slate-900 p-5 text-white shadow-sm lg:flex-row lg:items-center lg:justify-between">
        <div>
          <div className="inline-flex items-center gap-1.5 text-xs font-semibold text-emerald-400">
            <ShieldAlert className="h-4 w-4" />
            平台风控与内容审核中心
          </div>
          <h1 className="mt-1 text-xl font-bold">企业资质核验 · 岗位先审后发 · 合规留痕</h1>
        </div>

        <nav className="flex flex-wrap gap-1.5 rounded-xl bg-slate-800 p-1">
          {tabs.map((t) => {
            const Icon = t.icon;
            const active = pathname.startsWith(t.href);
            return (
              <Link
                key={t.href}
                href={t.href}
                className={`inline-flex items-center gap-1.5 rounded-lg px-3.5 py-2 text-xs font-semibold transition-all ${
                  active
                    ? "bg-emerald-600 text-white shadow-sm"
                    : "text-slate-300 hover:text-white"
                }`}
              >
                <Icon className="h-3.5 w-3.5" />
                {t.label}
              </Link>
            );
          })}
        </nav>
      </div>

      <div className="relative z-10">{children}</div>
    </div>
  );
}
