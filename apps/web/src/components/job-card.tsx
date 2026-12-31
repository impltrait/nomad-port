import Link from "next/link";
import { AlertTriangle, BadgeCheck, Pin } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { SOCIAL_SECURITY_LABELS, WORK_MODE_LABELS } from "@/lib/labels";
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
        "apple-card apple-card-interactive job-card-perf group block rounded-[20px] p-5",
        job.is_featured && "ring-1 ring-amber-400/50 bg-gradient-to-r from-amber-50/40 via-white to-white"
      )}
    >
      <div className="flex items-start gap-4">
        {/* Apple App Icon 风格圆角方标 */}
        <div
          className={cn(
            "flex h-12 w-12 shrink-0 items-center justify-center rounded-[14px] text-xs font-bold tracking-tight",
            job.company_is_overseas
              ? "bg-sky-500/10 text-sky-700"
              : "bg-emerald-500/10 text-emerald-700"
          )}
        >
          {initials}
        </div>

        {/* 主体内容（极简高可读两行结构） */}
        <div className="min-w-0 flex-1">
          <div className="flex flex-col gap-1.5 sm:flex-row sm:items-start sm:justify-between sm:gap-4">
            <div className="min-w-0">
              <div className="flex flex-wrap items-center gap-2">
                {job.is_featured && (
                  <Badge variant="amber" className="gap-1">
                    <Pin className="h-3 w-3" /> 精选
                  </Badge>
                )}
                <h3 className="truncate text-[16px] font-semibold tracking-tight text-[#1d1d1f] transition-colors group-hover:text-emerald-700">
                  {job.title}
                </h3>
              </div>

              <div className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-[#6e6e73]">
                <span className="font-medium text-[#1d1d1f]">{job.company_name}</span>
                {isVerified && (
                  <span className="inline-flex items-center gap-0.5 text-emerald-700">
                    <BadgeCheck className="h-3.5 w-3.5" />
                    认证
                  </span>
                )}
                <span aria-hidden="true">·</span>
                <span>{job.location_hint}</span>
                <span aria-hidden="true">·</span>
                <span>{formatRelativeTime(job.published_at)}</span>
              </div>
            </div>

            {/* 右侧清晰薪资锚点 */}
            <div className="shrink-0 sm:text-right">
              <span className="inline-block text-[15px] font-semibold tabular-nums text-[#1d1d1f]">
                {formatSalary(
                  job.salary_min,
                  job.salary_max,
                  job.salary_currency,
                  job.salary_period
                )}
              </span>
            </div>
          </div>

          {/* 精简透明属性（零视觉过载） */}
          <div className="mt-3 flex flex-wrap items-center gap-1.5">
            <Badge variant={job.work_mode === "overseas_async" ? "info" : "success"}>
              {WORK_MODE_LABELS[job.work_mode] || job.work_mode}
            </Badge>
            <Badge variant="secondary">
              {SOCIAL_SECURITY_LABELS[job.social_security_type] || job.social_security_type}
            </Badge>
            {!job.is_outsourcing && <Badge variant="outline">直招</Badge>}
            {hasRisk && (
              <Badge variant="danger" className="gap-1">
                <AlertTriangle className="h-3 w-3" />
                风控提示
              </Badge>
            )}

            <div className="ml-auto hidden flex-wrap gap-1.5 sm:flex">
              {job.tags.slice(0, 2).map((tag) => (
                <span
                  key={tag}
                  className="text-[11px] font-medium text-[#86868b]"
                >
                  #{tag}
                </span>
              ))}
            </div>
          </div>
        </div>
      </div>
    </Link>
  );
}
