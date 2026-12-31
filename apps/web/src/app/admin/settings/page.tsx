"use client";

import { useCallback, useEffect, useState } from "react";
import { CreditCard, Save, ShieldCheck, Users } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { API_BASE, clientHeaders } from "@/lib/api";
import type { User } from "@/types";

interface PaymentConfig {
  wechat_pay: { enabled: boolean; mch_id: string; app_id: string; notify_url: string };
  alipay: { enabled: boolean; app_id: string; notify_url: string };
  mock_dev_enabled: boolean;
  pricing: {
    pro_monthly_yuan: number;
    pro_yearly_yuan: number;
    feature_7d_yuan: number;
    feature_30d_yuan: number;
  };
}

interface PlatformConfig {
  site_name: string;
  icp_number: string;
  hr_license_number: string;
  require_captcha: boolean;
  auto_freeze_on_report: boolean;
}

const defaultPayment: PaymentConfig = {
  wechat_pay: { enabled: true, mch_id: "", app_id: "", notify_url: "" },
  alipay: { enabled: true, app_id: "", notify_url: "" },
  mock_dev_enabled: true,
  pricing: { pro_monthly_yuan: 49, pro_yearly_yuan: 349, feature_7d_yuan: 199, feature_30d_yuan: 599 },
};

const defaultPlatform: PlatformConfig = {
  site_name: "Nomad Port",
  icp_number: "",
  hr_license_number: "",
  require_captcha: true,
  auto_freeze_on_report: true,
};

