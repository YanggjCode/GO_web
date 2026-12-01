const tokenKey = "demo-token";

export function getToken(): string {
  return localStorage.getItem(tokenKey) || "";
}

export function setToken(value: string): void {
  localStorage.setItem(tokenKey, value);
}

export function clearToken(): void {
  localStorage.removeItem(tokenKey);
}
