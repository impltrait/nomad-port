import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export function formatSalary(
  min: number,
  max: number,
  currency: string,
  period: string
): string {
  const sym =
    currency === "CNY"
      ? "¥"
      : currency === "USD"
        ? "$"
        : currency === "HKD"
          ? "HK$"
          : currency === "SGD"
            ? "S$"
            : currency === "EUR"
              ? "€"
              : "£";

  const fmtNum = (n: number) => {
    if (currency === "CNY" && period === "monthly" && n >= 1000) {
      return `${(n / 1000).toFixed(n % 1000 === 0 ? 0 : 1)}k`;
    }
    if (n >= 1000 && period !== "hourly") {
      return `${(n / 1000).toFixed(n % 1000 === 0 ? 0 : 1)}k`;
    }
    return n.toLocaleString("en-US");
  };

  const unit =
    period === "monthly"
      ? "/月"
      : period === "yearly"
        ? "/年"
        : period === "hourly"
          ? "/时"
          : "/项目";

  return `${sym}${fmtNum(min)}–${sym}${fmtNum(max)}${unit}`;
}

export function formatRelativeTime(iso?: string | null): string {
  if (!iso) return "刚刚";
  const diffMs = Date.now() - new Date(iso).getTime();
  const mins = Math.floor(diffMs / 60000);
  if (mins < 1) return "刚刚";
  if (mins < 60) return `${mins}分钟前`;
  const hours = Math.floor(mins / 60);
  if (hours < 24) return `${hours}小时前`;
  const days = Math.floor(hours / 24);
  if (days < 30) return `${days}天前`;
  return new Date(iso).toLocaleDateString("zh-CN");
}
