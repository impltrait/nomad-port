import type { MetadataRoute } from "next";
import { fetchJobs } from "@/lib/api";

const SITE_URL = process.env.NEXT_PUBLIC_SITE_URL || "http://localhost:3000";

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const { items } = await fetchJobs({ page_size: "50" });
  const jobUrls: MetadataRoute.Sitemap = items.map((j) => ({
    url: `${SITE_URL}/jobs/${j.slug}`,
    lastModified: j.published_at ? new Date(j.published_at) : new Date(),
    changeFrequency: "daily",
    priority: 0.8,
  }));

  return [
    { url: SITE_URL, changeFrequency: "hourly", priority: 1.0 },
    { url: `${SITE_URL}/companies`, changeFrequency: "daily", priority: 0.7 },
    { url: `${SITE_URL}/remote/backend`, changeFrequency: "hourly", priority: 0.85 },
    { url: `${SITE_URL}/remote/frontend`, changeFrequency: "hourly", priority: 0.85 },
    { url: `${SITE_URL}/remote/ai`, changeFrequency: "hourly", priority: 0.9 },
    { url: `${SITE_URL}/remote/fullstack`, changeFrequency: "hourly", priority: 0.85 },
    ...jobUrls,
  ];
}
