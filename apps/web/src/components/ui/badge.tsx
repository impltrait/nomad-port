import * as React from "react";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "@/lib/utils";

const badgeVariants = cva(
  "inline-flex items-center rounded-full px-2.5 py-0.5 text-[11px] font-medium transition-colors whitespace-nowrap",
  {
    variants: {
      variant: {
        default: "bg-[#1d1d1f] text-white",
        secondary: "bg-black/[0.045] text-[#424245]",
        success: "bg-emerald-500/10 text-emerald-800",
        info: "bg-sky-500/10 text-sky-800",
        amber: "bg-amber-500/15 text-amber-900",
        danger: "bg-rose-500/10 text-rose-700",
        outline: "border border-black/[0.08] bg-white text-[#424245]",
      },
    },
    defaultVariants: {
      variant: "secondary",
    },
  }
);

export interface BadgeProps
  extends React.HTMLAttributes<HTMLSpanElement>,
    VariantProps<typeof badgeVariants> {}

export function Badge({ className, variant, ...props }: BadgeProps) {
  return <span className={cn(badgeVariants({ variant }), className)} {...props} />;
}
