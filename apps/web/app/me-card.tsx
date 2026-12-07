"use client";

import { useEffect, useState } from "react";
import { apiFetch } from "@/lib/api";
import { useAuth } from "@/lib/auth-context";

type MeState =
  | { status: "loading" }
  | { status: "ok"; userId: string }
  | { status: "error" };

// MeCard はGo APIの GET /me を呼び、自分の users.id を表示する（slice 1の確認用）
export function MeCard() {
  const { signOut } = useAuth();
  const [me, setMe] = useState<MeState>({ status: "loading" });

  useEffect(() => {
    // 画面が先に消えたら、届いた結果を捨てる
    let ignore = false;

    async function load() {
      try {
        const res = await apiFetch("/me");
        if (!res.ok) {
          throw new Error(`GET /me failed: ${res.status}`);
        }
        const body: { user_id: string } = await res.json();
        if (!ignore) {
          setMe({ status: "ok", userId: body.user_id });
        }
      } catch (err) {
        console.error(err);
        if (!ignore) {
          setMe({ status: "error" });
        }
      }
    }

    load();
    return () => {
      ignore = true;
    };
  }, []);

  return (
    <section className="flex flex-col gap-4 rounded-lg bg-surface p-6">
      {me.status === "loading" && <p className="text-muted">読み込み中...</p>}
      {me.status === "error" && (
        <p className="text-muted">user情報を取得できませんでした。</p>
      )}
      {me.status === "ok" && (
        <p>
          <span className="text-muted">あなたのusers.id: </span>
          <code className="break-all">{me.userId}</code>
        </p>
      )}
      <button
        type="button"
        onClick={signOut}
        className="self-start rounded-md border border-muted px-4 py-2 text-sm"
      >
        logout
      </button>
    </section>
  );
}
