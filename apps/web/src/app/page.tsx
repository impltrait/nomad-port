import Link from "next/link";
import { Suspense } from "react";
import {
  ArrowUpRight,
  BadgeCheck,
  Bell,
  ChevronDown,
  ShieldAlert,
  Sparkles,
} from "lucide-react";
import { HeroSearch } from "@/components/hero-search";
import { JobCard } from "@/components/job-card";
import { FilterBar } from "@/components/filter-bar";
import { fetchCompanies, fetchJobs, fetchJobsMeta } from "@/lib/api";
import { CATEGORY_LABELS } from "@/lib/labels";

export const revalidate = 30;

type SearchParams = Promise<Record<string, string | string[] | undefined>>;

function str(v: string | string[] | undefined): string | undefined {
  return Array.isArray(v) ? v[0] : v;
}

export default async function HomePage({
  searchParams,
}: {
  searchParams: SearchParams;
}) {
  const sp = await searchParams;
  const page = Number(str(sp.page) || "1") || 1;
  const category = str(sp.category);
  const query = str(sp.q);

  const [jobsRes, meta, companiesRes] = await Promise.all([
    fetchJobs({
      q: query,
      category,
      source_type: str(sp.source_type),
      work_mode: str(sp.work_mode),
      social_security_type: str(sp.social_security_type),
      english_level: str(sp.english_level),
      is_outsourcing: str(sp.is_outsourcing),
      tag: str(sp.tag),
      page: String(page),
      page_size: "20",
    }),
    fetchJobsMeta(),
    fetchCompanies({ verify_status: "approved" }),
  ]);

  const totalPages = Math.max(1, Math.ceil(jobsRes.total / jobsRes.page_size));
  const vettedCompanies = companiesRes.items.slice(0, 6);

  return (
    <div>
      {/* 1. Apple 极简美学 Hero */}
      <section className="apple-hero-bg border-b border-black/[0.06]">
        <div className="mx-auto max-w-4xl px-4 py-14 text-center sm:py-20">
          <p className="inline-flex items-center gap-1.5 rounded-full border border-black/[0.07] bg-white/90 px-3.5 py-1 text-xs font-medium text-[#424245] shadow-xs">
            <BadgeCheck className="h-3.5 w-3.5 text-emerald-600" />
            企业实名核验 · 岗前人工审帖 · 薪资透明
          </p>

          <h1 className="apple-display mx-auto mt-5 max-w-3xl font-bold text-[#1d1d1f]">
            找到真正属于你的
            <span className="bg-gradient-to-r from-emerald-600 to-teal-600 bg-clip-text text-transparent">
              远程工作
            </span>
          </h1>

          <p className="mx-auto mt-4 max-w-xl text-sm leading-relaxed text-[#6e6e73] sm:text-base">
            严选国内纯远程与出海异步高薪直招，透明标注五险一金与 EOR 合规。
          </p>

          <HeroSearch initialQuery={query || ""} />

          {vettedCompanies.length > 0 && (
            <div className="mt-10 flex flex-wrap items-center justify-center gap-x-6 gap-y-2">
              {vettedCompanies.map((c) => (
                <Link
                  key={c.id}
                  href={`/companies/${c.slug}`}
                  className="text-xs font-medium text-[#86868b] transition-colors hover:text-[#1d1d1f]"
                >
                  {c.name}
                </Link>
              ))}
            </div>
          )}
        </div>
      </section>

      {/* 2. 原生可滑动分类胶囊条（scroll-snap） */}
      <section className="border-b border-black/[0.06] bg-white/80">
        <div className="snap-scroller mx-auto max-w-6xl items-center gap-2 px-4 py-3.5">
          <Link
            href="/"
            className={`apple-pressable shrink-0 rounded-full px-4 py-1.5 text-xs font-medium transition-colors ${
              !category
                ? "bg-[#1d1d1f] text-white"
                : "bg-black/[0.04] text-[#424245] hover:bg-black/[0.08]"
            }`}
          >
            全部 ({jobsRes.total})
          </Link>
          {meta.categories.map((cat) => (
            <Link
              key={cat.key}
              href={`/remote/${cat.key}`}
              className={`apple-pressable shrink-0 rounded-full px-4 py-1.5 text-xs font-medium transition-colors ${
                category === cat.key
                  ? "bg-[#1d1d1f] text-white"
                  : "bg-black/[0.04] text-[#424245] hover:bg-black/[0.08]"
              }`}
            >
              {CATEGORY_LABELS[cat.key] || cat.key}
              <span className="ml-1 opacity-60">{cat.count}</span>
            </Link>
          ))}
        </div>
      </section>

      {/* 3. 极简呼吸感双栏主体 */}
      <div className="mx-auto max-w-6xl px-4 py-8">
        <div className="grid gap-8 lg:grid-cols-12">
          {/* 左栏：筛选与岗位卡片流 */}
          <div className="space-y-5 lg:col-span-8">
            <Suspense fallback={<div className="h-14 rounded-2xl bg-white" />}>
              <FilterBar basePath="/" topTags={meta.top_tags} />
            </Suspense>

            <div className="flex items-center justify-between px-1 text-xs text-[#6e6e73]">
              <span>{jobsRes.total} 个精选岗位</span>
              <span>精选置顶 · 最新发布</span>
            </div>

            <div className="space-y-3">
              {jobsRes.items.length > 0 ? (
                jobsRes.items.map((job) => <JobCard key={job.id} job={job} />)
              ) : (
                <div className="apple-card rounded-[24px] px-6 py-16 text-center">
                  <ShieldAlert className="mx-auto h-8 w-8 text-[#86868b]" />
                  <h2 className="mt-3 text-base font-semibold text-[#1d1d1f]">
                    暂未找到匹配的远程岗位
                  </h2>
                  <p className="mt-1 text-xs text-[#6e6e73]">
                    试试放宽筛选条件，或订阅新岗实时提醒。
                  </p>
                  <div className="mt-5 flex justify-center gap-2.5">
                    <Link
                      href="/"
                      className="apple-pressable rounded-full border border-black/[0.1] bg-white px-4 py-2 text-xs font-medium text-[#1d1d1f] hover:bg-black/[0.03]"
                    >
                      查看全部
                    </Link>
                    <Link
                      href="/account"
                      className="apple-pressable rounded-full bg-[#1d1d1f] px-4 py-2 text-xs font-medium text-white hover:bg-[#333336]"
                    >
                      开启订阅
                    </Link>
                  </div>
                </div>
              )}
            </div>

            {totalPages > 1 && (
              <div className="flex items-center justify-center gap-3 pt-4">
                {page > 1 && (
                  <Link
                    href={`/?page=${page - 1}`}
                    className="apple-pressable rounded-full border border-black/[0.1] bg-white px-4 py-1.5 text-xs font-medium text-[#1d1d1f]"
                  >
                    上一页
                  </Link>
                )}
                <span className="text-xs text-[#6e6e73]">
                  {page} / {totalPages}
                </span>
                {page < totalPages && (
                  <Link
                    href={`/?page=${page + 1}`}
                    className="apple-pressable rounded-full border border-black/[0.1] bg-white px-4 py-1.5 text-xs font-medium text-[#1d1d1f]"
                  >
                    下一页
                  </Link>
                )}
              </div>
            )}
          </div>

          {/* 右栏：极简 Apple 卡片侧边栏 */}
          <aside className="space-y-4 lg:col-span-4">
            <div className="sticky top-20 space-y-4">
              <div className="rounded-[24px] bg-[#1d1d1f] p-6 text-white shadow-[var(--shadow-apple-md)]">
                <div className="inline-flex items-center gap-1.5 text-xs font-medium text-emerald-400">
                  <Sparkles className="h-3.5 w-3.5" /> 智能匹配
                </div>
                <h2 className="mt-2 text-lg font-semibold tracking-tight">
                  AI 简历匹配打分
                </h2>
                <p className="mt-1.5 text-xs leading-6 text-white/70">
                  粘贴技能栈或经历，秒级评估岗位匹配度与技能缺口。
                </p>
                <Link
                  href="/match"
                  className="apple-pressable mt-5 inline-flex w-full items-center justify-center gap-1.5 rounded-full bg-white px-4 py-2.5 text-xs font-semibold text-[#1d1d1f] transition-colors hover:bg-white/90"
                >
                  开始测算 <ArrowUpRight className="h-3.5 w-3.5" />
                </Link>
              </div>

              <div className="apple-card rounded-[24px] p-6">
                <div className="flex items-center gap-2 text-sm font-semibold text-[#1d1d1f]">
                  <Bell className="h-4 w-4 text-emerald-600" />
                  新岗秒级推送
                </div>
                <p className="mt-1.5 text-xs leading-6 text-[#6e6e73]">
                  按技术栈定制提醒，严选远程岗上线即达邮件或企微。
                </p>
                <Link
                  href="/account"
                  className="apple-pressable mt-4 inline-flex w-full items-center justify-center rounded-full bg-black/[0.05] px-4 py-2 text-xs font-semibold text-[#1d1d1f] transition-colors hover:bg-black/[0.09]"
                >
                  配置推送规则
                </Link>
              </div>
            </div>
          </aside>
        </div>

        {/* 4. 极简原生 FAQ 折叠面板 */}
        <section className="apple-card mt-14 rounded-[24px] p-6 sm:p-8">
          <h2 className="text-base font-semibold text-[#1d1d1f]">常见问题</h2>
          <div className="mt-3 divide-y divide-black/[0.06]">
            {[
              {
                q: "如何确保岗位是真远程，而非先坐班再远程？",
                a: "所有入驻企业均须通过营业执照 KYB 人工核验，新发及修改核心字段的岗位均实行前置人工审帖，并结合敏感词拦截与求职者众包核验。",
              },
              {
                q: "国内纯远程与海外出海岗位的社保如何保障？",
                a: "国内直招岗位依法缴纳五险一金；海外出海远程岗位支持通过 EOR 合规代缴五险一金或外币结算，详情页均透明公示。",
              },
              {
                q: "遇到虚假薪资或收费陷阱怎么处理？",
                a: "请在岗位详情页点击「一键举报」，风控团队 30 分钟内核查；一经核实立即下架违规岗位、封禁企业并拉黑信用代码。",
              },
            ].map((item) => (
              <details key={item.q} className="group py-4">
                <summary className="flex cursor-pointer list-none items-center justify-between gap-4 text-sm font-medium text-[#1d1d1f] hover:text-emerald-700">
                  <span>{item.q}</span>
                  <ChevronDown className="h-4 w-4 shrink-0 text-[#86868b] transition-transform group-open:rotate-180" />
                </summary>
                <p className="mt-2.5 max-w-3xl text-xs leading-6 text-[#6e6e73]">{item.a}</p>
              </details>
            ))}
          </div>
        </section>
      </div>
    </div>
  );
}
