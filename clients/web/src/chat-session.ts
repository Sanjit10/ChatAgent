import { MAX_MESSAGE_UTF8_BYTES } from "./config.ts";
import { getTokenExpiry, isTokenExpired } from "./jwt.ts";
import type {
  ConnectionStatus,
  EndpointConfig,
  LoginRequest,
  NewMessagePayload,
  ServerEvent,
  SignupRequest,
  TimelineEntry,
  TokenStatus,
  UserProfile,
} from "./types.ts";
import type { AuthApiClient } from "./api.ts";

export interface SocketLike {
  readonly readyState: number;
  send(data: string): void;
  close(code?: number, reason?: string): void;
  addEventListener(type: "open", listener: () => void): void;
  addEventListener(type: "close", listener: () => void): void;
  addEventListener(type: "error", listener: () => void): void;
  addEventListener(type: "message", listener: (event: { data: string }) => void): void;
}

export type WebSocketFactory = (url: string) => SocketLike;

export interface SessionSnapshot {
  authenticated: boolean;
  user: UserProfile | null;
  selectedRoom: string;
  channelId: string | null;
  recentRooms: readonly string[];
  connectionStatus: ConnectionStatus;
  tokenStatus: TokenStatus;
  accessExpiry: Date | null;
}

export interface ChatSessionHooks {
  onStateChange?: (snapshot: SessionSnapshot) => void;
  onTimelineAppend?: (entry: TimelineEntry) => void;
  onTimelineClear?: () => void;
}

export interface ChatSessionOptions {
  api: Pick<AuthApiClient,
    "signup" | "login" | "refresh" | "revoke" | "joinChannel" | "getBacklogPage" | "acknowledgeBacklog"
  >;
  getConfig: () => EndpointConfig;
  createSocket?: WebSocketFactory;
  hooks?: ChatSessionHooks;
}

const WS_OPEN_READY_STATE = 1;
const utf8Encoder = new TextEncoder();

export function utf8ByteLength(value: string): number {
  return utf8Encoder.encode(value).length;
}

export function buildWebSocketUrl(wsBaseUrl: string, accessToken: string): string {
  const normalizedBase = wsBaseUrl.trim().replace(/\/+$/, "");
  const url = new URL(`${normalizedBase}/ws`);
  url.searchParams.set("token", accessToken);
  return url.toString();
}

export class ChatSession {
  private readonly api: ChatSessionOptions["api"];
  private readonly getConfig: () => EndpointConfig;
  private readonly createSocket: WebSocketFactory;
  private readonly hooks: ChatSessionHooks;

  private accessToken = "";
  private refreshToken = "";
  private currentUser: UserProfile | null = null;
  private selectedRoom: string;
  private desiredRoom: string;
  private channelId: string | null = null;
  private recentRooms: string[] = [];
  private connection: SocketLike | null = null;
  private connectionStatus: ConnectionStatus = "closed";
  private isRefreshing = false;
  private readonly seenMessageIds = new Set<number>();
  private readonly pendingChannelNames = new Map<string, string>();

  constructor(options: ChatSessionOptions) {
    this.api = options.api;
    this.getConfig = options.getConfig;
    this.createSocket =
      options.createSocket ?? ((url) => new WebSocket(url) as unknown as SocketLike);
    this.hooks = options.hooks ?? {};
    const defaultRoom = options.getConfig().defaultRoom;
    this.selectedRoom = defaultRoom;
    this.desiredRoom = defaultRoom;
    this.recentRooms = [defaultRoom];
  }

  getSnapshot(now: Date = new Date()): SessionSnapshot {
    const accessExpiry = getTokenExpiry(this.accessToken);
    let tokenStatus: TokenStatus;
    if (this.isRefreshing) {
      tokenStatus = "refreshing";
    } else if (!accessExpiry) {
      tokenStatus = "missing";
    } else if (accessExpiry.getTime() <= now.getTime()) {
      tokenStatus = "expired";
    } else {
      tokenStatus = "valid";
    }

    return {
      authenticated: this.currentUser !== null,
      user: this.currentUser ? { ...this.currentUser } : null,
      selectedRoom: this.selectedRoom,
      channelId: this.channelId,
      recentRooms: [...this.recentRooms],
      connectionStatus: this.connectionStatus,
      tokenStatus,
      accessExpiry,
    };
  }

  async signup(input: SignupRequest): Promise<void> {
    await this.api.signup({
      user_name: input.user_name.trim(),
      email: input.email.trim(),
      password: input.password,
    });
  }

