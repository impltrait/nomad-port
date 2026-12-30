"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import {
  Bell,
  Building2,
  Crown,
  Eye,
  EyeOff,
  LogOut,
  RefreshCw,
  ShieldAlert,
  UserCheck,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { API_BASE, clientHeaders } from "@/lib/api";
import type { User } from "@/types";

export default function AccountPage() {
  const [mode, setMode] = useState<"login" | "register">("login");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [displayName, setDisplayName] = useState("");

  // 图形验证码状态
  const [captchaId, setCaptchaId] = useState("");
  const [captchaImg, setCaptchaImg] = useState("");
  const [captchaCode, setCaptchaCode] = useState("");
  const [captchaLoading, setCaptchaLoading] = useState(false);

  const [user, setUser] = useState<User | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  // 订阅管理
  const [subs, setSubs] = useState<
    { id: number; channel: string; target: string; tags: string[]; is_active: boolean }[]
  >([]);
  const [subChannel, setSubChannel] = useState<"email" | "wecom" | "wechat_mp">("email");
  const [subTarget, setSubTarget] = useState("");
  const [subTags, setSubTags] = useState("go, postgresql");
  const [subNotice, setSubNotice] = useState("");

  const fetchCaptcha = useCallback(async () => {
    setCaptchaLoading(true);
    try {
      const res = await fetch(`${API_BASE}/api/v1/auth/captcha`);
      const body = await res.json().catch(() => ({}));
      if (res.ok && body?.data) {
        setCaptchaId(body.data.captcha_id);
        setCaptchaImg(body.data.image_data);
        setCaptchaCode("");
      }
    } finally {
      setCaptchaLoading(false);
    }
  }, []);

  const loadSubs = (token: string) => {
    fetch(`${API_BASE}/api/v1/subscriptions`, { headers: clientHeaders(token) })
      .then((r) => (r.ok ? r.json() : null))
      .then((d) => {
        if (Array.isArray(d?.data)) setSubs(d.data);
      })
      .catch(() => {});
  };

  useEffect(() => {
    const token = localStorage.getItem("remotecn_token");
    if (!token) {
      fetchCaptcha();
      return;
    }
    fetch(`${API_BASE}/api/v1/auth/me`, { headers: clientHeaders(token) })
      .then((r) => (r.ok ? r.json() : null))
      .then((d) => {
        if (d?.data) {
          setUser(d.data as User);
          loadSubs(token);
        } else {
          localStorage.removeItem("remotecn_token");
          fetchCaptcha();
        }
      })
      .catch(() => fetchCaptcha());
  }, [fetchCaptcha]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError("");
    try {
      const endpoint = mode === "login" ? "/api/v1/auth/login" : "/api/v1/auth/register";
      const payload =
        mode === "login"
          ? { email, password, captcha_id: captchaId, captcha_code: captchaCode }
          : {
              email,
              password,
              display_name: displayName,
              captcha_id: captchaId,
              captcha_code: captchaCode,
            };
      const res = await fetch(`${API_BASE}${endpoint}`, {
        method: "POST",
        headers: clientHeaders(),
        body: JSON.stringify(payload),
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) {
        fetchCaptcha();
        throw new Error(body?.error?.message || "操作失败，请重试");
      }
      localStorage.setItem("remotecn_token", body.data.token);
      setUser(body.data.user as User);
      loadSubs(body.data.token);
      window.dispatchEvent(new Event("remotecn-auth-change"));
    } catch (err) {
      setError(err instanceof Error ? err.message : "操作失败");
    } finally {
      setLoading(false);
    }
  };

  const logout = () => {
    localStorage.removeItem("remotecn_token");
    setUser(null);
    window.dispatchEvent(new Event("remotecn-auth-change"));
    fetchCaptcha();
  };

  const handleAddSub = async (e: React.FormEvent) => {
    e.preventDefault();
    const token = localStorage.getItem("remotecn_token");
    if (!token) return;
    setSubNotice("");
    const res = await fetch(`${API_BASE}/api/v1/subscriptions`, {
      method: "POST",
      headers: clientHeaders(token),
      body: JSON.stringify({
        channel: subChannel,
        target: subTarget,
        tags: subTags
          .split(",")
          .map((s) => s.trim())
          .filter(Boolean),
      }),
    });
    const body = await res.json().catch(() => ({}));
    if (!res.ok) {
      setSubNotice(body?.error?.message || "订阅失败");
      return;
    }
    setSubTarget("");
    setSubNotice("订阅已生效，有匹配新岗位上线时将实时推送通知。");
    loadSubs(token);
  };

  if (user) {
    const isStaff = user.role === "admin" || user.role === "reviewer";
    return (
      <div className="mx-auto max-w-3xl px-4 py-8 space-y-5">
        <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-sm">
          <div className="flex flex-wrap items-start justify-between gap-4">
            <div>
              <div className="flex items-center gap-2">
                <UserCheck className="h-5 w-5 text-emerald-600" />
                <h1 className="text-xl font-bold text-slate-900">{user.display_name}</h1>
              </div>
              <p className="mt-1 text-xs text-slate-500">{user.email}</p>
              <div className="mt-3 flex flex-wrap gap-2">
                <Badge variant={user.membership_tier === "pro" ? "amber" : "secondary"} className="gap-1">
                  {user.membership_tier === "pro" && <Crown className="h-3 w-3" />}
                  {user.membership_tier === "pro" ? "Pro 会员" : "标准会员"}
                </Badge>
                {user.company && (
                  <Badge variant={user.company.verify_status === "approved" ? "success" : "amber"}>
                    已绑定企业：{user.company.name}
                  </Badge>
                )}
              </div>
            </div>

            <div className="flex flex-wrap gap-2">
              {isStaff && (
                <Link
                  href="/admin/reviews/companies"
                  className="inline-flex h-8 items-center gap-1.5 rounded-lg bg-slate-900 px-3 text-xs font-medium text-white hover:bg-slate-800"
                >
                  <ShieldAlert className="h-3.5 w-3.5 text-emerald-400" /> 进入审核后台
                </Link>
              )}
              {user.company && (
                <Link
                  href="/employer/company"
                  className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-emerald-200 bg-emerald-50 px-3 text-xs font-medium text-emerald-800 hover:bg-emerald-100"
                >
                  <Building2 className="h-3.5 w-3.5" /> 进入企业工作台
                </Link>
              )}
              <Button variant="outline" size="sm" onClick={logout} className="gap-1.5">
                <LogOut className="h-3.5 w-3.5" /> 退出登录
              </Button>
            </div>
          </div>
        </div>

        {/* 新岗实时推送订阅 */}
        <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-sm">
          <h2 className="flex items-center gap-2 text-sm font-bold text-slate-900">
            <Bell className="h-4 w-4 text-emerald-600" />
            新岗实时推送订阅
          </h2>
          <p className="mt-1 text-xs text-slate-500">
            配置关注的技能关键词与接收方式，新远程岗位通过审核上线后将第一时间送达。
          </p>
          <form onSubmit={handleAddSub} className="mt-4 grid gap-2.5 sm:grid-cols-4">
            <select
              aria-label="推送渠道"
              value={subChannel}
              onChange={(e) => setSubChannel(e.target.value as "email" | "wecom" | "wechat_mp")}
              className="h-9 rounded-lg border border-slate-200 bg-slate-50 px-2.5 text-xs"
            >
              <option value="email">邮件推送</option>
              <option value="wecom">企业微信 Webhook</option>
              <option value="wechat_mp">微信服务号</option>
            </select>
            <input
              aria-label="接收地址"
              value={subTarget}
              onChange={(e) => setSubTarget(e.target.value)}
              placeholder={
                subChannel === "wecom"
                  ? "https://qyapi.weixin.qq.com/..."
                  : subChannel === "email"
                    ? "you@example.com"
                    : "微信 OpenID"
              }
              className="h-9 rounded-lg border border-slate-200 bg-slate-50 px-3 text-xs sm:col-span-2"
              required
            />
            <Button type="submit" size="sm" className="h-9">添加订阅</Button>
            <input
              aria-label="关注技能标签"
              value={subTags}
              onChange={(e) => setSubTags(e.target.value)}
              placeholder="关注标签（英文逗号分隔，如 go, ai, nextjs）"
              className="h-9 rounded-lg border border-slate-200 bg-slate-50 px-3 text-xs sm:col-span-4"
            />
          </form>
          {subNotice && <p className="mt-2 text-xs text-emerald-700">{subNotice}</p>}
          <div className="mt-4 space-y-2">
            {subs.length === 0 ? (
              <p className="text-xs text-slate-400">暂未添加推送订阅</p>
            ) : (
              subs.map((s) => (
                <div
                  key={s.id}
                  className="flex items-center justify-between rounded-lg border border-slate-100 bg-slate-50 px-3 py-2 text-xs"
                >
                  <div className="min-w-0">
                    <Badge variant="outline" className="mr-2">{s.channel}</Badge>
                    <span className="break-all font-medium text-slate-800">{s.target}</span>
                    {s.tags?.length > 0 && (
                      <span className="ml-2 text-slate-500">#{s.tags.join(" #")}</span>
                    )}
                  </div>
                  <Badge variant={s.is_active ? "success" : "secondary"}>
                    {s.is_active ? "推送中" : "已暂停"}
                  </Badge>
                </div>
              ))
            )}
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-md px-4 py-10">
      <div className="rounded-2xl border border-slate-200 bg-white p-6 shadow-sm">
        <div className="mb-5 text-center">
          <h1 className="text-lg font-bold text-slate-900">
            {mode === "login" ? "登录远程集" : "注册远程集账号"}
          </h1>
          <p className="mt-1 text-xs text-slate-500">
            浏览严选直招远程岗位、收藏心仪职位、开启新岗实时推送
          </p>
        </div>

        <div className="mb-5 flex gap-1.5 rounded-lg bg-slate-100 p-1">
          <button
            type="button"
            onClick={() => {
              setMode("login");
              setError("");
              fetchCaptcha();
            }}
            className={`flex-1 rounded-md py-1.5 text-xs font-semibold transition-colors ${
              mode === "login" ? "bg-white text-slate-900 shadow-sm" : "text-slate-600"
            }`}
          >
            登录
          </button>
          <button
            type="button"
            onClick={() => {
              setMode("register");
              setError("");
              fetchCaptcha();
            }}
            className={`flex-1 rounded-md py-1.5 text-xs font-semibold transition-colors ${
              mode === "register" ? "bg-white text-slate-900 shadow-sm" : "text-slate-600"
            }`}
          >
            注册账号
          </button>
        </div>

        <form onSubmit={handleSubmit} className="space-y-3.5">
          {mode === "register" && (
            <div>
              <label htmlFor="auth-display-name" className="mb-1 block text-xs font-medium text-slate-700">
                昵称
              </label>
              <input
                id="auth-display-name"
                name="name"
                type="text"
                autoComplete="name"
                enterKeyHint="next"
                value={displayName}
                onChange={(e) => setDisplayName(e.target.value)}
                placeholder="请输入您的称呼"
                className="h-9 w-full rounded-lg border border-slate-200 bg-slate-50 px-3 text-sm focus:border-emerald-500 focus:bg-white focus:outline-none"
                required
              />
            </div>
          )}

          <div>
            <label htmlFor="auth-email" className="mb-1 block text-xs font-medium text-slate-700">
              邮箱
            </label>
            <input
              id="auth-email"
              name="email"
              type="email"
              autoComplete="email"
              spellCheck={false}
              enterKeyHint="next"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="name@example.com"
              className="h-9 w-full rounded-lg border border-slate-200 bg-slate-50 px-3 text-sm focus:border-emerald-500 focus:bg-white focus:outline-none"
              required
            />
          </div>

          <div>
            <label htmlFor="auth-password" className="mb-1 block text-xs font-medium text-slate-700">
              密码
            </label>
            <div className="relative">
              <input
                id="auth-password"
                name="password"
                type={showPassword ? "text" : "password"}
                autoComplete={mode === "login" ? "current-password" : "new-password"}
                enterKeyHint="next"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                minLength={8}
                placeholder="至少 8 位字符"
                className="h-9 w-full rounded-lg border border-slate-200 bg-slate-50 pl-3 pr-9 text-sm focus:border-emerald-500 focus:bg-white focus:outline-none"
                required
              />
              <button
                type="button"
                onClick={() => setShowPassword((v) => !v)}
                aria-label={showPassword ? "隐藏密码" : "显示密码"}
                className="absolute right-2 top-1/2 -translate-y-1/2 rounded p-1 text-slate-400 hover:text-slate-700"
              >
                {showPassword ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
              </button>
            </div>
          </div>

          {/* 图形验证码 */}
          <div>
            <label htmlFor="auth-captcha" className="mb-1 block text-xs font-medium text-slate-700">
              图形验证码
            </label>
            <div className="flex items-center gap-2">
              <input
                id="auth-captcha"
                name="captcha_code"
                type="text"
                autoComplete="off"
                spellCheck={false}
                maxLength={4}
                enterKeyHint="done"
                value={captchaCode}
                onChange={(e) => setCaptchaCode(e.target.value.toUpperCase())}
                placeholder="4 位验证码"
                className="h-10 flex-1 rounded-lg border border-slate-200 bg-slate-50 px-3 text-sm font-mono tracking-widest uppercase focus:border-emerald-500 focus:bg-white focus:outline-none"
                required
              />
              <button
                type="button"
                onClick={fetchCaptcha}
                title="点击刷新验证码"
                aria-label="刷新图形验证码"
                className="relative flex h-10 w-32 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-slate-200 bg-slate-50 hover:border-emerald-300"
              >
                {captchaImg ? (
                  /* eslint-disable-next-line @next/next/no-img-element */
                  <img src={captchaImg} alt="图形验证码" className="h-full w-full object-cover" />
                ) : (
                  <RefreshCw className={`h-4 w-4 text-slate-400 ${captchaLoading ? "animate-spin" : ""}`} />
                )}
              </button>
            </div>
          </div>

          {error && (
            <p role="alert" className="rounded-lg bg-rose-50 px-3 py-2 text-xs text-rose-700">
              {error}
            </p>
          )}

          <Button type="submit" disabled={loading} className="w-full">
            {loading ? "提交中..." : mode === "login" ? "登录远程集" : "创建账号"}
          </Button>
        </form>
      </div>
    </div>
  );
}
