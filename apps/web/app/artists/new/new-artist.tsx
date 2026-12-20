"use client";

import { useRouter } from "next/navigation";
import { ArtistForm } from "@/components/artist-form";
import { createArtist } from "@/lib/artists";
import { addContact } from "@/lib/contact-list";

export function NewArtist() {
  const router = useRouter();

  return (
    <section className="flex flex-col gap-4">
      <h1 className="text-2xl font-semibold">Artistを追加</h1>
      <ArtistForm
        // 連絡先は1件以上必須なので、最初から空の欄を1つ出しておく
        initial={{ display_name: "", notes: "", contacts: addContact([]) }}
        submitLabel="追加する"
        onSubmit={async (input) => {
          const artist = await createArtist(input);
          router.push(`/artists/${artist.id}`);
        }}
      />
    </section>
  );
}
