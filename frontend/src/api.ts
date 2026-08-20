import type { LoginResult, Message, Room, User } from "./types";

export class ApiError extends Error {
  status: number;

  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

async function request<T>(path: string, options: RequestInit = {}, token?: string): Promise<T> {
  const headers = new Headers(options.headers);
  if (options.body) headers.set("Content-Type", "application/json");
  if (token) headers.set("Authorization", `Bearer ${token}`);

  const response = await fetch(`/api/v1${path}`, { ...options, headers });
  const payload = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw new ApiError(response.status, payload.error || "请求失败，请稍后重试");
  }
  return payload.data as T;
}

export const api = {
  register: (input: { username: string; email: string; password: string }) =>
    request<User>("/auth/register", { method: "POST", body: JSON.stringify(input) }),
  login: (input: { username: string; password: string }) =>
    request<LoginResult>("/auth/login", { method: "POST", body: JSON.stringify(input) }),
  me: (token: string) => request<User>("/me", {}, token),
  rooms: (token: string) => request<Room[]>("/rooms", {}, token),
  createRoom: (token: string, input: { name: string; description: string }) =>
    request<Room>("/rooms", { method: "POST", body: JSON.stringify(input) }, token),
  joinRoom: (token: string, roomId: number) =>
    request<{ joined: boolean }>(`/rooms/${roomId}/join`, { method: "POST" }, token),
  history: (token: string, roomId: number, beforeId?: number) =>
    request<Message[]>(
      `/rooms/${roomId}/messages?limit=50${beforeId ? `&before_id=${beforeId}` : ""}`,
      {},
      token,
    ),
  onlineUsers: (token: string, roomId: number) =>
    request<User[]>(`/rooms/${roomId}/online`, {}, token),
};
