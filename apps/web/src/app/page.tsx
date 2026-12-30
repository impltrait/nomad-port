import Link from "next/link";
import { Suspense } from "react";
import {
  ArrowRight,
  BadgeCheck,
  Bell,
  CheckCircle2,
  ChevronDown,
  ShieldAlert,
  ShieldCheck,
  Sparkles,
  Target,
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
      {/* 1. Remotive 风格居中高转化 Hero */}
      <section className="border-b border-slate-200/80 bg-gradient-to-b from-white via-emerald-50/35 to-slate-50/70">
        <div className="mx-auto max-w-5xl px-4 py-10 text-center sm:py-14">
          <div className="inline-flex items-center gap-1.5 rounded-full border border-emerald-200 bg-white px-3 py-1 text-xs font-semibold text-emerald-700 shadow-xs">
            <ShieldCheck className="h-3.5 w-3.5" />
            100% 营业执照核验 · 岗前人工审帖 · 拒绝假远程与招转培
          </div>

          <h1 className="mx-auto mt-4 max-w-3xl text-3xl font-extrabold tracking-tight text-slate-900 sm:text-5xl sm:leading-[1.15]">
            发现严选的
            <span className="bg-gradient-to-r from-emerald-600 to-teal-600 bg-clip-text text-transparent">
              中国远程工作
            </span>
            机会
          </h1>

          <p className="mx-auto mt-3.5 max-w-2xl text-sm leading-6 text-slate-600 sm:text-base">
            汇聚国内纯远程、混合办公与出海异步高薪直招岗位。透明标注薪资区间、五险一金 / EOR 合规、英语等级与外包属性。
          </p>

          {/* 核心大搜索框 */}
          <HeroSearch initialQuery={query || ""} />

          {/* Remotive 风格：已认证企业信任条 */}
          {vettedCompanies.length > 0 && (
            <div className="mt-8 border-t border-slate-200/70 pt-6">
              <p className="text-[11px] font-medium uppercase tracking-wider text-slate-400">
                已通过官方工商核验的远程优先团队
              </p>
              <div className="mt-3 flex flex-wrap items-center justify-center gap-x-6 gap-y-2">
                {vettedCompanies.map((c) => (
                  <Link
                    key={c.id}
                    href={`/companies/${c.slug}`}
                    className="inline-flex items-center gap-1 text-xs font-semibold text-slate-500 transition-colors hover:text-emerald-700"
                  >
                    <BadgeCheck className="h-3.5 w-3.5 text-emerald-500" />
                    {c.name}
                  </Link>
                ))}
              </div>
            </div>
          )}
        </div>
      </section>

      {/* 2. Remotive 风格横向分类胶囊条 */}
      <section className="border-b border-slate-200/70 bg-white">
        <div className="mx-auto flex max-w-6xl items-center gap-2 overflow-x-auto px-4 py-3">
          <Link
            href="/"
            className={`shrink-0 rounded-full border px-3.5 py-1.5 text-xs font-semibold transition-colors ${
              !category
                ? "border-slate-900 bg-slate-900 text-white"
                : "border-slate-200 bg-white text-slate-600 hover:border-emerald-300 hover:text-emerald-700"
            }`}
          >
            全部岗位 ({jobsRes.total})
          </Link>
          {meta.categories.map((cat) => (
            <Link
              key={cat.key}
              href={`/remote/${cat.key}`}
              className={`shrink-0 rounded-full border px-3.5 py-1.5 text-xs font-medium transition-colors ${
                category === cat.key
                  ? "border-emerald-600 bg-emerald-600 text-white"
                  : "border-slate-200 bg-white text-slate-600 hover:border-emerald-300 hover:text-emerald-700"
              }`}
            >
              {CATEGORY_LABELS[cat.key] || cat.key}
              <span className="ml-1 opacity-60">{cat.count}</span>
            </Link>
          ))}
        </div>
      </section>

      {/* 3. Remotive 经典双栏主体：左栏高密度岗位流 + 右栏粘性转化与风控侧边栏 */}
      <div className="mx-auto max-w-6xl px-4 py-6">
        <div className="grid gap-6 lg:grid-cols-12">
          {/* 左栏：筛选 + 岗位列表 */}
          <div className="space-y-4 lg:col-span-8">
            <Suspense fallback={<div className="h-20 rounded-2xl border bg-white" />}>
              <FilterBar basePath="/" topTags={meta.top_tags} />
            </Suspense>

            <div className="flex items-center justify-between px-1 text-xs text-slate-500">
              <span>
                共找到 <strong className="text-slate-900">{jobsRes.total}</strong> 个严选在线岗位
              </span>
              <span>按置顶优先 · 最新发布排序</span>
            </div>

            <div className="space-y-3">
              {jobsRes.items.length > 0 ? (
                jobsRes.items.map((job) => <JobCard key={job.id} job={job} />)
              ) : (
                <div className="rounded-2xl border border-dashed border-slate-300 bg-white px-6 py-16 text-center">
                  <ShieldAlert className="mx-auto h-9 w-9 text-slate-300" />
                  <h3 className="mt-3 text-sm font-bold text-slate-900">
                    暂未找到符合筛选条件的远程岗位
                  </h3>
                  <p className="mt-1 text-xs text-slate-500">
                    可尝试放宽关键词或筛选维度，或开启新岗实时订阅，有匹配机会时第一时间通知您。
                  </p>
                  <div className="mt-5 flex justify-center gap-2">
                    <Link
                      href="/"
                      className="rounded-lg border border-slate-200 bg-white px-4 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50"
                    >
                      重置筛选
                    </Link>
                    <Link
                      href="/account"
                      className="rounded-lg bg-emerald-600 px-4 py-2 text-xs font-semibold text-white hover:bg-emerald-700"
                    >
                      开启新岗订阅
                    </Link>
                  </div>
                </div>
              )}
            </div>

            {totalPages > 1 && (
              <div className="flex items-center justify-center gap-2 pt-4">
                {page > 1 && (
                  <Link
                    href={`/?page=${page - 1}`}
                    className="rounded-lg border border-slate-200 bg-white px-3.5 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
                  >
                    上一页
                  </Link>
                )}
                <span className="text-xs text-slate-500">
                  第 {page} / {totalPages} 页
                </span>
                {page < totalPages && (
                  <Link
                    href={`/?page=${page + 1}`}
                    className="rounded-lg border border-slate-200 bg-white px-3.5 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
                  >
                    下一页
                  </Link>
                )}
              </div>
            )}
          </div>

          {/* 右栏：Remotive 风格粘性转化侧边栏 */}
          <aside className="space-y-4 lg:col-span-4">
            <div className="sticky top-20 space-y-4">
              {/* 卡片 1：Remotive Accelerator 风格 AI 简历匹配 */}
              <div className="rounded-2xl bg-slate-900 p-5 text-white shadow-md">
                <div className="inline-flex items-center gap-1.5 rounded-full bg-emerald-500/20 px-2.5 py-0.5 text-[11px] font-semibold text-emerald-300">
                  <Sparkles className="h-3 w-3" /> 求职加速器
                </div>
                <h2 className="mt-2.5 text-base font-bold">AI 简历匹配与技能诊断</h2>
                <p className="mt-1.5 text-xs leading-5 text-slate-300">
                  粘贴技能或经历，秒级测算与全库远程岗位的匹配度、技能缺口及英语/时区适配度。
                </p>
                <Link
                  href="/match"
                  className="mt-4 inline-flex w-full items-center justify-center gap-1.5 rounded-xl bg-emerald-500 px-4 py-2.5 text-xs font-bold text-slate-950 transition-colors hover:bg-emerald-400"
                >
                  <Target className="h-4 w-4" />
                  立即测算岗位匹配度
                </Link>
              </div>

              {/* 卡片 2：Remotive Job Alerts 风格实时订阅 */}
              <div className="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
                <div className="flex items-center gap-2 text-sm font-bold text-slate-900">
                  <Bell className="h-4 w-4 text-emerald-600" />
                  新岗秒级推送订阅
                </div>
                <p className="mt-1.5 text-xs leading-5 text-slate-500">
                  设置你关注的技术栈与期望方向，新严选远程岗通过人工审核后第一时间推送至邮件或企微。
                </p>
                <Link
                  href="/account"
                  className="mt-3.5 inline-flex w-full items-center justify-center gap-1 rounded-xl border border-slate-200 bg-slate-50 px-4 py-2 text-xs font-semibold text-slate-800 transition-colors hover:border-emerald-300 hover:bg-emerald-50 hover:text-emerald-800"
                >
                  配置推送规则 <ArrowRight className="h-3.5 w-3.5" />
                </Link>
              </div>

              {/* 卡片 3：平台三道防骗保障 */}
              <div className="rounded-2xl border border-emerald-200/80 bg-emerald-50/50 p-5">
                <h2 className="text-xs font-bold uppercase tracking-wider text-emerald-900">
                  为什么选择远程集？
                </h2>
                <ul className="mt-3 space-y-2.5 text-xs text-slate-700">
                  <li className="flex items-start gap-2">
                    <CheckCircle2 className="mt-0.5 h-3.5 w-3.5 shrink-0 text-emerald-600" />
                    <span>
                      <strong>企业实名准入</strong>：营业执照与统一社会信用代码人工核验，拒绝空壳公司。
                    </span>
                  </li>
                  <li className="flex items-start gap-2">
                    <CheckCircle2 className="mt-0.5 h-3.5 w-3.5 shrink-0 text-emerald-600" />
                    <span>
                      <strong>透明薪酬与社保</strong>：强制公示薪资区间、五险一金 / EOR 及是否外包。
                    </span>
                  </li>
                  <li className="flex items-start gap-2">
                    <CheckCircle2 className="mt-0.5 h-3.5 w-3.5 shrink-0 text-emerald-600" />
                    <span>
                      <strong>众包避坑防线</strong>：一键举报假远程与招转培，核实即封禁并级联下架。
                    </span>
                  </li>
                </ul>
              </div>
            </div>
          </aside>
        </div>

        {/* 4. 原生无障碍 FAQ 折叠面板（modern-web-guidance: accordion） */}
        <section className="mt-12 rounded-2xl border border-slate-200 bg-white p-6 shadow-sm">
          <h2 className="text-base font-bold text-slate-900">远程求职常见问题</h2>
          <div className="mt-4 divide-y divide-slate-100">
            {[
              {
                q: "远程集如何确保岗位是真远程，而非“先坐班半年再远程”？",
                a: "所有入驻企业均须通过营业执照 KYB 核验，所有新发岗位及修改核心字段的岗位均实行人工前置审核；系统自动拦截招转培、收费押金与伪远程敏感词，同时开放求职者众包核验反馈。",
              },
              {
                q: "国内远程岗位和海外出海岗位的社保、发薪方式有什么区别？",
                a: "国内直招岗位通常依法缴纳五险一金；海外出海远程岗位支持通过 EOR（名义雇主）合规代缴国内五险一金，或以 USD/HKD 等币种按 Contractor 协议结算，每个岗位详情页均有明确标注。",
              },
              {
                q: "如果在沟通中遇到虚假薪资或收费陷阱怎么办？",
                a: "请立即在岗位详情页点击「一键举报」提交情况说明，平台风控团队会在 30 分钟内核查处置；一经核实立即下架违规岗位、封禁企业账号并将信用代码纳入黑名单。",
              },
            ].map((item) => (
              <details key={item.q} className="group py-3.5">
                <summary className="flex cursor-pointer list-none items-center justify-between gap-4 text-sm font-semibold text-slate-800 hover:text-emerald-700">
                  <span>{item.q}</span>
                  <ChevronDown className="h-4 w-4 shrink-0 text-slate-400 transition-transform group-open:rotate-180" />
                </summary>
                <p className="mt-2.5 text-xs leading-6 text-slate-600">{item.a}</p>
              </details>
            ))}
          </div>
        </section>
      </div>
    </div>
  );
}
