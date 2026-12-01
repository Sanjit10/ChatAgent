import { describe, expect, it, vi } from "vitest";
import {
  ChatSession,
  buildWebSocketUrl,
  type SocketLike,
} from "../src/chat-session.ts";
import type { EndpointConfig, TimelineEntry } from "../src/types.ts";

function makeJwt(offsetSeconds: number): string {
  const header = Buffer.from(JSON.stringify({ alg: "HS256", typ: "JWT" })).toString("base64url");
  const payload = Buffer.from(
    JSON.stringify({ exp: Math.floor(Date.now() / 1000) + offsetSeconds }),
  ).toString("base64url");
  return `${header}.${payload}.sig`;
}

class FakeSocket implements SocketLike {
  readyState = 0;
  readonly sent: string[] = [];
  closed = false;
  readonly url: string;
  private readonly listeners = new Map<string, Array<(arg?: unknown) => void>>();

  constructor(url: string) {
    this.url = url;
  }

  send(data: string): void {
    this.sent.push(data);
  }

  close(): void {
    this.closed = true;
    this.readyState = 3;
  }

  addEventListener: SocketLike["addEventListener"] = (
    type: string,
    listener: (...args: never[]) => void,
  ): void => {
    const list = this.listeners.get(type) ?? [];
    list.push(listener as (arg?: unknown) => void);
    this.listeners.set(type, list);
  };

  emitOpen(): void {
    this.readyState = 1;
    for (const fn of this.listeners.get("open") ?? []) fn();
  }

  emitClose(): void {
    this.readyState = 3;
    for (const fn of this.listeners.get("close") ?? []) fn();
  }

  emitMessage(data: unknown): void {
    const raw = typeof data === "string" ? data : JSON.stringify(data);
    for (const fn of this.listeners.get("message") ?? []) fn({ data: raw });
  }
}

const config: EndpointConfig = {
  authBaseUrl: "https://localhost:8060",
  wsBaseUrl: "wss://localhost:8080",
  defaultRoom: "general",
};

const persistedEvent = {
  type: "new_message",
  payload: {
    event_id: "11111111-1111-4111-8111-111111111111",
    message_id: 42,
    sender_name: "alice",
    content: "hello",
    sent_at: "2026-10-10T12:00:00Z",
  },
};

function createHarness() {
  const timeline: TimelineEntry[] = [];
  const sockets: FakeSocket[] = [];
  let clearedCount = 0;

  const api = {
    signup: vi.fn().mockResolvedValue({
      user_id: "u-1",
      user_name: "alice",
      email: "alice@example.test",
    }),
    login: vi.fn().mockResolvedValue({
      user_id: "u-1",
      user_name: "alice",
      email: "alice@example.test",
      access_token: makeJwt(600),
      refresh_token: "refresh-1",
    }),
    refresh: vi.fn().mockResolvedValue({
      access_token: makeJwt(600),
    }),
    revoke: vi.fn().mockResolvedValue(undefined),
    joinChannel: vi.fn().mockImplementation(async (name: string) => ({
      channel_id: `ch-${name}`,
      name,
    })),
  };

  const session = new ChatSession({
    api,
    getConfig: () => config,
    createSocket: (url) => {
      const socket = new FakeSocket(url);
      sockets.push(socket);
      return socket;
    },
    hooks: {
      onTimelineAppend: (entry) => timeline.push(entry),
      onTimelineClear: () => {
        timeline.length = 0;
        clearedCount += 1;
      },
    },
  });

  return { session, api, sockets, timeline, getClearedCount: () => clearedCount };
}

