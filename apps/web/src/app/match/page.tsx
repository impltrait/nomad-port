"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { CheckCircle2, Sparkles, Target } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { API_BASE, clientHeaders } from "@/lib/api";
import { CATEGORY_LABELS, ENGLISH_LEVEL_LABELS, WORK_MODE_LABELS } from "@/lib/labels";
import { formatSalary } from "@/lib/utils";
import type { JobListItem } from "@/types";

interface MatchResultItem {
  job: JobListItem;
  score: number;
  matched_skills: string[];
  missing_skills: string[];
  reasons: string[];
}

export default function MatchPage() {
  const [token, setToken] = useState<string | null>(null);
  const [skillsText, setSkillsText] = useState("go, postgresql, redis, nextjs");
  const [rawText, setRawText] = useState("");
  const [englishLevel, setEnglishLevel] = useState("reading");
  const [category, setCategory] = useState("backend");
  const [workMode, setWorkMode] = useState("remote_cn");
  const [results, setResults] = useState<MatchResultItem[]>([]);
  const [loading, setLoading] = useState(false);
  const [notice, setNotice] = useState<{ tone: "ok" | "err"; text: string } | null>(null);

  useEffect(() => {
    const t = localStorage.getItem("remotecn_token");
    setToken(t);
    if (!t) return;
    fetch(`${API_BASE}/api/v1/match/profile`, { headers: clientHeaders(t) })
      .then((r) => (r.ok ? r.json() : null))
      .then((d) => {
        const p = d?.data;
        if (p) {
          setSkillsText((p.skills || []).join(", "));
          setRawText(p.raw_text || "");
          setEnglishLevel(p.english_level || "reading");
          if (p.preferred_categories?.[0]) setCategory(p.preferred_categories[0]);
          if (p.preferred_work_modes?.[0]) setWorkMode(p.preferred_work_modes[0]);
        }
      })
      .catch(() => {});
  }, []);

  const buildPayload = () => ({
    headline: "远程工作候选人",
    raw_text: rawText,
    skills: skillsText
      .split(",")
      .map((s) => s.trim())
      .filter(Boolean),
    preferred_categories: category ? [category] : [],
    preferred_work_modes: workMode ? [workMode] : [],
    english_level: englishLevel,
  });

  const handlePreview = async (saveFirst: boolean) => {
    setLoading(true);
    setNotice(null);
    try {
      const payload = buildPayload();
      if (saveFirst) {
        if (!token) throw new Error("请先登录账号后再保存长期简历画像");
        const sr = await fetch(`${API_BASE}/api/v1/match/profile`, {
          method: "PUT",
          headers: clientHeaders(token),
          body: JSON.stringify(payload),
        });
        const sb = await sr.json().catch(() => ({}));
        if (!sr.ok) throw new Error(sb?.error?.message || "保存画像失败");
      }
      const res = await fetch(`${API_BASE}/api/v1/match/preview`, {
        method: "POST",
        headers: clientHeaders(token),
        body: JSON.stringify(payload),
      });
      const body = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(body?.error?.message || "匹配计算失败");
      setResults((body.data || []) as MatchResultItem[]);
      setNotice({
        tone: "ok",
        text: saveFirst
          ? "画像已保存，并已为你完成全库远程岗位匹配排序！"
          : `已完成即时匹配，共评估 ${(body.data || []).length} 个线上岗位。`,
      });
    } catch (err) {
      setNotice({
        tone: "err",
        text: err instanceof Error ? err.message : "匹配失败",
      });
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="mx-auto max-w-5xl px-4 py-6 space-y-5">
      <section className="rounded-2xl border border-emerald-200/80 bg-gradient-to-br from-emerald-50 via-white to-sky-50/60 p-6">
        <div className="inline-flex items-center gap-1.5 rounded-full border border-emerald-200 bg-white px-2.5 py-0.5 text-xs font-medium text-emerald-700">
          <Sparkles className="h-3.5 w-3.5" />
          技能画像 + pgvector 语义向量预留
        </div>
        <h1 className="mt-2.5 text-2xl font-bold text-slate-900">AI 简历匹配打分工作台</h1>
        <p className="mt-1 text-sm text-slate-600">
          粘贴你的简历片段或技能标签，系统综合技能重合度（55%）、模式/方向偏好（20%）、英语等级（15%）与企业信任分（10%）输出匹配度与技能缺口。
        </p>

        <div className="mt-5 grid gap-3 sm:grid-cols-3">
          <div className="sm:col-span-3">
            <label className="mb-1 block text-xs font-medium text-slate-700">核心技能标签（英文逗号分隔）</label>
            <input
              value={skillsText}
              onChange={(e) => setSkillsText(e.target.value)}
              className="h-9 w-full rounded-lg border border-slate-200 bg-white px-3 text-sm focus:border-emerald-500 focus:outline-none"
              placeholder="go, postgresql, redis, nextjs, typescript"
            />
          </div>
          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">目标方向</label>
            <select
              value={category}
              onChange={(e) => setCategory(e.target.value)}
              className="h-9 w-full rounded-lg border border-slate-200 bg-white px-2.5 text-sm"
            >
              <option value="">不限</option>
              {Object.entries(CATEGORY_LABELS).map(([k, v]) => (
                <option key={k} value={k}>{v}</option>
              ))}
            </select>
          </div>
          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">偏好远程模式</label>
            <select
              value={workMode}
              onChange={(e) => setWorkMode(e.target.value)}
              className="h-9 w-full rounded-lg border border-slate-200 bg-white px-2.5 text-sm"
            >
              <option value="">不限</option>
              {Object.entries(WORK_MODE_LABELS).map(([k, v]) => (
                <option key={k} value={k}>{v}</option>
              ))}
            </select>
          </div>
          <div>
            <label className="mb-1 block text-xs font-medium text-slate-700">英语水平</label>
            <select
              value={englishLevel}
              onChange={(e) => setEnglishLevel(e.target.value)}
              className="h-9 w-full rounded-lg border border-slate-200 bg-white px-2.5 text-sm"
            >
              {Object.entries(ENGLISH_LEVEL_LABELS).map(([k, v]) => (
                <option key={k} value={k}>{v}</option>
              ))}
            </select>
          </div>
          <div className="sm:col-span-3">
            <label className="mb-1 block text-xs font-medium text-slate-700">简历亮点 / 技术经历粘贴（自动提取技能关键词）</label>
            <textarea
              rows={3}
              value={rawText}
              onChange={(e) => setRawText(e.target.value)}
              placeholder="例如：6年 Go + PostgreSQL 高并发服务端架构经验，熟悉 PgBouncer、Redis、RAG/pgvector..."
              className="w-full rounded-lg border border-slate-200 bg-white p-2.5 text-sm focus:border-emerald-500 focus:outline-none"
            />
          </div>
        </div>

        <div className="mt-4 flex flex-wrap items-center gap-2">
          <Button onClick={() => handlePreview(false)} disabled={loading} className="gap-1.5">
            <Target className="h-4 w-4" />
            {loading ? "计算中..." : "立即匹配打分"}
          </Button>
          <Button variant="outline" onClick={() => handlePreview(true)} disabled={loading}>
            保存画像并匹配
          </Button>
          {notice && (
            <span className={`text-xs ${notice.tone === "ok" ? "text-emerald-700" : "text-rose-600"}`}>
              {notice.text}
            </span>
          )}
        </div>
      </section>

      <section className="space-y-3">
        {results.map((item) => (
          <Link
            key={item.job.id}
            href={`/jobs/${item.job.slug}`}
            className="block rounded-xl border border-slate-200 bg-white p-4 transition-all hover:border-emerald-300 hover:shadow-sm"
          >
            <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
              <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-2">
                  <h3 className="font-semibold text-slate-900">{item.job.title}</h3>
                  <Badge variant="outline">{item.job.company_name}</Badge>
                  <Badge variant="success">
                    {formatSalary(item.job.salary_min, item.job.salary_max, item.job.salary_currency, item.job.salary_period)}
                  </Badge>
                </div>

                <div className="mt-2 flex flex-wrap items-center gap-1.5 text-xs">
                  {item.matched_skills.map((s) => (
                    <Badge key={s} variant="success" className="gap-1">
                      <CheckCircle2 className="h-3 w-3" /> {s}
                    </Badge>
                  ))}
                  {item.missing_skills.map((s) => (
                    <Badge key={s} variant="outline" className="text-slate-400">
                      待补: {s}
                    </Badge>
                  ))}
                </div>

                {item.reasons.length > 0 && (
                  <p className="mt-2 text-xs text-slate-500">{item.reasons.join(" · ")}</p>
                )}
              </div>

              <div className="shrink-0 sm:text-right">
                <div
                  className={`inline-flex h-12 w-16 items-center justify-center rounded-xl border text-lg font-bold tabular-nums ${
                    item.score >= 75
                      ? "border-emerald-300 bg-emerald-50 text-emerald-800"
                      : item.score >= 50
                        ? "border-amber-300 bg-amber-50 text-amber-800"
                        : "border-slate-200 bg-slate-50 text-slate-600"
                  }`}
                >
                  {item.score}%
                </div>
                <div className="mt-1 text-[10px] text-slate-400">综合匹配度</div>
              </div>
            </div>
          </Link>
        ))}
      </section>
    </div>
  );
}
