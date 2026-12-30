import Link from "next/link";
import { ShieldCheck } from "lucide-react";

export function SiteFooter() {
  return (
    <footer className="mt-16 border-t border-slate-200 bg-white">
      <div className="mx-auto max-w-6xl px-4 py-10">
        <div className="grid gap-8 sm:grid-cols-2 lg:grid-cols-4">
          <div className="lg:col-span-2">
            <div className="flex items-center gap-2 font-bold text-slate-900">
              <ShieldCheck className="h-4.5 w-4.5 text-emerald-600" />
              <span>远程集 RemoteCN</span>
            </div>
            <p className="mt-2 max-w-md text-xs leading-6 text-slate-500">
              面向中国互联网与数字游民群体的高信噪比远程工作平台。坚持企业营业执照 KYB 核验、薪资与五险一金/EOR 透明、岗前人工审帖，拒绝招转培与假远程。
            </p>
          </div>

          <div>
            <h3 className="text-xs font-semibold text-slate-900">求职服务</h3>
            <ul className="mt-3 space-y-2 text-xs text-slate-500">
              <li><Link href="/" className="hover:text-emerald-700">精选远程岗位</Link></li>
              <li><Link href="/companies" className="hover:text-emerald-700">官方认证企业榜</Link></li>
              <li><Link href="/match" className="hover:text-emerald-700">AI 简历匹配打分</Link></li>
              <li><Link href="/pricing" className="hover:text-emerald-700">会员与订阅服务</Link></li>
            </ul>
          </div>

          <div>
            <h3 className="text-xs font-semibold text-slate-900">企业合作与合规</h3>
            <ul className="mt-3 space-y-2 text-xs text-slate-500">
              <li><Link href="/employer/company" className="hover:text-emerald-700">企业招聘入驻（KYB 认证）</Link></li>
              <li><Link href="/account" className="hover:text-emerald-700">订阅与消息推送设置</Link></li>
              <li className="text-slate-400">严禁收费/押金/培训贷 · 30分钟举报响应</li>
            </ul>
          </div>
        </div>

        <div className="mt-8 flex flex-col items-center justify-between gap-2 border-t border-slate-100 pt-5 text-[11px] text-slate-400 sm:flex-row">
          <span>© {new Date().getFullYear()} 远程集 RemoteCN · 保留所有权利</span>
          <span>依据《网络招聘服务管理规定》留存企业核验与内容审核日志</span>
        </div>
      </div>
    </footer>
  );
}
