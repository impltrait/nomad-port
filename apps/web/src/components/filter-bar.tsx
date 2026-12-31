"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { useTransition } from "react";
import { X } from "lucide-react";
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

  const selectCls =
    "min-h-8 rounded-full border border-black/[0.08] bg-white px-3 py-1.5 text-xs font-medium text-[#1d1d1f] transition-colors hover:border-black/20 focus:border-emerald-600 focus:outline-none";

  return (
    <div className="space-y-3">
      <div className="flex flex-wrap items-center gap-2">
        <select
          aria-label="岗位来源筛选"
          value={activeSource}
          onChange={(e) => pushFilter({ source_type: e.target.value })}
          className={selectCls}
        >
          <option value="">全部来源</option>
          <option value="curated_direct">国内直招</option>
          <option value="aggregated">出海高薪</option>
        </select>

        <select
          aria-label="远程工作模式"
          value={activeWorkMode}
          onChange={(e) => pushFilter({ work_mode: e.target.value })}
          className={selectCls}
        >
          <option value="">工作模式</option>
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
          className={selectCls}
        >
          <option value="">社保 / 发薪</option>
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
          className={selectCls}
        >
          <option value="">英语要求</option>
          {Object.entries(ENGLISH_LEVEL_LABELS).map(([k, v]) => (
            <option key={k} value={k}>
              {v}
            </option>
          ))}
        </select>

        <button
          type="button"
          onClick={() => pushFilter({ is_outsourcing: activeDirectOnly ? "" : "false" })}
          className={`apple-pressable min-h-8 rounded-full border px-3.5 py-1.5 text-xs font-medium transition-colors ${
            activeDirectOnly
              ? "border-[#1d1d1f] bg-[#1d1d1f] text-white"
              : "border-black/[0.08] bg-white text-[#424245] hover:border-black/20"
          }`}
        >
          零外包
        </button>

        {hasFilters && (
          <button
            type="button"
            onClick={resetAll}
            className="apple-pressable ml-auto inline-flex min-h-8 items-center gap-1 rounded-full px-3 py-1.5 text-xs font-medium text-[#6e6e73] hover:bg-black/[0.05] hover:text-[#1d1d1f]"
          >
            <X className="h-3.5 w-3.5" /> 重置
          </button>
        )}
      </div>

      {topTags.length > 0 && (
        <div
          className="snap-scroller items-center gap-1.5 pb-0.5"
          aria-label="技能标签筛选"
        >
          {topTags.slice(0, 12).map((t) => {
            const active = activeTag === t.key;
            return (
              <button
                key={t.key}
                type="button"
                onClick={() => pushFilter({ tag: active ? "" : t.key })}
                className={`apple-pressable shrink-0 rounded-full px-3 py-1 text-[11px] font-medium transition-colors ${
                  active
                    ? "bg-[#1d1d1f] text-white"
                    : "bg-black/[0.04] text-[#6e6e73] hover:bg-black/[0.08] hover:text-[#1d1d1f]"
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
