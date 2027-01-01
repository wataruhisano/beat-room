"use client";

import { musicalKeys } from "@/lib/beats";
import { maxTitleLength } from "@/lib/upload-form";

// APIの理由コードを、画面に出す文に変える
const errorMessages: Record<string, string> = {
  required: "入力してください",
  too_long: "長すぎます",
  invalid: "値が正しくありません",
};

const fileErrorMessages: Record<string, string> = {
  required: "MP3 fileを選んでください",
  not_mp3: "MP3として読めないfileです。MP3を選び直してください",
  too_large: "fileが大きすぎます（20MBまで）",
  too_short: "曲が短すぎます（5秒以上）",
  too_long: "曲が長すぎます（10分まで）",
};

export function fieldMessage(code: string | undefined): string | undefined {
  return code ? (errorMessages[code] ?? "入力を確認してください") : undefined;
}

export function fileMessage(code: string | undefined): string | undefined {
  return code
    ? (fileErrorMessages[code] ?? "fileを確認してください")
    : undefined;
}

export function FieldError({ text }: { text: string | undefined }) {
  if (!text) {
    return null;
  }
  return <span className="text-sm text-accent">{text}</span>;
}

export type BeatFieldValues = {
  title: string;
  bpm: string; // 入力欄の文字のまま。空なら未設定
  musicalKey: string; // 空なら未設定
};

type BeatFieldsProps = {
  values: BeatFieldValues;
  errors: Record<string, string>;
  onChange: (values: BeatFieldValues) => void;
};

// BeatFields はtitle、BPM、keyの入力欄。uploadと編集で共通
export function BeatFields({ values, errors, onChange }: BeatFieldsProps) {
  return (
    <>
      <label className="flex flex-col gap-1">
        <span className="text-sm">title（必須）</span>
        <input
          value={values.title}
          onChange={(e) => onChange({ ...values, title: e.target.value })}
          maxLength={maxTitleLength}
          className="rounded-md bg-surface px-3 py-2"
        />
        <FieldError text={fieldMessage(errors.title)} />
      </label>

      <div className="flex flex-wrap gap-4">
        <label className="flex flex-col gap-1">
          <span className="text-sm">BPM（任意、40〜250）</span>
          <input
            type="number"
            inputMode="numeric"
            min={40}
            max={250}
            value={values.bpm}
            onChange={(e) => onChange({ ...values, bpm: e.target.value })}
            className="w-32 rounded-md bg-surface px-3 py-2"
          />
          <FieldError text={fieldMessage(errors.bpm)} />
        </label>

        <label className="flex flex-col gap-1">
          <span className="text-sm">key（任意）</span>
          <select
            value={values.musicalKey}
            onChange={(e) =>
              onChange({ ...values, musicalKey: e.target.value })
            }
            className="w-32 rounded-md bg-surface px-2 py-2"
          >
            <option value="">未設定</option>
            {musicalKeys.map((key) => (
              <option key={key} value={key}>
                {key}
              </option>
            ))}
          </select>
          <FieldError text={fieldMessage(errors.musical_key)} />
        </label>
      </div>
    </>
  );
}
