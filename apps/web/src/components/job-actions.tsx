"use client";

import { useEffect, useRef, useState } from "react";
import { Bookmark, BookmarkCheck, Flag, ShieldAlert, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { API_BASE, clientHeaders } from "@/lib/api";

export function JobActions({ jobId, jobTitle }: { jobId: number; jobTitle: string }) {
  const dialogRef = useRef<HTMLDialogElement>(null);
  const [favorited, setFavorited] = useState(false);
  const [favMsg, setFavMsg] = useState("");
  const [reportType, setReportType] = useState("fake_remote");
  const [comment, setComment] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [reportNotice, setReportNotice] = useState<{ tone: "ok" | "err"; text: string } | null>(null);

  useEffect(() => {
    const token = localStorage.getItem("remotecn_token");
    if (!token) return;
    fetch(`${API_BASE}/api/v1/favorites`, { headers: clientHeaders(token) })
      .then((r) => (r.ok ? r.json() : null))
      .then((d) => {
        if (Array.isArray(d?.data) && d.data.includes(jobId)) {
          setFavorited(true);
        }
      })
      .catch(() => {});
  }, [jobId]);

  const toggleFavorite = async () => {
    const token = localStorage.getItem("remotecn_token");
    if (!token) {
      setFavMsg("请先登录后再收藏岗位");
      return;
    }
    const method = favorited ? "DELETE" : "POST";
    const res = await fetch(`${API_BASE}/api/v1/favorites/${jobId}`, {
      method,
      headers: clientHeaders(token),
    });
    if (res.ok) {
      setFavorited(!favorited);
      setFavMsg(!favorited ? "已加入收藏" : "已取消收藏");
    }
  };

  const openReportDialog = () => {
    setReportNotice(null);
    dialogRef.current?.showModal();
  };

  const closeReportDialog = () => {
    dialogRef.current?.close();
  };

  const submitReport = async (e: React.FormEvent) => {
    e.preventDefault();
    const token = localStorage.getItem("remotecn_token");
    if (!token) {
      setReportNotice({ tone: "err", text: "请先登录账号后再提交举报。" });
      return;
    }
    setSubmitting(true);
    setReportNotice(null);
    try {
      const res = await fetch(`${API_BASE}/api/v1/jobs/${jobId}/feedbacks`, {
        method: "POST",
        headers: clientHeaders(token),
        body: JSON.stringify({ feedback_type: reportType, comment }),
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(body?.error?.message || "举报提交失败");
      setComment("");
      setReportNotice({
        tone: "ok",
        text: "举报已提交！风控团队将在 30 分钟内优先核查处理。",
      });
    } catch (err) {
      setReportNotice({ tone: "err", text: err instanceof Error ? err.message : "提交失败" });
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="space-y-2">
      <div className="flex gap-2">
        <Button
          type="button"
          variant={favorited ? "secondary" : "outline"}
          size="sm"
          onClick={toggleFavorite}
          className="flex-1 gap-1.5"
        >
          {favorited ? (
            <>
              <BookmarkCheck className="h-3.5 w-3.5 text-emerald-600" /> 已收藏
            </>
          ) : (
            <>
              <Bookmark className="h-3.5 w-3.5" /> 收藏岗位
            </>
          )}
        </Button>

        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={openReportDialog}
          className="flex-1 gap-1.5 border-rose-200 text-rose-700 hover:bg-rose-50"
        >
          <Flag className="h-3.5 w-3.5" /> 一键举报
        </Button>
      </div>
      {favMsg && <p className="text-center text-[11px] text-slate-500">{favMsg}</p>}

      {/* Native accessible <dialog> with light-dismiss & Esc support (modern-web-guidance) */}
      <dialog
        ref={dialogRef}
        onClick={(e) => {
          if (e.target === dialogRef.current) closeReportDialog();
        }}
        className="w-[min(92vw,480px)] rounded-2xl border border-slate-200 bg-white p-0 shadow-2xl"
      >
        <div className="flex items-center justify-between border-b border-slate-100 px-5 py-3.5">
          <div className="flex items-center gap-2 text-sm font-bold text-slate-900">
            <ShieldAlert className="h-4 w-4 text-rose-600" />
            举报异常岗位 / 招转培 / 假远程
          </div>
          <button
            type="button"
            onClick={closeReportDialog}
            aria-label="关闭举报弹窗"
            className="rounded-lg p-1 text-slate-400 hover:bg-slate-100 hover:text-slate-700"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <form onSubmit={submitReport} className="space-y-4 p-5">
          <p className="text-xs text-slate-500">
            举报对象：<strong className="text-slate-800">{jobTitle}</strong>
          </p>

          <div>
            <label htmlFor="report-type" className="mb-1 block text-xs font-medium text-slate-700">
              异常类型
            </label>
            <select
              id="report-type"
              name="report_type"
              value={reportType}
              onChange={(e) => setReportType(e.target.value)}
              className="h-9 w-full rounded-lg border border-slate-200 bg-slate-50 px-3 text-sm"
            >
              <option value="fake_remote">假远程（要求坐班 / 先驻场后远程）</option>
              <option value="hidden_outsourcing">隐瞒外包 / 劳务派遣</option>
              <option value="salary_mismatch">薪资与标注严重不符 / 招转培收费</option>
              <option value="ghost_job">虚假岗位 / 长期挂着不招</option>
            </select>
          </div>

          <div>
            <label htmlFor="report-comment" className="mb-1 block text-xs font-medium text-slate-700">
              详细说明（至少 5 字）
            </label>
            <textarea
              id="report-comment"
              name="comment"
              rows={3}
              required
              minLength={5}
              value={comment}
              onChange={(e) => setComment(e.target.value)}
              placeholder="请简要说明沟通/面试遇到的违规情况，核实后平台将第一时间下架并处置企业。"
              className="w-full rounded-lg border border-slate-200 bg-slate-50 p-2.5 text-sm focus:border-emerald-500 focus:bg-white focus:outline-none"
            />
          </div>

          {reportNotice && (
            <p className={`rounded-lg p-2.5 text-xs ${reportNotice.tone === "ok" ? "bg-emerald-50 text-emerald-800" : "bg-rose-50 text-rose-700"}`}>
              {reportNotice.text}
            </p>
          )}

          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" size="sm" onClick={closeReportDialog}>
              取消
            </Button>
            <Button type="submit" variant="danger" size="sm" disabled={submitting}>
              {submitting ? "提交中..." : "提交风控举报"}
            </Button>
          </div>
        </form>
      </dialog>
    </div>
  );
}
