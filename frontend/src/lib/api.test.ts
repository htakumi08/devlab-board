import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";

import { apiFetch, CsrfTokenError } from "./api";

describe("apiFetch", () => {
  const mockFetch = vi.fn<typeof fetch>();

  beforeEach(() => {
    mockFetch.mockReset();
    vi.stubGlobal("fetch", mockFetch);
  });

  afterEach(() => vi.unstubAllGlobals());

  // テスト内容: GETは従来どおりCSRF取得を挟まず送る。
  // 必要な理由: 読み取りAPIの契約と余分な認証呼び出しを増やさないため。
  test("keeps GET requests unchanged", async () => {
    mockFetch.mockResolvedValue(new Response(null, { status: 200 }));
    await apiFetch("/api/dashboard");

    expect(mockFetch).toHaveBeenCalledTimes(1);
    expect(mockFetch.mock.calls[0][1]).toMatchObject({ credentials: "include" });
    expect(new Headers(mockFetch.mock.calls[0][1]?.headers).has("X-CSRF-TOKEN")).toBe(false);
  });

  // テスト内容: 各更新前に最新トークンをno-storeで取得し、更新要求に付与する。
  // 必要な理由: ログイン時にローテーションされるトークンを再利用しないため。
  test("fetches a fresh CSRF token for every mutation", async () => {
    mockFetch
      .mockResolvedValueOnce(Response.json({ token: "fresh-token" }))
      .mockResolvedValueOnce(new Response(null, { status: 200 }));

    await apiFetch("/api/auth/login", { method: "POST", body: "{}" });

    expect(mockFetch).toHaveBeenNthCalledWith(1, "http://localhost:30102/api/auth/csrf", {
      credentials: "include",
      cache: "no-store",
    });
    const mutation = mockFetch.mock.calls[1][1];
    expect(new Headers(mutation?.headers).get("X-CSRF-TOKEN")).toBe("fresh-token");
    expect(mutation).toMatchObject({ method: "POST", credentials: "include" });
  });

  // テスト内容: CSRF取得が失敗した場合は更新要求自体を送らない。
  // 必要な理由: token取得失敗で認証状態が部分的に変化するのを防ぐため。
  test("rejects mutations without sending them when CSRF retrieval fails", async () => {
    mockFetch.mockResolvedValue(new Response(null, { status: 503 }));

    await expect(apiFetch("/api/auth/logout", { method: "POST" })).rejects.toBeInstanceOf(CsrfTokenError);
    expect(mockFetch).toHaveBeenCalledTimes(1);
  });
});
