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
    <div className="mx-auto mt-7 max-w-xl">
      <form
        onSubmit={(e) => {
          e.preventDefault();
          submitQuery(q);
        }}
        role="search"
        className="flex items-center gap-2 rounded-full border border-black/[0.08] bg-white p-1.5 shadow-[var(--shadow-apple-md)] transition-all focus-within:border-emerald-500/70 focus-within:ring-4 focus-within:ring-emerald-500/10"
      >
        <div className="relative flex flex-1 items-center">
          <Search className="pointer-events-none absolute left-4 h-4 w-4 text-[#86868b]" />
          <input
            type="search"
            name="q"
            aria-label="搜索远程岗位"
            enterKeyHint="search"
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="搜索职位、技能或认证公司..."
            className="min-h-10 w-full rounded-full bg-transparent pl-10 pr-3 text-sm text-[#1d1d1f] placeholder:text-[#86868b] focus:outline-none"
          />
        </div>
        <button
          type="submit"
          className="apple-pressable min-h-10 shrink-0 rounded-full bg-[#1d1d1f] px-5 py-2 text-xs font-semibold text-white transition-colors hover:bg-[#333336]"
        >
          搜索
        </button>
      </form>

      <div className="mt-3.5 flex flex-wrap items-center justify-center gap-1.5 text-xs">
        {QUICK_KEYWORDS.map((kw) => (
          <button
            key={kw}
            type="button"
            onClick={() => {
              setQ(kw);
              submitQuery(kw);
            }}
            className="apple-pressable rounded-full bg-black/[0.045] px-3 py-1 text-[11px] font-medium text-[#424245] transition-colors hover:bg-black/[0.08] hover:text-[#1d1d1f]"
          >
            {kw}
          </button>
        ))}
      </div>
    </div>
  );
}
