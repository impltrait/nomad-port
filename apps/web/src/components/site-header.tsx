"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { Building2, ShieldAlert, ShieldCheck, Sparkles, User as UserIcon } from "lucide-react";
import { API_BASE, clientHeaders } from "@/lib/api";
import { cn } from "@/lib/utils";
import type { User } from "@/types";

export function SiteHeader() {
  const pathname = usePathname();
  const [user, setUser] = useState<User | null>(null);

  const loadMe = useCallback(() => {
    const token = localStorage.getItem("remotecn_token");
    if (!token) {
      setUser(null);
      return;
    }
    fetch(`${API_BASE}/api/v1/auth/me`, { headers: clientHeaders(token) })
      .then((r) => (r.ok ? r.json() : null))
      .then((d) => {
        if (d?.data) setUser(d.data as User);
        else setUser(null);
      })
      .catch(() => {});
  }, []);

  useEffect(() => {
    loadMe();
    const onAuthChange = () => loadMe();
    window.addEventListener("remotecn-auth-change", onAuthChange);
    window.addEventListener("storage", onAuthChange);
    return () => {
      window.removeEventListener("remotecn-auth-change", onAuthChange);
      window.removeEventListener("storage", onAuthChange);
    };
  }, [loadMe]);

  const isStaff = user?.role === "admin" || user?.role === "reviewer";
  const hasCompany = Boolean(user?.company);
  const isApprovedCompany = user?.company?.verify_status === "approved";

  const navItems = [
    { href: "/", label: "精选岗位" },
    { href: "/remote/backend", label: "后端研发" },
    { href: "/remote/ai", label: "AI / 大模型" },
    { href: "/match", label: "AI 简历匹配" },
    { href: "/companies", label: "认证企业" },
    { href: "/pricing", label: "会员服务" },
  ];

  return (
    <header className="sticky top-0 z-40 border-b border-slate-200/80 bg-white/95 backdrop-blur-md">
      <div className="mx-auto flex h-15 max-w-6xl items-center justify-between px-4 py-2.5">
        <div className="flex items-center gap-6">
          <Link href="/" className="flex items-center gap-2.5 font-bold tracking-tight text-slate-900">
            <span className="flex h-8 w-8 items-center justify-center rounded-xl bg-gradient-to-br from-emerald-500 to-teal-600 text-white shadow-sm">
              <ShieldCheck className="h-4.5 w-4.5" />
            </span>
            <div className="flex items-center gap-1.5">
              <span className="text-[16px]">远程集</span>
              <span className="hidden rounded-md border border-emerald-200/80 bg-emerald-50 px-1.5 py-0.5 text-[10px] font-semibold tracking-wider text-emerald-700 sm:inline">
                REMOTECN
              </span>
            </div>
          </Link>

          <nav aria-label="主导航" className="hidden items-center gap-0.5 lg:flex">
            {navItems.map((item) => {
              const active = item.href === "/" ? pathname === "/" : pathname.startsWith(item.href);
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  className={cn(
                    "rounded-lg px-3 py-1.5 text-sm font-medium transition-colors",
                    active
                      ? "bg-emerald-50 text-emerald-700"
                      : "text-slate-600 hover:bg-slate-100/80 hover:text-slate-900"
                  )}
                >
                  {item.label}
                </Link>
              );
            })}
          </nav>
        </div>

        {/* 右侧操作区：严格按角色隔离，普通求职者不可见企业工作台/审核后台/发布岗位 */}
        <div className="flex items-center gap-2">
          {isStaff && (
            <Link
              href="/admin/reviews/companies"
              className="inline-flex items-center gap-1 rounded-lg border border-slate-300 bg-slate-900 px-3 py-1.5 text-xs font-medium text-white transition-colors hover:bg-slate-800"
            >
              <ShieldAlert className="h-3.5 w-3.5 text-emerald-400" />
              审核后台
            </Link>
          )}

          {hasCompany && (
            <Link
              href="/employer/company"
              className="inline-flex items-center gap-1 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs font-medium text-slate-700 transition-colors hover:border-emerald-300 hover:text-emerald-700"
            >
              <Building2 className="h-3.5 w-3.5" />
              企业工作台
            </Link>
          )}

          {isApprovedCompany && (
            <Link
              href="/employer/jobs"
              className="inline-flex h-8 items-center gap-1.5 rounded-lg bg-gradient-to-r from-emerald-600 to-teal-600 px-3 text-xs font-semibold text-white shadow-sm transition-all hover:from-emerald-700 hover:to-teal-700"
            >
              <Sparkles className="h-3.5 w-3.5" />
              发布远程岗
            </Link>
          )}

          <Link
            href="/account"
            className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 text-xs font-medium text-slate-700 transition-colors hover:border-emerald-300 hover:text-emerald-700"
          >
            <UserIcon className="h-3.5 w-3.5 text-slate-500" />
            {user ? user.display_name : "登录 / 注册"}
          </Link>
        </div>
      </div>
    </header>
  );
}
