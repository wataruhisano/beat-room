"use client";

import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { BeatNotFoundError, getBeat, type Beat } from "@/lib/beats";

export type BeatState =
  | { status: "loading" }
  | { status: "ok"; beat: Beat }
  | { status: "not-found" }
  | { status: "error" };

// useBeat はURLの [id] を読み、そのBeatをAPIから取ってくる。
// 他人のBeatでも存在しないIDでも、APIは同じ404を返す（tenant isolation）
export function useBeat() {
  const { id } = useParams<{ id: string }>();
  const [state, setState] = useState<BeatState>({ status: "loading" });

  useEffect(() => {
    let ignore = false;
    async function load() {
      try {
        const beat = await getBeat(id);
        if (!ignore) {
          setState({ status: "ok", beat });
        }
      } catch (err) {
        if (ignore) {
          return;
        }
        if (err instanceof BeatNotFoundError) {
          setState({ status: "not-found" });
        } else {
          console.error(err);
          setState({ status: "error" });
        }
      }
    }
    load();
    return () => {
      ignore = true;
    };
  }, [id]);

  return { id, state, setState };
}
