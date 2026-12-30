import Link from "next/link";
import {
  AlertTriangle,
  BadgeCheck,
  CheckCircle2,
  Globe,
  Pin,
  ShieldCheck,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import {
  ENGLISH_LEVEL_LABELS,
  SOCIAL_SECURITY_LABELS,
  WORK_MODE_LABELS,
} from "@/lib/labels";
import { cn, formatRelativeTime, formatSalary } from "@/lib/utils";
import type { JobListItem } from "@/types";

export function JobCard({ job }: { job: JobListItem }) {
  const initials = job.company_name.slice(0, 2).toUpperCase();
  const isVerified =
    job.company_verify_status === "approved" || job.company_verify_status === "verified";
  const hasRisk = job.risk_flag_count > 0;

  return (
    <Link
      href={`/jobs/${job.slug}`}
      className={cn(
        "job-card-perf group relative block rounded-2xl border bg-white p-4 transition-all hover:-translate-y-0.5 hover:border-emerald-300 hover:shadow-md hover:shadow-slate-900/5",
        job.is_featured
          ? "border-amber-300/90 border-l-4 border-l-amber-400 bg-gradient-to-r from-amber-50/55 via-white to-white"
          : "border-slate-200/90"
      )}
    >
      <div className="flex items-start gap-3.5">
        {/* 企业图标 */}
        <div
          className={cn(
            "flex h-12 w-12 shrink-0 items-center justify-center rounded-xl border text-sm font-bold tracking-tight shadow-xs",
            job.company_is_overseas
              ? "border-sky-200 bg-sky-50 text-sky-700"
              : "border-emerald-200 bg-emerald-50 text-emerald-700"
          )}
        >
          {initials}
        </div>

        {/* 主体内容 */}
        <div className="min-w-0 flex-1">
          <div className="flex flex-col gap-1.5 sm:flex-row sm:items-start sm:justify-between sm:gap-4">
            <div className="min-w-0">
              <div className="flex flex-wrap items-center gap-1.5">
                {job.is_featured && (
                  <Badge variant="amber" className="gap-1 font-semibold">
                    <Pin className="h-3 w-3" /> 精选置顶
                  </Badge>
                )}
                <h3 className="truncate text-[15px] font-bold text-slate-900 transition-colors group-hover:text-emerald-700">
                  {job.title}
                </h3>
              </div>

              <div className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-slate-600">
                <span className="font-semibold text-slate-800">{job.company_name}</span>
                {isVerified && (
                  <span className="inline-flex items-center gap-0.5 rounded-full bg-emerald-50 px-2 py-0.5 text-[11px] font-medium text-emerald-700">
                    <BadgeCheck className="h-3 w-3" />
                    官方认证
                  </span>
                )}
                {job.company_is_overseas && (
                  <span className="inline-flex items-center gap-0.5 text-sky-700">
                    <Globe className="h-3 w-3" />
                    出海主体
                  </span>
                )}
                <span className="text-slate-300">·</span>
                <span className="inline-flex items-center gap-0.5 text-slate-500">
                  <ShieldCheck className="h-3 w-3 text-emerald-600" />
                  信任分 {job.company_trust_score}
                </span>
                <span className="text-slate-300">·</span>
                <span className="text-slate-400">{formatRelativeTime(job.published_at)}</span>
              </div>
            </div>

            {/* 突出薪资胶囊（Remotive 风格右侧视觉锚点） */}
            <div className="shrink-0 sm:text-right">
              <div className="inline-flex items-center rounded-xl border border-emerald-200 bg-emerald-50 px-3 py-1 text-sm font-bold tabular-nums text-emerald-800">
                {formatSalary(
                  job.salary_min,
                  job.salary_max,
                  job.salary_currency,
                  job.salary_period
                )}
              </div>
            </div>
          </div>

          {/* 透明属性与标签行 */}
          <div className="mt-3 flex flex-wrap items-center gap-1.5">
            <Badge variant={job.work_mode === "overseas_async" ? "info" : "success"}>
              {WORK_MODE_LABELS[job.work_mode] || job.work_mode}
            </Badge>
            <Badge variant="outline">
              {SOCIAL_SECURITY_LABELS[job.social_security_type] || job.social_security_type}
            </Badge>
            <Badge variant="outline">
              英语: {ENGLISH_LEVEL_LABELS[job.english_level] || job.english_level}
            </Badge>
            <Badge variant={job.is_outsourcing ? "amber" : "secondary"}>
              {job.is_outsourcing ? "含外包" : "直招零外包"}
            </Badge>

            {job.verified_real_count > 0 && (
              <Badge variant="success" className="gap-1">
                <CheckCircle2 className="h-3 w-3" />
                {job.verified_real_count} 人证实真远程
              </Badge>
            )}
            {hasRisk && (
              <Badge variant="danger" className="gap-1">
                <AlertTriangle className="h-3 w-3" />
                {job.risk_flag_count} 条踩雷警示
              </Badge>
            )}

            <div className="ml-auto hidden flex-wrap gap-1 sm:flex">
              {job.tags.slice(0, 3).map((tag) => (
                <span
                  key={tag}
                  className="rounded-md bg-slate-100 px-2 py-0.5 text-[11px] font-medium text-slate-600"
                >
                  {tag}
                </span>
              ))}
            </div>
          </div>
        </div>
      </div>
    </Link>
  );
}
