"use client";

import { useState } from "react";
import Link from "next/link";
import { Check, Crown, Pin } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { API_BASE, clientHeaders } from "@/lib/api";

export default function PricingPage() {
  const [notice, setNotice] = useState<{ tone: "ok" | "err"; text: string } | null>(null);
  const [busy, setBusy] = useState<string | null>(null);

  const buyMembership = async (productType: "pro_monthly" | "pro_yearly") => {
    const token = localStorage.getItem("remotecn_token");
    if (!token) {
      setNotice({ tone: "err", text: "请先登录账号后再开通会员。" });
      return;
    }
    setBusy(productType);
    setNotice(null);
    try {
      const createRes = await fetch(`${API_BASE}/api/v1/orders`, {
        method: "POST",
        headers: clientHeaders(token),
        body: JSON.stringify({ product_type: productType, pay_channel: "mock_dev" }),
      });
      const createBody = await createRes.json().catch(() => ({}));
      if (!createRes.ok) throw new Error(createBody?.error?.message || "创建订单失败");

      const orderNo = createBody.data.order_no;
      const payRes = await fetch(`${API_BASE}/api/v1/orders/${orderNo}/mock-pay`, {
        method: "POST",
        headers: clientHeaders(token),
      });
      const payBody = await payRes.json().catch(() => ({}));
      if (!payRes.ok) throw new Error(payBody?.error?.message || "支付确认失败");

      window.dispatchEvent(new Event("remotecn-auth-change"));
      setNotice({
        tone: "ok",
        text: `订单 ${orderNo} 支付成功，Pro 会员权益已即时生效。`,
      });
    } catch (err) {
      setNotice({
        tone: "err",
        text: err instanceof Error ? err.message : "操作失败",
      });
    } finally {
      setBusy(null);
    }
  };

  return (
    <div className="mx-auto max-w-5xl px-4 py-8 space-y-6">
      <div className="text-center">
        <h1 className="text-2xl font-bold text-slate-900 sm:text-3xl">简单透明的商业化方案</h1>
        <p className="mt-2 text-sm text-slate-600">
          冷启动期 B 端基础发帖永久免费，C 端免费浏览全部严选直招岗位；付费仅用于加速曝光与深度求职效率。
        </p>
      </div>

      {notice && (
        <div
          className={`rounded-xl border p-3.5 text-center text-xs ${
            notice.tone === "ok"
              ? "border-emerald-200 bg-emerald-50 text-emerald-800"
              : "border-rose-200 bg-rose-50 text-rose-700"
          }`}
        >
          {notice.text}
        </div>
      )}

      <div className="grid gap-4 md:grid-cols-3">
        <div className="rounded-2xl border border-slate-200 bg-white p-6">
          <Badge variant="secondary">C 端免费版</Badge>
          <div className="mt-3 text-3xl font-bold text-slate-900">¥0</div>
          <p className="mt-1 text-xs text-slate-500">所有求职者默认享有</p>
          <ul className="mt-5 space-y-2.5 text-xs text-slate-600">
            <li className="flex items-center gap-2"><Check className="h-4 w-4 text-emerald-600" /> 浏览全部严选直招岗位</li>
            <li className="flex items-center gap-2"><Check className="h-4 w-4 text-emerald-600" /> 查看企业工商核验与信任分</li>
            <li className="flex items-center gap-2"><Check className="h-4 w-4 text-emerald-600" /> 参与众包踩雷 / 真实好评反馈</li>
          </ul>
          <Link href="/" className="mt-6 block w-full rounded-lg border border-slate-200 py-2 text-center text-xs font-medium text-slate-700 hover:bg-slate-50">
            继续浏览岗位
          </Link>
        </div>

        <div className="rounded-2xl border-2 border-emerald-500 bg-white p-6 shadow-sm">
          <Badge variant="default" className="gap-1">
            <Crown className="h-3 w-3" /> 求职者 Pro 会员
          </Badge>
          <div className="mt-3 flex items-baseline gap-2">
            <span className="text-3xl font-bold text-slate-900">¥49</span>
            <span className="text-xs text-slate-500">/ 月（年卡 ¥349）</span>
          </div>
          <p className="mt-1 text-xs text-slate-500">抢占高薪出海与纯远程先机</p>
          <ul className="mt-5 space-y-2.5 text-xs text-slate-700">
            <li className="flex items-center gap-2"><Check className="h-4 w-4 text-emerald-600" /> 解锁全网聚合远程岗位库</li>
            <li className="flex items-center gap-2"><Check className="h-4 w-4 text-emerald-600" /> 企微 / 微信服务号新岗秒级推送</li>
            <li className="flex items-center gap-2"><Check className="h-4 w-4 text-emerald-600" /> 无限次 AI 简历匹配打分与技能诊断</li>
          </ul>
          <div className="mt-6 flex gap-2">
            <Button size="sm" className="flex-1" disabled={busy !== null} onClick={() => buyMembership("pro_monthly")}>
              {busy === "pro_monthly" ? "处理中..." : "开通月卡"}
            </Button>
            <Button size="sm" variant="outline" className="flex-1" disabled={busy !== null} onClick={() => buyMembership("pro_yearly")}>
              {busy === "pro_yearly" ? "处理中..." : "年卡 ¥349"}
            </Button>
          </div>
        </div>

        <div className="rounded-2xl border border-amber-200 bg-amber-50/40 p-6">
          <Badge variant="amber" className="gap-1">
            <Pin className="h-3 w-3" /> B 端置顶 / 加急
          </Badge>
          <div className="mt-3 flex items-baseline gap-2">
            <span className="text-3xl font-bold text-slate-900">¥199</span>
            <span className="text-xs text-slate-500">/ 7 天（30 天 ¥599）</span>
          </div>
          <p className="mt-1 text-xs text-slate-500">基础发帖免费，置顶获 5x 精准曝光</p>
          <ul className="mt-5 space-y-2.5 text-xs text-slate-700">
            <li className="flex items-center gap-2"><Check className="h-4 w-4 text-amber-600" /> 首页金色置顶高亮排序</li>
            <li className="flex items-center gap-2"><Check className="h-4 w-4 text-amber-600" /> 触发订阅池优先推送提醒</li>
            <li className="flex items-center gap-2"><Check className="h-4 w-4 text-amber-600" /> 自动同步 Next.js ISR 全站刷新</li>
          </ul>
          <Link href="/employer/company" className="mt-6 block w-full rounded-lg bg-slate-900 py-2 text-center text-xs font-medium text-white hover:bg-slate-800">
            前往企业认证入驻
          </Link>
        </div>
      </div>
    </div>
  );
}