export default function AdminSettingsPage() {
  const [payment, setPayment] = useState<PaymentConfig>(defaultPayment);
  const [platform, setPlatform] = useState<PlatformConfig>(defaultPlatform);
  const [users, setUsers] = useState<User[]>([]);
  const [userQuery, setUserQuery] = useState("");
  const [notice, setNotice] = useState<{ tone: "ok" | "err"; text: string } | null>(null);
  const [saving, setSaving] = useState(false);

  const loadAll = useCallback(async (q = "") => {
    const token = localStorage.getItem("remotecn_token");
    if (!token) return;
    const [sr, ur] = await Promise.all([
      fetch(`${API_BASE}/api/v1/admin/settings`, { headers: clientHeaders(token) }),
      fetch(`${API_BASE}/api/v1/admin/users${q ? `?q=${encodeURIComponent(q)}` : ""}`, {
        headers: clientHeaders(token),
      }),
    ]);
    if (!sr.ok) {
      setNotice({ tone: "err", text: "仅超级管理员（admin）可访问系统参数与权限配置。" });
      return;
    }
    const sb = await sr.json().catch(() => ({}));
    if (sb?.data?.payment_config) setPayment({ ...defaultPayment, ...sb.data.payment_config });
    if (sb?.data?.platform_config) setPlatform({ ...defaultPlatform, ...sb.data.platform_config });
    if (ur.ok) {
      const ub = await ur.json().catch(() => ({}));
      setUsers((ub?.data || []) as User[]);
    }
  }, []);

  useEffect(() => {
    loadAll();
  }, [loadAll]);

  const saveSetting = async (key: "payment_config" | "platform_config", value: unknown) => {
    const token = localStorage.getItem("remotecn_token");
    if (!token) return;
    setSaving(true);
    setNotice(null);
    try {
      const res = await fetch(`${API_BASE}/api/v1/admin/settings/${key}`, {
        method: "PUT",
        headers: clientHeaders(token),
        body: JSON.stringify(value),
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(body?.error?.message || "保存失败");
      setNotice({
        tone: "ok",
        text: key === "payment_config" ? "收款渠道与定价配置已保存并记录审计日志。" : "平台基础与合规参数已保存。",
      });
    } catch (err) {
      setNotice({ tone: "err", text: err instanceof Error ? err.message : "保存失败" });
    } finally {
      setSaving(false);
    }
  };

  const updateUserRole = async (id: number, role: string, status: string) => {
    const token = localStorage.getItem("remotecn_token");
    if (!token) return;
    setNotice(null);
    const res = await fetch(`${API_BASE}/api/v1/admin/users/${id}`, {
      method: "PATCH",
      headers: clientHeaders(token),
      body: JSON.stringify({ role, status }),
    });
    const body = await res.json().catch(() => ({}));
    if (!res.ok) {
      setNotice({ tone: "err", text: body?.error?.message || "更新权限失败" });
      return;
    }
    setNotice({ tone: "ok", text: `用户 #${id} 权限已更新为 ${role} / ${status}` });
    loadAll(userQuery);
  };

  const inputCls =
    "min-h-9 w-full rounded-xl border border-black/[0.08] bg-slate-50 px-3 py-1.5 text-sm focus:border-emerald-500 focus:bg-white focus:outline-none";

  return (
    <div className="space-y-6">
      {notice && (
        <div
          className={`rounded-2xl border p-3.5 text-xs ${
            notice.tone === "ok"
              ? "border-emerald-200 bg-emerald-50 text-emerald-800"
              : "border-rose-200 bg-rose-50 text-rose-700"
          }`}
        >
          {notice.text}
        </div>
      )}

      {/* 1. 收款与支付渠道配置（微信支付 + 支付宝 + 定价） */}
      <section className="apple-card rounded-[24px] p-6 space-y-5">
        <div className="flex items-center justify-between border-b border-black/[0.06] pb-3">
          <h2 className="flex items-center gap-2 text-base font-bold">
            <CreditCard className="h-4.5 w-4.5 text-emerald-600" />
            会员收款平台与商业化定价配置
          </h2>
          <Button size="sm" disabled={saving} onClick={() => saveSetting("payment_config", payment)} className="gap-1.5">
            <Save className="h-3.5 w-3.5" /> 保存支付配置
          </Button>
        </div>

        <div className="grid gap-5 md:grid-cols-2">
          {/* 微信支付 */}
          <div className="space-y-3 rounded-2xl border border-black/[0.06] bg-slate-50 p-4">
            <div className="flex items-center justify-between">
              <span className="text-sm font-semibold">微信支付（WeChat Pay）</span>
              <label className="inline-flex cursor-pointer items-center gap-2 text-xs">
                <input
                  type="checkbox"
                  checked={payment.wechat_pay.enabled}
                  onChange={(e) =>
                    setPayment({ ...payment, wechat_pay: { ...payment.wechat_pay, enabled: e.target.checked } })
                  }
                  className="h-4 w-4 rounded accent-emerald-600"
                />
                启用
              </label>
            </div>
            <input
              value={payment.wechat_pay.mch_id}
              onChange={(e) => setPayment({ ...payment, wechat_pay: { ...payment.wechat_pay, mch_id: e.target.value } })}
              placeholder="微信商户号 (MchID)"
              className={inputCls}
            />
            <input
              value={payment.wechat_pay.app_id}
              onChange={(e) => setPayment({ ...payment, wechat_pay: { ...payment.wechat_pay, app_id: e.target.value } })}
              placeholder="关联公众号 / 小程序 AppID"
              className={inputCls}
            />
            <input
              value={payment.wechat_pay.notify_url}
              onChange={(e) =>
                setPayment({ ...payment, wechat_pay: { ...payment.wechat_pay, notify_url: e.target.value } })
              }
              placeholder="支付异步回调 Notify URL"
              className={inputCls}
            />
          </div>

          {/* 支付宝 */}
          <div className="space-y-3 rounded-2xl border border-black/[0.06] bg-slate-50 p-4">
            <div className="flex items-center justify-between">
              <span className="text-sm font-semibold">支付宝（Alipay）</span>
              <label className="inline-flex cursor-pointer items-center gap-2 text-xs">
                <input
                  type="checkbox"
                  checked={payment.alipay.enabled}
                  onChange={(e) =>
                    setPayment({ ...payment, alipay: { ...payment.alipay, enabled: e.target.checked } })
                  }
                  className="h-4 w-4 rounded accent-emerald-600"
                />
                启用
              </label>
            </div>
            <input
              value={payment.alipay.app_id}
              onChange={(e) => setPayment({ ...payment, alipay: { ...payment.alipay, app_id: e.target.value } })}
              placeholder="支付宝开放平台 AppID"
              className={inputCls}
            />
            <input
              value={payment.alipay.notify_url}
              onChange={(e) => setPayment({ ...payment, alipay: { ...payment.alipay, notify_url: e.target.value } })}
              placeholder="支付宝回调 Notify URL"
              className={inputCls}
            />
            <p className="text-[11px] text-[#86868b]">
              私钥/证书建议通过服务端环境变量或 KMS 注入，不以明文落库。
            </p>
          </div>
        </div>

        <div className="grid gap-3 sm:grid-cols-4">
          <div>
            <label className="mb-1 block text-xs text-[#6e6e73]">Pro 月卡（元）</label>
            <input
              type="number"
              value={payment.pricing.pro_monthly_yuan}
              onChange={(e) =>
                setPayment({ ...payment, pricing: { ...payment.pricing, pro_monthly_yuan: Number(e.target.value) } })
              }
              className={inputCls}
            />
          </div>
          <div>
            <label className="mb-1 block text-xs text-[#6e6e73]">Pro 年卡（元）</label>
            <input
              type="number"
              value={payment.pricing.pro_yearly_yuan}
              onChange={(e) =>
                setPayment({ ...payment, pricing: { ...payment.pricing, pro_yearly_yuan: Number(e.target.value) } })
              }
              className={inputCls}
            />
          </div>
          <div>
            <label className="mb-1 block text-xs text-[#6e6e73]">岗位置顶 7 天（元）</label>
            <input
              type="number"
              value={payment.pricing.feature_7d_yuan}
              onChange={(e) =>
                setPayment({ ...payment, pricing: { ...payment.pricing, feature_7d_yuan: Number(e.target.value) } })
              }
              className={inputCls}
            />
          </div>
          <div>
            <label className="mb-1 block text-xs text-[#6e6e73]">岗位置顶 30 天（元）</label>
            <input
              type="number"
              value={payment.pricing.feature_30d_yuan}
              onChange={(e) =>
                setPayment({ ...payment, pricing: { ...payment.pricing, feature_30d_yuan: Number(e.target.value) } })
              }
              className={inputCls}
            />
          </div>
        </div>
      </section>

      {/* 2. 平台基础与合规参数 */}
      <section className="apple-card rounded-[24px] p-6 space-y-4">
        <div className="flex items-center justify-between border-b border-black/[0.06] pb-3">
          <h2 className="flex items-center gap-2 text-base font-bold">
            <ShieldCheck className="h-4.5 w-4.5 text-emerald-600" />
            站点合规与安全参数
          </h2>
          <Button size="sm" disabled={saving} onClick={() => saveSetting("platform_config", platform)} className="gap-1.5">
            <Save className="h-3.5 w-3.5" /> 保存站点参数
          </Button>
        </div>

        <div className="grid gap-3.5 sm:grid-cols-3">
          <div>
            <label className="mb-1 block text-xs text-[#6e6e73]">站点品牌名</label>
            <input
              value={platform.site_name}
              onChange={(e) => setPlatform({ ...platform, site_name: e.target.value })}
              className={inputCls}
            />
          </div>
          <div>
            <label className="mb-1 block text-xs text-[#6e6e73]">ICP 备案号</label>
            <input
              value={platform.icp_number}
              onChange={(e) => setPlatform({ ...platform, icp_number: e.target.value })}
              className={inputCls}
            />
          </div>
          <div>
            <label className="mb-1 block text-xs text-[#6e6e73]">人力资源服务备案号</label>
            <input
              value={platform.hr_license_number}
              onChange={(e) => setPlatform({ ...platform, hr_license_number: e.target.value })}
              className={inputCls}
            />
          </div>
        </div>
      </section>

      {/* 3. 用户与角色权限管理（RBAC） */}
      <section className="apple-card rounded-[24px] p-6 space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3 border-b border-black/[0.06] pb-3">
          <h2 className="flex items-center gap-2 text-base font-bold">
            <Users className="h-4.5 w-4.5 text-emerald-600" />
            用户与角色权限管理（RBAC）
          </h2>
          <form
            onSubmit={(e) => {
              e.preventDefault();
              loadAll(userQuery);
            }}
            className="flex gap-2"
          >
            <input
              value={userQuery}
              onChange={(e) => setUserQuery(e.target.value)}
              placeholder="搜索邮箱或昵称"
              className="min-h-8 rounded-full border border-black/[0.08] bg-slate-50 px-3 text-xs"
            />
            <Button size="sm" variant="outline" type="submit">搜索</Button>
          </form>
        </div>

        <div className="divide-y divide-black/[0.06]">
          {users.map((u) => (
            <div key={u.id} className="flex flex-wrap items-center justify-between gap-3 py-3 text-xs">
              <div>
                <div className="flex items-center gap-2 font-semibold">
                  <span>{u.display_name}</span>
                  <Badge variant={u.role === "admin" ? "default" : u.role === "reviewer" ? "info" : "secondary"}>
                    {u.role}
                  </Badge>
                  <Badge variant={u.status === "active" ? "success" : "danger"}>{u.status}</Badge>
                </div>
                <p className="mt-0.5 text-[#6e6e73]">{u.email}</p>
              </div>

              <div className="flex items-center gap-2">
                <select
                  aria-label={`调整 ${u.display_name} 角色`}
                  value={u.role}
                  onChange={(e) => updateUserRole(u.id, e.target.value, u.status)}
                  className="min-h-8 rounded-full border border-black/[0.1] bg-white px-2.5 text-xs"
                >
                  <option value="seeker">seeker（普通用户）</option>
                  <option value="reviewer">reviewer（审核员）</option>
                  <option value="admin">admin（管理员）</option>
                </select>
                <Button
                  size="sm"
                  variant={u.status === "active" ? "outline" : "accent"}
                  onClick={() => updateUserRole(u.id, u.role, u.status === "active" ? "suspended" : "active")}
                >
                  {u.status === "active" ? "禁用账号" : "恢复正常"}
                </Button>
              </div>
            </div>
          ))}
        </div>
      </section>
    </div>
  );
}
