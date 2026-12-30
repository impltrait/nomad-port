"use client";

import { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { AlertTriangle, Lock, Pencil, Plus, Send, XCircle } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { API_BASE, clientHeaders } from "@/lib/api";
import {
  CATEGORY_LABELS,
  ENGLISH_LEVEL_LABELS,
  JOB_STATUS_LABELS,
  SOCIAL_SECURITY_LABELS,
  WORK_MODE_LABELS,
} from "@/lib/labels";
import { formatSalary } from "@/lib/utils";
import type { Company, EmployerJob } from "@/types";

const emptyJobForm = {
  title: "",
  category: "backend",
  work_mode: "remote_cn",
  salary_min: "25000",
  salary_max: "40000",
  salary_currency: "CNY",
  salary_period: "monthly",
  social_security_type: "five_one",
  english_level: "reading",
  is_outsourcing: false,
  tags: "go, postgresql, nextjs",
  location_hint: "中国大陆全境可远程",
  experience_hint: "3-5年",
  summary: "",
  description_md: "",
  apply_type: "email" as "email" | "external_url" | "wechat",
  apply_target: "",
};

export default function EmployerJobsPage() {
  const [token, setToken] = useState<string | null>(null);
  const [company, setCompany] = useState<Company | null>(null);
  const [jobs, setJobs] = useState<EmployerJob[]>([]);
  const [loading, setLoading] = useState(true);
  const [showEditor, setShowEditor] = useState(false);
  const [editingJob, setEditingJob] = useState<EmployerJob | null>(null);
  const [form, setForm] = useState(emptyJobForm);
  const [saving, setSaving] = useState(false);
  const [notice, setNotice] = useState<{ tone: "ok" | "err"; text: string } | null>(null);

  const loadData = useCallback(async (t: string) => {
    setLoading(true);
    try {
      const cr = await fetch(`${API_BASE}/api/v1/employer/company`, { headers: clientHeaders(t) });
      const cb = await cr.json().catch(() => ({}));
      const comp = (cb?.data || null) as Company | null;
      setCompany(comp);

      if (comp && comp.verify_status === "approved") {
        const jr = await fetch(`${API_BASE}/api/v1/employer/jobs`, { headers: clientHeaders(t) });
        const jb = await jr.json().catch(() => ({}));
        setJobs((jb?.data || []) as EmployerJob[]);
      }
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    const t = localStorage.getItem("remotecn_token");
    setToken(t);
    if (t) loadData(t);
    else setLoading(false);
  }, [loadData]);

  const openCreate = () => {
    setEditingJob(null);
    setForm(emptyJobForm);
    setShowEditor(true);
    setNotice(null);
  };

  const openEdit = (j: EmployerJob) => {
    setEditingJob(j);
    setForm({
      title: j.title,
      category: j.category,
      work_mode: j.work_mode,
      salary_min: String(j.salary_min),
      salary_max: String(j.salary_max),
      salary_currency: j.salary_currency,
      salary_period: j.salary_period,
      social_security_type: j.social_security_type,
      english_level: j.english_level,
      is_outsourcing: j.is_outsourcing,
      tags: (j.tags || []).join(", "),
      location_hint: j.location_hint,
      experience_hint: j.experience_hint,
      summary: j.summary,
      description_md: j.description_md,
      apply_type: j.apply_type,
      apply_target: j.apply_target,
    });
    setShowEditor(true);
    setNotice(null);
  };

  const saveJob = async (action: "draft" | "submit") => {
    if (!token) return;
    setSaving(true);
    setNotice(null);
    try {
      const payload = {
        ...form,
        salary_min: Number(form.salary_min),
        salary_max: Number(form.salary_max),
        tags: form.tags.split(",").map((s) => s.trim()).filter(Boolean),
        action,
      };
      const url = editingJob
        ? `${API_BASE}/api/v1/employer/jobs/${editingJob.id}`
        : `${API_BASE}/api/v1/employer/jobs`;
      const res = await fetch(url, {
        method: editingJob ? "PUT" : "POST",
        headers: clientHeaders(token),
        body: JSON.stringify(payload),
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(body?.error?.message || "保存失败");

      const reReview = Boolean(body?.data?.triggered_re_review);
      setNotice({
        tone: "ok",
        text: reReview
          ? "已修改核心敏感字段，该岗位已自动回退至待审核（pending_review）队列，审核通过后重新上线。"
          : action === "draft"
            ? "岗位草稿已保存。"
            : "已提交至平台审核队列（pending_review），审核通过后将立即对 C 端可见。",
      });
      setShowEditor(false);
      await loadData(token);
    } catch (err) {
      setNotice({ tone: "err", text: err instanceof Error ? err.message : "操作失败" });
    } finally {
      setSaving(false);
    }
  };

  const submitJob = async (id: number) => {
    if (!token) return;
    const res = await fetch(`${API_BASE}/api/v1/employer/jobs/${id}/submit`, {
      method: "POST",
      headers: clientHeaders(token),
    });
    const body = await res.json().catch(() => ({}));
    if (!res.ok) {
      setNotice({ tone: "err", text: body?.error?.message || "提交失败" });
      return;
    }
    setNotice({ tone: "ok", text: "岗位已提交至审核队列！" });
    loadData(token);
  };

  const closeJob = async (id: number) => {
    if (!token) return;
    await fetch(`${API_BASE}/api/v1/employer/jobs/${id}/close`, {
      method: "POST",
      headers: clientHeaders(token),
    });
    setNotice({ tone: "ok", text: "岗位已主动下架关闭。" });
    loadData(token);
  };

  if (!token) {
    return (
      <div className="rounded-2xl border border-amber-200 bg-amber-50 p-6 text-center">
        <p className="text-sm font-medium text-amber-900">请先登录账号</p>
        <Link href="/account" className="mt-3 inline-flex rounded-lg bg-emerald-600 px-4 py-2 text-xs font-semibold text-white">
          前往登录
        </Link>
      </div>
    );
  }

  if (loading) {
    return <div className="rounded-2xl border border-slate-200 bg-white p-8 text-center text-xs text-slate-400">正在校验企业认证状态...</div>;
  }

  // 强门槛拦截：未绑定企业或未通过 KYB 审核禁止发岗
  if (!company || company.verify_status !== "approved") {
    return (
      <div className="rounded-2xl border border-amber-200 bg-white p-8 text-center shadow-sm">
        <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-amber-50 text-amber-600">
          <Lock className="h-6 w-6" />
        </div>
        <h2 className="mt-3 text-base font-bold text-slate-900">
          {!company
            ? "发布岗位前，请先完成企业主体认证（KYB）"
            : company.verify_status === "pending"
              ? "您的企业认证正在人工审核中"
              : company.verify_status === "rejected"
                ? "您的企业认证未通过，暂无法发布岗位"
                : "您的企业已被封禁，禁止发布岗位"}
        </h2>
        <p className="mx-auto mt-1.5 max-w-md text-xs leading-5 text-slate-500">
          为杜绝虚假招聘与外包诈骗，平台后端接口已强制校验企业状态。仅通过人工营业执照核验（approved）的官方认证企业可创建和提交岗位。
        </p>
        <Link
          href="/employer/company"
          className="mt-5 inline-flex rounded-lg bg-emerald-600 px-5 py-2 text-xs font-semibold text-white shadow-sm hover:bg-emerald-700"
        >
          前往企业 KYB 认证页 →
        </Link>
      </div>
    );
  }

  const inputCls =
    "h-9 w-full rounded-lg border border-slate-200 bg-slate-50 px-3 text-sm text-slate-900 focus:border-emerald-500 focus:bg-white focus:outline-none";

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="text-xs text-slate-600">
          当前认证主体：<strong className="text-slate-900">{company.name}</strong> · 共 {jobs.length} 个岗位
        </div>
        <Button size="sm" onClick={openCreate} className="gap-1.5">
          <Plus className="h-4 w-4" /> 新建远程岗位
        </Button>
      </div>

      {notice && (
        <div className={`rounded-xl border p-3 text-xs ${notice.tone === "ok" ? "border-emerald-200 bg-emerald-50 text-emerald-800" : "border-rose-200 bg-rose-50 text-rose-700"}`}>
          {notice.text}
        </div>
      )}

      {/* 创建/编辑表单 */}
      {showEditor && (
        <div className="space-y-4 rounded-2xl border border-emerald-200 bg-white p-6 shadow-sm">
          <div className="flex items-center justify-between border-b border-slate-100 pb-3">
            <h3 className="text-base font-bold text-slate-900">
              {editingJob ? `编辑岗位：${editingJob.title}` : "发布新远程岗位"}
            </h3>
            <Button variant="ghost" size="sm" onClick={() => setShowEditor(false)}>取消</Button>
          </div>

          {editingJob?.status === "published" && (
            <div className="flex items-start gap-2 rounded-xl border border-amber-200 bg-amber-50 p-3 text-xs text-amber-900">
              <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-amber-600" />
              修改<strong>标题、薪资区间、远程模式、社保、外包标识或投递地址</strong>将自动触发重新审核（状态回退为 pending_review），审核通过前 C 端暂时隐藏。
            </div>
          )}

          <div className="grid gap-3.5 sm:grid-cols-2">
            <div className="sm:col-span-2">
              <label className="mb-1 block text-xs font-medium text-slate-700">岗位标题 *</label>
              <input value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} className={inputCls} required />
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">岗位分类 *</label>
              <select value={form.category} onChange={(e) => setForm({ ...form, category: e.target.value })} className={inputCls}>
                {Object.entries(CATEGORY_LABELS).map(([k, v]) => <option key={k} value={k}>{v}</option>)}
              </select>
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">远程工作模式 *</label>
              <select value={form.work_mode} onChange={(e) => setForm({ ...form, work_mode: e.target.value })} className={inputCls}>
                {Object.entries(WORK_MODE_LABELS).map(([k, v]) => <option key={k} value={k}>{v}</option>)}
              </select>
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">最低薪资 *</label>
              <input type="number" min={1} value={form.salary_min} onChange={(e) => setForm({ ...form, salary_min: e.target.value })} className={inputCls} />
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">最高薪资 *</label>
              <input type="number" min={1} value={form.salary_max} onChange={(e) => setForm({ ...form, salary_max: e.target.value })} className={inputCls} />
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">币种 / 周期</label>
              <div className="flex gap-2">
                <select value={form.salary_currency} onChange={(e) => setForm({ ...form, salary_currency: e.target.value })} className={inputCls}>
                  <option value="CNY">CNY</option><option value="USD">USD</option><option value="HKD">HKD</option><option value="SGD">SGD</option>
                </select>
                <select value={form.salary_period} onChange={(e) => setForm({ ...form, salary_period: e.target.value })} className={inputCls}>
                  <option value="monthly">按月</option><option value="yearly">按年</option><option value="hourly">按时</option><option value="project">按项目</option>
                </select>
              </div>
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">五险一金 / EOR 合规 *</label>
              <select value={form.social_security_type} onChange={(e) => setForm({ ...form, social_security_type: e.target.value })} className={inputCls}>
                {Object.entries(SOCIAL_SECURITY_LABELS).map(([k, v]) => <option key={k} value={k}>{v}</option>)}
              </select>
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">英语要求</label>
              <select value={form.english_level} onChange={(e) => setForm({ ...form, english_level: e.target.value })} className={inputCls}>
                {Object.entries(ENGLISH_LEVEL_LABELS).map(([k, v]) => <option key={k} value={k}>{v}</option>)}
              </select>
            </div>
            <div className="flex items-end pb-2">
              <label className="inline-flex cursor-pointer items-center gap-2 text-xs text-slate-700">
                <input type="checkbox" checked={form.is_outsourcing} onChange={(e) => setForm({ ...form, is_outsourcing: e.target.checked })} className="h-4 w-4 rounded border-slate-300 text-emerald-600" />
                该岗位为外包 / 驻场性质
              </label>
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">直投方式 *</label>
              <select value={form.apply_type} onChange={(e) => setForm({ ...form, apply_type: e.target.value as "email" | "external_url" | "wechat" })} className={inputCls}>
                <option value="email">招聘邮箱</option><option value="external_url">官网链接</option><option value="wechat">HR 微信</option>
              </select>
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-slate-700">投递地址 *</label>
              <input value={form.apply_target} onChange={(e) => setForm({ ...form, apply_target: e.target.value })} placeholder="hr@company.com / https://..." className={inputCls} />
            </div>
            <div className="sm:col-span-2">
              <label className="mb-1 block text-xs font-medium text-slate-700">技能标签（英文逗号分隔）</label>
              <input value={form.tags} onChange={(e) => setForm({ ...form, tags: e.target.value })} className={inputCls} />
            </div>
            <div className="sm:col-span-2">
              <label className="mb-1 block text-xs font-medium text-slate-700">岗位详情（Markdown，至少 20 字）*</label>
              <textarea rows={6} value={form.description_md} onChange={(e) => setForm({ ...form, description_md: e.target.value })} className="w-full rounded-lg border border-slate-200 bg-slate-50 p-3 text-sm focus:border-emerald-500 focus:bg-white focus:outline-none" />
            </div>
          </div>

          <div className="flex flex-wrap gap-2 pt-2">
            <Button onClick={() => saveJob("submit")} disabled={saving} className="gap-1.5">
              <Send className="h-3.5 w-3.5" />
              {saving ? "处理中..." : editingJob?.status === "published" ? "保存修改" : "保存并提交审核"}
            </Button>
            {(!editingJob || editingJob.status === "draft") && (
              <Button variant="outline" onClick={() => saveJob("draft")} disabled={saving}>
                仅存为草稿
              </Button>
            )}
          </div>
        </div>
      )}

      {/* 岗位列表 */}
      <div className="space-y-2.5">
        {jobs.length === 0 ? (
          <div className="rounded-2xl border border-dashed border-slate-300 bg-white py-12 text-center text-xs text-slate-500">
            暂未发布任何岗位，点击右上角「新建远程岗位」开始创建。
          </div>
        ) : (
          jobs.map((j) => {
            const st = JOB_STATUS_LABELS[j.status] || { label: j.status, variant: "secondary" as const };
            return (
              <div key={j.id} className="rounded-xl border border-slate-200 bg-white p-4 shadow-sm">
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div>
                    <div className="flex flex-wrap items-center gap-2">
                      <Badge variant={st.variant}>{st.label}</Badge>
                      <h3 className="text-sm font-bold text-slate-900">{j.title}</h3>
                    </div>
                    <p className="mt-1 text-xs text-slate-500">
                      {WORK_MODE_LABELS[j.work_mode] || j.work_mode} · {formatSalary(j.salary_min, j.salary_max, j.salary_currency, j.salary_period)} · {SOCIAL_SECURITY_LABELS[j.social_security_type]}
                    </p>
                    {j.status === "rejected" && j.reject_reason && (
                      <p className="mt-1.5 rounded-lg bg-rose-50 px-2.5 py-1.5 text-xs font-medium text-rose-700">
                        驳回原因：{j.reject_reason}
                      </p>
                    )}
                  </div>
                  <div className="flex flex-wrap gap-1.5">
                    {j.status !== "closed" && (
                      <Button size="sm" variant="outline" onClick={() => openEdit(j)} className="gap-1">
                        <Pencil className="h-3 w-3" /> 编辑
                      </Button>
                    )}
                    {(j.status === "draft" || j.status === "rejected") && (
                      <Button size="sm" onClick={() => submitJob(j.id)} className="gap-1">
                        <Send className="h-3 w-3" /> 提交审核
                      </Button>
                    )}
                    {j.status !== "closed" && (
                      <Button size="sm" variant="ghost" onClick={() => closeJob(j.id)} className="gap-1 text-slate-500 hover:text-rose-600">
                        <XCircle className="h-3.5 w-3.5" /> 下架
                      </Button>
                    )}
                  </div>
                </div>
              </div>
            );
          })
        )}
      </div>
    </div>
  );
}
