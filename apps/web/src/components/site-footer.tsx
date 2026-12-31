import Link from "next/link";
import { ShieldCheck } from "lucide-react";

export function SiteFooter() {
  return (
    <footer className="mt-16 border-t border-black/[0.06] bg-white">
      <div className="mx-auto max-w-6xl px-4 py-10">
        <div className="grid gap-8 sm:grid-cols-2 lg:grid-cols-4">
          <div className="lg:col-span-2">
            <div className="flex items-center gap-2 font-bold text-[#1d1d1f]">
              <span className="flex h-6 w-6 items-center justify-center rounded-md bg-[#1d1d1f] text-white">
                <ShieldCheck className="h-3.5 w-3.5 text-emerald-400" />
              </span>
              <span>Nomad Port</span>
            </div>
            <p className="mt-2.5 max-w-md text-xs leading-6 text-[#6e6e73]">
              面向中国互联网与数字游民群体的高信噪比远程工作平台。坚持企业营业执照 KYB 核验、薪资与五险一金/EOR 透明、岗前人工审帖，拒绝招转培与假远程。
            </p>
          </div>

          <div>
            <h3 className="text-xs font-semibold text-[#1d1d1f]">求职服务</h3>
            <ul className="mt-3 space-y-2 text-xs text-[#6e6e73]">
              <li><Link href="/" className="hover:text-emerald-600">精选远程岗位</Link></li>
              <li><Link href="/companies" className="hover:text-emerald-600">官方认证企业榜</Link></li>
              <li><Link href="/match" className="hover:text-emerald-600">AI 简历匹配打分</Link></li>
              <li><Link href="/pricing" className="hover:text-emerald-600">会员与订阅服务</Link></li>
            </ul>
          </div>

          <div>
            <h3 className="text-xs font-semibold text-[#1d1d1f]">企业合作与合规</h3>
            <ul className="mt-3 space-y-2 text-xs text-[#6e6e73]">
              <li><Link href="/employer/company" className="hover:text-emerald-600">企业招聘入驻（KYB 认证）</Link></li>
              <li><Link href="/account" className="hover:text-emerald-600">个人资料与推送订阅</Link></li>
              <li className="text-[#86868b]">严禁收费/押金/培训贷 · 30 分钟举报响应</li>
            </ul>
          </div>
        </div>

        <div className="mt-8 flex flex-col items-center justify-between gap-2 border-t border-black/[0.06] pt-5 text-[11px] text-[#86868b] sm:flex-row">
          <span>© {new Date().getFullYear()} Nomad Port · 保留所有权利</span>
          <span>依据《网络招聘服务管理规定》留存企业核验与内容审核日志</span>
        </div>
      </div>
    </footer>
  );
}
