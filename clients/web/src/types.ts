export interface EndpointConfig {
  authBaseUrl: string;
  wsBaseUrl: string;
  defaultRoom: string;
}

export interface UserProfile {
  id: string;
  userName: string;
  email: string;
}

export interface SignupRequest {
  user_name: string;
  email: string;
  password: string;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface AuthUserResponse {
  user_id: string;
  user_name: string;
  email: string;
  created_at?: string;
  updated_at?: string;
}

export interface LoginResponse extends AuthUserResponse {
  access_token: string;
  refresh_token: string;
}

export interface RefreshResponse {
  access_token: string;
}

export interface JoinChannelRequest {
  name: string;
}

export interface JoinChannelResponse {
  channel_id: string;
  name: string;
}

export interface NewMessagePayload {
  event_id: string;
  message_id: number;
  sender_id?: string | null;
  sender_name: string;
  channel_id?: string;
  content: string;
  sent_at: string;
}

export interface BacklogPage {
  messages: NewMessagePayload[];
  next_since_id: number | null;
}

export interface ChannelSubscribedPayload {
  channel_id: string;
}

export interface MessageAcceptedPayload {
  event_id: string;
}

export interface ErrorPayload {
  code?: string;
  message: string;
  event_id?: string;
}

export type ServerEvent =
  | { type: "new_message"; payload: NewMessagePayload }
  | { type: "channel_subscribed"; payload: ChannelSubscribedPayload }
  | { type: "message_accepted"; payload: MessageAcceptedPayload }
  | { type: "error"; payload: ErrorPayload }
  | { type: string; payload?: unknown };

export type ConnectionStatus = "closed" | "connecting" | "open" | "error";

export type TokenStatus = "missing" | "valid" | "expired" | "refreshing";

export type TimelineEntry =
  | {
      kind: "message";
      id: number;
      eventId: string;
      senderName: string;
      content: string;
      sentAt: string;
      isSelf: boolean;
    }
  | {
      kind: "system" | "error";
      text: string;
      timestamp: string;
    };