  async login(input: LoginRequest): Promise<void> {
    const data = await this.api.login({
      email: input.email.trim(),
      password: input.password,
    });

    this.accessToken = data.access_token;
    this.refreshToken = data.refresh_token;
    this.currentUser = {
      id: data.user_id,
      userName: data.user_name,
      email: data.email,
    };
    this.desiredRoom = this.getConfig().defaultRoom;
    this.selectedRoom = this.desiredRoom;
    this.channelId = null;
    this.recentRooms = [this.desiredRoom];

    this.emitState();
    await this.connectWebSocket();
  }

  async refreshAccessToken(): Promise<string> {
    if (!this.refreshToken) {
      throw new Error("Missing refresh token");
    }

    this.isRefreshing = true;
    this.emitState();

    try {
      const data = await this.api.refresh(this.refreshToken);
      this.accessToken = data.access_token;
      this.isRefreshing = false;
      this.emitState();
      this.appendSystem("Access token refreshed.");
      return this.accessToken;
    } catch (error) {
      this.isRefreshing = false;
      this.emitState();
      throw error;
    }
  }

  async revokeAndLogout(): Promise<string> {
    const token = this.refreshToken;
    this.closeWebSocket();
    this.accessToken = "";
    this.refreshToken = "";
    this.currentUser = null;
    this.channelId = null;
    this.seenMessageIds.clear();
    const defaultRoom = this.getConfig().defaultRoom;
    this.selectedRoom = defaultRoom;
    this.desiredRoom = defaultRoom;
    this.recentRooms = [defaultRoom];
    this.hooks.onTimelineClear?.();
    this.emitState();

    if (!token) {
      return "Signed out.";
    }

    try {
      await this.api.revoke(token);
      return "Signed out and refresh token revoked.";
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      return `Signed out locally; revoke failed: ${message}`;
    }
  }

  closeWebSocket(): void {
    const active = this.connection;
    this.connection = null;
    this.pendingChannelNames.clear();
    if (active) {
      active.close();
    }
    if (this.connectionStatus !== "closed") {
      this.connectionStatus = "closed";
      this.emitState();
    }
  }

  async connectWebSocket(hasRetried = false): Promise<void> {
    if (typeof WebSocket === "undefined" && this.createSocket === undefined) {
      this.appendError("Browser does not support WebSockets.");
      return;
    }

    if (isTokenExpired(this.accessToken)) {
      if (hasRetried) {
        this.appendError("Access token remained expired after refresh.");
        return;
      }
      try {
        await this.refreshAccessToken();
        await this.connectWebSocket(true);
      } catch (error) {
        this.appendError(error instanceof Error ? error.message : String(error));
      }
      return;
    }

    this.closeWebSocket();
    this.connectionStatus = "connecting";
    this.emitState();

    let socket: SocketLike;
    try {
      const url = buildWebSocketUrl(this.getConfig().wsBaseUrl, this.accessToken);
      socket = this.createSocket(url);
    } catch (error) {
      this.connectionStatus = "error";
      this.emitState();
      this.appendError(error instanceof Error ? error.message : String(error));
      return;
    }

    this.connection = socket;
    let opened = false;
    let replayOnSubscription = this.channelId !== null;

    socket.addEventListener("open", () => {
      if (this.connection !== socket) return;
      opened = true;
      this.connectionStatus = "open";
      this.emitState();
      if (this.currentUser) {
        this.appendSystem(`Connected as ${this.currentUser.userName}.`);
      }
      void this.requestRoomChange(this.desiredRoom);
    });

    socket.addEventListener("close", async () => {
      if (this.connection !== socket) return;
      this.connection = null;
      this.connectionStatus = "closed";
      this.emitState();

      if (!opened && !hasRetried && this.refreshToken) {
        this.appendSystem("WebSocket rejected token; refreshing access token...");
        try {
          await this.refreshAccessToken();
          await this.connectWebSocket(true);
        } catch (error) {
          this.appendError(error instanceof Error ? error.message : String(error));
        }
      }
    });

    socket.addEventListener("error", () => {
      if (this.connection !== socket) return;
      this.connectionStatus = "error";
      this.emitState();
    });

    socket.addEventListener("message", (event) => {
      if (this.connection !== socket) return;
      try {
        const parsed = JSON.parse(event.data) as ServerEvent;
        this.routeEvent(parsed);
        if (replayOnSubscription && parsed.type === "channel_subscribed" && this.channelId) {
          replayOnSubscription = false;
          void this.replayBacklog(socket, this.channelId);
        }
      } catch {
        this.appendError("Received malformed WebSocket event.");
      }
    });
  }

