const apiBaseUrl = import.meta.env.VITE_API_BASE_URL ?? "http://localhost:30102";

export class CsrfTokenError extends Error {
  constructor() {
    super("CSRF token could not be obtained");
    this.name = "CsrfTokenError";
  }
}

// 共通設定を付けてバックエンドAPIへリクエストする。
export async function apiFetch(path: string, init: RequestInit = {}) {
  const method = (init.method ?? "GET").toUpperCase();
  const headers = new Headers(init.headers);
  headers.set("Content-Type", "application/json");

  if (!["GET", "HEAD", "OPTIONS"].includes(method)) {
    let token: unknown;
    try {
      const csrfResponse = await fetch(`${apiBaseUrl}/api/auth/csrf`, {
        credentials: "include",
        cache: "no-store",
      });
      if (!csrfResponse.ok) throw new Error("CSRF request failed");
      token = (await csrfResponse.json() as { token?: unknown }).token;
    } catch {
      throw new CsrfTokenError();
    }
    if (typeof token !== "string" || token.length === 0) throw new CsrfTokenError();
    headers.set("X-CSRF-TOKEN", token);
  }

  return fetch(`${apiBaseUrl}${path}`, {
    ...init,
    credentials: "include",
    headers,
  });
}
