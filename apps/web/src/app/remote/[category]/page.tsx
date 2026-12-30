import Link from "next/link";
import { Suspense } from "react";
import type { Metadata } from "next";
import { JobCard } from "@/components/job-card";
import { FilterBar } from "@/components/filter-bar";
import { fetchJobs, fetchJobsMeta } from "@/lib/api";
import { CATEGORY_LABELS } from "@/lib/labels";

export const revalidate = 60;

export async function generateMetadata({
  params,
}: {
  params: Promise<{ category: string }>;
}): Promise<Metadata> {
  const { category } = await params;
  const label = CATEGORY_LABELS[category] || category;
  return {
    title: `${label}远程工作招聘`,
    description: `精选最新${label}远程工作岗位，涵盖国内纯远程、混合办公与海外出海异步机会。`,
  };
}

export default async function CategoryPage({
  params,
  searchParams,
}: {
  params: Promise<{ category: string }>;
  searchParams: Promise<Record<string, string | string[] | undefined>>;
}) {
  const { category } = await params;
  const sp = await searchParams;
  const str = (v: string | string[] | undefined) => (Array.isArray(v) ? v[0] : v);
  const label = CATEGORY_LABELS[category] || category;

  const [jobsRes, meta] = await Promise.all([
    fetchJobs({
      category,
      q: str(sp.q),
      work_mode: str(sp.work_mode),
      social_security_type: str(sp.social_security_type),
      english_level: str(sp.english_level),
      is_outsourcing: str(sp.is_outsourcing),
      tag: str(sp.tag),
    }),
    fetchJobsMeta(),
  ]);

  return (
    <div className="mx-auto max-w-6xl px-4 py-6">
      <div className="mb-4 flex flex-wrap items-end justify-between gap-2">
        <div>
          <p className="text-xs font-medium text-emerald-700">分类聚合</p>
          <h1 className="text-2xl font-bold text-slate-900">{label} · 远程工作</h1>
        </div>
        <Link href="/" className="text-xs font-medium text-slate-500 hover:text-slate-900">
          查看全部分类 →
        </Link>
      </div>

      <Suspense fallback={<div className="h-20 rounded-xl border bg-white" />}>
        <FilterBar basePath={`/remote/${category}`} topTags={meta.top_tags} />
      </Suspense>

      <div className="mt-4 space-y-2.5">
        {jobsRes.items.length > 0 ? (
          jobsRes.items.map((job) => <JobCard key={job.id} job={job} />)
        ) : (
          <div className="rounded-xl border border-dashed border-slate-300 bg-white py-12 text-center text-sm text-slate-500">
            该分类暂无符合条件的岗位
          </div>
        )}
      </div>
    </div>
  );
}
