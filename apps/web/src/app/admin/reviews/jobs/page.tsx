"use client";

import { useCallback, useEffect, useState } from "react";
import { CheckCircle2, ClipboardList, XCircle } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { API_BASE, clientHeaders } from "@/lib/api";
import { AUDIT_ACTION_LABELS, JOB_STATUS_LABELS, SOCIAL_SECURITY_LABELS, WORK_MODE_LABELS } from "@/lib/labels";
import { formatSalary } from "@/lib/utils";
import type { AuditLogItem } from "@/types";

interface JobReviewRow {
  id: number;
  title: string;
  company_name: string;
  company_verify_status: string;
  work_mode: string;
  salary_min: number;
  salary_max: number;
  salary_currency: string;
  salary_period: string;
  social_security_type: string;
  is_outsourcing: boolean;
  apply_type: string;
  apply_target: string;
  description_md: string;
  status: string;
  reject_reason: string;
}

export default function AdminJobReviewsPage() {
  const [statusFilter, setStatusFilter] = useState("pending_review");
  const [jobs, setJobs] = useState<JobReviewRow[]>([]);
  const [logs, setLogs] = useState<AuditLogItem[]>([]);
  const [reasons, setReasons] = useState<Record<number, string>>({});
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  const load = useCallback(async () => {
    const token = localStorage.getItem("remotecn_token");
    if (!token) {
      setError("请先使用管理员或审核员账号登录。");
      return;
    }
    const [jr, lr] = await Promise.all([
      fetch(`${API_BASE}/api/v1/admin/reviews/jobs?status=${encodeURIComponent(statusFilter)}`, { headers: clientHeaders(token) }),
      fetch(`${API_BASE}/api/v1/admin/audit-logs`, { headers: clientHeaders(token) }),
    ]);
    if (!jr.ok) {
      setError("无审核权限或 API 未运行。");
      return;
    }
    const jb = await jr.json().catch(() => ({}));
    const lb = await lr.json().catch(() => ({}));
    setJobs((jb.data || []) as JobReviewRow[]);
    setLogs((lb.data || []) as AuditLogItem[]);
    setError("");
  }, [statusFilter]);

  useEffect(() => {
    load();
  }, [load]);

  const moderateJob = async (id: number, action: "approve" | "reject") => {
    const token = localStorage.getItem("remotecn_token");
    if (!token) return;
    setNotice("");
    const reason = (reasons[id] || "").trim();
    if (action === "reject" && reason.length < 3) {
      setNotice("驳回岗位请填写明确原因（至少 3 个字，如：假远程/薪资不透明/隐瞒外包）。");
      return;
    }
    const res = await fetch(`${API_BASE}/api/v1/admin/reviews/jobs/${id}/${action}`, {
      method: "POST",
      headers: clientHeaders(token),
      body: JSON.stringify(action === "reject" ? { reason } : {}),
    });
    const body = await res.json().catch(() => ({}));
    if (!res.ok) {
      setNotice(body?.error?.message || "审核失败");
      return;
    }
    setNotice(action === "approve" ? "岗位已审核通过并上线，已自动刷新缓存并触发推送！" : "岗位已驳回并写入审计日志。");
    load();
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex flex-wrap gap-1.5">
          {[
            { k: "pending_review", l: "待审核" },
            { k: "published", l: "已发布" },
            { k: "rejected", l: "已驳回" },
            { k: "closed", l: "已关闭" },
            { k: "all", l: "全部" },
          ].map((s) => (
            <button
              key={s.k}
              type="button"
              onClick={() => setStatusFilter(s.k)}
              className={`rounded-lg border px-3 py-1.5 text-xs font-medium ${
                statusFilter === s.k
                  ? "border-emerald-600 bg-emerald-600 text-white"
                  : "border-slate-200 bg-white text-slate-600 hover:bg-slate-50"
              }`}
            >
              {s.l}
            </button>
          ))}
        </div>
        <span className="text-xs text-slate-500">共 {jobs.length} 个岗位</span>
      </div>

      {error && <div className="rounded-xl border border-amber-200 bg-amber-50 p-4 text-xs text-amber-900">{error}</div>}
      {notice && <div className="rounded-xl border border-emerald-200 bg-emerald-50 p-3 text-xs text-emerald-800">{notice}</div>}

      <div className="space-y-3">
        {jobs.length === 0 && !error && (
          <div className="rounded-2xl border border-dashed border-slate-300 bg-white py-10 text-center text-xs text-slate-400">
            当前队列暂无岗位
          </div>
        )}
        {jobs.map((j) => {
          const st = JOB_STATUS_LABELS[j.status] || { label: j.status, variant: "secondary" as const };
          return (
            <div key={j.id} className="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
              <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
                <div className="min-w-0 flex-1 space-y-1.5">
                  <div className="flex flex-wrap items-center gap-2">
                    <Badge variant={st.variant}>{st.label}</Badge>
                    <h3 className="text-base font-bold text-slate-900">{j.title}</h3>
                    <Badge variant="outline">{j.company_name}</Badge>
                  </div>
                  <p className="text-xs text-slate-600">
                    {WORK_MODE_LABELS[j.work_mode]} · {formatSalary(j.salary_min, j.salary_max, j.salary_currency, j.salary_period)} · {SOCIAL_SECURITY_LABELS[j.social_security_type]} · {j.is_outsourcing ? "外包" : "直招零外包"}
                  </p>
                  <p className="text-xs text-slate-500">
                    投递方式：{j.apply_type} → <code>{j.apply_target}</code>
                  </p>
                  <p className="line-clamp-3 rounded-lg bg-slate-50 p-2.5 text-xs leading-5 text-slate-600">
                    {j.description_md}
                  </p>
                  {j.reject_reason && (
                    <p className="text-xs font-medium text-rose-700">历史驳回原因：{j.reject_reason}</p>
                  )}
                </div>

                <div className="flex w-full flex-col gap-2 lg:w-64">
                  <input
                    value={reasons[j.id] || ""}
                    onChange={(e) => setReasons((prev) => ({ ...prev, [j.id]: e.target.value }))}
                    placeholder="驳回原因（如：假远程/薪资不透明）"
                    className="h-8 rounded-lg border border-slate-200 bg-slate-50 px-2.5 text-xs"
                  />
                  <div className="flex gap-1.5">
                    {j.status !== "published" && (
                      <Button size="sm" onClick={() => moderateJob(j.id, "approve")} className="flex-1 gap-1">
                        <CheckCircle2 className="h-3.5 w-3.5" /> 审核通过
                      </Button>
                    )}
                    {j.status !== "rejected" && (
                      <Button size="sm" variant="outline" onClick={() => moderateJob(j.id, "reject")} className="flex-1 gap-1">
                        <XCircle className="h-3.5 w-3.5" /> 驳回
                      </Button>
                    )}
                  </div>
                </div>
              </div>
            </div>
          );
        })}
      </div>

      {/* 不可变审计日志 */}
      <section className="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
        <h2 className="flex items-center gap-2 text-sm font-bold text-slate-900">
          <ClipboardList className="h-4 w-4 text-emerald-600" />
          平台审核审计日志（audit_logs · 最近 100 条）
        </h2>
        <div className="mt-3 divide-y divide-slate-100">
          {logs.length === 0 ? (
            <p className="py-4 text-xs text-slate-400">暂无审核记录</p>
          ) : (
            logs.slice(0, 20).map((log) => (
              <div key={log.id} className="flex flex-wrap items-center justify-between gap-2 py-2.5 text-xs">
                <div className="flex flex-wrap items-center gap-2">
                  <Badge variant="outline">{log.target_type} #{log.target_id}</Badge>
                  <Badge variant={log.action === "approve" ? "success" : "danger"}>
                    {AUDIT_ACTION_LABELS[log.action] || log.action}
                  </Badge>
                  <span className="text-slate-600">
                    {log.from_status} → <strong>{log.to_status}</strong>
                  </span>
                  {log.reason && <span className="text-slate-500">原因：{log.reason}</span>}
                </div>
                <div className="text-[11px] text-slate-400">
                  操作人：{log.operator_name} · {new Date(log.created_at).toLocaleString("zh-CN")}
                </div>
              </div>
            ))
          )}
        </div>
      </section>
    </div>
  );
}
