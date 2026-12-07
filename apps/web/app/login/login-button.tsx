"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { useAuth } from "@/lib/auth-context";

export function LoginButton() {
  const { state, signInWithGoogle } = useAuth();
  const router = useRouter();
  const [failed, setFailed] = useState(false);

  // login済みなら（loginに成功した直後も含めて）homeへ移動する
  useEffect(() => {
    if (state.status === "signed-in") {
      router.replace("/");
    }
  }, [state.status, router]);

  async function handleClick() {
    setFailed(false);
    try {
      await signInWithGoogle();
    } catch (err) {
      // popupを閉じた場合もここに来る
      console.error(err);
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
