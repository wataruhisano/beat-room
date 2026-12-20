"use client";

import Link from "next/link";
import { useState } from "react";
import { archiveArtist, contactTypeLabels, restoreArtist } from "@/lib/artists";
import { ArtistStatus } from "./artist-status";
import { useArtist } from "./use-artist";

export function ArtistDetail() {
  const { id, state, setState } = useArtist();
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);

  if (state.status !== "ok") {
    return <ArtistStatus state={state} />;
  }
  const { artist } = state;
  const archived = artist.archived_at !== null;

  // archive / restore。どちらも物理削除はしない（履歴保持）
  async function toggleArchive() {
    if (
      !archived &&
      !window.confirm(
        `${artist.display_name} をarchiveしますか？一覧から隠れますが、データは残り、あとで戻せます。`,
      )
    ) {
      return;
    }
    setBusy(true);
    setFailed(false);
    try {
      const next = archived ? await restoreArtist(id) : await archiveArtist(id);
      setState({ status: "ok", artist: next });
    } catch (err) {
      console.error(err);
      setFailed(true);
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="flex flex-col gap-6">
      <Link href="/artists" className="text-sm text-muted">
        ← Artists
      </Link>
      <div className="flex flex-wrap items-center gap-3">
        <h1 className="text-2xl font-semibold break-all">
          {artist.display_name}
        </h1>
        {archived && (
          <span className="rounded-md border border-muted px-2 py-0.5 text-xs text-muted">
            archive済み
          </span>
        )}
      </div>

      <div className="flex flex-col gap-2">
        <h2 className="text-sm text-muted">連絡先</h2>
        <ul className="flex flex-col gap-1">
          {artist.contacts.map((contact) => (
            <li key={`${contact.type}:${contact.value}`} className="break-all">
              {contactTypeLabels[contact.type]}: {contact.value}
              {contact.is_primary && (
                <span className="ml-2 text-xs text-accent">主要</span>
              )}
            </li>
          ))}
        </ul>
      </div>

      {artist.notes !== "" && (
        <div className="flex flex-col gap-2">
          <h2 className="text-sm text-muted">notes</h2>
          <p className="whitespace-pre-wrap break-all">{artist.notes}</p>
        </div>
      )}

      {failed && (
        <p className="text-sm text-muted">
          変更できませんでした。もう一度試してください。
        </p>
      )}
      <div className="flex gap-3">
        <Link
          href={`/artists/${id}/edit`}
          className="rounded-md bg-accent px-4 py-2 text-sm font-medium text-background"
        >
          編集
        </Link>
        <button
          type="button"
          onClick={toggleArchive}
          disabled={busy}
          className="rounded-md border border-muted px-4 py-2 text-sm disabled:opacity-50"
        >
          {archived ? "archiveから戻す" : "archive"}
        </button>
      </div>
    </section>
  );
}
