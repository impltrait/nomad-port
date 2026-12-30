"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Search } from "lucide-react";

const QUICK_KEYWORDS = ["Go", "Next.js", "AI", "PostgreSQL", "产品经理", "出海"];

export function HeroSearch({ initialQuery = "" }: { initialQuery?: string }) {
  const router = useRouter();
  const [q, setQ] = useState(initialQuery);

  const submitQuery = (keyword: string) => {
    const trimmed = keyword.trim();
    if (!trimmed) {
      router.push("/");
      return;
    }
    router.push(`/?q=${encodeURIComponent(trimmed)}`);
  };

  return (
    <div className="mx-auto mt-6 max-w-2xl">
      <form
        onSubmit={(e) => {
          e.preventDefault();
          submitQuery(q);
        }}
        role="search"
        className="flex items-center gap-2 rounded-2xl border border-slate-200 bg-white p-1.5 shadow-lg shadow-slate-900/5 transition-all focus-within:border-emerald-500 focus-within:ring-4 focus-within:ring-emerald-500/15"
      >
        <div className="relative flex flex-1 items-center">
          <Search className="pointer-events-none absolute left-3.5 h-4.5 w-4.5 text-slate-400" />
          <input
            type="search"
            name="q"
            aria-label="搜索远程岗位"
            enterKeyHint="search"
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="搜索职位名称、技能栈或认证企业（如 Go、AI、前端、出海）..."
            className="h-11 w-full rounded-xl bg-transparent pl-10 pr-3 text-sm text-slate-900 placeholder:text-slate-400 focus:outline-none"
          />
        </div>
        <button
          type="submit"
          className="h-11 shrink-0 rounded-xl bg-slate-900 px-6 text-sm font-semibold text-white transition-colors hover:bg-emerald-600"
        >
          搜索岗位
        </button>
      </form>

      <div className="mt-3 flex flex-wrap items-center justify-center gap-1.5 text-xs">
        <span className="text-slate-400">热门搜索：</span>
        {QUICK_KEYWORDS.map((kw) => (
          <button
            key={kw}
            type="button"
            onClick={() => {
              setQ(kw);
              submitQuery(kw);
            }}
            className="rounded-full border border-slate-200 bg-white px-2.5 py-0.5 font-medium text-slate-600 transition-colors hover:border-emerald-300 hover:bg-emerald-50 hover:text-emerald-700"
          >
            {kw}
          </button>
        ))}
      </div>
    </div>
  );
}
