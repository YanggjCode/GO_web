import { get, post } from "@/api/http";

export interface UserInfo {
  username: string;
}

export interface LoginResult {
  token: string;
  user: UserInfo;
}

export function login(username: string, password: string): Promise<LoginResult> {
  return post<LoginResult>("/api/v1/auth/login", { username, password });
}

export function fetchMe(): Promise<UserInfo> {
  return get<UserInfo>("/api/v1/auth/me");
}
