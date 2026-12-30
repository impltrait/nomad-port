import { ShieldAlert } from "lucide-react";

export function SafetyBanner() {
  return (
    <div
      role="status"
      className="border-b border-amber-200/80 bg-amber-50/90 text-amber-950"
    >
      <div className="mx-auto flex max-w-6xl items-center justify-center gap-2 px-4 py-1.5 text-center text-[11px] font-medium sm:text-xs">
        <ShieldAlert className="h-3.5 w-3.5 shrink-0 text-amber-600" />
        <span>
          <strong>防骗警示：</strong>
          远程集严禁任何企业提前收取押金、报名费、培训贷或“招转培”。如遇“先坐班再远程”或收费陷阱，请在详情页点击「一键举报」，平台 30 分钟内核查处置。
        </span>
      </div>
    </div>
  );
}
