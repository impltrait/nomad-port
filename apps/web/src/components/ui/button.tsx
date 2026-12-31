import * as React from "react";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "@/lib/utils";

const buttonVariants = cva(
  "apple-pressable inline-flex items-center justify-center rounded-full text-sm font-medium transition-colors disabled:pointer-events-none disabled:opacity-50 whitespace-nowrap",
  {
    variants: {
      variant: {
        default: "bg-[#1d1d1f] text-white hover:bg-[#333336] shadow-xs",
        accent: "bg-emerald-600 text-white hover:bg-emerald-700 shadow-xs",
        secondary: "bg-black/[0.05] text-[#1d1d1f] hover:bg-black/[0.09]",
        outline: "border border-black/[0.1] bg-white text-[#1d1d1f] hover:bg-black/[0.03]",
        ghost: "text-[#6e6e73] hover:bg-black/[0.04] hover:text-[#1d1d1f]",
        danger: "bg-rose-600 text-white hover:bg-rose-700",
      },
      size: {
        default: "min-h-9 px-4 py-2",
        sm: "min-h-8 px-3.5 py-1.5 text-xs",
        lg: "min-h-11 px-6 py-2.5 text-sm",
      },
    },
    defaultVariants: {
      variant: "default",
      size: "default",
    },
  }
);

export interface ButtonProps
  extends React.ButtonHTMLAttributes<HTMLButtonElement>,
    VariantProps<typeof buttonVariants> {}

export const Button = React.forwardRef<HTMLButtonElement, ButtonProps>(
  ({ className, variant, size, ...props }, ref) => (
    <button
      ref={ref}
      className={cn(buttonVariants({ variant, size }), className)}
      {...props}
    />
  )
);
Button.displayName = "Button";
