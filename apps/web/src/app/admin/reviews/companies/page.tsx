"use client";

import { useCallback, useEffect, useState } from "react";
import { BadgeCheck, ExternalLink, ShieldBan, XCircle } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { API_BASE, clientHeaders } from "@/lib/api";
import { VERIFY_STATUS_LABELS } from "@/lib/labels";
import type { Company } from "@/types";

export default function AdminCompanyReviewsPage() {
  const [statusFilter, setStatusFilter] = useState("pending");
  const [items, setItems] = useState<Company[]>([]);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [reasons, setReasons] = useState<Record<number, string>>({});

  const load = useCallback(async () => {
    const token = localStorage.getItem("remotecn_token");
    if (!token) {
      setError("请先使用管理员（admin@remotecn.local）或审核员（reviewer@remotecn.local）账号登录。");
      return;
    }
    const res = await fetch(
      `${API_BASE}/api/v1/admin/reviews/companies?status=${encodeURIComponent(statusFilter)}`,
      { headers: clientHeaders(token) }
    );
    if (!res.ok) {
      setError("无审核后台访问权限或服务未启动。");
      return;
    }
    const body = await res.json().catch(() => ({}));
    setItems((body.data || []) as Company[]);
    setError("");
  }, [statusFilter]);

  useEffect(() => {
    load();
  }, [load]);

  const act = async (id: number, action: "approve" | "reject" | "suspend", isOutsourcing = false) => {
    const token = localStorage.getItem("remotecn_token");
    if (!token) return;
    setNotice("");
    const reason = (reasons[id] || "").trim();
    if ((action === "reject" || action === "suspend") && reason.length < 3) {
      setNotice("驳回或封禁前请先在输入框填写明确原因（至少 3 个字）。");
      return;
    }
    const res = await fetch(`${API_BASE}/api/v1/admin/reviews/companies/${id}/${action}`, {
      method: "POST",
      headers: clientHeaders(token),
      body: JSON.stringify(action === "approve" ? { is_outsourcing_agency: isOutsourcing } : { reason }),
    });
    const body = await res.json().catch(() => ({}));
    if (!res.ok) {
      setNotice(body?.error?.message || "操作失败");
      return;
    }
    if (action === "suspend") {
      setNotice(`企业已封禁，并已级联下架 ${body?.data?.closed_jobs_count ?? 0} 个关联岗位，已写入审计日志。`);
    } else if (action === "approve") {
      setNotice("企业 KYB 审核已通过，已解锁发岗权限并写入审计日志。");
    } else {
      setNotice("已驳回该企业认证并记录驳回原因。");
    }
    load();
  };

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex flex-wrap gap-1.5">
          {[
            { k: "pending", l: "待审核" },
            { k: "approved", l: "已通过" },
            { k: "rejected", l: "已驳回" },
            { k: "suspended", l: "已封禁" },
            { k: "all", l: "全部" },
          ].map((s) => (
            <button
              key={s.k}
              type="button"
              onClick={() => setStatusFilter(s.k)}
              className={`rounded-lg border px-3 py-1.5 text-xs font-medium transition-colors ${
                statusFilter === s.k
                  ? "border-emerald-600 bg-emerald-600 text-white"
                  : "border-slate-200 bg-white text-slate-600 hover:bg-slate-50"
              }`}
            >
              {s.l}
            </button>
          ))}
        </div>
        <span className="text-xs text-slate-500">共 {items.length} 条记录</span>
      </div>

      {error && <div className="rounded-xl border border-amber-200 bg-amber-50 p-4 text-xs text-amber-900">{error}</div>}
      {notice && <div className="rounded-xl border border-emerald-200 bg-emerald-50 p-3 text-xs text-emerald-800">{notice}</div>}

      <div className="space-y-3">
        {items.length === 0 && !error && (
          <div className="rounded-2xl border border-dashed border-slate-300 bg-white py-12 text-center text-xs text-slate-400">
            当前筛选条件下暂无企业认证记录
          </div>
        )}
        {items.map((c) => {
          const lic = c.business_license_url
            ? c.business_license_url.startsWith("/uploads/")
              ? `${API_BASE}${c.business_license_url}`
              : c.business_license_url
            : "";
          return (
            <div key={c.id} className="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
              <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
                <div className="space-y-1.5">
                  <div className="flex flex-wrap items-center gap-2">
                    <h3 className="text-base font-bold text-slate-900">{c.name}</h3>
                    <Badge variant={c.verify_status === "approved" ? "success" : c.verify_status === "pending" ? "amber" : "danger"}>
                      {VERIFY_STATUS_LABELS[c.verify_status] || c.verify_status}
                    </Badge>
                    {c.is_overseas_entity && <Badge variant="info">海外主体</Badge>}
                    {c.is_outsourcing_agency && <Badge variant="amber">外包机构</Badge>}
                  </div>
                  <p className="text-xs text-slate-600">
                    工商全称：<strong>{c.legal_name || "-"}</strong> · 信用代码：<code>{c.uscc || "海外主体无"}</code>
                  </p>
                  <p className="text-xs text-slate-500">
                    联系人：{c.contact_name || "-"}（{c.contact_title || "-"}） · 企业邮箱：{c.corporate_email || "-"}
                  </p>
                  <div className="flex flex-wrap gap-3 pt-1 text-xs">
                    {c.website_url && (
                      <a href={c.website_url} target="_blank" rel="noreferrer" className="inline-flex items-center gap-1 text-emerald-700 hover:underline">
                        官网 <ExternalLink className="h-3 w-3" />
                      </a>
                    )}
                    {lic && (
                      <a href={lic} target="_blank" rel="noreferrer" className="inline-flex items-center gap-1 font-medium text-sky-700 hover:underline">
                        查看营业执照原图 <ExternalLink className="h-3 w-3" />
                      </a>
                    )}
                  </div>
                  {c.reject_reason && (
                    <p className="rounded-lg bg-rose-50 px-2.5 py-1.5 text-xs text-rose-700">
                      历史处理原因：{c.reject_reason}
                    </p>
                  )}
                </div>

                <div className="flex w-full flex-col gap-2 lg:w-72">
                  <input
                    value={reasons[c.id] || ""}
                    onChange={(e) => setReasons((prev) => ({ ...prev, [c.id]: e.target.value }))}
                    placeholder="驳回 / 封禁原因（操作驳回或封禁时必填）"
                    className="h-8 rounded-lg border border-slate-200 bg-slate-50 px-2.5 text-xs focus:border-emerald-500 focus:bg-white focus:outline-none"
                  />
                  <div className="flex flex-wrap gap-1.5">
                    {c.verify_status !== "approved" && (
                      <Button size="sm" onClick={() => act(c.id, "approve", c.is_outsourcing_agency)} className="flex-1 gap-1">
                        <BadgeCheck className="h-3.5 w-3.5" /> 通过认证
                      </Button>
                    )}
                    {c.verify_status === "pending" && (
                      <Button size="sm" variant="outline" onClick={() => act(c.id, "reject")} className="flex-1 gap-1">
                        <XCircle className="h-3.5 w-3.5" /> 驳回
                      </Button>
                    )}
                    {c.verify_status !== "suspended" && (
                      <Button size="sm" variant="danger" onClick={() => act(c.id, "suspend")} className="gap-1">
                        <ShieldBan className="h-3.5 w-3.5" /> 封禁并下架
                      </Button>
                    )}
                  </div>
                </div>
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}
