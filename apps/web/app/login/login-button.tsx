"use client";

import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { useAuth } from "@/lib/auth-context";

export function LoginButton() {
  const { state, signInWithGoogle } = useAuth();
  const router = useRouter();
  const [failed, setFailed] = useState(false);
  // このbuttonでloginしている最中か。そのときの移動先は handleClick が決める
  const signingIn = useRef(false);

  // すでにlogin済みでこの画面を開いたときは、homeへ移動する
  useEffect(() => {
    if (state.status === "signed-in" && !signingIn.current) {
      router.replace("/");
    }
  }, [state.status, router]);

  async function handleClick() {
    setFailed(false);
    signingIn.current = true;
    try {
      const isNewUser = await signInWithGoogle();
      // 初めてのloginの直後だけ、最初のBeatの登録へ（スキップ可）
      router.replace(isNewUser ? "/onboarding" : "/");
    } catch (err) {
      // popupを閉じた場合もここに来る
      console.error(err);
      signingIn.current = false;
      setFailed(true);
    }
  }

  return (
    <div className="flex flex-col gap-2">
      <button
        type="button"
        onClick={handleClick}
        disabled={state.status !== "signed-out"}
        className="self-start rounded-md bg-accent px-4 py-2 font-medium text-background disabled:opacity-50"
      >
        Googleでlogin
      </button>
      {failed && (
        <p className="text-sm text-muted">
          loginできませんでした。もう一度試してください。
        </p>
      )}
    </div>
  );
}
