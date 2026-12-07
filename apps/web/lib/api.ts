import { createApiFetch } from "./api-client";
import { getFirebaseAuth } from "./firebase";

// app全体で使う apiFetch。browserからGo APIを直接呼ぶ（ADR 0015）。
// tokenは毎回Firebaseから取り出す。期限（約1時間）が近ければSDKが自動で更新する。
export const apiFetch = createApiFetch(
  process.env.NEXT_PUBLIC_API_URL ?? "",
  async () => {
    const user = getFirebaseAuth().currentUser;
    return user ? user.getIdToken() : null;
  },
);
