"use client";

import { useRouter } from "next/navigation";
import { BeatUploadForm } from "@/components/beat-upload-form";

// 2曲目以降の登録（Flow B）。保存後はLibraryで登録したBeatを強調する
export function NewBeat() {
  const router = useRouter();

  return (
    <section className="flex flex-col gap-4">
      <h1 className="text-2xl font-semibold">Beatを追加</h1>
      <BeatUploadForm
        onUploaded={(beat) => router.push(`/beats?new=${beat.id}`)}
      />
    </section>
  );
}
