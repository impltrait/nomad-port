"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { Building2, ShieldAlert, ShieldCheck, Sparkles, User as UserIcon } from "lucide-react";
import {
  AUTH_CHANGE_EVENT,
  fetchCurrentUser,
  getAuthToken,
  getCachedUser,
} from "@/lib/auth-client";
import { cn } from "@/lib/utils";
import type { User } from "@/types";

export function SiteHeader() {
  const pathname = usePathname();
  const [user, setUser] = useState<User | null>(null);
  const [authReady, setAuthReady] = useState(false);

  const loadMe = useCallback(async () => {
    const token = getAuthToken();
    if (!token) {
      setUser(null);
      setAuthReady(true);
      return;
    }
    const cached = getCachedUser<User>();
    if (cached) {
      setUser(cached);
      setAuthReady(true);
    }
    const res = await fetchCurrentUser<User>(token);
    if (res.status === "ok") {
      setUser(res.user);
    } else if (res.status === "unauthorized") {
      setUser(null);
    }
    setAuthReady(true);
  }, []);

  useEffect(() => {
    loadMe();
    const onAuthChange = () => loadMe();
    window.addEventListener(AUTH_CHANGE_EVENT, onAuthChange);
    window.addEventListener("storage", onAuthChange);
    return () => {
      window.removeEventListener(AUTH_CHANGE_EVENT, onAuthChange);
      window.removeEventListener("storage", onAuthChange);
    };
  }, [loadMe]);

  const isStaff = user?.role === "admin" || user?.role === "reviewer";
  const hasCompany = Boolean(user?.company);
  const isApprovedCompany = user?.company?.verify_status === "approved";

  const navItems = [
    { href: "/", label: "精选岗位" },
    { href: "/remote/backend", label: "后端" },
    { href: "/remote/ai", label: "AI" },
    { href: "/match", label: "AI 匹配" },
    { href: "/companies", label: "认证企业" },
    { href: "/pricing", label: "会员" },
  ];

  return (
    <header className="apple-glass sticky top-0 z-40 border-b border-black/[0.06]">
      <div className="mx-auto flex min-h-14 max-w-6xl items-center justify-between gap-4 px-4 py-2">
        <Link href="/" className="flex items-center gap-2.5 font-semibold tracking-tight text-[#1d1d1f]">
          <span className="flex h-7 w-7 items-center justify-center rounded-[9px] bg-[#1d1d1f] text-white">
            <ShieldCheck className="h-4 w-4 text-emerald-400" />
          </span>
          <span className="text-[15px] font-semibold">Nomad Port</span>
        </Link>

        {/* 居中极简分段导航（Apple 风格） */}
        <nav
          aria-label="主导航"
          className="hidden items-center gap-1 rounded-full border border-black/[0.05] bg-black/[0.03] p-1 md:flex"
        >
          {navItems.map((item) => {
            const active = item.href === "/" ? pathname === "/" : pathname.startsWith(item.href);
            return (
              <Link
                key={item.href}
                href={item.href}
                className={cn(
                  "rounded-full px-3.5 py-1 text-xs font-medium transition-all",
                  active
                    ? "bg-white text-[#1d1d1f] shadow-xs"
                    : "text-[#6e6e73] hover:text-[#1d1d1f]"
                )}
              >
                {item.label}
              </Link>
            );
          })}
        </nav>

        {/* 角色严格隔离的操作区 */}
        <div className="flex items-center gap-2">
          {isStaff && (
            <Link
              href="/admin/reviews/companies"
              className="apple-pressable inline-flex min-h-8 items-center gap-1 rounded-full bg-[#1d1d1f] px-3 py-1 text-xs font-medium text-white hover:bg-[#333336]"
            >
              <ShieldAlert className="h-3.5 w-3.5 text-emerald-400" />
              审核后台
            </Link>
          )}

          {hasCompany && (
            <Link
              href="/employer/company"
              className="apple-pressable inline-flex min-h-8 items-center gap-1 rounded-full border border-black/[0.08] bg-white px-3 py-1 text-xs font-medium text-[#1d1d1f] hover:bg-black/[0.03]"
            >
              <Building2 className="h-3.5 w-3.5" />
              企业工作台
            </Link>
          )}

          {isApprovedCompany && (
            <Link
              href="/employer/jobs"
              className="apple-pressable inline-flex min-h-8 items-center gap-1 rounded-full bg-emerald-600 px-3 py-1 text-xs font-semibold text-white hover:bg-emerald-700"
            >
              <Sparkles className="h-3.5 w-3.5" />
              发布岗位
            </Link>
          )}

          {!authReady ? (
            <span
              aria-hidden="true"
              className="inline-block h-8 w-16 animate-pulse rounded-full bg-black/[0.06]"
            />
          ) : (
            <Link
              href="/account"
              className="apple-pressable inline-flex min-h-8 items-center gap-1.5 rounded-full border border-black/[0.08] bg-white px-3.5 py-1 text-xs font-medium text-[#1d1d1f] transition-colors hover:bg-black/[0.03]"
            >
              <UserIcon className="h-3.5 w-3.5 text-[#6e6e73]" />
              {user ? user.display_name : "登录"}
            </Link>
          )}
        </div>
      </div>
    </header>
  );
}
