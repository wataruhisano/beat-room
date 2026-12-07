"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";
import { useAuth } from "@/lib/auth-context";

// RequireAuth はloginしている人にだけ中身を見せる。
// loginしていなければ /login へ移動する。
// これは画面の出し分けにすぎない。dataを守るのはGo APIのwithAuth（ADR 0011）。
export function RequireAuth({ children }: { children: React.ReactNode }) {
  const { state } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (state.status === "signed-out") {
      router.replace("/login");
    }
  }, [state.status, router]);

  if (state.status !== "signed-in") {
    return <p className="text-muted">確認中...</p>;
  }
  return children;
}
