"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import {
  AlertTriangle,
  BadgeCheck,
  Clock,
  ShieldBan,
  UploadCloud,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { API_BASE, clientHeaders } from "@/lib/api";
import type { Company } from "@/types";

export default function EmployerCompanyPage() {
  const [token, setToken] = useState<string | null>(null);
  const [company, setCompany] = useState<Company | null>(null);
  const [loading, setLoading] = useState(true);
  const [uploading, setUploading] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [notice, setNotice] = useState<{ tone: "ok" | "err"; text: string } | null>(null);

  const [form, setForm] = useState({
    name: "",
    legal_name: "",
    uscc: "",
    business_license_url: "",
    website_url: "",
    wechat_mp_url: "",
    corporate_email: "",
    contact_name: "",
    contact_title: "",
    is_overseas_entity: false,
    is_outsourcing_agency: false,
    company_size: "20-50人",
    industry: "",
    headquarters: "",
    description: "",
  });

  const loadCompany = useCallback(async (t: string) => {
    setLoading(true);
    try {
      const res = await fetch(`${API_BASE}/api/v1/employer/company`, {
        headers: clientHeaders(t),
      });
      const body = await res.json().catch(() => ({}));
      const c = body?.data as Company | null;
      setCompany(c);
      if (c) {
        setForm({
          name: c.name || "",
          legal_name: c.legal_name || "",
          uscc: c.uscc || "",
          business_license_url: c.business_license_url || "",
          website_url: c.website_url || "",
          wechat_mp_url: c.wechat_mp_url || "",
          corporate_email: c.corporate_email || "",
          contact_name: c.contact_name || "",
          contact_title: c.contact_title || "",
          is_overseas_entity: Boolean(c.is_overseas_entity),
          is_outsourcing_agency: Boolean(c.is_outsourcing_agency),
          company_size: c.company_size || "20-50人",
          industry: c.industry || "",
          headquarters: c.headquarters || "",
          description: c.description || "",
        });
      }
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    const t = localStorage.getItem("remotecn_token");
    setToken(t);
    if (t) loadCompany(t);
    else setLoading(false);
  }, [loadCompany]);

  const handleUploadLicense = async (file: File) => {
    if (!token) return;
    setUploading(true);
    setNotice(null);
    try {
      const fd = new FormData();
      fd.append("file", file);
      const res = await fetch(`${API_BASE}/api/v1/uploads/license`, {
        method: "POST",
        headers: { Authorization: `Bearer ${token}` },
        body: fd,
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(body?.error?.message || "上传失败");
      setForm((prev) => ({ ...prev, business_license_url: body.data.url }));
      setNotice({ tone: "ok", text: "营业执照上传成功！" });
    } catch (err) {
      setNotice({ tone: "err", text: err instanceof Error ? err.message : "上传失败" });
    } finally {
      setUploading(false);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!token) return;
    setSubmitting(true);
    setNotice(null);
    try {
      const method = company ? "PUT" : "POST";
      const res = await fetch(`${API_BASE}/api/v1/employer/company`, {
        method,
        headers: clientHeaders(token),
        body: JSON.stringify(form),
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(body?.error?.message || "提交失败");
      setCompany(body.data as Company);
      setNotice({
        tone: "ok",
        text:
          body.data.verify_status === "pending"
            ? "企业认证资料已提交至人工审核队列，请耐心等待审核结果。"
            : "企业资料已更新保存。",
      });
    } catch (err) {
      setNotice({ tone: "err", text: err instanceof Error ? err.message : "提交失败" });
    } finally {
      setSubmitting(false);
    }
  };

  if (!token) {
    return (
      <div className="rounded-2xl border border-amber-200 bg-amber-50 p-6 text-center">
        <p className="text-sm font-medium text-amber-900">请先登录账号以绑定企业主体并进行 KYB 官方认证</p>
        <Link href="/account" className="mt-3 inline-flex rounded-lg bg-emerald-600 px-4 py-2 text-xs font-semibold text-white hover:bg-emerald-700">
          前往登录 / 注册
        </Link>
      </div>
    );
  }

  if (loading) {
    return <div className="rounded-2xl border border-slate-200 bg-white p-8 text-center text-xs text-slate-400">正在加载企业认证状态...</div>;
  }

  const inputCls =
    "h-9 w-full rounded-lg border border-slate-200 bg-slate-50 px-3 text-sm text-slate-900 focus:border-emerald-500 focus:bg-white focus:outline-none focus:ring-2 focus:ring-emerald-500/20";
  const licensePreview = form.business_license_url
    ? form.business_license_url.startsWith("/uploads/")
      ? `${API_BASE}${form.business_license_url}`
      : form.business_license_url
    : "";

  return (
    <div className="space-y-5">
      {/* KYB 状态横幅 */}
      {company?.verify_status === "approved" && (
        <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-emerald-200 bg-emerald-50 p-4">
          <div className="flex items-start gap-3">
            <BadgeCheck className="mt-0.5 h-5 w-5 shrink-0 text-emerald-600" />
            <div>
              <div className="flex items-center gap-2 text-sm font-bold text-emerald-900">
                官方认证企业已通过
                <Badge variant="success">信任分 {company.trust_score}</Badge>
              </div>
              <p className="mt-0.5 text-xs text-emerald-800">
                您已解锁岗位发布权限。注意：若修改企业全称、信用代码或营业执照，将自动重新进入人工审核。
              </p>
            </div>
          </div>
          <Link href="/employer/jobs" className="rounded-lg bg-emerald-600 px-4 py-2 text-xs font-semibold text-white hover:bg-emerald-700">
            去发布远程岗位 →
          </Link>
        </div>
      )}

      {company?.verify_status === "pending" && (
        <div className="flex items-start gap-3 rounded-2xl border border-amber-200 bg-amber-50 p-4">
          <Clock className="mt-0.5 h-5 w-5 shrink-0 text-amber-600" />
          <div>
            <div className="text-sm font-bold text-amber-900">企业认证审核中（pending）</div>
            <p className="mt-0.5 text-xs text-amber-800">
              平台审核员正在核验您的工商主体与营业执照，审核通过后将自动解锁发岗权限并通知您。
            </p>
          </div>
        </div>
      )}

      {company?.verify_status === "rejected" && (
        <div className="flex items-start gap-3 rounded-2xl border border-rose-200 bg-rose-50 p-4">
          <AlertTriangle className="mt-0.5 h-5 w-5 shrink-0 text-rose-600" />
          <div>
            <div className="text-sm font-bold text-rose-900">企业认证已被驳回（rejected）</div>
            <p className="mt-1 text-xs font-medium text-rose-800">
              驳回原因：{company.reject_reason || "资料不完整"}
            </p>
            <p className="mt-0.5 text-xs text-rose-700">
              请在下方修改资料后重新提交，提交后状态将自动回到待审核队列。
            </p>
          </div>
        </div>
      )}

      {company?.verify_status === "suspended" && (
        <div className="flex items-start gap-3 rounded-2xl border border-rose-300 bg-rose-100/70 p-4">
          <ShieldBan className="mt-0.5 h-5 w-5 shrink-0 text-rose-700" />
          <div>
            <div className="text-sm font-bold text-rose-950">该企业已被平台封禁（suspended）</div>
            <p className="mt-1 text-xs text-rose-900">
              封禁原因：{company.reject_reason || "违反平台反假远程/反诈骗规范"}。名下所有在线岗位已自动级联下架，禁止自助重提。
            </p>
          </div>
        </div>
      )}

      {/* 企业认证表单 */}
      <form
        onSubmit={handleSubmit}
        className="space-y-5 rounded-2xl border border-slate-200 bg-white p-6 shadow-sm"
      >
        <div className="flex items-center justify-between border-b border-slate-100 pb-3">
          <h2 className="text-base font-bold text-slate-900">
            {company ? "企业主体与 KYB 认证资料" : "首次绑定企业并申请官方认证"}
          </h2>
          {company && <Badge variant="outline">状态：{company.verify_status}</Badge>}
        </div>

        <div className="grid gap-4 sm:grid-cols-2">
          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">品牌 / 对外简称 *</label>
            <input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} placeholder="例如：星云基础架构" className={inputCls} required />
          </div>
          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">工商注册企业全称 *</label>
            <input value={form.legal_name} onChange={(e) => setForm({ ...form, legal_name: e.target.value })} placeholder="与营业执照完全一致的全称" className={inputCls} required />
          </div>

          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">
              统一社会信用代码（18位）{form.is_overseas_entity ? "（海外主体可选）" : " *"}
            </label>
            <input value={form.uscc} onChange={(e) => setForm({ ...form, uscc: e.target.value })} placeholder="91330106MA2GXXXXXX" className={inputCls} required={!form.is_overseas_entity} />
          </div>
          <div className="flex flex-col justify-end gap-2 pb-1">
            <label className="inline-flex cursor-pointer items-center gap-2 text-xs text-slate-700">
              <input type="checkbox" checked={form.is_overseas_entity} onChange={(e) => setForm({ ...form, is_overseas_entity: e.target.checked })} className="h-4 w-4 rounded border-slate-300 text-emerald-600" />
              海外注册主体（新加坡/欧美/香港等）
            </label>
            <label className="inline-flex cursor-pointer items-center gap-2 text-xs text-slate-700">
              <input type="checkbox" checked={form.is_outsourcing_agency} onChange={(e) => setForm({ ...form, is_outsourcing_agency: e.target.checked })} className="h-4 w-4 rounded border-slate-300 text-emerald-600" />
              如实申报：属于人力外包 / 劳务派遣机构
            </label>
          </div>

          {/* 营业执照上传 + URL */}
          <div className="sm:col-span-2 rounded-xl border border-dashed border-slate-300 bg-slate-50/70 p-4">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <div className="text-xs font-semibold text-slate-800">营业执照 / 注册证书图片 *</div>
                <p className="mt-0.5 text-[11px] text-slate-500">支持 JPG/PNG/WEBP（≤ 5MB），或直接填写对象存储图片 URL</p>
              </div>
              <label className="inline-flex cursor-pointer items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-3 py-1.5 text-xs font-medium text-slate-700 shadow-sm hover:border-emerald-300">
                <UploadCloud className="h-4 w-4 text-emerald-600" />
                {uploading ? "上传中..." : "上传执照图片"}
                <input
                  type="file"
                  accept=".jpg,.jpeg,.png,.webp"
                  className="hidden"
                  onChange={(e) => {
                    const f = e.target.files?.[0];
                    if (f) handleUploadLicense(f);
                  }}
                />
              </label>
            </div>
            <input
              value={form.business_license_url}
              onChange={(e) => setForm({ ...form, business_license_url: e.target.value })}
              placeholder="上传后自动填充，或粘贴 https://... 营业执照图片链接"
              className={`${inputCls} mt-3 bg-white`}
              required
            />
            {licensePreview && (
              <div className="mt-3">
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img src={licensePreview} alt="营业执照预览" className="max-h-44 rounded-lg border border-slate-200 object-contain bg-white p-1" />
              </div>
            )}
          </div>

          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">认证联系人姓名 *</label>
            <input value={form.contact_name} onChange={(e) => setForm({ ...form, contact_name: e.target.value })} placeholder="例如：林知夏" className={inputCls} required />
          </div>
          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">联系人职位 *</label>
            <input value={form.contact_title} onChange={(e) => setForm({ ...form, contact_title: e.target.value })} placeholder="例如：HRBP / CTO / 创始人" className={inputCls} required />
          </div>

          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">企业官网链接</label>
            <input value={form.website_url} onChange={(e) => setForm({ ...form, website_url: e.target.value })} placeholder="https://example.com" className={inputCls} />
          </div>
          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">公众号 / 官方招聘主页链接</label>
            <input value={form.wechat_mp_url} onChange={(e) => setForm({ ...form, wechat_mp_url: e.target.value })} placeholder="https://mp.weixin.qq.com/..." className={inputCls} />
          </div>

          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">企业邮箱（可选）</label>
            <input type="email" value={form.corporate_email} onChange={(e) => setForm({ ...form, corporate_email: e.target.value })} placeholder="hr@company.com" className={inputCls} />
          </div>
          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">行业方向</label>
            <input value={form.industry} onChange={(e) => setForm({ ...form, industry: e.target.value })} placeholder="例如：AI 应用 / 云原生 / 出海 SaaS" className={inputCls} />
          </div>

          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">团队规模</label>
            <input value={form.company_size} onChange={(e) => setForm({ ...form, company_size: e.target.value })} placeholder="20-50人" className={inputCls} />
          </div>
          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">总部所在地</label>
            <input value={form.headquarters} onChange={(e) => setForm({ ...form, headquarters: e.target.value })} placeholder="杭州（全远程）" className={inputCls} />
          </div>

          <div className="sm:col-span-2">
            <label className="mb-1 block text-xs font-medium text-slate-700">企业简介与远程文化</label>
            <textarea rows={3} value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} placeholder="介绍公司主营业务、团队分布与异步协作方式" className="w-full rounded-lg border border-slate-200 bg-slate-50 p-3 text-sm focus:border-emerald-500 focus:bg-white focus:outline-none" />
          </div>
        </div>

        {notice && (
          <p className={`rounded-lg p-3 text-xs ${notice.tone === "ok" ? "bg-emerald-50 text-emerald-800" : "bg-rose-50 text-rose-700"}`}>
            {notice.text}
          </p>
        )}

        <Button type="submit" disabled={submitting || company?.verify_status === "suspended"} className="w-full">
          {submitting
            ? "提交中..."
            : !company
              ? "提交企业认证申请"
              : company.verify_status === "rejected"
                ? "修改并重新提交审核"
                : "保存企业资料"}
        </Button>
      </form>
    </div>
  );
}