  async requestRoomChange(rawName: string): Promise<boolean> {
    const name = rawName.trim() || this.getConfig().defaultRoom;
    this.desiredRoom = name;

    const socket = this.connection;
    if (!socket || socket.readyState !== WS_OPEN_READY_STATE) {
      this.appendError("WebSocket is not connected.");
      return false;
    }

    try {
      if (isTokenExpired(this.accessToken) && this.refreshToken) {
        await this.refreshAccessToken();
      }
      if (this.connection !== socket) return false;
      const resolved = await this.api.joinChannel(name, this.accessToken);
      if (this.connection !== socket) return false;
      this.pendingChannelNames.set(resolved.channel_id, resolved.name);
      this.desiredRoom = resolved.name;
      return this.sendEvent("subscribe_channel", { channel_id: resolved.channel_id });
    } catch (error) {
      if (this.connection === socket) {
        this.appendError(error instanceof Error ? error.message : String(error));
      }
      return false;
    }
  }

  sendMessage(rawMessage: string): boolean {
    const message = rawMessage.trim();
    if (!message) {
      return false;
    }

    if (utf8ByteLength(message) > MAX_MESSAGE_UTF8_BYTES) {
      this.appendError(`Message exceeds ${MAX_MESSAGE_UTF8_BYTES} UTF-8 bytes.`);
      return false;
    }

    return this.sendEvent("send_message", { message });
  }

  routeEvent(event: ServerEvent): void {
    switch (event.type) {
      case "new_message":
        this.appendMessage(event.payload as NewMessagePayload);
        break;
      case "channel_subscribed": {
        const payload = event.payload as { channel_id: string };
        const name = this.pendingChannelNames.get(payload.channel_id) ?? this.desiredRoom;
        this.pendingChannelNames.delete(payload.channel_id);
        this.selectedRoom = name;
        this.desiredRoom = name;
        this.channelId = payload.channel_id;
        this.recentRooms = [
          name,
          ...this.recentRooms.filter((room) => room !== name),
        ].slice(0, 8);
        this.emitState();
        this.appendSystem(`Joined #${name}.`);
        break;
      }
      case "message_accepted": {
        const payload = event.payload as { event_id: string };
        this.appendSystem(`Message accepted (${payload.event_id}).`);
        break;
      }
      case "error": {
        const payload = event.payload as { message?: string };
        this.appendError(payload?.message || "Server reported an error.");
        break;
      }
      default:
        this.appendError(`Unsupported event: ${event.type}`);
    }
  }

  private appendMessage(message: NewMessagePayload): void {
    if (this.seenMessageIds.has(message.message_id)) return;
    const isSelf =
      this.currentUser !== null &&
      (message.sender_id === undefined
        ? message.sender_name === this.currentUser.userName
        : message.sender_id === this.currentUser.id);

    this.hooks.onTimelineAppend?.({
      kind: "message",
      id: message.message_id,
      eventId: message.event_id,
      senderName: message.sender_name,
      content: message.content,
      sentAt: message.sent_at,
      isSelf,
    });
    this.seenMessageIds.add(message.message_id);
  }

  private async replayBacklog(socket: SocketLike, channelId: string): Promise<void> {
    const isCurrent = () => this.connection === socket && this.channelId === channelId;
    // A live ID can be newer than a missed one, so only replay pages advance this cursor.
    let sinceId = 0;
    try {
      while (isCurrent()) {
        const page = await this.api.getBacklogPage(channelId, sinceId, this.accessToken);
        if (!isCurrent()) return;
        for (const message of page.messages) this.appendMessage(message);
        if (page.messages.length > 0) {
          await this.api.acknowledgeBacklog(channelId, page.messages.map((message) => message.message_id), this.accessToken);
        }
        if (page.next_since_id === null) return;
        sinceId = page.next_since_id;
      }
    } catch (error) {
      if (isCurrent()) {
        const message = error instanceof Error ? error.message : String(error);
        this.appendError(`Catch-up failed. Reconnect to retry. ${message}`);
      }
    }
  }

  private sendEvent(type: string, payload: unknown): boolean {
    if (!this.connection || this.connection.readyState !== WS_OPEN_READY_STATE) {
      this.appendError("WebSocket is not connected.");
      return false;
    }

    this.connection.send(JSON.stringify({ type, payload }));
    return true;
  }

  private appendSystem(text: string): void {
    this.hooks.onTimelineAppend?.({
      kind: "system",
      text,
      timestamp: new Date().toISOString(),
    });
  }

  private appendError(text: string): void {
    this.hooks.onTimelineAppend?.({
      kind: "error",
      text,
      timestamp: new Date().toISOString(),
    });
  }

  private emitState(): void {
    this.hooks.onStateChange?.(this.getSnapshot());
  }
}
