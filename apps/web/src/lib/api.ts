import type {
  Company,
  CompanyDetailResponse,
  JobDetailResponse,
  JobListResponse,
  JobMetaResponse,
} from "@/types";

export const API_BASE =
  typeof window === "undefined"
    ? process.env.API_INTERNAL_URL || process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080"
    : process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

async function fetchJSON<T>(path: string, init?: RequestInit & { next?: { revalidate?: number } }): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...(init?.headers || {}),
    },
  });
  const body = await res.json().catch(() => ({}));
  if (!res.ok) {
    const msg = body?.error?.message || `请求失败 (${res.status})`;
    throw new Error(msg);
  }
  return body.data as T;
}

export async function fetchJobs(params: Record<string, string | undefined>): Promise<JobListResponse> {
  const sp = new URLSearchParams();
  Object.entries(params).forEach(([k, v]) => {
    if (v && v.trim() !== "") sp.set(k, v.trim());
  });
  const qs = sp.toString();
  try {
    return await fetchJSON<JobListResponse>(`/api/v1/jobs${qs ? `?${qs}` : ""}`, {
      next: { revalidate: 30 },
    });
  } catch {
    return { items: [], total: 0, page: 1, page_size: 20 };
  }
}

export async function fetchJobsMeta(): Promise<JobMetaResponse> {
  try {
    return await fetchJSON<JobMetaResponse>("/api/v1/jobs/meta", {
      next: { revalidate: 60 },
    });
  } catch {
    return { categories: [], work_modes: [], top_tags: [] };
  }
}

export async function fetchJobBySlug(slug: string): Promise<JobDetailResponse | null> {
  try {
    return await fetchJSON<JobDetailResponse>(`/api/v1/jobs/${encodeURIComponent(slug)}`, {
      next: { revalidate: 60 },
    });
  } catch {
    return null;
  }
}

export async function fetchCompanies(params?: { q?: string; verify_status?: string }): Promise<{ items: Company[] }> {
  const sp = new URLSearchParams();
  if (params?.q) sp.set("q", params.q);
  if (params?.verify_status) sp.set("verify_status", params.verify_status);
  const qs = sp.toString();
  try {
    return await fetchJSON<{ items: Company[] }>(`/api/v1/companies${qs ? `?${qs}` : ""}`, {
      next: { revalidate: 60 },
    });
  } catch {
    return { items: [] };
  }
}

export async function fetchCompanyBySlug(slug: string): Promise<CompanyDetailResponse | null> {
  try {
    return await fetchJSON<CompanyDetailResponse>(`/api/v1/companies/${encodeURIComponent(slug)}`, {
      next: { revalidate: 60 },
    });
  } catch {
    return null;
  }
}

export function clientHeaders(token?: string | null): Record<string, string> {
  const h: Record<string, string> = { "Content-Type": "application/json" };
  if (token) h.Authorization = `Bearer ${token}`;
  return h;
}
