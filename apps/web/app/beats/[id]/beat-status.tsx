import Link from "next/link";
import type { BeatState } from "./use-beat";

// BeatStatus はBeatがまだ表示できないとき（読み込み中・見つからない・失敗）の表示
export function BeatStatus({
  state,
}: {
  state: Exclude<BeatState, { status: "ok" }>;
}) {
  if (state.status === "loading") {
    return <p className="text-muted">読み込み中...</p>;
  }
  return (
    <section className="flex flex-col gap-3">
      <p className="text-muted">
        {state.status === "not-found"
          ? "このBeatは見つかりませんでした。"
          : "Beatを取得できませんでした。"}
      </p>
      <Link href="/beats" className="text-sm text-accent">
        Libraryへ戻る
      </Link>
    </section>
  );
}
