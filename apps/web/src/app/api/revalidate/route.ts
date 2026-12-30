import { revalidatePath } from "next/cache";
import { NextResponse } from "next/server";

export async function POST(req: Request) {
  const body = await req.json().catch(() => ({}));
  const expected = process.env.REVALIDATE_SECRET || "remotecn-revalidate-dev";
  if (body?.secret !== expected) {
    return NextResponse.json({ error: "unauthorized" }, { status: 401 });
  }
  const paths: string[] = Array.isArray(body?.paths) ? body.paths : ["/"];
  for (const p of paths) {
    if (typeof p === "string" && p.startsWith("/")) {
      revalidatePath(p);
    }
  }
  return NextResponse.json({ revalidated: paths });
}
