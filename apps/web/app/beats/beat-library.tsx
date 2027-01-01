"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import { formatDuration, listBeats, type Beat } from "@/lib/beats";

type ListState =
  { status: "loading" } | { status: "ok"; beats: Beat[] } | { status: "error" };

// BeatLibrary は自分のBeatの一覧（簡易版。検索・絞り込み・tagsはslice 4）。
// ?new={id} 付きで開くと、登録したばかりのBeatを強調し、次の一歩を案内する（Flow A）
export function BeatLibrary() {
  const newId = useSearchParams().get("new");
  const [archived, setArchived] = useState(false);
  const [list, setList] = useState<ListState>({ status: "loading" });

  useEffect(() => {
    let ignore = false;
    async function load() {
      try {
        const beats = await listBeats(archived);
        if (!ignore) {
          setList({ status: "ok", beats });
        }
      } catch (err) {
        console.error(err);
        if (!ignore) {
          setList({ status: "error" });
        }
      }
    }
    load();
    return () => {
      ignore = true;
    };
  }, [archived]);

  const empty = list.status === "ok" && list.beats.length === 0;

  return (
    <section className="flex flex-col gap-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Library</h1>
        <Link
          href="/beats/new"
          className="rounded-md bg-accent px-4 py-2 text-sm font-medium text-background"
        >
          + Beatを追加
        </Link>
      </div>

      {newId && (
        <div className="flex flex-col gap-2 rounded-md border border-accent p-4">
          <p>Beatを登録しました。</p>
          <p className="text-sm text-muted">
            次は、Beatを送る相手のArtistを登録しましょう。
          </p>
          <Link href="/artists/new" className="self-start text-sm text-accent">
            Artistを登録する →
          </Link>
        </div>
      )}

      <label className="flex items-center gap-1 self-start text-sm">
        <input
          type="checkbox"
          checked={archived}
          onChange={(e) => setArchived(e.target.checked)}
        />
        archive済みを表示
      </label>

      {list.status === "loading" && <p className="text-muted">読み込み中...</p>}
      {list.status === "error" && (
        <p className="text-muted">一覧を取得できませんでした。</p>
      )}

      {empty && archived && (
        <p className="text-muted">archive済みのBeatはありません。</p>
      )}
      {/* Beatが0件のときは、大きなupload導線を出す（onboardingをスキップした人向け） */}
      {empty && !archived && (
        <Link
          href="/beats/new"
          className="flex flex-col items-center gap-2 rounded-lg border border-dashed border-muted p-10 text-center"
        >
          <span className="text-lg font-medium">最初のBeatを登録する</span>
          <span className="text-sm text-muted">
            MP3を1曲選ぶだけで始められます
          </span>
        </Link>
      )}

      {list.status === "ok" && list.beats.length > 0 && (
        <ul className="flex flex-col gap-2">
          {list.beats.map((beat) => (
            <li key={beat.id}>
              <Link
                href={`/beats/${beat.id}`}
                className={`flex flex-wrap items-center gap-x-4 gap-y-1 rounded-md bg-surface p-3 ${
                  beat.id === newId ? "ring-2 ring-accent" : ""
                }`}
              >
                <span className="min-w-0 flex-1 font-medium break-all">
                  {beat.title}
                </span>
                <span className="text-sm text-muted">
                  {[
                    beat.bpm !== null ? `${beat.bpm} BPM` : null,
                    beat.musical_key,
                    formatDuration(beat.duration_ms),
                  ]
                    .filter(Boolean)
                    .join(" · ")}
                </span>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
