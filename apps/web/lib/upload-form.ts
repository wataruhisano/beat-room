// フォームの入力からAPIへ送るものを作る、純粋な関数（画面から切り離してtestする）。
// components/beat-upload-form.tsx が使う。仕様は upload-form.test.ts

export const maxTitleLength = 200;

// titleFromFilename はfile名から拡張子を除き、titleの候補にする。
// 例: "Night Drive v2.mp3" → "Night Drive v2"。先頭の . は拡張子とみなさない
export function titleFromFilename(filename: string): string {
  const lastDotIndex = filename.lastIndexOf(".");
  if (lastDotIndex > 0) {
    filename = filename.slice(0, lastDotIndex);
  }
  filename = filename.trim();
  if (filename.length > maxTitleLength) {
    filename = filename.slice(0, maxTitleLength);
  }
  return filename;
}

export type UploadInput = {
  file: File;
  title: string;
  bpm: string; // 入力欄の文字のまま。空なら未設定
  musicalKey: string; // 空なら未設定
};

// buildUploadForm はAPIへ送る multipart/form-data の中身を作る。
// 欄の名前はGo APIの readUploadForm（beat_handlers.go）と同じ。任意の欄は空なら送らない
export function buildUploadForm(input: UploadInput): FormData {
  const form = new FormData();
  form.append("file", input.file);
  form.append("title", input.title);
  const bpm = input.bpm.trim();
  if (bpm !== "") {
    form.append("bpm", bpm);
  }
  if (input.musicalKey !== "") {
    form.append("musical_key", input.musicalKey);
  }
  return form;
}
