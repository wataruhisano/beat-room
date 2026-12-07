import { connection } from "next/server";
import { fetchApiStatus } from "@/lib/api-status";

// Server Component。Next.jsのserverからAPIの/healthzを確認する（Phase 0）。
// <Suspense>の中で使う。
export async function ApiStatusText() {
  await connection();
  const status = await fetchApiStatus(process.env.API_URL);
  return <p className="text-sm text-muted">API: {status}</p>;
}
