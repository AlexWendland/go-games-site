const BASE_URL = "";

export function apiFetch(path: string, init?: RequestInit): Promise<Response> {
  return fetch(`${BASE_URL}${path}`, init);
}

export function getWsUrl(path: string): string {
  return window.location.origin.replace(/^http/, "ws") + path;
}
