// @vitest-environment happy-dom

import fs from "node:fs";
import path from "node:path";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { mountChatApp } from "../src/ui.ts";
import type { SocketLike } from "../src/chat-session.ts";

const indexHtml = fs.readFileSync(path.resolve(process.cwd(), "index.html"), "utf8");
const bodyMatch = indexHtml.match(/<body[^>]*>([\s\S]*)<\/body>/i);
const indexBodyHtml = bodyMatch?.[1] ?? "";

function makeJwt(offsetSeconds: number): string {
  const header = Buffer.from(JSON.stringify({ alg: "HS256", typ: "JWT" })).toString("base64url");
  const payload = Buffer.from(
    JSON.stringify({ exp: Math.floor(Date.now() / 1000) + offsetSeconds }),
  ).toString("base64url");
  return `${header}.${payload}.sig`;
}

class MockSocket implements SocketLike {
  readyState = 1;
  readonly sent: string[] = [];
  private readonly handlers = new Map<string, Array<(arg?: unknown) => void>>();

  send(data: string): void {
    this.sent.push(data);
  }

  close(): void {
    this.readyState = 3;
  }

  addEventListener: SocketLike["addEventListener"] = (
    type: string,
    listener: (...args: never[]) => void,
  ): void => {
    const list = this.handlers.get(type) ?? [];
    list.push(listener as (arg?: unknown) => void);
    this.handlers.set(type, list);
  };

  trigger(type: string, payload?: unknown): void {
    for (const fn of this.handlers.get(type) ?? []) {
      fn(payload);
    }
  }
}

describe("ChatWebUI DOM integration", () => {
  beforeEach(() => {
    document.body.innerHTML = indexBodyHtml;
    window.sessionStorage.clear();
  });

  it("supports keyboard navigation on auth tabs and toggles password visibility", () => {
    const app = mountChatApp();
    const loginTab = document.getElementById("login-tab") as HTMLButtonElement;
    const signupTab = document.getElementById("signup-tab") as HTMLButtonElement;
    const loginPanel = document.getElementById("login-panel") as HTMLElement;
    const signupPanel = document.getElementById("signup-panel") as HTMLElement;

    loginTab.focus();
    loginTab.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowRight", bubbles: true }));

    expect(signupTab.getAttribute("aria-selected")).toBe("true");
    expect(loginTab.getAttribute("aria-selected")).toBe("false");
    expect(signupPanel.hidden).toBe(false);
    expect(loginPanel.hidden).toBe(true);

    const passwordInput = document.getElementById("login-password") as HTMLInputElement;
    const toggle = document.querySelector(
      '[data-password-toggle="login-password"]',
    ) as HTMLButtonElement;
    toggle.click();
    expect(passwordInput.type).toBe("text");
    expect(toggle.getAttribute("aria-pressed")).toBe("true");

    toggle.click();
    expect(passwordInput.type).toBe("password");
    expect(toggle.getAttribute("aria-pressed")).toBe("false");

    app.destroy();
  });

  it("guards Enter-to-submit during IME composition and renders untrusted text safely", async () => {
    let activeSocket: MockSocket | null = null;
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(
        new Response(
          JSON.stringify({
            user_id: "u-1",
            user_name: "alice",
            email: "alice@example.test",
            access_token: makeJwt(600),
            refresh_token: "ref-1",
          }),
          { status: 200 },
        ),
      )
      .mockResolvedValue(
        new Response(JSON.stringify({ channel_id: "ch-general", name: "general" }), { status: 200 }),
      );

    const app = mountChatApp({
      fetchImpl: fetchMock,
      createSocket: () => {
        activeSocket = new MockSocket();
        return activeSocket;
      },
    });

    await app.session.login({ email: "alice@example.test", password: "secret" });
    activeSocket!.trigger("open");

    const textarea = document.getElementById("message-input") as HTMLTextAreaElement;
    textarea.value = "こんにちは";

    // IME composition Enter must NOT submit
    const composingEvent = new KeyboardEvent("keydown", {
      key: "Enter",
      bubbles: true,
      cancelable: true,
      isComposing: true,
    });
    textarea.dispatchEvent(composingEvent);
    expect(activeSocket!.sent.filter((s) => s.includes("send_message"))).toHaveLength(0);

    // Safari fallback keyCode 229 must NOT submit
    const safariComposing = new KeyboardEvent("keydown", {
      key: "Enter",
      keyCode: 229,
      bubbles: true,
      cancelable: true,
    });
    textarea.dispatchEvent(safariComposing);
    expect(activeSocket!.sent.filter((s) => s.includes("send_message"))).toHaveLength(0);

    // Regular Enter submits
    textarea.dispatchEvent(
      new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }),
    );
    expect(activeSocket!.sent.filter((s) => s.includes("send_message"))).toHaveLength(1);
    expect(textarea.value).toBe("");

    // Untrusted HTML payload renders literally without creating DOM elements
    app.session.routeEvent({
      type: "new_message",
      payload: {
        event_id: "evt-1",
        message_id: 99,
        sender_name: "mallory",
        content: '<img src=x onerror="window.__xss=1">',
        sent_at: "2026-10-10T12:00:00Z",
      },
    });

    const messages = document.getElementById("messages")!;
    expect(messages.querySelector("img")).toBeNull();
    expect(messages.textContent).toContain('<img src=x onerror="window.__xss=1">');

    app.destroy();
  });

  it("fills login form and switches tab after successful signup", async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(
      new Response(
        JSON.stringify({
          user_id: "u-2",
          user_name: "bob",
          email: "bob@example.test",
        }),
        { status: 201 },
      ),
    );

    const app = mountChatApp({ fetchImpl: fetchMock });

    (document.getElementById("signup-tab") as HTMLButtonElement).click();
    (document.getElementById("signup-username") as HTMLInputElement).value = "bob";
    (document.getElementById("signup-email") as HTMLInputElement).value = "bob@example.test";
    (document.getElementById("signup-password") as HTMLInputElement).value = "pass1234";

    const signupForm = document.getElementById("signup-form") as HTMLFormElement;
    signupForm.dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));

    await vi.waitFor(() => {
      expect(document.getElementById("login-tab")!.getAttribute("aria-selected")).toBe("true");
    });

    expect((document.getElementById("login-email") as HTMLInputElement).value).toBe(
      "bob@example.test",
    );
    expect((document.getElementById("login-password") as HTMLInputElement).value).toBe("pass1234");

    app.destroy();
  });

  it("updates and resets server endpoints from settings form", () => {
    const app = mountChatApp();

    const authInput = document.getElementById("settings-auth-url") as HTMLInputElement;
    const wsInput = document.getElementById("settings-ws-url") as HTMLInputElement;
    const roomInput = document.getElementById("settings-default-room") as HTMLInputElement;
    authInput.value = "https://auth.internal:9060";
    wsInput.value = "wss://ws.internal:9080";
    roomInput.value = "ops";

    const settingsForm = document.getElementById("settings-form") as HTMLFormElement;
    settingsForm.dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));

    expect(app.getConfig()).toEqual({
      authBaseUrl: "https://auth.internal:9060",
      wsBaseUrl: "wss://ws.internal:9080",
      defaultRoom: "ops",
    });

    (document.getElementById("settings-reset-button") as HTMLButtonElement).click();
    expect(app.getConfig().authBaseUrl).toBe("https://localhost:8060");
    expect(app.getConfig().wsBaseUrl).toBe("wss://localhost:8080");
    expect(app.getConfig().defaultRoom).toBe("general");

    app.destroy();
  });
});
