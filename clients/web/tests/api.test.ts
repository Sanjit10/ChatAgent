import { describe, expect, it, vi } from "vitest";
import { ApiError, AuthApiClient } from "../src/api.ts";

describe("AuthApiClient", () => {
  it("sends JSON signup and login requests to configured base URL", async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(
      new Response(
        JSON.stringify({
          user_id: "u-1",
          user_name: "alice",
          email: "alice@example.test",
          access_token: "acc",
          refresh_token: "ref",
        }),
        { status: 200, headers: { "Content-Type": "application/json" } },
      ),
    );

    const client = new AuthApiClient({
      getBaseUrl: () => "https://localhost:8060/",
      fetchImpl: fetchMock,
    });

    const result = await client.login({
      email: "alice@example.test",
      password: "secret",
    });

    expect(result.access_token).toBe("acc");
    expect(fetchMock).toHaveBeenCalledTimes(1);
    const [url, init] = fetchMock.mock.calls[0]!;
    expect(url).toBe("https://localhost:8060/api/login");
    expect(init?.method).toBe("POST");
    expect(init?.mode).toBe("cors");
  });

  it("passes Bearer refresh token on refresh and handles 204 on revoke", async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ access_token: "new-acc" }), { status: 200 }),
      )
      .mockResolvedValueOnce(new Response(null, { status: 204 }));

    const client = new AuthApiClient({
      getBaseUrl: () => "https://localhost:8060",
      fetchImpl: fetchMock,
    });

    const refreshed = await client.refresh("ref-token");
    expect(refreshed.access_token).toBe("new-acc");

    await expect(client.revoke("ref-token")).resolves.toBeUndefined();
    const [, revokeInit] = fetchMock.mock.calls[1]!;
    expect((revokeInit?.headers as Record<string, string>).Authorization).toBe(
      "Bearer ref-token",
    );
  });

  it("surfaces server error JSON as ApiError with status", async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(
      new Response(JSON.stringify({ error: "Wrong password." }), { status: 401 }),
    );

    const client = new AuthApiClient({
      getBaseUrl: () => "https://localhost:8060",
      fetchImpl: fetchMock,
    });

    await expect(
      client.login({ email: "alice@example.test", password: "bad" }),
    ).rejects.toMatchObject({
      name: "ApiError",
      message: "Wrong password.",
      status: 401,
    });
  });

  it("maps timeout DOMException to descriptive ApiError", async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockRejectedValue(new DOMException("Timed out", "TimeoutError"));

    const client = new AuthApiClient({
      getBaseUrl: () => "https://localhost:8060",
      fetchImpl: fetchMock,
      timeoutMs: 5000,
    });

    await expect(client.refresh("ref")).rejects.toThrow(ApiError);
    await expect(client.refresh("ref")).rejects.toThrow(/timed out after 5s/i);
  });

  it("fetches and acknowledges a page with the access token", async () => {
    const message = {
      event_id: "evt-1",
      message_id: 8,
      sender_id: null,
      sender_name: "[deleted user]",
      channel_id: "ch-1",
      content: "missed message",
      sent_at: "2026-10-10T12:00:00Z",
    };
    const page = { messages: [message], next_since_id: 8 };
    const fetchMock = vi.fn<typeof fetch>()
      .mockResolvedValueOnce(new Response(JSON.stringify(page)))
      .mockResolvedValueOnce(new Response(null, { status: 204 }))
      .mockResolvedValueOnce(new Response(JSON.stringify({ ...page, next_since_id: 7 })))
      .mockResolvedValueOnce(new Response(JSON.stringify({
        messages: [{ ...message, channel_id: "other-room" }], next_since_id: null,
      })));
    const client = new AuthApiClient({ getBaseUrl: () => "https://localhost:8060", fetchImpl: fetchMock });

    await expect(client.getBacklogPage("ch-1", 5, "acc-token")).resolves.toEqual(page);
    await expect(client.acknowledgeBacklog("ch-1", [8], "acc-token")).resolves.toBeUndefined();
    expect(fetchMock.mock.calls).toEqual([
      ["https://localhost:8060/api/channels/ch-1/backlog?since_id=5", expect.objectContaining({
        method: "GET", headers: expect.objectContaining({ Authorization: "Bearer acc-token" }),
      })],
      ["https://localhost:8060/api/channels/ch-1/backlog/ack", expect.objectContaining({
        method: "POST", headers: expect.objectContaining({ Authorization: "Bearer acc-token" }),
        body: JSON.stringify({ message_ids: [8] }),
      })],
    ]);
    await expect(client.getBacklogPage("ch-1", 5, "acc-token")).rejects.toThrow(/backlog cursor/i);
    await expect(client.getBacklogPage("ch-1", 5, "acc-token")).rejects.toThrow(/backlog message/i);
  });

  it("joins channels with Bearer access token", async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(
      new Response(JSON.stringify({ channel_id: "ch-1", name: "general" }), { status: 200 }),
    );

    const client = new AuthApiClient({
      getBaseUrl: () => "https://localhost:8060",
      fetchImpl: fetchMock,
    });

    const channel = await client.joinChannel("general", "acc-token");
    expect(channel).toEqual({ channel_id: "ch-1", name: "general" });

    const [url, init] = fetchMock.mock.calls[0]!;
    expect(url).toBe("https://localhost:8060/api/channels/join");
    expect(init?.method).toBe("POST");
    expect((init?.headers as Record<string, string>).Authorization).toBe("Bearer acc-token");
    expect(init?.body).toBe(JSON.stringify({ name: "general" }));
  });
});
