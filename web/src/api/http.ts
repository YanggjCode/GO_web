import axios, { type AxiosError } from "axios";

import { clearToken, getToken } from "@/api/token";

interface Envelope<T> {
  code: number;
  message: string;
  data?: T;
}

export const http = axios.create();

http.interceptors.request.use((config) => {
  const token = getToken();
  if (token) {
    config.headers.Authorization = "Bearer " + token;
  }
  return config;
});

http.interceptors.response.use(
  (resp) => {
    const payload = resp.data as Envelope<unknown>;
    if (payload.code >= 400) {
      return Promise.reject(new Error(payload.message || "请求失败"));
    }
    return payload.data as never;
  },
  (error: AxiosError<Envelope<unknown>>) => {
    const payload = error.response?.data;
    if (payload?.code === 401 || error.response?.status === 401) {
      clearToken();
      if (!window.location.pathname.startsWith("/login")) {
        window.location.assign("/login");
      }
    }
    return Promise.reject(new Error(payload?.message || error.message || "请求失败"));
  },
);

export function get<T>(url: string, params?: Record<string, string>): Promise<T> {
  return http.get(url, { params }) as Promise<T>;
}

export function post<T>(url: string, body?: unknown): Promise<T> {
  return http.post(url, body) as Promise<T>;
}

export function patch<T>(url: string, body?: unknown): Promise<T> {
  return http.patch(url, body) as Promise<T>;
}

export function del<T>(url: string): Promise<T> {
  return http.delete(url) as Promise<T>;
}
