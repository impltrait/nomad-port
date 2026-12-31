"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import Link from "next/link";
import {
  Building2,
  Check,
  CheckCircle2,
  ChevronDown,
  Crown,
  Minus,
  ShieldCheck,
  Sparkles,
  X,
} from "lucide-react";
import { API_BASE, clientHeaders } from "@/lib/api";
import {
  AUTH_CHANGE_EVENT,
  fetchCurrentUser,
  getAuthToken,
  getCachedUser,
} from "@/lib/auth-client";
import type { User } from "@/types";

type AudienceTab = "personal" | "enterprise";
type BillingCycle = "yearly" | "monthly";
type PayChannel = "wechat_pay" | "alipay";

const COMPARISON_ROWS: Array<{
  category?: string;
  label: string;
  free: string | boolean;
  pro: string | boolean;
}> = [
  { category: "岗位覆盖与筛选", label: "国内严选直招远程岗位", free: true, pro: true },
  { label: "高薪出海与全网精选远程库", free: "部分预览", pro: "全量解锁" },
  { label: "时区重叠 / 英语等级 / EOR 高级筛选", free: false, pro: true },
  { category: "触达与推送效率", label: "新岗过审实时推送（微信 / 企微 / 邮件）", free: false, pro: "秒级触达" },
  { label: "自定义关键词与期望薪资订阅组", free: "1 组（每日汇总）", pro: "无限组（实时推送）" },
  { category: "AI 求职助手", label: "AI 简历与岗位匹配度打分", free: "3 次 / 天", pro: "无限次" },
  { label: "技能差距诊断与投递策略建议", free: false, pro: true },
  { category: "防骗与信任保障", label: "企业营业执照 KYB 认证标识", free: true, pro: true },
  { label: "历史举报记录与企业响应率透视", free: "基础概览", pro: "完整透视" },
];

const FAQ_ITEMS = [
  {
    q: "开通 Pro 会员后权益何时生效？",
    a: "支付完成后系统将即时升级您的账号等级，无需等待人工审核。全网远程岗位库、实时推送订阅及无限次 AI 简历匹配能力立即解锁。",
  },
  {
    q: "支持哪些支付方式？",
    a: "支持微信支付与支付宝收款方式。具体可用收款通道由平台管理员后台统一维护，支付过程全程加密留痕。",
  },
  {
    q: "连续包年与连续包月有什么区别？",
    a: "两者享有完全一致的 Pro 会员全部权益。选择连续包年（¥349/年，折合 ¥29/月）相比按月订阅（¥49/月）每年可立省 ¥239，优惠幅度约 41%。",
  },
  {
    q: "平台如何保证远程岗位的真实性？",
    a: "所有入驻企业均须完成营业执照与统一社会信用代码 KYB 核验，每个岗位上线前均经过防骗规则拦截与人工前置审核，并结合用户众包反馈持续巡检。",
  },
  {
    q: "企业发布基础远程岗位需要收费吗？",
    a: "不需要。通过企业 KYB 认证后，基础远程岗位发布永久免费；企业仅在需要首页置顶高亮或急聘曝光加速时按需选购置顶包。",
  },
  {
    q: "遇到假远程或招转培如何处理？",
    a: "在任意岗位详情页点击「举报异常」即可提交线索。平台承诺 30 分钟内响应核查，一旦核实违规将立即下架岗位并封禁涉事企业。",
  },
];

