import { apiFetch } from "./api";

// Go APIのBeatのJSONと同じ形（apps/api/beat_handlers.go）

export type Beat = {
  id: string;
  title: string;
  bpm: number | null;
  musical_key: string | null;
  duration_ms: number;
  original_filename: string;
  byte_size: number;
  archived_at: string | null;
  created_at: string;
  updated_at: string;
};

// 編集で送る内容（MP3は差し替えない）
export type BeatMetaInput = {
  title: string;
  bpm: number | null;
  musical_key: string | null;
};

// 400のとき、APIが返す「どの欄が、なぜだめか」。例: {"file": "not_mp3"}
export type BeatFieldErrors = Record<string, string>;

export class BeatValidationError extends Error {
  constructor(public readonly fields: BeatFieldErrors) {
    super("invalid beat");
    this.name = "BeatValidationError";
  }
}

export class BeatNotFoundError extends Error {
  constructor() {
    super("beat not found");
    this.name = "BeatNotFoundError";
  }
}

// 24 keyのcanonical表記（ADR 0014）。APIとDBのlistと同じ
export const musicalKeys = [
  "C",
  "C#",
  "D",
  "D#",
  "E",
  "F",
  "F#",
  "G",
  "G#",
  "A",
  "A#",
  "B",
  "Cm",
  "C#m",
  "Dm",
  "D#m",
  "Em",
  "Fm",
  "F#m",
  "Gm",
  "G#m",
  "Am",
  "A#m",
  "Bm",
] as const;

// 受け付けるMP3の条件（ADR 0013）。最終的な判定はAPIが行う。
// 画面では、送る前に分かる「大きすぎる」だけを先に知らせる
export const maxUploadBytes = 20 * 1024 * 1024;

async function readBeatResponse(res: Response): Promise<Beat> {
  if (res.status === 404) {
    throw new BeatNotFoundError();
  }
  if (res.status === 400) {
    const body: { errors?: BeatFieldErrors } = await res.json();
    throw new BeatValidationError(body.errors ?? {});
  }
  if (!res.ok) {
    throw new Error(`beat request failed: ${res.status}`);
  }
  return res.json();
}

export async function listBeats(archived: boolean): Promise<Beat[]> {
  const res = await apiFetch(`/beats${archived ? "?archived=true" : ""}`);
  if (!res.ok) {
    throw new Error(`list beats failed: ${res.status}`);
  }
  const body: { beats: Beat[] } = await res.json();
  return body.beats;
}

export async function getBeat(id: string): Promise<Beat> {
  return readBeatResponse(await apiFetch(`/beats/${encodeURIComponent(id)}`));
}

// uploadBeat はMP3とtitleなどをmultipart/form-dataで送る。
// Content-Typeは書かない。FormDataを渡すと、browserが区切り線付きで自動で付ける
export async function uploadBeat(form: FormData): Promise<Beat> {
  return readBeatResponse(
    await apiFetch("/beats", { method: "POST", body: form }),
  );
}

export async function updateBeat(
  id: string,
  input: BeatMetaInput,
): Promise<Beat> {
  return readBeatResponse(
    await apiFetch(`/beats/${encodeURIComponent(id)}`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(input),
    }),
  );
}

export async function archiveBeat(id: string): Promise<Beat> {
  return readBeatResponse(
    await apiFetch(`/beats/${encodeURIComponent(id)}/archive`, {
      method: "POST",
    }),
  );
}

export async function restoreBeat(id: string): Promise<Beat> {
  return readBeatResponse(
    await apiFetch(`/beats/${encodeURIComponent(id)}/restore`, {
      method: "POST",
    }),
  );
}

// 表示用: 125000 → "2:05"
export function formatDuration(ms: number): string {
  const total = Math.round(ms / 1000);
  const minutes = Math.floor(total / 60);
  const seconds = total % 60;
  return `${minutes}:${seconds.toString().padStart(2, "0")}`;
}

// 表示用: 5242880 → "5.0 MB"
export function formatBytes(bytes: number): string {
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}
