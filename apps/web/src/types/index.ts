export interface JobListItem {
  id: number;
  company_id: number;
  slug: string;
  title: string;
  category: string;
  work_mode: string;
  source_type: "curated_direct" | "aggregated";
  salary_min: number;
  salary_max: number;
  salary_currency: string;
  salary_period: string;
  social_security_type: string;
  english_level: string;
  is_outsourcing: boolean;
  tags: string[];
  location_hint: string;
  experience_hint: string;
  summary: string;
  is_featured: boolean;
  featured_until?: string | null;
  risk_flag_count: number;
  verified_real_count: number;
  published_at?: string | null;
  company_slug: string;
  company_name: string;
  company_verify_status: string;
  company_trust_score: number;
  company_is_overseas: boolean;
  company_logo_url: string;
}

export interface JobDetail extends JobListItem {
  description_md: string;
  apply_type: "external_url" | "email" | "wechat";
  apply_target: string;
  extra: Record<string, unknown>;
  status: string;
  expires_at?: string | null;
  created_at: string;
  updated_at: string;
  company_legal_name: string;
  company_is_outsourcing_agency: boolean;
  company_website_url: string;
  company_size: string;
  company_industry: string;
  company_headquarters: string;
}

export interface FacetCount {
  key: string;
  count: number;
}

export interface ConfirmedFeedback {
  id: number;
  job_id: number;
  feedback_type: string;
  comment: string;
  created_at: string;
  reporter_name: string;
}

export interface JobListResponse {
  items: JobListItem[];
  total: number;
  page: number;
  page_size: number;
}

export interface JobMetaResponse {
  categories: FacetCount[];
  work_modes: FacetCount[];
  top_tags: FacetCount[];
}

export interface JobDetailResponse {
  job: JobDetail;
  feedback_summary: FacetCount[];
  feedbacks: ConfirmedFeedback[];
}

export interface Company {
  id: number;
  slug: string;
  name: string;
  legal_name: string;
  uscc?: string | null;
  business_license_url?: string;
  wechat_mp_url?: string;
  corporate_email?: string;
  contact_name?: string;
  contact_title?: string;
  is_overseas_entity: boolean;
  is_outsourcing_agency: boolean;
  verify_status: "pending" | "approved" | "rejected" | "suspended" | string;
  reject_reason?: string;
  trust_score: number;
  website_url: string;
  logo_url: string;
  description: string;
  company_size: string;
  industry: string;
  headquarters: string;
  profile_extra: Record<string, unknown>;
  open_jobs_count?: number;
  created_at?: string;
}

export interface EmployerJob {
  id: number;
  company_id: number;
  slug: string;
  title: string;
  category: string;
  work_mode: string;
  salary_min: number;
  salary_max: number;
  salary_currency: string;
  salary_period: string;
  social_security_type: string;
  english_level: string;
  is_outsourcing: boolean;
  tags: string[];
  location_hint: string;
  experience_hint: string;
  summary: string;
  description_md: string;
  apply_type: "external_url" | "email" | "wechat";
  apply_target: string;
  status: "draft" | "pending_review" | "published" | "rejected" | "closed";
  reject_reason: string;
  close_reason: string;
  updated_at: string;
  published_at?: string | null;
}

export interface AuditLogItem {
  id: number;
  operator_id: number;
  operator_name: string;
  target_type: "company" | "job" | "feedback";
  target_id: number;
  action: string;
  from_status: string;
  to_status: string;
  reason: string;
  created_at: string;
}

export interface CompanyDetailResponse {
  company: Company;
  jobs: JobListItem[];
}

export interface User {
  id: number;
  email?: string | null;
  display_name: string;
  role: "seeker" | "reviewer" | "admin";
  membership_tier: "free" | "pro";
  status: string;
  company?: {
    id: number;
    name: string;
    verify_status: string;
  } | null;
}
