"use client";

import { useState } from "react";
import { AlertTriangle, CheckCircle2, MessageSquareWarning } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { API_BASE, clientHeaders } from "@/lib/api";
import { FEEDBACK_TYPE_LABELS } from "@/lib/labels";
import type { ConfirmedFeedback, FacetCount } from "@/types";

export function FeedbackPanel({
  jobId,
  initialSummary,
  initialItems,
}: {
  jobId: number;
  initialSummary: FacetCount[];
  initialItems: ConfirmedFeedback[];
}) {
  const [feedbackType, setFeedbackType] = useState("verified_real");
  const [comment, setComment] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [message, setMessage] = useState<{ tone: "ok" | "err"; text: string } | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const token =
      typeof window !== "undefined" ? localStorage.getItem("remotecn_token") : null;
    if (!token) {
      setMessage({ tone: "err", text: "请先前往右上角「登录 / 会员」后再提交众包反馈。" });
      return;
    }
    setSubmitting(true);
    setMessage(null);
    try {
      const res = await fetch(`${API_BASE}/api/v1/jobs/${jobId}/feedbacks`, {
        method: "POST",
        headers: clientHeaders(token),
        body: JSON.stringify({
          feedback_type: feedbackType,
          comment,
        }),
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) {
        throw new Error(data?.error?.message || "提交失败");
      }
      setComment("");
      setMessage({
        tone: "ok",
        text: "反馈已提交！审核通过后将计入该岗位的真实性指标与企业信任分。",
      });
    } catch (err) {
      setMessage({
        tone: "err",
        text: err instanceof Error ? err.message : "提交失败",
      });
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <section className="rounded-xl border border-slate-200 bg-white p-5">
      <div className="flex items-center justify-between gap-2">
        <h2 className="flex items-center gap-2 text-base font-semibold text-slate-900">
          <MessageSquareWarning className="h-4.5 w-4.5 text-emerald-600" />
          众包核验 · 真假远程 / 踩雷反馈
        </h2>
        <span className="text-xs text-slate-400">同用户同类型仅限一次，防刷票</span>
      </div>

      {initialSummary.length > 0 && (
        <div className="mt-3 flex flex-wrap gap-2">
          {initialSummary.map((s) => {
            const meta = FEEDBACK_TYPE_LABELS[s.key] || { label: s.key, tone: "warn" as const };
            return (
              <Badge
                key={s.key}
                variant={meta.tone === "ok" ? "success" : "danger"}
                className="gap-1"
              >
                {meta.tone === "ok" ? (
                  <CheckCircle2 className="h-3 w-3" />
                ) : (
                  <AlertTriangle className="h-3 w-3" />
                )}
                {meta.label}: {s.count}
              </Badge>
            );
          })}
        </div>
      )}

      {initialItems.length > 0 ? (
        <div className="mt-4 space-y-2.5">
          {initialItems.map((fb) => {
            const meta = FEEDBACK_TYPE_LABELS[fb.feedback_type] || {
              label: fb.feedback_type,
              tone: "warn" as const,
            };
            return (
              <div
                key={fb.id}
                className="rounded-lg border border-slate-100 bg-slate-50 p-3 text-xs"
              >
                <div className="flex items-center justify-between gap-2">
                  <div className="flex items-center gap-2">
                    <Badge variant={meta.tone === "ok" ? "success" : "danger"}>
                      {meta.label}
                    </Badge>
                    <span className="font-medium text-slate-700">{fb.reporter_name}</span>
                  </div>
                  <span className="text-slate-400">
                    {new Date(fb.created_at).toLocaleDateString("zh-CN")}
                  </span>
                </div>
                <p className="mt-1.5 leading-5 text-slate-600">{fb.comment}</p>
              </div>
            );
          })}
        </div>
      ) : (
        <p className="mt-3 text-xs text-slate-500">
          暂无已核实的众包反馈。如果你刚面试完该岗位，欢迎分享真实体验帮助后来者避坑。
        </p>
      )}

      <form onSubmit={handleSubmit} className="mt-5 space-y-3 border-t border-slate-100 pt-4">
        <div className="flex flex-wrap gap-2">
          {Object.entries(FEEDBACK_TYPE_LABELS).map(([k, v]) => (
            <button
              key={k}
              type="button"
              onClick={() => setFeedbackType(k)}
              className={`rounded-md border px-2.5 py-1 text-xs font-medium transition-colors ${
                feedbackType === k
                  ? v.tone === "ok"
                    ? "border-emerald-400 bg-emerald-50 text-emerald-800"
                    : "border-rose-400 bg-rose-50 text-rose-800"
                  : "border-slate-200 bg-white text-slate-600 hover:bg-slate-50"
              }`}
            >
              {v.label}
            </button>
          ))}
        </div>
        <textarea
          value={comment}
          onChange={(e) => setComment(e.target.value)}
          rows={3}
          required
          minLength={5}
          placeholder="描述你的面试/沟通经历（如：是否要求坐班、是否外包转签、实际薪资范围是否与 JD 一致）"
          className="w-full rounded-lg border border-slate-200 bg-slate-50 p-2.5 text-sm text-slate-900 placeholder:text-slate-400 focus:border-emerald-500 focus:bg-white focus:outline-none focus:ring-2 focus:ring-emerald-500/20"
        />
        {message && (
          <p
            className={`text-xs ${
              message.tone === "ok" ? "text-emerald-700" : "text-rose-600"
            }`}
          >
            {message.text}
          </p>
        )}
        <Button type="submit" size="sm" disabled={submitting}>
          {submitting ? "提交中..." : "提交核验反馈"}
        </Button>
      </form>
    </section>
  );
}
