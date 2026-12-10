import type {
  AuthUserResponse,
  BacklogPage,
  JoinChannelResponse,
  LoginRequest,
  LoginResponse,
  RefreshResponse,
  SignupRequest,
} from "./types.ts";

export interface AuthApiOptions {
  getBaseUrl: () => string;
  fetchImpl?: typeof fetch;
  timeoutMs?: number;
}

export class ApiError extends Error {
  readonly status?: number;

  constructor(message: string, options?: ErrorOptions & { status?: number }) {
    super(message, options);
    this.name = "ApiError";
    this.status = options?.status;
  }
}

export class AuthApiClient {
  private readonly getBaseUrl: () => string;
  private readonly fetchImpl: typeof fetch;
  private readonly timeoutMs: number;

  constructor(options: AuthApiOptions) {
    this.getBaseUrl = options.getBaseUrl;
    this.fetchImpl = options.fetchImpl ?? ((input, init) => fetch(input, init));
    this.timeoutMs = options.timeoutMs ?? 15_000;
  }

  async signup(input: SignupRequest): Promise<AuthUserResponse> {
    return this.request<AuthUserResponse>("/api/signup", {
      method: "POST",
      body: JSON.stringify(input),
    });
  }

  async login(input: LoginRequest): Promise<LoginResponse> {
    return this.request<LoginResponse>("/api/login", {
      method: "POST",
      body: JSON.stringify(input),
    });
  }

  async refresh(refreshToken: string): Promise<RefreshResponse> {
    return this.request<RefreshResponse>("/api/refresh", {
      method: "POST",
      headers: {
        Authorization: `Bearer ${refreshToken}`,
      },
    });
  }

  async revoke(refreshToken: string): Promise<void> {
    await this.request<null>("/api/revoke", {
      method: "POST",
      headers: {
        Authorization: `Bearer ${refreshToken}`,
      },
    });
  }

  async joinChannel(name: string, accessToken: string): Promise<JoinChannelResponse> {
    return this.request<JoinChannelResponse>("/api/channels/join", {
      method: "POST",
      headers: {
        Authorization: `Bearer ${accessToken}`,
      },
      body: JSON.stringify({ name }),
    });
  }

  async getBacklogPage(channelId: string, sinceId: number, accessToken: string): Promise<BacklogPage> {
    const params = new URLSearchParams({ since_id: String(sinceId) });
    const page = await this.request<BacklogPage>(`/api/channels/${encodeURIComponent(channelId)}/backlog?${params}`, {
      method: "GET",
      headers: { Authorization: `Bearer ${accessToken}` },
    });
    if (!Array.isArray(page?.messages)) {
      throw new ApiError("Invalid backlog page.");
    }
    let lastId = sinceId;
    for (const message of page.messages) {
      if (
        message?.channel_id !== channelId ||
        !Number.isSafeInteger(message.message_id) || message.message_id <= lastId ||
        typeof message.content !== "string" || typeof message.event_id !== "string" ||
        (message.sender_id !== null && typeof message.sender_id !== "string") ||
        typeof message.sender_name !== "string" || typeof message.sent_at !== "string" ||
        !Number.isFinite(Date.parse(message.sent_at))
      ) {
        throw new ApiError("Invalid backlog message.");
      }
      lastId = message.message_id;
    }
    if (page.next_since_id !== null && (page.next_since_id !== lastId || lastId === sinceId)) {
      throw new ApiError("Invalid backlog cursor.");
    }
    return page;
  }

  async acknowledgeBacklog(channelId: string, messageIds: number[], accessToken: string): Promise<void> {
    await this.request<null>(`/api/channels/${encodeURIComponent(channelId)}/backlog/ack`, {
      method: "POST",
      headers: { Authorization: `Bearer ${accessToken}` },
      body: JSON.stringify({ message_ids: messageIds }),
    });
  }

  private async request<T>(path: string, init: RequestInit): Promise<T> {
    const url = new URL(path, `${this.getBaseUrl().replace(/\/+$/, "")}/`).toString();
    const signal =
      typeof AbortSignal !== "undefined" && typeof AbortSignal.timeout === "function"
        ? AbortSignal.timeout(this.timeoutMs)
        : undefined;

    let response: Response;
    try {
      response = await this.fetchImpl(url, {
        mode: "cors",
        ...init,
        signal,
        headers: {
          "Content-Type": "application/json",
          ...init.headers,
        },
      });
    } catch (cause) {
      if (cause instanceof DOMException && cause.name === "TimeoutError") {
        throw new ApiError(
          `Request to ${path} timed out after ${Math.round(this.timeoutMs / 1000)}s`,
          { cause },
        );
      }
      throw new ApiError(
        `Could not reach auth server at ${this.getBaseUrl()}`,
        { cause },
      );
    }

    if (response.status === 204) {
      return null as T;
    }

    const text = await response.text();
    let data: unknown = null;
    if (text) {
      try {
        data = JSON.parse(text);
      } catch {
        data = { error: text };
      }
    }

    if (!response.ok) {
      const serverMessage =
        typeof data === "object" && data !== null && "error" in data
          ? String((data as { error: unknown }).error)
          : "";
      throw new ApiError(
        serverMessage || response.statusText || `Request failed (${response.status})`,
        { status: response.status },
      );
    }

    return data as T;
  }
}
