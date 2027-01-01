"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { BeatFields, type BeatFieldValues } from "@/components/beat-fields";
import {
  BeatValidationError,
  updateBeat,
  type Beat,
  type BeatFieldErrors,
} from "@/lib/beats";
import { BeatStatus } from "../beat-status";
import { useBeat } from "../use-beat";

export function EditBeat() {
  const { id, state } = useBeat();

  if (state.status !== "ok") {
    return <BeatStatus state={state} />;
  }
  return <EditBeatForm id={id} beat={state.beat} />;
}

// 読み込めたBeatを初期値にして、title・BPM・keyを編集する。MP3は差し替えない
function EditBeatForm({ id, beat }: { id: string; beat: Beat }) {
  const router = useRouter();
  const [values, setValues] = useState<BeatFieldValues>({
    title: beat.title,
    bpm: beat.bpm !== null ? String(beat.bpm) : "",
    musicalKey: beat.musical_key ?? "",
  });
  const [errors, setErrors] = useState<BeatFieldErrors>({});
  const [saving, setSaving] = useState(false);
  const [failed, setFailed] = useState(false);

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const bpm = values.bpm.trim();
    if (bpm !== "" && !/^\d+$/.test(bpm)) {
      setErrors({ bpm: "invalid" });
      return;
    }
    setSaving(true);
    setFailed(false);
    setErrors({});
    try {
      await updateBeat(id, {
        title: values.title,
        bpm: bpm === "" ? null : Number(bpm),
        musical_key: values.musicalKey === "" ? null : values.musicalKey,
      });
      router.push(`/beats/${id}`);
    } catch (err) {
      if (err instanceof BeatValidationError) {
        setErrors(err.fields);
      } else {
        console.error(err);
        setFailed(true);
      }
    } finally {
      setSaving(false);
    }
  }

  return (
    <section className="flex flex-col gap-4">
      <Link href={`/beats/${id}`} className="text-sm text-muted">
        ← {beat.title}
      </Link>
      <h1 className="text-2xl font-semibold">Beatを編集</h1>
      <form onSubmit={handleSubmit} className="flex flex-col gap-6" noValidate>
        <BeatFields values={values} errors={errors} onChange={setValues} />
        {failed && (
          <p className="text-sm text-muted">
            保存できませんでした。もう一度試してください。
          </p>
        )}
        <button
          type="submit"
          disabled={saving}
          className="self-start rounded-md bg-accent px-4 py-2 font-medium text-background disabled:opacity-50"
        >
          {saving ? "保存中..." : "保存する"}
        </button>
      </form>
    </section>
  );
}
