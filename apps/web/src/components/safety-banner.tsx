import { ShieldCheck } from "lucide-react";

export function SafetyBanner() {
  return (
    <div
      role="status"
      className="border-b border-black/[0.05] bg-[#1d1d1f] text-white/90"
    >
      <div className="mx-auto flex max-w-6xl items-center justify-center gap-2 px-4 py-1.5 text-center text-[11px] tracking-wide">
        <ShieldCheck className="h-3.5 w-3.5 shrink-0 text-emerald-400" />
        <span>
          严选承诺：拒绝一切收费、押金、培训贷与假远程 · 发现异常请一键举报，30 分钟内风控响应
        </span>
      </div>
    </div>
  );
}
