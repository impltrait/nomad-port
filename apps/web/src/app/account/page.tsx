"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import {
  Bell,
  Building2,
  Crown,
  Eye,
  EyeOff,
  KeyRound,
  LogOut,
  RefreshCw,
  ShieldAlert,
  UserCheck,
  UserCog,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { API_BASE, clientHeaders } from "@/lib/api";
import {
  clearAuthSession,
  fetchCurrentUser,
  getAuthToken,
  getCachedUser,
  setAuthSession,
  updateCachedUser,
} from "@/lib/auth-client";
import type { User } from "@/types";

interface FullUser extends User {
  phone?: string | null;
  preferences?: Record<string, string> | string;
}

export default function AccountPage() {
  const [mode, setMode] = useState<"login" | "register">("login");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [displayName, setDisplayName] = useState("");

  // 图形验证码
  const [captchaId, setCaptchaId] = useState("");
  const [captchaImg, setCaptchaImg] = useState("");
  const [captchaCode, setCaptchaCode] = useState("");
  const [captchaLoading, setCaptchaLoading] = useState(false);

  const [user, setUser] = useState<FullUser | null>(null);
  const [authChecking, setAuthChecking] = useState(true);
  const [sessionError, setSessionError] = useState(false);
  const [activeTab, setActiveTab] = useState<"profile" | "subs" | "security">("profile");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  // 个人资料表单
  const [profileForm, setProfileForm] = useState({
    display_name: "",
    phone: "",
    headline: "",
    timezone: "UTC+8 北京时间",
    portfolio_url: "",
    job_status: "open_to_offers",
    preferred_work_mode: "remote_cn",
    target_salary: "",
  });
  const [profileNotice, setProfileNotice] = useState<{ tone: "ok" | "err"; text: string } | null>(null);

  // 修改密码表单
  const [pwdForm, setPwdForm] = useState({ current_password: "", new_password: "" });
  const [pwdNotice, setPwdNotice] = useState<{ tone: "ok" | "err"; text: string } | null>(null);

  // 订阅管理
  const [subs, setSubs] = useState<
    { id: number; channel: string; target: string; tags: string[]; is_active: boolean }[]
  >([]);
  const [subChannel, setSubChannel] = useState<"email" | "wecom" | "wechat_mp">("email");
  const [subTarget, setSubTarget] = useState("");
  const [subTags, setSubTags] = useState("go, postgresql");
  const [subNotice, setSubNotice] = useState("");

  const syncProfileForm = (u: FullUser) => {
    let prefs: Record<string, string> = {};
    if (typeof u.preferences === "string") {
      try {
        prefs = JSON.parse(u.preferences);
      } catch {
        prefs = {};
      }
    } else if (u.preferences && typeof u.preferences === "object") {
      prefs = u.preferences;
    }
    setProfileForm({
      display_name: u.display_name || "",
      phone: u.phone || "",
      headline: prefs.headline || "",
      timezone: prefs.timezone || "UTC+8 北京时间",
      portfolio_url: prefs.portfolio_url || "",
      job_status: prefs.job_status || "open_to_offers",
      preferred_work_mode: prefs.preferred_work_mode || "remote_cn",
      target_salary: prefs.target_salary || "",
    });
  };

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

  const hydrateSession = useCallback(async () => {
    const token = getAuthToken();
    if (!token) {
      setUser(null);
      setSessionError(false);
      setAuthChecking(false);
      fetchCaptcha();
      return;
    }

    const cached = getCachedUser<FullUser>();
    if (cached) {
      setUser(cached);
      syncProfileForm(cached);
      setAuthChecking(false);
    }

    const res = await fetchCurrentUser<FullUser>(token);
    if (res.status === "ok") {
      setUser(res.user);
      syncProfileForm(res.user);
      loadSubs(token);
      setSessionError(false);
      setAuthChecking(false);
    } else if (res.status === "unauthorized") {
      setUser(null);
      setSessionError(false);
      setAuthChecking(false);
      fetchCaptcha();
    } else {
      // 网络或服务端临时异常：绝不清除 token，避免误闪退登录
      setSessionError(!cached);
      setAuthChecking(false);
    }
  }, [fetchCaptcha]);

  useEffect(() => {
    hydrateSession();
  }, [hydrateSession]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    setError("");
    try {
      const endpoint = mode === "login" ? "/api/v1/auth/login" : "/api/v1/auth/register";
      const payload =
        mode === "login"
          ? { email, password, captcha_id: captchaId, captcha_code: captchaCode }
          : { email, password, display_name: displayName, captcha_id: captchaId, captcha_code: captchaCode };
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
      const u = body.data.user as FullUser;
      setAuthSession(body.data.token, u);
      setUser(u);
      syncProfileForm(u);
      loadSubs(body.data.token);
    } catch (err) {
      setError(err instanceof Error ? err.message : "操作失败");
    } finally {
      setLoading(false);
    }
  };

  const handleSaveProfile = async (e: React.FormEvent) => {
    e.preventDefault();
    const token = localStorage.getItem("remotecn_token");
    if (!token) return;
    setProfileNotice(null);
    const res = await fetch(`${API_BASE}/api/v1/auth/profile`, {
      method: "PUT",
      headers: clientHeaders(token),
      body: JSON.stringify(profileForm),
    });
    const body = await res.json().catch(() => ({}));
    if (!res.ok) {
      setProfileNotice({ tone: "err", text: body?.error?.message || "保存失败" });
      return;
    }
    const updated = body.data as FullUser;
    setUser(updated);
    updateCachedUser(updated);
    setProfileNotice({ tone: "ok", text: "个人资料与求职偏好已更新保存。" });
  };

  const handleChangePassword = async (e: React.FormEvent) => {
    e.preventDefault();
    const token = localStorage.getItem("remotecn_token");
    if (!token) return;
    setPwdNotice(null);
    const res = await fetch(`${API_BASE}/api/v1/auth/password`, {
      method: "PUT",
      headers: clientHeaders(token),
      body: JSON.stringify(pwdForm),
    });
    const body = await res.json().catch(() => ({}));
    if (!res.ok) {
      setPwdNotice({ tone: "err", text: body?.error?.message || "修改失败" });
      return;
    }
    setPwdForm({ current_password: "", new_password: "" });
    setPwdNotice({ tone: "ok", text: "密码修改成功，下次登录请使用新密码。" });
  };

  const logout = () => {
    clearAuthSession();
    setUser(null);
    setSessionError(false);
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
        tags: subTags.split(",").map((s) => s.trim()).filter(Boolean),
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

  const inputCls =
    "min-h-9 w-full rounded-xl border border-black/[0.08] bg-slate-50 px-3 py-1.5 text-sm focus:border-emerald-500 focus:bg-white focus:outline-none";

  if (authChecking) {
    return (
      <div className="mx-auto max-w-3xl px-4 py-8 space-y-5">
        <div className="apple-card animate-pulse rounded-[24px] p-6 space-y-4">
          <div className="h-6 w-36 rounded-lg bg-black/[0.06]" />
          <div className="h-4 w-52 rounded-lg bg-black/[0.04]" />
          <div className="h-10 w-full rounded-full bg-black/[0.04]" />
        </div>
        <div className="apple-card animate-pulse rounded-[24px] p-6 space-y-4">
          <div className="h-5 w-44 rounded-lg bg-black/[0.06]" />
          <div className="grid gap-4 sm:grid-cols-2">
            <div className="h-10 rounded-xl bg-black/[0.04]" />
            <div className="h-10 rounded-xl bg-black/[0.04]" />
            <div className="h-10 rounded-xl bg-black/[0.04]" />
            <div className="h-10 rounded-xl bg-black/[0.04]" />
          </div>
        </div>
      </div>
    );
  }

  if (sessionError && !user) {
    return (
      <div className="mx-auto max-w-md px-4 py-16 text-center">
        <div className="apple-card rounded-[24px] p-7 space-y-4">
          <h1 className="text-base font-bold text-[#1d1d1f]">暂时无法连接认证服务</h1>
          <p className="text-xs text-[#6e6e73]">
            您的登录状态已保留，请确认后端 API 服务（localhost:8080）正常运行后重试。
          </p>
          <div className="flex justify-center gap-2.5">
            <Button size="sm" onClick={() => { setAuthChecking(true); hydrateSession(); }}>
              重新连接
            </Button>
            <Button size="sm" variant="outline" onClick={logout}>
              重新登录
            </Button>
          </div>
        </div>
      </div>
    );
  }

  if (user) {
    const isStaff = user.role === "admin" || user.role === "reviewer";
    return (
      <div className="mx-auto max-w-3xl px-4 py-8 space-y-5">
        {/* 账号名片 */}
        <div className="apple-card rounded-[24px] p-6">
          <div className="flex flex-wrap items-start justify-between gap-4">
            <div>
              <div className="flex items-center gap-2">
                <UserCheck className="h-5 w-5 text-emerald-600" />
                <h1 className="text-xl font-bold">{user.display_name}</h1>
              </div>
              <p className="mt-1 text-xs text-[#6e6e73]">{user.email}</p>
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
                  className="apple-pressable inline-flex min-h-8 items-center gap-1.5 rounded-full bg-[#1d1d1f] px-3.5 text-xs font-medium text-white"
                >
                  <ShieldAlert className="h-3.5 w-3.5 text-emerald-400" /> 审核后台
                </Link>
              )}
              {user.company && (
                <Link
                  href="/employer/company"
                  className="apple-pressable inline-flex min-h-8 items-center gap-1.5 rounded-full border border-emerald-500/30 bg-emerald-500/10 px-3.5 text-xs font-medium text-emerald-700"
                >
                  <Building2 className="h-3.5 w-3.5" /> 企业工作台
                </Link>
              )}
              <Button variant="outline" size="sm" onClick={logout} className="gap-1.5">
                <LogOut className="h-3.5 w-3.5" /> 退出登录
              </Button>
            </div>
          </div>

          {/* Apple 分段 Tab */}
          <div className="mt-6 flex gap-1.5 rounded-full bg-black/[0.045] p-1">
            {[
              { id: "profile", label: "个人资料与偏好", icon: UserCog },
              { id: "subs", label: "新岗推送订阅", icon: Bell },
              { id: "security", label: "账号安全", icon: KeyRound },
            ].map((t) => {
              const Icon = t.icon;
              return (
                <button
                  key={t.id}
                  type="button"
                  onClick={() => setActiveTab(t.id as "profile" | "subs" | "security")}
                  className={`flex flex-1 items-center justify-center gap-1.5 rounded-full py-2 text-xs font-semibold transition-all ${
                    activeTab === t.id ? "bg-white text-[#1d1d1f] shadow-xs" : "text-[#6e6e73]"
                  }`}
                >
                  <Icon className="h-3.5 w-3.5" /> {t.label}
                </button>
              );
            })}
          </div>
        </div>

        {/* Tab 1: 个人资料与远程求职偏好 */}
        {activeTab === "profile" && (
          <form onSubmit={handleSaveProfile} className="apple-card rounded-[24px] p-6 space-y-4">
            <h2 className="text-sm font-bold">个人资料与远程偏好设置</h2>
            <div className="grid gap-4 sm:grid-cols-2">
              <div>
                <label htmlFor="p-name" className="mb-1 block text-xs font-medium text-[#6e6e73]">昵称 *</label>
                <input id="p-name" value={profileForm.display_name} onChange={(e) => setProfileForm({ ...profileForm, display_name: e.target.value })} className={inputCls} required />
              </div>
              <div>
                <label htmlFor="p-phone" className="mb-1 block text-xs font-medium text-[#6e6e73]">绑定手机号</label>
                <input id="p-phone" type="tel" autoComplete="tel" value={profileForm.phone} onChange={(e) => setProfileForm({ ...profileForm, phone: e.target.value })} placeholder="13800138000" className={inputCls} />
              </div>
              <div>
                <label htmlFor="p-headline" className="mb-1 block text-xs font-medium text-[#6e6e73]">职业头衔</label>
                <input id="p-headline" value={profileForm.headline} onChange={(e) => setProfileForm({ ...profileForm, headline: e.target.value })} placeholder="例如：资深 Go / 分布式系统工程师" className={inputCls} />
              </div>
              <div>
                <label htmlFor="p-tz" className="mb-1 block text-xs font-medium text-[#6e6e73]">所在时区</label>
                <select id="p-tz" value={profileForm.timezone} onChange={(e) => setProfileForm({ ...profileForm, timezone: e.target.value })} className={inputCls}>
                  <option value="UTC+8 北京时间">UTC+8 北京时间</option>
                  <option value="UTC+9 东京/首尔">UTC+9 东京/首尔</option>
                  <option value="UTC+7 东南亚">UTC+7 东南亚</option>
                  <option value="UTC+0 欧洲时区">UTC+0 欧洲时区</option>
                  <option value="UTC-8 北美西岸">UTC-8 北美西岸</option>
                </select>
              </div>
              <div>
                <label htmlFor="p-status" className="mb-1 block text-xs font-medium text-[#6e6e73]">当前求职状态</label>
                <select id="p-status" value={profileForm.job_status} onChange={(e) => setProfileForm({ ...profileForm, job_status: e.target.value })} className={inputCls}>
                  <option value="actively_looking">积极看机会（随时可面试）</option>
                  <option value="open_to_offers">观望高薪/出海好机会</option>
                  <option value="not_looking">暂不考虑换工作</option>
                </select>
              </div>
              <div>
                <label htmlFor="p-mode" className="mb-1 block text-xs font-medium text-[#6e6e73]">偏好远程模式</label>
                <select id="p-mode" value={profileForm.preferred_work_mode} onChange={(e) => setProfileForm({ ...profileForm, preferred_work_mode: e.target.value })} className={inputCls}>
                  <option value="remote_cn">国内纯远程</option>
                  <option value="overseas_async">出海异步远程</option>
                  <option value="hybrid_cn">国内混合办公</option>
                  <option value="contract_project">项目制 / 顾问</option>
                </select>
              </div>
              <div>
                <label htmlFor="p-salary" className="mb-1 block text-xs font-medium text-[#6e6e73]">期望月薪 / 范围</label>
                <input id="p-salary" value={profileForm.target_salary} onChange={(e) => setProfileForm({ ...profileForm, target_salary: e.target.value })} placeholder="例如：35k-50k CNY 或 $7k+ USD" className={inputCls} />
              </div>
              <div>
                <label htmlFor="p-url" className="mb-1 block text-xs font-medium text-[#6e6e73]">个人主页 / GitHub / 作品集</label>
                <input id="p-url" type="url" value={profileForm.portfolio_url} onChange={(e) => setProfileForm({ ...profileForm, portfolio_url: e.target.value })} placeholder="https://github.com/username" className={inputCls} />
              </div>
            </div>
            {profileNotice && (
              <p className={`text-xs ${profileNotice.tone === "ok" ? "text-emerald-600" : "text-rose-600"}`}>
                {profileNotice.text}
              </p>
            )}
            <Button type="submit" size="sm">保存个人资料</Button>
          </form>
        )}

        {/* Tab 2: 新岗订阅 */}
        {activeTab === "subs" && (
          <div className="apple-card rounded-[24px] p-6">
            <h2 className="text-sm font-bold">新岗实时推送订阅</h2>
            <p className="mt-1 text-xs text-[#6e6e73]">
              配置关注的技能关键词与接收方式，新远程岗位通过审核上线后将第一时间送达。
            </p>
            <form onSubmit={handleAddSub} className="mt-4 grid gap-2.5 sm:grid-cols-4">
              <select
                aria-label="推送渠道"
                value={subChannel}
                onChange={(e) => setSubChannel(e.target.value as "email" | "wecom" | "wechat_mp")}
                className={inputCls}
              >
                <option value="email">邮件推送</option>
                <option value="wecom">企业微信 Webhook</option>
                <option value="wechat_mp">微信服务号</option>
              </select>
              <input
                aria-label="接收地址"
                value={subTarget}
                onChange={(e) => setSubTarget(e.target.value)}
                placeholder={subChannel === "wecom" ? "https://qyapi.weixin.qq.com/..." : subChannel === "email" ? "you@example.com" : "微信 OpenID"}
                className={`${inputCls} sm:col-span-2`}
                required
              />
              <Button type="submit" size="sm">添加订阅</Button>
              <input
                aria-label="关注技能标签"
                value={subTags}
                onChange={(e) => setSubTags(e.target.value)}
                placeholder="关注标签（英文逗号分隔，如 go, ai, nextjs）"
                className={`${inputCls} sm:col-span-4`}
              />
            </form>
            {subNotice && <p className="mt-2 text-xs text-emerald-600">{subNotice}</p>}
            <div className="mt-4 space-y-2">
              {subs.length === 0 ? (
                <p className="text-xs text-[#86868b]">暂未添加推送订阅</p>
              ) : (
                subs.map((s) => (
                  <div key={s.id} className="flex items-center justify-between rounded-xl border border-black/[0.06] bg-slate-50 px-3.5 py-2.5 text-xs">
                    <div className="min-w-0">
                      <Badge variant="outline" className="mr-2">{s.channel}</Badge>
                      <span className="break-all font-medium">{s.target}</span>
                      {s.tags?.length > 0 && <span className="ml-2 text-[#6e6e73]">#{s.tags.join(" #")}</span>}
                    </div>
                    <Badge variant={s.is_active ? "success" : "secondary"}>{s.is_active ? "推送中" : "已暂停"}</Badge>
                  </div>
                ))
              )}
            </div>
          </div>
        )}

        {/* Tab 3: 账号安全 */}
        {activeTab === "security" && (
          <form onSubmit={handleChangePassword} className="apple-card rounded-[24px] p-6 space-y-4">
            <h2 className="text-sm font-bold">修改登录密码</h2>
            <div className="max-w-md space-y-3">
              <div>
                <label htmlFor="cur-pwd" className="mb-1 block text-xs font-medium text-[#6e6e73]">当前密码</label>
                <input
                  id="cur-pwd"
                  name="current_password"
                  type="password"
                  autoComplete="current-password"
                  value={pwdForm.current_password}
                  onChange={(e) => setPwdForm({ ...pwdForm, current_password: e.target.value })}
                  className={inputCls}
                  required
                />
              </div>
              <div>
                <label htmlFor="new-pwd" className="mb-1 block text-xs font-medium text-[#6e6e73]">新密码（至少 8 位）</label>
                <input
                  id="new-pwd"
                  name="new_password"
                  type="password"
                  autoComplete="new-password"
                  minLength={8}
                  value={pwdForm.new_password}
                  onChange={(e) => setPwdForm({ ...pwdForm, new_password: e.target.value })}
                  className={inputCls}
                  required
                />
              </div>
              {pwdNotice && (
                <p className={`text-xs ${pwdNotice.tone === "ok" ? "text-emerald-600" : "text-rose-600"}`}>
                  {pwdNotice.text}
                </p>
              )}
              <Button type="submit" size="sm">更新密码</Button>
            </div>
          </form>
        )}
      </div>
    );
  }

  return (
    <div className="mx-auto max-w-md px-4 py-12">
      <div className="apple-card rounded-[28px] p-7">
        <div className="mb-6 text-center">
          <h1 className="text-xl font-bold">
            {mode === "login" ? "登录 Nomad Port" : "创建 Nomad Port 账号"}
          </h1>
          <p className="mt-1 text-xs text-[#6e6e73]">
            发现严选远程工作、收藏心仪职位、开启新岗实时推送
          </p>
        </div>

        <div className="mb-5 flex gap-1.5 rounded-full bg-black/[0.045] p-1">
          <button
            type="button"
            onClick={() => {
              setMode("login");
              setError("");
              fetchCaptcha();
            }}
            className={`flex-1 rounded-full py-1.5 text-xs font-semibold transition-colors ${
              mode === "login" ? "bg-white text-[#1d1d1f] shadow-xs" : "text-[#6e6e73]"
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
            className={`flex-1 rounded-full py-1.5 text-xs font-semibold transition-colors ${
              mode === "register" ? "bg-white text-[#1d1d1f] shadow-xs" : "text-[#6e6e73]"
            }`}
          >
            注册账号
          </button>
        </div>

        <form onSubmit={handleSubmit} className="space-y-3.5">
          {mode === "register" && (
            <div>
              <label htmlFor="auth-display-name" className="mb-1 block text-xs font-medium text-[#6e6e73]">昵称</label>
              <input
                id="auth-display-name"
                name="name"
                type="text"
                autoComplete="name"
                enterKeyHint="next"
                value={displayName}
                onChange={(e) => setDisplayName(e.target.value)}
                placeholder="请输入您的称呼"
                className={inputCls}
                required
              />
            </div>
          )}

          <div>
            <label htmlFor="auth-email" className="mb-1 block text-xs font-medium text-[#6e6e73]">邮箱</label>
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
              className={inputCls}
              required
            />
          </div>

          <div>
            <label htmlFor="auth-password" className="mb-1 block text-xs font-medium text-[#6e6e73]">密码</label>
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
                className={`${inputCls} pr-9`}
                required
              />
              <button
                type="button"
                onClick={() => setShowPassword((v) => !v)}
                aria-label={showPassword ? "隐藏密码" : "显示密码"}
                className="absolute right-2.5 top-1/2 -translate-y-1/2 rounded p-1 text-[#86868b] hover:text-[#1d1d1f]"
              >
                {showPassword ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
              </button>
            </div>
          </div>

          <div>
            <label htmlFor="auth-captcha" className="mb-1 block text-xs font-medium text-[#6e6e73]">图形验证码</label>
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
                className="min-h-10 flex-1 rounded-xl border border-black/[0.08] bg-slate-50 px-3 font-mono text-sm tracking-widest uppercase focus:border-emerald-500 focus:bg-white focus:outline-none"
                required
              />
              <button
                type="button"
                onClick={fetchCaptcha}
                title="点击刷新验证码"
                aria-label="刷新图形验证码"
                className="relative flex h-10 w-32 shrink-0 items-center justify-center overflow-hidden rounded-xl border border-black/[0.08] bg-slate-50"
              >
                {captchaImg ? (
                  /* eslint-disable-next-line @next/next/no-img-element */
                  <img src={captchaImg} alt="图形验证码" className="h-full w-full object-cover" />
                ) : (
                  <RefreshCw className={`h-4 w-4 text-[#86868b] ${captchaLoading ? "animate-spin" : ""}`} />
                )}
              </button>
            </div>
          </div>

          {error && (
            <p role="alert" className="rounded-xl bg-rose-500/10 px-3 py-2 text-xs text-rose-600">
              {error}
            </p>
          )}

          <Button type="submit" disabled={loading} className="w-full">
            {loading ? "提交中..." : mode === "login" ? "登录 Nomad Port" : "创建账号"}
          </Button>
        </form>
      </div>
    </div>
  );
}
