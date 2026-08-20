export interface User {
  id: number;
  username: string;
  email: string;
  created_at: string;
}

export interface Room {
  id: number;
  name: string;
  description: string;
  created_by: number;
  created_at: string;
  updated_at: string;
}

export interface Message {
  id: number;
  room_id: number;
  user_id: number;
  username: string;
  content: string;
  created_at: string;
}

export interface LoginResult {
  token: string;
  user: User;
}

export type SocketState = "connecting" | "online" | "retrying" | "offline";

export interface SocketMessage {
  type: "chat" | "error" | "user_joined" | "user_left";
  room_id?: number;
  message?: Message;
  user_id?: number;
  username?: string;
  error?: string;
  sent_at: string;
}
