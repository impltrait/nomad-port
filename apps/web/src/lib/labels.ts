export const CATEGORY_LABELS: Record<string, string> = {
  backend: "后端研发",
  frontend: "前端研发",
  fullstack: "全栈开发",
  ai: "AI / 大模型",
  mobile: "移动端",
  devops: "云原生 / SRE",
  product: "产品经理",
  design: "设计工程",
  data: "数据工程",
  marketing: "出海增长",
  ops: "运营支持",
  other: "其他远程",
};

export const WORK_MODE_LABELS: Record<string, string> = {
  remote_cn: "国内纯远程",
  hybrid_cn: "国内混合",
  overseas_async: "出海异步",
  contract_project: "项目制",
};

export const SOCIAL_SECURITY_LABELS: Record<string, string> = {
  five_one: "五险一金",
  eor: "EOR 合规代缴",
  self_managed: "自行缴纳/补贴",
  none: "无社保",
};

export const ENGLISH_LEVEL_LABELS: Record<string, string> = {
  none: "无英语要求",
  reading: "读写文档",
  working: "工作沟通",
  fluent: "流利双语",
};

export const FEEDBACK_TYPE_LABELS: Record<string, { label: string; tone: "ok" | "warn" }> = {
  verified_real: { label: "真实远程好评", tone: "ok" },
  fake_remote: { label: "假远程（要求坐班）", tone: "warn" },
  hidden_outsourcing: { label: "隐瞒外包/驻场", tone: "warn" },
  salary_mismatch: { label: "薪资与标注不符", tone: "warn" },
  ghost_job: { label: "虚假/长期不招", tone: "warn" },
};

export const VERIFY_STATUS_LABELS: Record<string, string> = {
  approved: "官方认证企业",
  verified: "官方认证企业",
  pending: "认证审核中",
  unverified: "未认证",
  rejected: "认证已驳回",
  suspended: "已被封禁",
  blacklisted: "已被封禁",
};

export const JOB_STATUS_LABELS: Record<string, { label: string; variant: "secondary" | "amber" | "success" | "danger" | "outline" }> = {
  draft: { label: "草稿", variant: "secondary" },
  pending_review: { label: "待审核", variant: "amber" },
  published: { label: "已发布", variant: "success" },
  rejected: { label: "已驳回", variant: "danger" },
  closed: { label: "已关闭", variant: "outline" },
};

export const AUDIT_ACTION_LABELS: Record<string, string> = {
  approve: "审核通过",
  reject: "驳回",
  suspend: "封禁并级联下架",
  restore: "恢复",
  close: "关闭",
  confirm: "采信反馈",
  dismiss: "忽略反馈",
};
