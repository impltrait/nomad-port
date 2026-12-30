import Link from "next/link";
import { notFound } from "next/navigation";
import type { Metadata } from "next";
import {
  ArrowLeft,
  BadgeCheck,
  Building2,
  ExternalLink,
  Globe,
  Mail,
  MessageCircle,
  ShieldCheck,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { MarkdownView } from "@/components/markdown-view";
import { FeedbackPanel } from "@/components/feedback-panel";
import { JobActions } from "@/components/job-actions";
import { fetchJobBySlug } from "@/lib/api";
import {
  CATEGORY_LABELS,
  ENGLISH_LEVEL_LABELS,
  SOCIAL_SECURITY_LABELS,
  WORK_MODE_LABELS,
} from "@/lib/labels";
import { formatRelativeTime, formatSalary } from "@/lib/utils";

export const revalidate = 60;

export async function generateMetadata({
  params,
}: {
  params: Promise<{ slug: string }>;
}): Promise<Metadata> {
  const { slug } = await params;
  const data = await fetchJobBySlug(slug);
  if (!data) return { title: "岗位不存在" };
  const j = data.job;
  const sal = formatSalary(j.salary_min, j.salary_max, j.salary_currency, j.salary_period);
  return {
    title: `${j.title} · ${sal} - ${j.company_name}`,
    description: j.summary || `${j.company_name} 正在招聘 ${j.title}（${sal}）`,
  };
}

export default async function JobDetailPage({
  params,
}: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = await params;
  const data = await fetchJobBySlug(slug);
  if (!data) notFound();

  const { job, feedback_summary, feedbacks } = data;
  const salaryText = formatSalary(
    job.salary_min,
    job.salary_max,
    job.salary_currency,
    job.salary_period
  );

  // Google JobPosting 结构化数据（SEO 利器）
  const jsonLd = {
    "@context": "https://schema.org",
    "@type": "JobPosting",
    title: job.title,
    description: job.summary || job.description_md.slice(0, 300),
    datePosted: job.published_at || job.created_at,
    validThrough: job.expires_at || undefined,
    employmentType: job.work_mode === "contract_project" ? "CONTRACTOR" : "FULL_TIME",
    jobLocationType: "TELECOMMUTE",
    applicantLocationRequirements: { "@type": "Country", name: "CN" },
    hiringOrganization: {
      "@type": "Organization",
      name: job.company_name,
      sameAs: job.company_website_url || undefined,
    },
    baseSalary: {
      "@type": "MonetaryAmount",
      currency: job.salary_currency,
      value: {
        "@type": "QuantitativeValue",
        minValue: job.salary_min,
        maxValue: job.salary_max,
        unitText: job.salary_period.toUpperCase(),
      },
    },
  };

  const applyHref =
    job.apply_type === "email"
      ? `mailto:${job.apply_target}?subject=${encodeURIComponent(`[远程集] 应聘 ${job.title}`)}`
      : job.apply_type === "external_url"
        ? job.apply_target
        : undefined;

  const extra = (job.extra || {}) as Record<string, unknown>;

  return (
    <div className="mx-auto max-w-6xl px-4 py-6">
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: JSON.stringify(jsonLd) }}
      />

      <Link
        href="/"
        className="inline-flex items-center gap-1.5 text-xs font-medium text-slate-500 hover:text-slate-900"
      >
        <ArrowLeft className="h-3.5 w-3.5" /> 返回远程岗位列表
      </Link>

      <div className="mt-4 grid gap-6 lg:grid-cols-3">
        {/* 左栏：正文与众包反馈 */}
        <div className="space-y-5 lg:col-span-2">
          <article className="rounded-xl border border-slate-200 bg-white p-6">
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant={job.work_mode === "overseas_async" ? "info" : "success"}>
                {WORK_MODE_LABELS[job.work_mode] || job.work_mode}
              </Badge>
              <Badge variant="outline">{CATEGORY_LABELS[job.category] || job.category}</Badge>
              {job.source_type === "aggregated" && <Badge variant="info">全网聚合</Badge>}
              <span className="text-xs text-slate-400">
                发布于 {formatRelativeTime(job.published_at)}
              </span>
            </div>

            <h1 className="mt-3 text-xl font-bold tracking-tight text-slate-900 sm:text-2xl">
              {job.title}
            </h1>

            <div className="mt-3 flex flex-wrap items-center gap-3">
              <span className="inline-flex items-center rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-1 text-base font-bold text-emerald-800">
                {salaryText}
              </span>
              <span className="text-sm text-slate-600">{job.location_hint}</span>
            </div>

            {/* 透明合规核验条 */}
            <div className="mt-5 grid grid-cols-2 gap-3 rounded-xl border border-slate-100 bg-slate-50 p-3.5 text-xs sm:grid-cols-4">
              <div>
                <div className="text-slate-400">社保 / 合规</div>
                <div className="mt-1 font-semibold text-slate-800">
                  {SOCIAL_SECURITY_LABELS[job.social_security_type] || job.social_security_type}
                </div>
              </div>
              <div>
                <div className="text-slate-400">英语要求</div>
                <div className="mt-1 font-semibold text-slate-800">
                  {ENGLISH_LEVEL_LABELS[job.english_level] || job.english_level}
                </div>
              </div>
              <div>
                <div className="text-slate-400">是否外包</div>
                <div className="mt-1 font-semibold text-slate-800">
                  {job.is_outsourcing ? "含外包/驻场" : "直招零外包"}
                </div>
              </div>
              <div>
                <div className="text-slate-400">经验要求</div>
                <div className="mt-1 font-semibold text-slate-800">
                  {job.experience_hint || "不限"}
                </div>
              </div>
            </div>

            {typeof extra.timezone_overlap === "string" && (
              <div className="mt-3 flex flex-wrap gap-3 text-xs text-slate-600">
                <span>重叠工作时区：{extra.timezone_overlap}</span>
                {extra.async_ratio !== undefined && (
                  <span>异步协作比例：{String(extra.async_ratio)}%</span>
                )}
              </div>
            )}

            <div className="mt-5 flex flex-wrap gap-1.5">
              {job.tags.map((t) => (
                <Link
                  key={t}
                  href={`/?tag=${encodeURIComponent(t)}`}
                  className="rounded-md bg-slate-100 px-2.5 py-1 text-xs font-medium text-slate-700 hover:bg-emerald-50 hover:text-emerald-700"
                >
                  #{t}
                </Link>
              ))}
            </div>

            <div className="mt-6 border-t border-slate-100 pt-5">
              <MarkdownView content={job.description_md} />
            </div>
          </article>

          <FeedbackPanel
            jobId={job.id}
            initialSummary={feedback_summary}
            initialItems={feedbacks}
          />
        </div>

        {/* 右栏：直投卡片与企业信任档案 */}
        <aside className="space-y-4">
          <div className="sticky top-20 space-y-4">
            <div className="rounded-xl border border-emerald-200 bg-white p-5 shadow-sm">
              <h2 className="text-sm font-semibold text-slate-900">直投此岗位</h2>
              <p className="mt-1 text-xs text-slate-500">
                不经过猎头中转，直接联系招聘团队。投递时可备注来自「远程集」。
              </p>

              {applyHref ? (
                <a
                  href={applyHref}
                  target={job.apply_type === "external_url" ? "_blank" : undefined}
                  rel="noreferrer"
                  className="mt-4 flex h-10 w-full items-center justify-center gap-2 rounded-lg bg-emerald-600 text-sm font-medium text-white shadow-sm transition-colors hover:bg-emerald-700"
                >
                  {job.apply_type === "email" ? (
                    <>
                      <Mail className="h-4 w-4" /> 发送邮件直投
                    </>
                  ) : (
                    <>
                      <ExternalLink className="h-4 w-4" /> 前往官网投递
                    </>
                  )}
                </a>
              ) : (
                <div className="mt-4 flex items-center gap-2 rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-2.5 text-sm font-medium text-emerald-800">
                  <MessageCircle className="h-4 w-4 shrink-0" />
                  <span>微信号：{job.apply_target}</span>
                </div>
              )}

              <p className="mt-2 break-all text-center text-[11px] text-slate-400">
                {job.apply_target}
              </p>

              <div className="mt-4 border-t border-slate-100 pt-3.5">
                <JobActions jobId={job.id} jobTitle={job.title} />
              </div>
            </div>

            <div className="rounded-xl border border-slate-200 bg-white p-5">
              <div className="flex items-start gap-3">
                <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg border border-slate-200 bg-slate-50 font-bold text-slate-700">
                  <Building2 className="h-5 w-5 text-emerald-600" />
                </div>
                <div className="min-w-0">
                  <Link
                    href={`/companies/${job.company_slug}`}
                    className="font-semibold text-slate-900 hover:text-emerald-700"
                  >
                    {job.company_name}
                  </Link>
                  {job.company_legal_name && (
                    <p className="truncate text-[11px] text-slate-400">
                      {job.company_legal_name}
                    </p>
                  )}
                </div>
              </div>

              <div className="mt-4 space-y-2 text-xs text-slate-600">
                <div className="flex items-center justify-between">
                  <span className="text-slate-400">信任评分</span>
                  <span className="inline-flex items-center gap-1 font-semibold text-emerald-700">
                    <ShieldCheck className="h-3.5 w-3.5" />
                    {job.company_trust_score} / 100
                  </span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="text-slate-400">工商校验</span>
                  <span className="inline-flex items-center gap-1 font-medium text-slate-800">
                    {job.company_verify_status === "approved" || job.company_verify_status === "verified" ? (
                      <>
                        <BadgeCheck className="h-3.5 w-3.5 text-emerald-600" /> 官方认证企业
                      </>
                    ) : (
                      "认证审核中"
                    )}
                  </span>
                </div>
                {job.company_industry && (
                  <div className="flex items-center justify-between">
                    <span className="text-slate-400">行业方向</span>
                    <span className="text-slate-800">{job.company_industry}</span>
                  </div>
                )}
                {job.company_size && (
                  <div className="flex items-center justify-between">
                    <span className="text-slate-400">团队规模</span>
                    <span className="text-slate-800">{job.company_size}</span>
                  </div>
                )}
                {job.company_headquarters && (
                  <div className="flex items-center justify-between">
                    <span className="text-slate-400">主体所在</span>
                    <span className="text-slate-800">{job.company_headquarters}</span>
                  </div>
                )}
              </div>

              <div className="mt-4 flex gap-2 border-t border-slate-100 pt-3">
                <Link
                  href={`/companies/${job.company_slug}`}
                  className="flex-1 rounded-lg border border-slate-200 py-1.5 text-center text-xs font-medium text-slate-700 hover:bg-slate-50"
                >
                  查看信任档案
                </Link>
                {job.company_website_url && (
                  <a
                    href={job.company_website_url}
                    target="_blank"
                    rel="noreferrer"
                    className="inline-flex items-center justify-center rounded-lg border border-slate-200 px-3 py-1.5 text-xs text-slate-600 hover:bg-slate-50"
                  >
                    <Globe className="h-3.5 w-3.5" />
                  </a>
                )}
              </div>
            </div>
          </div>
        </aside>
      </div>
    </div>
  );
}
