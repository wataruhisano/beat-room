"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import {
  contactTypeLabels,
  listArtists,
  type ArtistSummary,
  type ListArtistsOptions,
} from "@/lib/artists";

type ListState =
  | { status: "loading" }
  | { status: "ok"; artists: ArtistSummary[] }
  | { status: "error" };

// ArtistList は自分のArtist一覧。検索・並び替え・archive済みの切り替えができる（ADR 0016）
export function ArtistList() {
  const [options, setOptions] = useState<ListArtistsOptions>({
    query: "",
    sort: "created",
    archived: false,
  });
  const [list, setList] = useState<ListState>({ status: "loading" });

  // options が変わるたびに一覧を取り直す
  useEffect(() => {
    let ignore = false;
    // 入力のたびにAPIを呼ばないよう、打ち終わって300ms待ってから取りに行く
    const timer = setTimeout(async () => {
      try {
        const artists = await listArtists(options);
        if (!ignore) {
          setList({ status: "ok", artists });
        }
      } catch (err) {
        console.error(err);
        if (!ignore) {
          setList({ status: "error" });
        }
      }
    }, 300);
    return () => {
      ignore = true;
      clearTimeout(timer);
    };
  }, [options]);

  return (
    <section className="flex flex-col gap-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Artists</h1>
        <Link
          href="/artists/new"
          className="rounded-md bg-accent px-4 py-2 text-sm font-medium text-background"
        >
          + Artistを追加
        </Link>
      </div>

      <div className="flex flex-wrap items-center gap-3">
        <input
          type="search"
          aria-label="名前か連絡先で検索"
          placeholder="名前か連絡先で検索"
          value={options.query}
          onChange={(e) => setOptions({ ...options, query: e.target.value })}
          className="min-w-0 flex-1 rounded-md bg-surface px-3 py-2"
        />
        <select
          aria-label="並び順"
          value={options.sort}
          onChange={(e) =>
            setOptions({
              ...options,
              sort: e.target.value as ListArtistsOptions["sort"],
            })
          }
          className="rounded-md bg-surface px-2 py-2"
        >
          <option value="created">追加が新しい順</option>
          <option value="name">名前順</option>
        </select>
        <label className="flex items-center gap-1 text-sm">
          <input
            type="checkbox"
            checked={options.archived}
            onChange={(e) =>
              setOptions({ ...options, archived: e.target.checked })
            }
          />
          archive済みを表示
        </label>
      </div>

      {list.status === "loading" && <p className="text-muted">読み込み中...</p>}
      {list.status === "error" && (
        <p className="text-muted">一覧を取得できませんでした。</p>
      )}
      {list.status === "ok" && list.artists.length === 0 && (
        <p className="text-muted">
          {options.query.trim() !== ""
            ? "該当するArtistはいません。"
            : options.archived
              ? "archive済みのArtistはいません。"
              : "まだArtistがいません。最初のArtistを追加しましょう。"}
        </p>
      )}
      {list.status === "ok" && list.artists.length > 0 && (
        <ul className="flex flex-col gap-2">
          {list.artists.map((artist) => (
            <li key={artist.id}>
              <Link
                href={`/artists/${artist.id}`}
                className="flex flex-col gap-1 rounded-md bg-surface p-3"
              >
                <span className="font-medium">{artist.display_name}</span>
                {artist.primary_contact && (
                  <span className="text-sm text-muted">
                    {contactTypeLabels[artist.primary_contact.type]}:{" "}
                    {artist.primary_contact.value}
                  </span>
                )}
              </Link>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
