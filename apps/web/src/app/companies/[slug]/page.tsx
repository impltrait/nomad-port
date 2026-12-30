import { notFound } from "next/navigation";
import { BadgeCheck, Globe, ShieldCheck } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { JobCard } from "@/components/job-card";
import { fetchCompanyBySlug } from "@/lib/api";
import { VERIFY_STATUS_LABELS } from "@/lib/labels";

export const revalidate = 60;

export default async function CompanyDetailPage({
  params,
}: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = await params;
  const data = await fetchCompanyBySlug(slug);
  if (!data) notFound();

  const { company, jobs } = data;
  const extra = (company.profile_extra || {}) as Record<string, unknown>;
  const benefits = Array.isArray(extra.benefits) ? (extra.benefits as string[]) : [];

  return (
    <div className="mx-auto max-w-6xl px-4 py-6">
      <div className="rounded-xl border border-slate-200 bg-white p-6">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
          <div>
            <div className="flex flex-wrap items-center gap-2">
              <h1 className="text-2xl font-bold text-slate-900">{company.name}</h1>
              <Badge variant={company.verify_status === "approved" || company.verify_status === "verified" ? "success" : "outline"} className="gap-1">
                {(company.verify_status === "approved" || company.verify_status === "verified") && <BadgeCheck className="h-3.5 w-3.5" />}
                {VERIFY_STATUS_LABELS[company.verify_status] || company.verify_status}
              </Badge>
              {company.is_overseas_entity && (
                <Badge variant="info" className="gap-1">
                  <Globe className="h-3 w-3" /> 海外主体
                </Badge>
              )}
              {company.is_outsourcing_agency && (
                <Badge variant="amber">外包/劳务派遣</Badge>
              )}
            </div>
            {company.legal_name && (
              <p className="mt-1 text-xs text-slate-400">
                主体全称：{company.legal_name}
                {company.uscc ? ` · 统一社会信用代码：${company.uscc}` : ""}
              </p>
            )}
          </div>
          <div className="inline-flex items-center gap-1.5 rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-2 text-sm font-bold text-emerald-800">
            <ShieldCheck className="h-4.5 w-4.5" />
            信任评分 {company.trust_score} / 100
          </div>
        </div>

        <p className="mt-4 text-sm leading-6 text-slate-600">{company.description}</p>

        <div className="mt-4 flex flex-wrap gap-2 text-xs text-slate-500">
          <span>{company.industry}</span>
          <span>·</span>
          <span>{company.company_size}</span>
          <span>·</span>
          <span>{company.headquarters}</span>
          {typeof extra.remote_culture === "string" && (
            <>
              <span>·</span>
              <span className="text-emerald-700">{extra.remote_culture}</span>
            </>
          )}
        </div>

        {benefits.length > 0 && (
          <div className="mt-4 flex flex-wrap gap-1.5">
            {benefits.map((b) => (
              <Badge key={b} variant="secondary">
                {b}
              </Badge>
            ))}
          </div>
        )}
      </div>

      <h2 className="mt-6 mb-3 text-base font-semibold text-slate-900">
        在招远程岗位（{jobs.length}）
      </h2>
      <div className="space-y-2.5">
        {jobs.length > 0 ? (
          jobs.map((job) => <JobCard key={job.id} job={job} />)
        ) : (
          <div className="rounded-xl border border-dashed border-slate-300 bg-white py-10 text-center text-sm text-slate-500">
            该企业当前暂无在招远程岗位
          </div>
        )}
      </div>
    </div>
  );
}