export default function PricingPage() {
  const [audience, setAudience] = useState<AudienceTab>("personal");
  const [billing, setBilling] = useState<BillingCycle>("yearly");
  const [payChannel, setPayChannel] = useState<PayChannel>("wechat_pay");
  const [agreed, setAgreed] = useState(true);
  const [user, setUser] = useState<User | null>(null);

  const [modalMode, setModalMode] = useState<"closed" | "login" | "checkout" | "success">("closed");
  const [submitting, setSubmitting] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [successOrderNo, setSuccessOrderNo] = useState<string | null>(null);

  const dialogRef = useRef<HTMLDialogElement>(null);

  const loadUser = useCallback(async () => {
    const token = getAuthToken();
    if (!token) {
      setUser(null);
      return;
    }
    const cached = getCachedUser<User>();
    if (cached) setUser(cached);

    const res = await fetchCurrentUser<User>(token);
    if (res.status === "ok") {
      setUser(res.user);
    } else if (res.status === "unauthorized") {
      setUser(null);
    }
  }, []);

  useEffect(() => {
    loadUser();
    const onAuthChange = () => loadUser();
    window.addEventListener(AUTH_CHANGE_EVENT, onAuthChange);
    window.addEventListener("storage", onAuthChange);
    return () => {
      window.removeEventListener(AUTH_CHANGE_EVENT, onAuthChange);
      window.removeEventListener("storage", onAuthChange);
    };
  }, [loadUser]);

  const openSubscribeModal = () => {
    setErrorMsg(null);
    setSuccessOrderNo(null);
    const token = localStorage.getItem("remotecn_token");
    if (!token) {
      setModalMode("login");
    } else {
      setModalMode("checkout");
    }
    dialogRef.current?.showModal();
  };

  const closeModal = () => {
    dialogRef.current?.close();
    setModalMode("closed");
    setErrorMsg(null);
  };

  const handleConfirmPayment = async () => {
    if (!agreed) {
      setErrorMsg("请先阅读并勾选同意《Nomad Port 付费服务协议》。");
      return;
    }
    const token = localStorage.getItem("remotecn_token");
    if (!token) {
      setModalMode("login");
      return;
    }

    const productType = billing === "yearly" ? "pro_yearly" : "pro_monthly";
    setSubmitting(true);
    setErrorMsg(null);
    try {
      const createRes = await fetch(`${API_BASE}/api/v1/orders`, {
        method: "POST",
        headers: clientHeaders(token),
        body: JSON.stringify({ product_type: productType, pay_channel: payChannel }),
      });
      const createBody = await createRes.json().catch(() => ({}));
      if (!createRes.ok) {
        throw new Error(createBody?.error?.message || "创建订单失败，请稍后重试");
      }

      const orderNo = createBody.data.order_no as string;
      const payRes = await fetch(`${API_BASE}/api/v1/orders/${orderNo}/mock-pay`, {
        method: "POST",
        headers: clientHeaders(token),
      });
      const payBody = await payRes.json().catch(() => ({}));
      if (!payRes.ok) {
        throw new Error(payBody?.error?.message || "支付确认失败，请稍后重试");
      }

      setSuccessOrderNo(orderNo);
      setModalMode("success");
      window.dispatchEvent(new Event("remotecn-auth-change"));
      loadUser();
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "支付处理失败");
    } finally {
      setSubmitting(false);
    }
  };

  const isPro = user?.membership_tier === "pro";
  const isApprovedCompany = user?.company?.verify_status === "approved";
  const proMonthlyDisplay = billing === "yearly" ? 29 : 49;
  const proTotalPrice = billing === "yearly" ? 349 : 49;
  const proDurationLabel = billing === "yearly" ? "365 天（按年计费 ¥349）" : "30 天（按月计费 ¥49）";

  return (
    <div className="min-h-screen bg-[#f5f5f7] pb-24">
      {/* Hero 顶部区（Kimi 极简居中风） */}
      <section className="mx-auto max-w-5xl px-4 pb-8 pt-12 text-center sm:pt-16">
        <div className="inline-flex items-center gap-1.5 rounded-full border border-black/[0.06] bg-white px-3.5 py-1 text-xs font-medium text-[#424245] shadow-xs">
          <Sparkles className="h-3.5 w-3.5 text-emerald-600" />
          Nomad Port 会员计划
        </div>

        <h1 className="mt-4 text-3xl font-bold tracking-tight text-[#1d1d1f] sm:text-4xl">
          升级会员，解锁高薪远程先机
        </h1>
        <p className="mx-auto mt-3 max-w-xl text-sm text-[#6e6e73] sm:text-base">
          更早获取严选远程直招与出海机会、秒级推送提醒与无限次 AI 简历匹配，让远程求职不再受限。
        </p>

        {isPro && (
          <div className="mt-4 inline-flex items-center gap-2 rounded-full border border-emerald-200 bg-emerald-50 px-4 py-1.5 text-xs font-medium text-emerald-800">
            <Crown className="h-3.5 w-3.5 text-emerald-600" />
            当前账号已是 Pro 会员，全部进阶权益已解锁
          </div>
        )}

        {/* 个人版 / 企业版 分段切换 */}
        <div className="mt-7 flex justify-center">
          <div
            role="tablist"
            aria-label="方案类型"
            className="inline-flex items-center rounded-full border border-black/[0.06] bg-black/[0.04] p-1"
          >
            <button
              type="button"
              role="tab"
              aria-selected={audience === "personal"}
              onClick={() => setAudience("personal")}
              className={`rounded-full px-6 py-1.5 text-xs font-semibold transition-all sm:text-sm ${
                audience === "personal"
                  ? "bg-white text-[#1d1d1f] shadow-xs"
                  : "text-[#6e6e73] hover:text-[#1d1d1f]"
              }`}
            >
              个人版
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={audience === "enterprise"}
              onClick={() => setAudience("enterprise")}
              className={`rounded-full px-6 py-1.5 text-xs font-semibold transition-all sm:text-sm ${
                audience === "enterprise"
                  ? "bg-white text-[#1d1d1f] shadow-xs"
                  : "text-[#6e6e73] hover:text-[#1d1d1f]"
              }`}
            >
              企业版
            </button>
          </div>
        </div>
      </section>

      {audience === "personal" ? (
        <>
          {/* 个人版：计费周期切换 + 统一卡片网格 */}
          <section className="mx-auto max-w-4xl px-4">
            <div className="mb-6 flex flex-col items-start justify-between gap-4 sm:flex-row sm:items-center">
              <div>
                <h2 className="text-lg font-semibold text-[#1d1d1f]">按你的节奏解锁更多可能</h2>
                <p className="mt-0.5 text-xs text-[#6e6e73]">透明定价，无隐藏扣费，支持微信支付与支付宝</p>
              </div>

              {/* 连续包月 / 连续包年 切换（带立省标签） */}
              <div className="inline-flex items-center rounded-full border border-black/[0.06] bg-black/[0.04] p-1">
                <button
                  type="button"
                  onClick={() => setBilling("monthly")}
                  className={`rounded-full px-4 py-1.5 text-xs font-medium transition-all ${
                    billing === "monthly"
                      ? "bg-white text-[#1d1d1f] shadow-xs"
                      : "text-[#6e6e73] hover:text-[#1d1d1f]"
                  }`}
                >
                  连续包月
                </button>
                <button
                  type="button"
                  onClick={() => setBilling("yearly")}
                  className={`inline-flex items-center gap-1.5 rounded-full px-4 py-1.5 text-xs font-medium transition-all ${
                    billing === "yearly"
                      ? "bg-white text-[#1d1d1f] shadow-xs"
                      : "text-[#6e6e73] hover:text-[#1d1d1f]"
                  }`}
                >
                  <span>连续包年</span>
                  <span className="rounded-full bg-emerald-100 px-2 py-0.5 text-[10px] font-semibold text-emerald-700">
                    立省 ¥239
                  </span>
                </button>
              </div>
            </div>

            <div className="grid gap-5 md:grid-cols-2">
              {/* 免费版卡片 */}
              <div className="flex flex-col rounded-3xl border border-black/[0.06] bg-white p-7 shadow-xs">
                <div>
                  <div className="flex items-center justify-between">
                    <h3 className="text-xl font-bold text-[#1d1d1f]">免费版</h3>
                    <span className="rounded-full bg-black/[0.04] px-2.5 py-0.5 text-[11px] font-medium text-[#6e6e73]">
                      默认方案
                    </span>
                  </div>
                  <p className="mt-1.5 text-xs text-[#6e6e73]">
                    面向所有远程求职者，零门槛浏览严选直招岗位
                  </p>
                </div>

                <div className="mt-6">
                  <div className="flex items-baseline gap-1">
                    <span className="text-lg font-semibold text-[#1d1d1f]">¥</span>
                    <span className="text-4xl font-bold tracking-tight text-[#1d1d1f]">0</span>
                    <span className="ml-1 text-xs text-[#6e6e73]">/ 月</span>
                  </div>
                  <p className="mt-1.5 text-xs text-[#6e6e73]">永久免费使用，无需绑定支付方式</p>
                </div>

                <Link
                  href="/"
                  className="apple-pressable mt-6 block w-full rounded-full border border-black/[0.1] bg-white py-2.5 text-center text-sm font-medium text-[#1d1d1f] transition-colors hover:bg-black/[0.03]"
                >
                  继续浏览精选岗位
                </Link>

                <ul className="mt-7 flex-1 space-y-3 text-xs text-[#424245]">
                  <li className="flex items-start gap-2.5">
                    <Check className="mt-0.5 h-4 w-4 shrink-0 text-[#1d1d1f]" />
                    <span>浏览全部国内严选直招远程岗位</span>
                  </li>
                  <li className="flex items-start gap-2.5">
                    <Check className="mt-0.5 h-4 w-4 shrink-0 text-[#1d1d1f]" />
                    <span>查看企业营业执照 KYB 核验标识与信任分</span>
                  </li>
                  <li className="flex items-start gap-2.5">
                    <Check className="mt-0.5 h-4 w-4 shrink-0 text-[#1d1d1f]" />
                    <span>岗位收藏、举报异常与众包踩雷反馈</span>
                  </li>
                  <li className="flex items-start gap-2.5">
                    <Check className="mt-0.5 h-4 w-4 shrink-0 text-[#1d1d1f]" />
                    <span>每日 3 次基础 AI 简历匹配预览</span>
                  </li>
                </ul>
              </div>

              {/* Pro 会员卡片（Kimi 核心转化卡片风格） */}
              <div className="flex flex-col rounded-3xl border border-[#1d1d1f]/15 bg-white p-7 shadow-sm ring-1 ring-black/[0.04]">
                <div>
                  <div className="flex items-center justify-between">
                    <h3 className="text-xl font-bold text-[#1d1d1f]">Pro 会员</h3>
                    <span className="inline-flex items-center gap-1 rounded-full bg-[#1d1d1f] px-2.5 py-0.5 text-[11px] font-medium text-white">
                      <Crown className="h-3 w-3 text-emerald-400" />
                      最受欢迎
                    </span>
                  </div>
                  <p className="mt-1.5 text-xs text-[#6e6e73]">
                    抢占高薪出海与纯远程先机，全面提速求职效率
                  </p>
                </div>

                <div className="mt-6">
                  <div className="flex items-baseline gap-1">
                    <span className="text-lg font-semibold text-[#1d1d1f]">¥</span>
                    <span className="text-4xl font-bold tracking-tight text-[#1d1d1f]">
                      {proMonthlyDisplay}
                    </span>
                    <span className="ml-1 text-xs text-[#6e6e73]">/ 月</span>
                    {billing === "yearly" && (
                      <span className="ml-2 text-xs text-[#86868b] line-through">¥49 / 月</span>
                    )}
                  </div>
                  <p className="mt-1.5 text-xs text-[#6e6e73]">
                    {billing === "yearly"
                      ? "按年计费 ¥349 / 年，折合每月仅 ¥29"
                      : "按月计费 ¥49 / 月，随时可取消"}
                  </p>
                </div>

                <button
                  type="button"
                  onClick={openSubscribeModal}
                  className="apple-pressable mt-6 w-full rounded-full bg-[#1d1d1f] py-2.5 text-center text-sm font-semibold text-white transition-colors hover:bg-[#333336]"
                >
                  {isPro ? "续费订阅" : "订阅"}
                </button>

                <ul className="mt-7 space-y-3 text-xs text-[#1d1d1f]">
                  <li className="flex items-start gap-2.5">
                    <Check className="mt-0.5 h-4 w-4 shrink-0 text-[#1d1d1f]" />
                    <span>包含免费版全部权益，全站无限制浏览</span>
                  </li>
                  <li className="space-y-1">
                    <div className="flex items-start gap-2.5">
                      <Check className="mt-0.5 h-4 w-4 shrink-0 text-[#1d1d1f]" />
                      <span>解锁全网精选远程与高薪出海岗位库</span>
                    </div>
                    <p className="pl-6 text-[11px] text-[#6e6e73]">
                      └ 支持时区重叠度、英语等级与美元/EOR 合规深度筛选
                    </p>
                  </li>
                  <li className="space-y-1">
                    <div className="flex items-start gap-2.5">
                      <Check className="mt-0.5 h-4 w-4 shrink-0 text-[#1d1d1f]" />
                      <span>新岗过审秒级推送提醒</span>
                    </div>
                    <p className="pl-6 text-[11px] text-[#6e6e73]">
                      └ 支持微信服务号 / 企业微信 / 邮件自定义关键词订阅
                    </p>
                  </li>
                </ul>

                <div className="my-5 border-t border-black/[0.06]" />

                <p className="mb-3 text-[11px] font-semibold text-[#6e6e73]">进阶效率工具</p>
                <ul className="space-y-3 text-xs text-[#1d1d1f]">
                  <li className="flex items-start gap-2.5">
                    <Check className="mt-0.5 h-4 w-4 shrink-0 text-emerald-600" />
                    <span>无限次 AI 简历匹配打分与技能差距诊断</span>
                  </li>
                  <li className="flex items-start gap-2.5">
                    <Check className="mt-0.5 h-4 w-4 shrink-0 text-emerald-600" />
                    <span>企业历史举报记录与招聘响应率深度透视</span>
                  </li>
                </ul>
              </div>
            </div>
          </section>

          {/* 吸顶权益对比表（Kimi「哪个计划更适合你」） */}
          <section className="mx-auto mt-20 max-w-4xl px-4">
            <h2 className="text-center text-2xl font-bold tracking-tight text-[#1d1d1f]">
              哪个计划更适合你
            </h2>

            <div className="mt-8 overflow-x-auto rounded-3xl border border-black/[0.06] bg-white shadow-xs">
              <table className="w-full min-w-[600px] border-collapse text-left">
                <thead>
                  <tr className="border-b border-black/[0.06] bg-[#fafafa]">
                    <th className="w-[46%] px-6 py-5 align-bottom">
                      <div className="text-xs font-medium text-[#6e6e73]">计费方式</div>
                      <button
                        type="button"
                        onClick={() => setBilling(billing === "yearly" ? "monthly" : "yearly")}
                        className="mt-2 inline-flex items-center gap-2 rounded-full border border-black/[0.08] bg-white px-3 py-1 text-xs font-medium text-[#1d1d1f] hover:bg-black/[0.02]"
                      >
                        <span>{billing === "yearly" ? "当前：按年计费" : "当前：按月计费"}</span>
                        <span className="text-[11px] text-emerald-600">切换</span>
                      </button>
                    </th>
                    <th className="w-[27%] px-5 py-5 align-bottom">
                      <div className="text-sm font-bold text-[#1d1d1f]">免费版</div>
                      <div className="mt-1 text-xs text-[#6e6e73]">¥0 / 月</div>
                      <Link
                        href="/"
                        className="mt-3 inline-block rounded-full border border-black/[0.1] px-4 py-1 text-xs font-medium text-[#1d1d1f] hover:bg-black/[0.03]"
                      >
                        免费使用
                      </Link>
                    </th>
                    <th className="w-[27%] px-5 py-5 align-bottom">
                      <div className="text-sm font-bold text-[#1d1d1f]">Pro 会员</div>
                      <div className="mt-1 text-xs text-[#6e6e73]">
                        ¥{proMonthlyDisplay} / 月{billing === "yearly" ? "（年付）" : ""}
                      </div>
                      <button
                        type="button"
                        onClick={openSubscribeModal}
                        className="apple-pressable mt-3 inline-block rounded-full bg-[#1d1d1f] px-5 py-1 text-xs font-semibold text-white hover:bg-[#333336]"
                      >
                        {isPro ? "续费" : "订阅"}
                      </button>
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-black/[0.05] text-xs">
                  {COMPARISON_ROWS.map((row) => (
                    <tr key={row.label} className="hover:bg-black/[0.01]">
                      <td className="px-6 py-3.5 text-[#1d1d1f]">
                        {row.category && (
                          <div className="mb-1 text-[10px] font-semibold uppercase tracking-wider text-[#86868b]">
                            {row.category}
                          </div>
                        )}
                        <span className="font-medium">{row.label}</span>
                      </td>
                      <td className="px-5 py-3.5 text-[#6e6e73]">
                        {typeof row.free === "boolean" ? (
                          row.free ? (
                            <Check className="h-4 w-4 text-[#1d1d1f]" />
                          ) : (
                            <Minus className="h-4 w-4 text-[#d2d2d7]" />
                          )
                        ) : (
                          row.free
                        )}
                      </td>
                      <td className="px-5 py-3.5 font-medium text-[#1d1d1f]">
                        {typeof row.pro === "boolean" ? (
                          row.pro ? (
                            <Check className="h-4 w-4 text-emerald-600" />
                          ) : (
                            <Minus className="h-4 w-4 text-[#d2d2d7]" />
                          )
                        ) : (
                          <span className="text-emerald-700">{row.pro}</span>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </section>
        </>
      ) : (
        /* 企业版：Kimi 简洁左右分栏 + 置顶曝光透明定价 */
        <section className="mx-auto max-w-4xl px-4 space-y-6">
          <div className="grid gap-6 rounded-3xl border border-black/[0.06] bg-white p-8 shadow-xs md:grid-cols-2 md:items-center">
            <div>
              <p className="text-xs font-semibold text-emerald-600">面向远程友好型企业</p>
              <h2 className="mt-2 text-2xl font-bold tracking-tight text-[#1d1d1f]">
                零噪音触达严选远程人才
                <br />
                基础发帖永久免费
              </h2>
              <p className="mt-3 text-xs leading-relaxed text-[#6e6e73]">
                完成企业营业执照 KYB 核验后即可免费发布远程岗位，告别综合招聘平台的无效简历轰炸。
              </p>
            </div>
            <div className="space-y-4 border-t border-black/[0.06] pt-6 md:border-l md:border-t-0 md:pl-8 md:pt-0">
              <div>
                <p className="text-xs text-[#6e6e73]">快速开始招聘</p>
                <p className="mt-1 text-lg font-bold text-[#1d1d1f]">自助入驻 · 按需选购置顶曝光</p>
              </div>
              <Link
                href={isApprovedCompany ? "/employer/jobs" : "/employer/company"}
                className="apple-pressable block w-full rounded-full bg-[#1d1d1f] py-2.5 text-center text-sm font-semibold text-white hover:bg-[#333336]"
              >
                {isApprovedCompany ? "进入岗位管理工作台" : "前往企业认证入驻"}
              </Link>
              <ul className="space-y-2 text-xs text-[#424245]">
                <li className="flex items-center gap-2">
                  <Check className="h-3.5 w-3.5 text-emerald-600" />
                  企业官方认证徽章，大幅提升候选人信任度
                </li>
                <li className="flex items-center gap-2">
                  <Check className="h-3.5 w-3.5 text-emerald-600" />
                  前置人工审核机制，远离恶意竞争与低质引流
                </li>
                <li className="flex items-center gap-2">
                  <Check className="h-3.5 w-3.5 text-emerald-600" />
                  支持随时为指定在线岗位开启首页置顶与推送加速
                </li>
              </ul>
            </div>
          </div>

          <div className="grid gap-5 md:grid-cols-2">
            <div className="flex flex-col rounded-3xl border border-black/[0.06] bg-white p-7 shadow-xs">
              <div className="flex items-center justify-between">
                <h3 className="text-lg font-bold text-[#1d1d1f]">7 天置顶曝光包</h3>
                <Building2 className="h-4 w-4 text-[#6e6e73]" />
              </div>
              <p className="mt-1 text-xs text-[#6e6e73]">适合急聘核心岗位，快速收获高质量简历</p>
              <div className="mt-5 flex items-baseline gap-1">
                <span className="text-base font-semibold text-[#1d1d1f]">¥</span>
                <span className="text-3xl font-bold text-[#1d1d1f]">199</span>
                <span className="ml-1 text-xs text-[#6e6e73]">/ 7 天</span>
              </div>
              <ul className="mt-5 flex-1 space-y-2.5 text-xs text-[#424245]">
                <li className="flex items-center gap-2"><Check className="h-4 w-4 text-[#1d1d1f]" /> 首页精选置顶高亮排序（约 5x 曝光）</li>
                <li className="flex items-center gap-2"><Check className="h-4 w-4 text-[#1d1d1f]" /> 触发订阅池优先推送提醒</li>
                <li className="flex items-center gap-2"><Check className="h-4 w-4 text-[#1d1d1f]" /> 全站缓存即时刷新生效</li>
              </ul>
              <Link
                href={isApprovedCompany ? "/employer/jobs" : "/employer/company"}
                className="apple-pressable mt-6 block w-full rounded-full bg-[#1d1d1f] py-2.5 text-center text-xs font-semibold text-white hover:bg-[#333336]"
              >
                {isApprovedCompany ? "选择岗位并置顶" : "先完成企业认证"}
              </Link>
            </div>

            <div className="flex flex-col rounded-3xl border border-black/[0.06] bg-white p-7 shadow-xs">
              <div className="flex items-center justify-between">
                <h3 className="text-lg font-bold text-[#1d1d1f]">30 天长效急聘包</h3>
                <span className="rounded-full bg-emerald-100 px-2.5 py-0.5 text-[10px] font-semibold text-emerald-700">
                  更划算
                </span>
              </div>
              <p className="mt-1 text-xs text-[#6e6e73]">适合长期扩招岗位与多批次远程团队建设</p>
              <div className="mt-5 flex items-baseline gap-1">
                <span className="text-base font-semibold text-[#1d1d1f]">¥</span>
                <span className="text-3xl font-bold text-[#1d1d1f]">599</span>
                <span className="ml-1 text-xs text-[#6e6e73]">/ 30 天</span>
              </div>
              <ul className="mt-5 flex-1 space-y-2.5 text-xs text-[#424245]">
                <li className="flex items-center gap-2"><Check className="h-4 w-4 text-[#1d1d1f]" /> 持续 30 天首页置顶与分类优先曝光</li>
                <li className="flex items-center gap-2"><Check className="h-4 w-4 text-[#1d1d1f]" /> 专属急聘角标与每周自动刷新</li>
                <li className="flex items-center gap-2"><Check className="h-4 w-4 text-[#1d1d1f]" /> 纳入社群与服务号周度精选推荐位</li>
              </ul>
              <Link
                href={isApprovedCompany ? "/employer/jobs" : "/employer/company"}
                className="apple-pressable mt-6 block w-full rounded-full border border-black/[0.12] bg-white py-2.5 text-center text-xs font-semibold text-[#1d1d1f] hover:bg-black/[0.03]"
              >
                {isApprovedCompany ? "选择岗位并置顶" : "先完成企业认证"}
              </Link>
            </div>
          </div>
        </section>
      )}

      {/* 双栏常见问题 FAQ（原生 details/summary 手风琴） */}
      <section className="mx-auto mt-20 max-w-4xl px-4">
        <h2 className="text-center text-2xl font-bold tracking-tight text-[#1d1d1f]">常见问题</h2>
        <div className="mt-8 grid gap-x-8 gap-y-2 md:grid-cols-2">
          {FAQ_ITEMS.map((item) => (
            <details
              key={item.q}
              className="group border-b border-black/[0.07] py-4"
            >
              <summary className="flex cursor-pointer list-none items-center justify-between gap-3 text-sm font-medium text-[#1d1d1f]">
                <span>{item.q}</span>
                <ChevronDown className="h-4 w-4 shrink-0 text-[#86868b] transition-transform duration-200 group-open:rotate-180" />
              </summary>
              <p className="mt-2.5 text-xs leading-relaxed text-[#6e6e73]">{item.a}</p>
            </details>
          ))}
        </div>

        <p className="mt-10 text-center text-xs text-[#86868b]">
          订阅即表示您已阅读并同意《Nomad Port 付费服务协议》与《隐私政策》
        </p>
      </section>

      {/* 原生 <dialog> 订阅收银台 / 未登录引导弹窗（参考 Kimi 订阅弹窗交互） */}
      <dialog
        ref={dialogRef}
        onClick={(e) => {
          if (e.target === dialogRef.current) closeModal();
        }}
        className="w-[min(92vw,440px)] rounded-3xl border border-black/[0.08] p-0 shadow-2xl"
      >
        <div className="p-6">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2">
              <span className="flex h-7 w-7 items-center justify-center rounded-lg bg-[#1d1d1f] text-white">
                <ShieldCheck className="h-4 w-4 text-emerald-400" />
              </span>
              <span className="text-sm font-semibold text-[#1d1d1f]">
                {modalMode === "login"
                  ? "登录后继续订阅"
                  : modalMode === "success"
                    ? "订阅成功"
                    : "确认订阅 Nomad Port Pro"}
              </span>
            </div>
            <button
              type="button"
              onClick={closeModal}
              aria-label="关闭弹窗"
              className="rounded-full p-1.5 text-[#6e6e73] transition-colors hover:bg-black/[0.05] hover:text-[#1d1d1f]"
            >
              <X className="h-4 w-4" />
            </button>
          </div>

          {modalMode === "login" && (
            <div className="mt-6 space-y-5 text-center">
              <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-[#f5f5f7]">
                <Crown className="h-6 w-6 text-[#1d1d1f]" />
              </div>
              <div>
                <h3 className="text-base font-bold text-[#1d1d1f]">请先登录您的 Nomad Port 账号</h3>
                <p className="mt-1.5 text-xs leading-relaxed text-[#6e6e73]">
                  会员权益将与您的个人账号实时绑定，登录后即可完成 Pro 会员订阅并立即生效。
                </p>
              </div>
              <div className="flex flex-col gap-2.5 pt-1">
                <Link
                  href="/account"
                  onClick={closeModal}
                  className="apple-pressable block w-full rounded-full bg-[#1d1d1f] py-2.5 text-center text-sm font-semibold text-white hover:bg-[#333336]"
                >
                  前往登录 / 注册
                </Link>
                <button
                  type="button"
                  onClick={closeModal}
                  className="w-full rounded-full py-2 text-xs font-medium text-[#6e6e73] hover:text-[#1d1d1f]"
                >
                  稍后再说
                </button>
              </div>
            </div>
          )}

          {modalMode === "checkout" && (
            <div className="mt-5 space-y-5">
              {/* 弹窗内也可快速切换包年/包月 */}
              <div className="grid grid-cols-2 gap-2.5">
                <button
                  type="button"
                  onClick={() => setBilling("yearly")}
                  className={`rounded-2xl border p-3 text-left transition-all ${
                    billing === "yearly"
                      ? "border-[#1d1d1f] bg-[#fafafa] ring-1 ring-[#1d1d1f]"
                      : "border-black/[0.08] bg-white hover:border-black/20"
                  }`}
                >
                  <div className="flex items-center justify-between">
                    <span className="text-xs font-semibold text-[#1d1d1f]">连续包年</span>
                    <span className="rounded-full bg-emerald-100 px-1.5 py-0.5 text-[10px] font-semibold text-emerald-700">
                      省¥239
                    </span>
                  </div>
                  <div className="mt-1.5 text-lg font-bold text-[#1d1d1f]">¥349</div>
                  <div className="text-[11px] text-[#6e6e73]">折合 ¥29 / 月</div>
                </button>

                <button
                  type="button"
                  onClick={() => setBilling("monthly")}
                  className={`rounded-2xl border p-3 text-left transition-all ${
                    billing === "monthly"
                      ? "border-[#1d1d1f] bg-[#fafafa] ring-1 ring-[#1d1d1f]"
                      : "border-black/[0.08] bg-white hover:border-black/20"
                  }`}
                >
                  <div className="text-xs font-semibold text-[#1d1d1f]">连续包月</div>
                  <div className="mt-1.5 text-lg font-bold text-[#1d1d1f]">¥49</div>
                  <div className="text-[11px] text-[#6e6e73]">按月灵活订阅</div>
                </button>
              </div>

              {/* 支付方式选择 */}
              <div>
                <p className="mb-2 text-xs font-medium text-[#6e6e73]">选择支付方式</p>
                <div className="grid grid-cols-2 gap-2.5">
                  <button
                    type="button"
                    onClick={() => setPayChannel("wechat_pay")}
                    className={`flex items-center justify-center gap-2 rounded-xl border py-2.5 text-xs font-semibold transition-all ${
                      payChannel === "wechat_pay"
                        ? "border-emerald-600 bg-emerald-50/70 text-emerald-800"
                        : "border-black/[0.08] bg-white text-[#424245] hover:bg-black/[0.02]"
                    }`}
                  >
                    <span className="h-2 w-2 rounded-full bg-emerald-500" />
                    微信支付
                  </button>
                  <button
                    type="button"
                    onClick={() => setPayChannel("alipay")}
                    className={`flex items-center justify-center gap-2 rounded-xl border py-2.5 text-xs font-semibold transition-all ${
                      payChannel === "alipay"
                        ? "border-sky-600 bg-sky-50/70 text-sky-800"
                        : "border-black/[0.08] bg-white text-[#424245] hover:bg-black/[0.02]"
                    }`}
                  >
                    <span className="h-2 w-2 rounded-full bg-sky-500" />
                    支付宝
                  </button>
                </div>
              </div>

              {/* 订单明细 */}
              <div className="rounded-2xl bg-[#f5f5f7] px-4 py-3 text-xs space-y-1.5">
                <div className="flex justify-between text-[#6e6e73]">
                  <span>开通账号</span>
                  <span className="font-medium text-[#1d1d1f]">{user?.display_name || user?.email}</span>
                </div>
                <div className="flex justify-between text-[#6e6e73]">
                  <span>服务周期</span>
                  <span className="font-medium text-[#1d1d1f]">{proDurationLabel}</span>
                </div>
                <div className="flex justify-between border-t border-black/[0.06] pt-2 text-sm font-bold text-[#1d1d1f]">
                  <span>应付金额</span>
                  <span>¥{proTotalPrice}</span>
                </div>
              </div>

              {/* 协议勾选 */}
              <label className="flex cursor-pointer items-start gap-2 text-[11px] text-[#6e6e73]">
                <input
                  type="checkbox"
                  checked={agreed}
                  onChange={(e) => setAgreed(e.target.checked)}
                  className="mt-0.5 h-3.5 w-3.5 rounded accent-[#1d1d1f]"
                />
                <span>我已阅读并同意《Nomad Port 付费服务协议》，确认本次订阅服务。</span>
              </label>

              {errorMsg && (
                <div className="rounded-xl border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-700">
                  {errorMsg}
                </div>
              )}

              <button
                type="button"
                disabled={submitting}
                onClick={handleConfirmPayment}
                className="apple-pressable w-full rounded-full bg-[#1d1d1f] py-3 text-sm font-semibold text-white transition-colors hover:bg-[#333336] disabled:opacity-50"
              >
                {submitting ? "正在安全支付..." : `确认支付 ¥${proTotalPrice}`}
              </button>
            </div>
          )}

          {modalMode === "success" && (
            <div className="mt-6 space-y-5 text-center">
              <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-emerald-100">
                <CheckCircle2 className="h-6 w-6 text-emerald-600" />
              </div>
              <div>
                <h3 className="text-base font-bold text-[#1d1d1f]">Pro 会员已即时生效</h3>
                <p className="mt-1.5 text-xs text-[#6e6e73]">
                  订单号：{successOrderNo}
                </p>
                <p className="mt-1 text-xs text-[#6e6e73]">
                  全网远程岗位库、秒级推送与无限次 AI 简历匹配已为您解锁。
                </p>
              </div>
              <div className="flex gap-2.5 pt-1">
                <Link
                  href="/match"
                  onClick={closeModal}
                  className="apple-pressable flex-1 rounded-full bg-[#1d1d1f] py-2.5 text-center text-xs font-semibold text-white hover:bg-[#333336]"
                >
                  体验 AI 简历匹配
                </Link>
                <button
                  type="button"
                  onClick={closeModal}
                  className="flex-1 rounded-full border border-black/[0.1] py-2.5 text-xs font-medium text-[#1d1d1f] hover:bg-black/[0.03]"
                >
                  完成
                </button>
              </div>
            </div>
          )}
        </div>
      </dialog>
    </div>
  );
}
