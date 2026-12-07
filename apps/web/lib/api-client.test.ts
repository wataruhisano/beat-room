import { afterEach, describe, expect, it, vi } from "vitest";
import { createApiFetch, NotSignedInError } from "./api-client";

describe("createApiFetch", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  // fetchを偽物に差し替え、どう呼ばれたかを記録する
  function stubFetch(response = new Response("{}", { status: 200 })) {
    const fetchMock = vi.fn().mockResolvedValue(response);
    vi.stubGlobal("fetch", fetchMock);
    return fetchMock;
  }

  // 偽物のfetchが受け取った引数を取り出す
  function lastCall(fetchMock: ReturnType<typeof stubFetch>) {
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit];
    return { url, init, headers: new Headers(init.headers) };
  }

  it("sends the ID token as a Bearer token to baseURL + path", async () => {
    const fetchMock = stubFetch();
    const apiFetch = createApiFetch("http://api.test", async () => "token-123");

    await apiFetch("/me");

    expect(fetchMock).toHaveBeenCalledTimes(1);
    const { url, headers } = lastCall(fetchMock);
    expect(url).toBe("http://api.test/me");
    expect(headers.get("Authorization")).toBe("Bearer token-123");
  });

  it("keeps the method, body, and other headers given by the caller", async () => {
    const fetchMock = stubFetch();
    const apiFetch = createApiFetch("http://api.test", async () => "token-123");

    await apiFetch("/artists", {
      method: "POST",
      body: JSON.stringify({ display_name: "Kenji" }),
      headers: { "Content-Type": "application/json" },
    });

    const { init, headers } = lastCall(fetchMock);
    expect(init.method).toBe("POST");
    expect(init.body).toBe('{"display_name":"Kenji"}');
    expect(headers.get("Content-Type")).toBe("application/json");
    expect(headers.get("Authorization")).toBe("Bearer token-123");
  });

  it("returns the response as it is, including error statuses", async () => {
    const response = new Response('{"status":"unauthorized"}', { status: 401 });
    stubFetch(response);
    const apiFetch = createApiFetch("http://api.test", async () => "token-123");

    await expect(apiFetch("/me")).resolves.toBe(response);
  });

  it("throws NotSignedInError without calling the API when signed out", async () => {
    const fetchMock = stubFetch();
    const apiFetch = createApiFetch("http://api.test", async () => null);

    await expect(apiFetch("/me")).rejects.toBeInstanceOf(NotSignedInError);
    expect(fetchMock).not.toHaveBeenCalled();
  });
});
