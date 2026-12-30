import Link from "next/link";
import { BadgeCheck, Building2, Globe, ShieldCheck } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { fetchCompanies } from "@/lib/api";
import { VERIFY_STATUS_LABELS } from "@/lib/labels";

export const revalidate = 60;

export default async function CompaniesPage() {
  const { items } = await fetchCompanies();

  return (
    <div className="mx-auto max-w-6xl px-4 py-6">
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-900">严选远程企业信任榜</h1>
        <p className="mt-1 text-sm text-slate-500">
          基于企业工商信息校验、外包属性识别与众包真实面试反馈动态计算信任评分（0–100）。
        </p>
      </div>

      <div className="grid gap-4 md:grid-cols-2">
        {items.map((c) => (
          <Link
            key={c.id}
            href={`/companies/${c.slug}`}
            className="rounded-xl border border-slate-200 bg-white p-5 transition-all hover:border-emerald-300 hover:shadow-sm"
          >
            <div className="flex items-start justify-between gap-3">
              <div className="flex items-start gap-3">
                <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg border border-emerald-200 bg-emerald-50 text-emerald-700">
                  <Building2 className="h-5 w-5" />
                </div>
                <div>
                  <h2 className="font-semibold text-slate-900">{c.name}</h2>
                  <p className="text-xs text-slate-500">{c.industry || "远程团队"}</p>
                </div>
              </div>
              <Badge variant="success" className="gap-1">
                <ShieldCheck className="h-3 w-3" /> {c.trust_score} 分
              </Badge>
            </div>

            <p className="mt-3 line-clamp-2 text-xs leading-5 text-slate-600">
              {c.description}
            </p>

            <div className="mt-4 flex flex-wrap items-center gap-2 text-xs text-slate-500">
              {c.verify_status === "approved" || c.verify_status === "verified" ? (
                <span className="inline-flex items-center gap-1 text-emerald-700">
                  <BadgeCheck className="h-3.5 w-3.5" /> {VERIFY_STATUS_LABELS[c.verify_status]}
                </span>
              ) : (
                <Badge variant="outline">{VERIFY_STATUS_LABELS[c.verify_status] || c.verify_status}</Badge>
              )}
              {c.is_overseas_entity && (
                <span className="inline-flex items-center gap-1 text-sky-700">
                  <Globe className="h-3 w-3" /> 出海主体
                </span>
              )}
              <span>·</span>
              <span>{c.headquarters}</span>
              <span className="ml-auto font-medium text-emerald-700">
                在招 {c.open_jobs_count ?? 0} 个岗位 →
              </span>
            </div>
          </Link>
        ))}
      </div>
    </div>
  );
}