describe("ChatSession", () => {
  it("builds WebSocket URLs with properly encoded token query parameter", () => {
    const url = buildWebSocketUrl("wss://localhost:8080/", "a+b/c==");
    const parsed = new URL(url);
    expect(parsed.origin).toBe("wss://localhost:8080");
    expect(parsed.pathname).toBe("/ws");
    expect(parsed.searchParams.get("token")).toBe("a+b/c==");
  });

  it("renders repeated live events once by database message ID", () => {
    const { session, timeline } = createHarness();
    session.routeEvent(persistedEvent);
    session.routeEvent(persistedEvent);

    expect(timeline).toHaveLength(1);
    expect(timeline[0]).toMatchObject({
      kind: "message",
      id: 42,
      senderName: "alice",
      content: "hello",
    });

    session.routeEvent({
      ...persistedEvent,
      payload: { ...persistedEvent.payload, message_id: 43 },
    });
    expect(timeline).toHaveLength(2);
  });

  it("changes room labels only on server confirmation and preserves previous room on join failure", async () => {
    const { session, api, sockets, timeline } = createHarness();
    session.routeEvent({
      type: "channel_subscribed",
      payload: { channel_id: "resolved-id" },
    });
    expect(session.getSnapshot().selectedRoom).toBe("general");
    expect(session.getSnapshot().channelId).toBe("resolved-id");

    session.routeEvent({
      type: "error",
      payload: { message: "could not subscribe channel" },
    });
    expect(session.getSnapshot().selectedRoom).toBe("general");

    await session.login({ email: "alice@example.test", password: "pw" });
    sockets[0]!.emitOpen();
    await vi.waitFor(() => {
      expect(sockets[0]!.sent).toContain(
        JSON.stringify({ type: "subscribe_channel", payload: { channel_id: "ch-general" } }),
      );
    });
    session.routeEvent({ type: "channel_subscribed", payload: { channel_id: "ch-general" } });

    api.joinChannel.mockRejectedValueOnce(new Error("join failed"));
    expect(await session.requestRoomChange("ops")).toBe(false);
    expect(session.getSnapshot().selectedRoom).toBe("general");
    expect(session.getSnapshot().channelId).toBe("ch-general");
    expect(timeline.at(-1)).toMatchObject({ kind: "error", text: "join failed" });
  });

  it("resets rendered-message deduplication and revokes token on logout", async () => {
    const { session, api, timeline, getClearedCount } = createHarness();
    await session.login({ email: "alice@example.test", password: "pw" });

    session.routeEvent(persistedEvent);
    expect(timeline.filter((e) => e.kind === "message")).toHaveLength(1);

    const status = await session.revokeAndLogout();
    expect(status).toMatch(/revoked/i);
    expect(api.revoke).toHaveBeenCalledWith("refresh-1");
    expect(getClearedCount()).toBe(1);

    session.routeEvent(persistedEvent);
    expect(timeline.filter((e) => e.kind === "message")).toHaveLength(1);
  });

  it("refreshes expired token before opening WebSocket and joins default room on open", async () => {
    const { session, api, sockets } = createHarness();
    api.login.mockResolvedValueOnce({
      user_id: "u-1",
      user_name: "alice",
      email: "alice@example.test",
      access_token: makeJwt(-60),
      refresh_token: "refresh-1",
    });

    await session.login({ email: "alice@example.test", password: "pw" });

    expect(api.refresh).toHaveBeenCalledWith("refresh-1");
    expect(sockets).toHaveLength(1);
    sockets[0]!.emitOpen();

    await vi.waitFor(() => {
      expect(api.joinChannel).toHaveBeenCalledWith("general", expect.any(String));
      expect(sockets[0]!.sent).toContain(
        JSON.stringify({ type: "subscribe_channel", payload: { channel_id: "ch-general" } }),
      );
    });
  });

  it("refreshes and retries once when WebSocket closes before opening", async () => {
    const { session, api, sockets } = createHarness();
    await session.login({ email: "alice@example.test", password: "pw" });

    expect(sockets).toHaveLength(1);
    sockets[0]!.emitClose();

    await vi.waitFor(() => {
      expect(api.refresh).toHaveBeenCalledTimes(1);
      expect(sockets).toHaveLength(2);
    });
  });

  it("rejects messages exceeding 4096 UTF-8 bytes", async () => {
    const { session, sockets, timeline } = createHarness();
    await session.login({ email: "alice@example.test", password: "pw" });
    sockets[0]!.emitOpen();

    // 1025 4-byte emoji = 4100 UTF-8 bytes (> 4096)
    const oversized = "🚀".repeat(1025);
    expect(session.sendMessage(oversized)).toBe(false);
    expect(timeline.at(-1)).toMatchObject({
      kind: "error",
      text: "Message exceeds 4096 UTF-8 bytes.",
    });
  });
});
