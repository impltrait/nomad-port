"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useTransition } from "react";
import { SlidersHorizontal, X } from "lucide-react";
import {
  ENGLISH_LEVEL_LABELS,
  SOCIAL_SECURITY_LABELS,
  WORK_MODE_LABELS,
} from "@/lib/labels";
import type { FacetCount } from "@/types";

export function FilterBar({
  basePath = "/",
  topTags,
}: {
  basePath?: string;
  topTags: FacetCount[];
}) {
  const router = useRouter();
  const sp = useSearchParams();
  const [, startTransition] = useTransition();

  const activeSource = sp.get("source_type") || "";
  const activeWorkMode = sp.get("work_mode") || "";
  const activeSS = sp.get("social_security_type") || "";
  const activeEng = sp.get("english_level") || "";
  const activeDirectOnly = sp.get("is_outsourcing") === "false";
  const activeTag = sp.get("tag") || "";
  const activeQ = sp.get("q") || "";

  const pushFilter = (patch: Record<string, string>) => {
    const next = new URLSearchParams(sp.toString());
    Object.entries(patch).forEach(([k, v]) => {
      if (!v) next.delete(k);
      else next.set(k, v);
    });
    next.delete("page");
    const qs = next.toString();
    startTransition(() => {
      router.push(qs ? `${basePath}?${qs}` : basePath);
    });
  };

  const resetAll = () => {
    startTransition(() => router.push(basePath));
  };

  const hasFilters = Boolean(
    activeQ || activeSource || activeWorkMode || activeSS || activeEng || activeDirectOnly || activeTag
  );

  return (
    <div className="rounded-2xl border border-slate-200/90 bg-white p-3.5 shadow-sm">
      <div className="flex flex-wrap items-center gap-2">
        <select
          aria-label="岗位来源筛选"
          value={activeSource}
          onChange={(e) => pushFilter({ source_type: e.target.value })}
          className="h-9 rounded-lg border border-slate-200 bg-slate-50 px-2.5 text-xs font-medium text-slate-700 transition-colors hover:bg-white focus:border-emerald-500 focus:bg-white focus:outline-none"
        >
          <option value="">来源：全部岗位</option>
          <option value="curated_direct">国内严选直招</option>
          <option value="aggregated">出海高薪精选</option>
        </select>

        <select
          aria-label="远程工作模式"
          value={activeWorkMode}
          onChange={(e) => pushFilter({ work_mode: e.target.value })}
          className="h-9 rounded-lg border border-slate-200 bg-slate-50 px-2.5 text-xs font-medium text-slate-700 transition-colors hover:bg-white focus:border-emerald-500 focus:bg-white focus:outline-none"
        >
          <option value="">工作模式：全部</option>
          {Object.entries(WORK_MODE_LABELS).map(([k, v]) => (
            <option key={k} value={k}>
              {v}
            </option>
          ))}
        </select>

        <select
          aria-label="社保合规方式"
          value={activeSS}
          onChange={(e) => pushFilter({ social_security_type: e.target.value })}
          className="h-9 rounded-lg border border-slate-200 bg-slate-50 px-2.5 text-xs font-medium text-slate-700 transition-colors hover:bg-white focus:border-emerald-500 focus:bg-white focus:outline-none"
        >
          <option value="">发薪/社保：全部</option>
          {Object.entries(SOCIAL_SECURITY_LABELS).map(([k, v]) => (
            <option key={k} value={k}>
              {v}
            </option>
          ))}
        </select>

        <select
          aria-label="英语等级要求"
          value={activeEng}
          onChange={(e) => pushFilter({ english_level: e.target.value })}
          className="h-9 rounded-lg border border-slate-200 bg-slate-50 px-2.5 text-xs font-medium text-slate-700 transition-colors hover:bg-white focus:border-emerald-500 focus:bg-white focus:outline-none"
        >
          <option value="">英语要求：不限</option>
          {Object.entries(ENGLISH_LEVEL_LABELS).map(([k, v]) => (
            <option key={k} value={k}>
              {v}
            </option>
          ))}
        </select>

        <button
          type="button"
          onClick={() => pushFilter({ is_outsourcing: activeDirectOnly ? "" : "false" })}
          className={`h-9 rounded-lg border px-3 text-xs font-medium transition-colors ${
            activeDirectOnly
              ? "border-emerald-500 bg-emerald-50 text-emerald-700"
              : "border-slate-200 bg-slate-50 text-slate-600 hover:bg-white"
          }`}
        >
          仅直招零外包
        </button>

        {hasFilters && (
          <button
            type="button"
            onClick={resetAll}
            className="ml-auto inline-flex h-9 items-center gap-1 rounded-lg px-2.5 text-xs font-medium text-slate-500 hover:bg-slate-100 hover:text-slate-900"
          >
            <X className="h-3.5 w-3.5" /> 清除筛选
          </button>
        )}
      </div>

      {topTags.length > 0 && (
        <div className="mt-3 flex flex-wrap items-center gap-1.5 border-t border-slate-100 pt-2.5">
          <span className="inline-flex items-center gap-1 pr-1 text-[11px] font-medium text-slate-400">
            <SlidersHorizontal className="h-3 w-3" /> 技能标签:
          </span>
          {topTags.slice(0, 10).map((t) => {
            const active = activeTag === t.key;
            return (
              <button
                key={t.key}
                type="button"
                onClick={() => pushFilter({ tag: active ? "" : t.key })}
                className={`rounded-full px-2.5 py-0.5 text-[11px] font-medium transition-colors ${
                  active
                    ? "bg-slate-900 text-white"
                    : "bg-slate-100 text-slate-600 hover:bg-emerald-50 hover:text-emerald-700"
                }`}
              >
                {t.key}
              </button>
            );
          })}
        </div>
      )}
    </div>
  );
}
