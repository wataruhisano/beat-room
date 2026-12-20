"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { ArtistForm } from "@/components/artist-form";
import { updateArtist } from "@/lib/artists";
import { ArtistStatus } from "../artist-status";
import { useArtist } from "../use-artist";

export function EditArtist() {
  const router = useRouter();
  const { id, state } = useArtist();

  if (state.status !== "ok") {
    return <ArtistStatus state={state} />;
  }
  const { artist } = state;

  return (
    <section className="flex flex-col gap-4">
      <Link href={`/artists/${id}`} className="text-sm text-muted">
        ← {artist.display_name}
      </Link>
      <h1 className="text-2xl font-semibold">Artistを編集</h1>
      <ArtistForm
        initial={{
          display_name: artist.display_name,
          notes: artist.notes,
          contacts: artist.contacts,
        }}
        submitLabel="保存する"
        onSubmit={async (input) => {
          // 連絡先は丸ごと置き換え（ADR 0016）
          await updateArtist(id, input);
          router.push(`/artists/${id}`);
        }}
      />
    </section>
  );
}
