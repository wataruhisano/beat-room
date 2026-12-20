import Link from "next/link";
import type { ArtistState } from "./use-artist";

// ArtistStatus はArtistがまだ表示できないとき（読み込み中・見つからない・失敗）の表示
export function ArtistStatus({
  state,
}: {
  state: Exclude<ArtistState, { status: "ok" }>;
}) {
  if (state.status === "loading") {
    return <p className="text-muted">読み込み中...</p>;
  }
  return (
    <section className="flex flex-col gap-3">
      <p className="text-muted">
        {state.status === "not-found"
          ? "このArtistは見つかりませんでした。"
          : "Artistを取得できませんでした。"}
      </p>
      <Link href="/artists" className="text-sm text-accent">
        Artists一覧へ戻る
      </Link>
    </section>
  );
}
