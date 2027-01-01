"use client";

import { useState } from "react";
import {
  BeatValidationError,
  maxUploadBytes,
  uploadBeat,
  type Beat,
  type BeatFieldErrors,
} from "@/lib/beats";
import { buildUploadForm, titleFromFilename } from "@/lib/upload-form";
import {
  BeatFields,
  FieldError,
  fileMessage,
  type BeatFieldValues,
} from "./beat-fields";

type BeatUploadFormProps = {
  // 保存できたら呼ばれる。移動先は呼び出す側（新規追加 / onboarding）が決める
  onUploaded: (beat: Beat) => void;
};

// BeatUploadForm はMP3を選んでtitleなどを確かめ、保存する（Flow A / B）。
// 失敗しても選んだfileと入力値は残し、そのまま再試行できる
export function BeatUploadForm({ onUploaded }: BeatUploadFormProps) {
  const [file, setFile] = useState<File | null>(null);
  const [values, setValues] = useState<BeatFieldValues>({
    title: "",
    bpm: "",
    musicalKey: "",
  });
  // titleを利用者が自分で書き換えたか。書き換えていなければ、file名から入れ直してよい
  const [titleEdited, setTitleEdited] = useState(false);
  const [errors, setErrors] = useState<BeatFieldErrors>({});
  const [saving, setSaving] = useState(false);
  const [failed, setFailed] = useState(false);

  function handleFile(selected: File | null) {
    setFile(selected);
    setErrors((prev) => ({ ...prev, file: "" }));
    if (!selected) {
      return;
    }
    // 送る前に分かる「大きすぎる」だけは、ここで知らせる
    if (selected.size > maxUploadBytes) {
      setErrors((prev) => ({ ...prev, file: "too_large" }));
    }
    if (!titleEdited) {
      setValues((prev) => ({
        ...prev,
        title: titleFromFilename(selected.name),
      }));
    }
  }

  function handleValues(next: BeatFieldValues) {
    if (next.title !== values.title) {
      setTitleEdited(true);
    }
    setValues(next);
  }

  async function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!file) {
      setErrors({ file: "required" });
      return;
    }
    if (file.size > maxUploadBytes) {
      setErrors({ file: "too_large" });
      return;
    }
    setSaving(true);
    setFailed(false);
    setErrors({});
    try {
      const beat = await uploadBeat(
        buildUploadForm({
          file,
          title: values.title,
          bpm: values.bpm,
          musicalKey: values.musicalKey,
        }),
      );
      onUploaded(beat);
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
    <form onSubmit={handleSubmit} className="flex flex-col gap-6" noValidate>
      <label className="flex flex-col gap-1">
        <span className="text-sm">MP3 file（20MBまで、5秒〜10分）</span>
        <input
          type="file"
          accept=".mp3,audio/mpeg"
          onChange={(e) => handleFile(e.target.files?.[0] ?? null)}
          className="text-sm file:mr-3 file:rounded-md file:border-0 file:bg-surface file:px-3 file:py-2 file:text-foreground"
        />
        <FieldError text={fileMessage(errors.file || undefined)} />
      </label>

      <BeatFields values={values} errors={errors} onChange={handleValues} />

      {failed && (
        <p className="text-sm text-muted">
          uploadできませんでした。入力はそのままなので、もう一度試してください。
        </p>
      )}
      <button
        type="submit"
        disabled={saving}
        className="self-start rounded-md bg-accent px-4 py-2 font-medium text-background disabled:opacity-50"
      >
        {saving ? "upload中..." : "保存する"}
      </button>
    </form>
  );
}
