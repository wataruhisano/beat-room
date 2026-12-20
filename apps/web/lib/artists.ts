import { apiFetch } from "./api";

// Go APIのArtistのJSONと同じ形（apps/api/artist_handlers.go）

export type ContactType = "instagram" | "discord" | "email" | "other";

export type Contact = {
  type: ContactType;
  value: string;
  is_primary: boolean;
};

export type Artist = {
  id: string;
  display_name: string;
  notes: string;
  archived_at: string | null;
  created_at: string;
  updated_at: string;
  contacts: Contact[];
};

export type ArtistSummary = {
  id: string;
  display_name: string;
  archived_at: string | null;
  created_at: string;
  primary_contact: { type: ContactType; value: string } | null;
};

// 作成・編集で送る内容
export type ArtistInput = {
  display_name: string;
  notes: string;
  contacts: Contact[];
};

// 400のとき、APIが返す「どの項目が、なぜだめか」。例: {"contacts.1.value": "invalid"}
export type FieldErrors = Record<string, string>;

export class ArtistValidationError extends Error {
  constructor(public readonly fields: FieldErrors) {
    super("invalid artist");
    this.name = "ArtistValidationError";
  }
}

export class ArtistNotFoundError extends Error {
  constructor() {
    super("artist not found");
    this.name = "ArtistNotFoundError";
  }
}

export const contactTypeLabels: Record<ContactType, string> = {
  instagram: "Instagram",
  discord: "Discord",
  email: "Email",
  other: "Other",
};

async function readArtistResponse(res: Response): Promise<Artist> {
  if (res.status === 404) {
    throw new ArtistNotFoundError();
  }
  if (res.status === 400) {
    const body: { errors?: FieldErrors } = await res.json();
    throw new ArtistValidationError(body.errors ?? {});
  }
  if (!res.ok) {
    throw new Error(`artist request failed: ${res.status}`);
  }
  return res.json();
}

export type ListArtistsOptions = {
  query: string;
  sort: "created" | "name";
  archived: boolean;
};

export async function listArtists(
  options: ListArtistsOptions,
): Promise<ArtistSummary[]> {
  const params = new URLSearchParams();
  if (options.query.trim() !== "") {
    params.set("q", options.query.trim());
  }
  if (options.sort === "name") {
    params.set("sort", "name");
  }
  if (options.archived) {
    params.set("archived", "true");
  }
  const qs = params.toString();
  const res = await apiFetch(`/artists${qs ? `?${qs}` : ""}`);
  if (!res.ok) {
    throw new Error(`list artists failed: ${res.status}`);
  }
  const body: { artists: ArtistSummary[] } = await res.json();
  return body.artists;
}

export async function getArtist(id: string): Promise<Artist> {
  return readArtistResponse(
    await apiFetch(`/artists/${encodeURIComponent(id)}`),
  );
}

export async function createArtist(input: ArtistInput): Promise<Artist> {
  return readArtistResponse(
    await apiFetch("/artists", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(input),
    }),
  );
}

export async function updateArtist(
  id: string,
  input: ArtistInput,
): Promise<Artist> {
  return readArtistResponse(
    await apiFetch(`/artists/${encodeURIComponent(id)}`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(input),
    }),
  );
}

export async function archiveArtist(id: string): Promise<Artist> {
  return readArtistResponse(
    await apiFetch(`/artists/${encodeURIComponent(id)}/archive`, {
      method: "POST",
    }),
  );
}

export async function restoreArtist(id: string): Promise<Artist> {
  return readArtistResponse(
    await apiFetch(`/artists/${encodeURIComponent(id)}/restore`, {
      method: "POST",
    }),
  );
}
