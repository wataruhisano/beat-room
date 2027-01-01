"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { BeatUploadForm } from "@/components/beat-upload-form";

// 初めてloginした直後だけ表示する、最初のBeatの登録（Flow A、ADR 0017）。
// スキップするとLibraryへ。完了の記録はDBに持たない
export function Onboarding() {
  const router = useRouter();

  return (
    <section className="flex flex-col gap-4">
      <h1 className="text-2xl font-semibold">ようこそ</h1>
      <p className="text-muted">
        まず、送りたいBeatを1曲登録しましょう。titleはfile名から自動で入ります。
      </p>
      <BeatUploadForm
        onUploaded={(beat) => router.replace(`/beats?new=${beat.id}`)}
      />
      <Link href="/beats" className="self-start text-sm text-muted">
        あとで登録する（スキップ）
      </Link>
    </section>
  );
}
