"use client";

import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { ArtistNotFoundError, getArtist, type Artist } from "@/lib/artists";

export type ArtistState =
  | { status: "loading" }
  | { status: "ok"; artist: Artist }
  | { status: "not-found" }
  | { status: "error" };

// useArtist はURLの [id] を読み、そのArtistをAPIから取ってくる。
// 他人のArtistでも存在しないIDでも、APIは同じ404を返す（tenant isolation）
export function useArtist() {
  const { id } = useParams<{ id: string }>();
  const [state, setState] = useState<ArtistState>({ status: "loading" });

  useEffect(() => {
    let ignore = false;

    async function load() {
      try {
        const artist = await getArtist(id);
        if (!ignore) {
          setState({ status: "ok", artist });
        }
      } catch (err) {
        if (ignore) {
          return;
        }
        if (err instanceof ArtistNotFoundError) {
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
