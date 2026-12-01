import { AuthApiClient } from "./api.ts";
import { ChatSession, utf8ByteLength, type SessionSnapshot } from "./chat-session.ts";
import {
  DEFAULT_CONFIG,
  MAX_MESSAGE_UTF8_BYTES,
  loadEndpointConfig,
  resetEndpointConfig,
  saveEndpointConfig,
} from "./config.ts";
import { initFormAccessibility, initPasswordToggles } from "./form-accessibility.ts";
import { formatRemainingDuration } from "./jwt.ts";
import { closeDialogWithAnimation, createSidebarDrawer, enhanceModalDialog } from "./top-layer.ts";
import type { EndpointConfig, TimelineEntry } from "./types.ts";

type AuthTab = "login" | "signup";

const timeFormatter = new Intl.DateTimeFormat(undefined, {
  hour: "2-digit",
  minute: "2-digit",
  second: "2-digit",
});

function formatTime(value: Date | string): string {
  const date = typeof value === "string" ? new Date(value) : value;
  return Number.isNaN(date.getTime()) ? "--:--:--" : timeFormatter.format(date);
}

function getElement<T extends HTMLElement>(id: string, doc: Document = document): T {
  const el = doc.getElementById(id);
  if (!el) {
    throw new Error(`Missing required element #${id}`);
  }
  return el as T;
}

function setFormBusy(form: HTMLFormElement, busy: boolean): void {
  for (const control of Array.from(form.elements)) {
    if (
      control instanceof HTMLButtonElement ||
      control instanceof HTMLInputElement ||
      control instanceof HTMLTextAreaElement ||
      control instanceof HTMLSelectElement
    ) {
      control.disabled = busy;
    }
  }
  form.setAttribute("aria-busy", String(busy));
}

function runViewTransition(updateDom: () => void, afterFinish?: () => void): void {
  if (typeof document.startViewTransition !== "function") {
    updateDom();
    afterFinish?.();
    return;
  }

  const transition = document.startViewTransition(() => {
    updateDom();
  });
  transition.finished.finally(() => {
    afterFinish?.();
  });
}

export interface ChatAppController {
  session: ChatSession;
  getConfig(): EndpointConfig;
  destroy(): void;
}

export function mountChatApp(options?: {
  storage?: Storage;
  createSocket?: (url: string) => import("./chat-session.ts").SocketLike;
  fetchImpl?: typeof fetch;
}): ChatAppController {
  const storage =
    options?.storage ??
    (typeof window !== "undefined" ? window.sessionStorage : undefined);

  let endpointConfig: EndpointConfig = loadEndpointConfig(storage);
  let activeView: "auth" | "chat" = "auth";
  let stickToBottom = true;

  const el = {
    authView: getElement<HTMLElement>("auth-view"),
    chatView: getElement<HTMLElement>("chat-view"),
    authHeading: getElement<HTMLHeadingElement>("auth-heading"),
    roomHeading: getElement<HTMLHeadingElement>("room-label"),
    authStatus: getElement<HTMLElement>("auth-status"),
    authStatusText: getElement<HTMLElement>("auth-status-text"),
    authLog: getElement<HTMLElement>("auth-log"),
    authEndpointPreview: getElement<HTMLElement>("auth-endpoint-preview"),

    tablist: getElement<HTMLElement>("auth-tablist"),
    loginTab: getElement<HTMLButtonElement>("login-tab"),
    signupTab: getElement<HTMLButtonElement>("signup-tab"),
    loginPanel: getElement<HTMLElement>("login-panel"),
    signupPanel: getElement<HTMLElement>("signup-panel"),

    loginForm: getElement<HTMLFormElement>("login-form"),
    loginEmail: getElement<HTMLInputElement>("login-email"),
    loginPassword: getElement<HTMLInputElement>("login-password"),

    signupForm: getElement<HTMLFormElement>("signup-form"),
    signupUsername: getElement<HTMLInputElement>("signup-username"),
    signupEmail: getElement<HTMLInputElement>("signup-email"),
    signupPassword: getElement<HTMLInputElement>("signup-password"),

    userLabel: getElement<HTMLElement>("user-label"),
    tokenStatus: getElement<HTMLElement>("token-status"),
    tokenStatusText: getElement<HTMLElement>("token-status-text"),
    connectionStatus: getElement<HTMLElement>("connection-status"),
    connectionStatusText: getElement<HTMLElement>("connection-status-text"),
    accessExpiry: getElement<HTMLElement>("access-expiry"),
    accessRemaining: getElement<HTMLElement>("access-remaining"),
    channelIdLabel: getElement<HTMLElement>("channel-id-label"),

    workspaceMain: getElement<HTMLElement>("chat-main-pane"),
    sidebar: getElement<HTMLElement>("chat-sidebar"),
    drawerOpenButton: getElement<HTMLButtonElement>("drawer-open-button"),
    drawerCloseButton: getElement<HTMLButtonElement>("drawer-close-button"),

    roomForm: getElement<HTMLFormElement>("room-form"),
    roomInput: getElement<HTMLInputElement>("room-input"),
    recentRoomsList: getElement<HTMLUListElement>("recent-rooms-list"),

    messagesScroll: getElement<HTMLElement>("messages-scroll"),
    messagesList: getElement<HTMLOListElement>("messages"),
    messagesEmpty: getElement<HTMLElement>("messages-empty"),
    jumpLatestButton: getElement<HTMLButtonElement>("jump-latest-button"),

    messageForm: getElement<HTMLFormElement>("message-form"),
    messageInput: getElement<HTMLTextAreaElement>("message-input"),
    byteCounter: getElement<HTMLElement>("byte-counter"),

    refreshButton: getElement<HTMLButtonElement>("refresh-button"),
    reconnectButton: getElement<HTMLButtonElement>("reconnect-button"),
    logoutButton: getElement<HTMLButtonElement>("logout-button"),

    settingsDialog: getElement<HTMLDialogElement>("settings-dialog"),
    settingsForm: getElement<HTMLFormElement>("settings-form"),
    settingsAuthUrl: getElement<HTMLInputElement>("settings-auth-url"),
    settingsWsUrl: getElement<HTMLInputElement>("settings-ws-url"),
    settingsDefaultRoom: getElement<HTMLInputElement>("settings-default-room"),
    settingsError: getElement<HTMLElement>("settings-error"),
    settingsResetButton: getElement<HTMLButtonElement>("settings-reset-button"),
    settingsCancelButton: getElement<HTMLButtonElement>("settings-cancel-button"),
  };

  const cleanupFormA11y = initFormAccessibility(document);
  initPasswordToggles(document);
  enhanceModalDialog(el.settingsDialog);

  const drawer = createSidebarDrawer({
    sidebar: el.sidebar,
    openButton: el.drawerOpenButton,
    closeButton: el.drawerCloseButton,
    inertTarget: el.workspaceMain,
  });

  const api = new AuthApiClient({
    getBaseUrl: () => endpointConfig.authBaseUrl,
    fetchImpl: options?.fetchImpl,
  });

  const setAuthFeedback = (message: string, tone: "neutral" | "success" | "error" = "neutral") => {
    el.authLog.dataset.tone = tone;
    el.authLog.textContent = `${formatTime(new Date())}  ${message}`;
  };

  const syncEndpointPreview = () => {
    el.authEndpointPreview.textContent = `${endpointConfig.authBaseUrl} · ${endpointConfig.wsBaseUrl}`;
  };

  const updateByteCounter = () => {
    const bytes = utf8ByteLength(el.messageInput.value.trim());
    el.byteCounter.textContent = `${bytes} / ${MAX_MESSAGE_UTF8_BYTES} B`;
    el.byteCounter.dataset.state =
      bytes > MAX_MESSAGE_UTF8_BYTES
        ? "over"
        : bytes > MAX_MESSAGE_UTF8_BYTES * 0.85
          ? "warn"
          : "ok";
  };

  const scrollToLatest = (smooth = false) => {
    stickToBottom = true;
    el.jumpLatestButton.hidden = true;
    const prefersReducedMotion =
      typeof window !== "undefined" &&
      typeof window.matchMedia === "function" &&
      window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (typeof el.messagesScroll.scrollTo === "function") {
      el.messagesScroll.scrollTo({
        top: el.messagesScroll.scrollHeight,
        behavior: smooth && !prefersReducedMotion ? "smooth" : "auto",
      });
    } else {
      el.messagesScroll.scrollTop = el.messagesScroll.scrollHeight;
    }
  };

  const appendTimelineEntry = (entry: TimelineEntry) => {
    el.messagesEmpty.hidden = true;

    const item = document.createElement("li");
    item.className = "timeline-item";

    if (entry.kind === "message") {
      item.dataset.kind = "message";
      item.dataset.self = String(entry.isSelf);

      const article = document.createElement("article");
      article.className = "message-card";

      const meta = document.createElement("header");
      meta.className = "message-meta";

      const sender = document.createElement("span");
      sender.className = "message-sender";
      sender.textContent = entry.senderName;

      const time = document.createElement("time");
      time.className = "message-time";
      time.dateTime = entry.sentAt;
      time.textContent = formatTime(entry.sentAt);

      meta.append(sender, time);

      const body = document.createElement("p");
      body.className = "message-body";
      body.textContent = entry.content;

      article.append(meta, body);
      item.append(article);
    } else {
      item.dataset.kind = entry.kind;

      const notice = document.createElement("div");
      notice.className = "timeline-notice";

      const badge = document.createElement("span");
      badge.className = "notice-badge";
      badge.textContent = entry.kind === "error" ? "Error" : "System";

      const text = document.createElement("span");
      text.className = "notice-text";
      text.textContent = entry.text;

      const time = document.createElement("time");
      time.className = "notice-time";
      time.dateTime = entry.timestamp;
      time.textContent = formatTime(entry.timestamp);

      notice.append(badge, text, time);
      item.append(notice);
    }

    el.messagesList.appendChild(item);

    if (stickToBottom) {
      scrollToLatest(false);
    } else {
      el.jumpLatestButton.hidden = false;
    }
  };

  const renderRecentRooms = (snapshot: SessionSnapshot) => {
    const items = snapshot.recentRooms.map((roomName) => {
      const li = document.createElement("li");
      const button = document.createElement("button");
      button.type = "button";
      button.className = "room-chip";
      button.dataset.room = roomName;
      const isActive = roomName === snapshot.selectedRoom && snapshot.channelId !== null;
      button.setAttribute("aria-current", isActive ? "true" : "false");

      const hash = document.createElement("span");
      hash.className = "room-hash";
      hash.setAttribute("aria-hidden", "true");
      hash.textContent = "#";

      const label = document.createElement("span");
      label.textContent = roomName;

      button.append(hash, label);
      button.addEventListener("click", () => {
        el.roomInput.value = roomName;
        void session.requestRoomChange(roomName);
        if (drawer.isDrawerMode()) {
          drawer.close();
        }
      });

      li.append(button);
      return li;
    });

    el.recentRoomsList.replaceChildren(...items);
  };

  const renderState = (snapshot: SessionSnapshot) => {
    // Auth badge
    el.authStatus.dataset.state = snapshot.authenticated ? "authenticated" : "offline";
    el.authStatusText.textContent = snapshot.authenticated ? "Authenticated" : "Offline";

    // Token badge + expiry readout
    el.tokenStatus.dataset.state = snapshot.tokenStatus;
    const tokenLabels: Record<SessionSnapshot["tokenStatus"], string> = {
      missing: "Token missing",
      valid: "Token valid",
      expired: "Token expired",
      refreshing: "Refreshing token",
    };
    el.tokenStatusText.textContent = tokenLabels[snapshot.tokenStatus];

    if (snapshot.accessExpiry) {
      el.accessExpiry.textContent = formatTime(snapshot.accessExpiry);
      el.accessRemaining.textContent = formatRemainingDuration(snapshot.accessExpiry);
    } else {
      el.accessExpiry.textContent = "Unknown";
      el.accessRemaining.textContent = "—";
    }

    // Connection badge
    el.connectionStatus.dataset.state = snapshot.connectionStatus;
    const connectionLabels: Record<SessionSnapshot["connectionStatus"], string> = {
      closed: "WS closed",
      connecting: "WS connecting",
      open: "WS open",
      error: "WS error",
    };
    el.connectionStatusText.textContent = connectionLabels[snapshot.connectionStatus];

    // User & Room
    if (snapshot.user) {
      el.userLabel.textContent = `${snapshot.user.userName} · ${snapshot.user.email}`;
    } else {
      el.userLabel.textContent = "Not signed in";
    }

    el.roomHeading.textContent = snapshot.selectedRoom;
    el.channelIdLabel.textContent = snapshot.channelId
      ? snapshot.channelId.slice(0, 8)
      : "unresolved";
    renderRecentRooms(snapshot);

    // View transition between Auth and Chat
    const nextView = snapshot.authenticated ? "chat" : "auth";
    if (nextView !== activeView) {
      activeView = nextView;
      runViewTransition(
        () => {
          el.authView.hidden = nextView !== "auth";
          el.chatView.hidden = nextView !== "chat";
        },
        () => {
          if (nextView === "chat") {
            document.title = `#${snapshot.selectedRoom} | Musak`;
            el.roomHeading.focus();
          } else {
            document.title = "Sign in | Musak";
            el.authHeading.focus();
          }
        },
      );
    } else if (nextView === "chat") {
      document.title = `#${snapshot.selectedRoom} | Musak`;
    }
  };

  const session = new ChatSession({
    api,
    getConfig: () => endpointConfig,
    createSocket: options?.createSocket,
    hooks: {
      onStateChange: renderState,
      onTimelineAppend: appendTimelineEntry,
      onTimelineClear: () => {
        el.messagesList.replaceChildren();
        el.messagesEmpty.hidden = false;
        el.jumpLatestButton.hidden = true;
        stickToBottom = true;
      },
    },
  });

  // Accessible Auth Tabs with roving tabindex & keyboard navigation
  const tabs: readonly { name: AuthTab; tab: HTMLButtonElement; panel: HTMLElement }[] = [
    { name: "login", tab: el.loginTab, panel: el.loginPanel },
    { name: "signup", tab: el.signupTab, panel: el.signupPanel },
  ];

  const activateTab = (name: AuthTab, focusTab = false) => {
    for (const item of tabs) {
      const selected = item.name === name;
      item.tab.setAttribute("aria-selected", String(selected));
      item.tab.tabIndex = selected ? 0 : -1;
      item.panel.hidden = !selected;
      if (selected && focusTab) {
        item.tab.focus();
      }
    }
    if (activeView === "auth") {
      document.title = name === "login" ? "Sign in | Musak" : "Create account | Musak";
    }
  };

  el.loginTab.addEventListener("click", () => activateTab("login"));
  el.signupTab.addEventListener("click", () => activateTab("signup"));

  el.tablist.addEventListener("keydown", (event) => {
    const currentIndex = tabs.findIndex((item) => item.tab === document.activeElement);
    if (currentIndex === -1) return;

    let nextIndex = currentIndex;
    if (event.key === "ArrowRight") {
      nextIndex = (currentIndex + 1) % tabs.length;
    } else if (event.key === "ArrowLeft") {
      nextIndex = (currentIndex - 1 + tabs.length) % tabs.length;
    } else if (event.key === "Home") {
      nextIndex = 0;
    } else if (event.key === "End") {
      nextIndex = tabs.length - 1;
    } else {
      return;
    }

    event.preventDefault();
    const target = tabs[nextIndex];
    if (target) {
      activateTab(target.name, true);
    }
  });

  // Auth form handlers
  el.loginForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (!el.loginForm.reportValidity()) return;

    const email = el.loginEmail.value.trim();
    const password = el.loginPassword.value;

    setFormBusy(el.loginForm, true);
    setAuthFeedback("Signing in...");
    try {
      await session.login({ email, password });
      setAuthFeedback("Signed in.", "success");
    } catch (error) {
      setAuthFeedback(error instanceof Error ? error.message : String(error), "error");
    } finally {
      setFormBusy(el.loginForm, false);
    }
  });

  el.signupForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (!el.signupForm.reportValidity()) return;

    const userName = el.signupUsername.value.trim();
    const email = el.signupEmail.value.trim();
    const password = el.signupPassword.value;

    setFormBusy(el.signupForm, true);
    setAuthFeedback("Creating account...");
    try {
      await session.signup({ user_name: userName, email, password });
      el.loginEmail.value = email;
      el.loginPassword.value = password;
      activateTab("login");
      setAuthFeedback("Account created. Sign in credentials filled.", "success");
      el.loginEmail.focus();
    } catch (error) {
      setAuthFeedback(error instanceof Error ? error.message : String(error), "error");
    } finally {
      setFormBusy(el.signupForm, false);
    }
  });

  // Room switching
  el.roomForm.addEventListener("submit", (event) => {
    event.preventDefault();
    void session.requestRoomChange(el.roomInput.value);
    if (drawer.isDrawerMode()) {
      drawer.close();
    }
  });

  // Composer: IME-safe Enter-to-submit + UTF-8 byte counter
  el.messageInput.addEventListener("input", updateByteCounter);
  el.messageInput.addEventListener("keydown", (event) => {
    if (event.key === "Enter" && !event.shiftKey) {
      event.preventDefault();
      // Guard against IME composition confirmation (including Safari's keyCode 229 fallback).
      if (event.isComposing || event.keyCode === 229) {
        return;
      }
      el.messageForm.requestSubmit();
    }
  });

  el.messageForm.addEventListener("submit", (event) => {
    event.preventDefault();
    const sent = session.sendMessage(el.messageInput.value);
    if (sent) {
      el.messageInput.value = "";
      updateByteCounter();
      el.messageInput.focus();
    }
  });

  // Smart auto-scroll tracking
  el.messagesScroll.addEventListener("scroll", () => {
    const distanceFromBottom =
      el.messagesScroll.scrollHeight -
      el.messagesScroll.scrollTop -
      el.messagesScroll.clientHeight;
    stickToBottom = distanceFromBottom < 48;
    if (stickToBottom) {
      el.jumpLatestButton.hidden = true;
    }
  });

  el.jumpLatestButton.addEventListener("click", () => scrollToLatest(true));

  // Session actions
  el.refreshButton.addEventListener("click", async () => {
    el.refreshButton.disabled = true;
    try {
      await session.refreshAccessToken();
    } catch (error) {
      appendTimelineEntry({
        kind: "error",
        text: error instanceof Error ? error.message : String(error),
        timestamp: new Date().toISOString(),
      });
    } finally {
      el.refreshButton.disabled = false;
    }
  });

  el.reconnectButton.addEventListener("click", () => {
    void session.connectWebSocket();
  });

  el.logoutButton.addEventListener("click", async () => {
    if (drawer.isDrawerMode()) {
      drawer.close();
    }
    const result = await session.revokeAndLogout();
    setAuthFeedback(result, result.includes("failed") ? "error" : "neutral");
  });

  // Endpoint settings native <dialog>
  const openSettings = () => {
    el.settingsAuthUrl.value = endpointConfig.authBaseUrl;
    el.settingsWsUrl.value = endpointConfig.wsBaseUrl;
    el.settingsDefaultRoom.value = endpointConfig.defaultRoom;
    el.settingsError.hidden = true;
    el.settingsError.textContent = "";
    el.settingsDialog.showModal();
  };

  document.querySelectorAll<HTMLButtonElement>("[data-open-settings]").forEach((button) => {
    button.addEventListener("click", openSettings);
  });

  el.settingsCancelButton.addEventListener("click", () => {
    void closeDialogWithAnimation(el.settingsDialog, "cancel");
  });

  el.settingsResetButton.addEventListener("click", () => {
    el.settingsAuthUrl.value = DEFAULT_CONFIG.authBaseUrl;
    el.settingsWsUrl.value = DEFAULT_CONFIG.wsBaseUrl;
    el.settingsDefaultRoom.value = DEFAULT_CONFIG.defaultRoom;
    el.settingsError.hidden = true;
    endpointConfig = resetEndpointConfig(storage);
    syncEndpointPreview();
  });

  el.settingsForm.addEventListener("submit", (event) => {
    event.preventDefault();
    try {
      endpointConfig = saveEndpointConfig(
        {
          authBaseUrl: el.settingsAuthUrl.value,
          wsBaseUrl: el.settingsWsUrl.value,
          defaultRoom: el.settingsDefaultRoom.value,
        },
        storage,
      );
      el.roomInput.value = endpointConfig.defaultRoom;
      syncEndpointPreview();
      void closeDialogWithAnimation(el.settingsDialog, "saved");
      setAuthFeedback("Server endpoints updated.", "success");
    } catch (error) {
      el.settingsError.textContent = error instanceof Error ? error.message : String(error);
      el.settingsError.hidden = false;
    }
  });

  el.settingsDialog.addEventListener("close", () => {
    el.settingsDialog.returnValue = "";
  });

  // Cleanup on page unload + 1-second token status heartbeat
  const onUnload = () => session.closeWebSocket();
  window.addEventListener("pagehide", onUnload);
  window.addEventListener("beforeunload", onUnload);

  const ticker = window.setInterval(() => {
    renderState(session.getSnapshot());
  }, 1000);

  // Initial render
  el.roomInput.value = endpointConfig.defaultRoom;
  syncEndpointPreview();
  activateTab("login");
  updateByteCounter();
  renderState(session.getSnapshot());

  return {
    session,
    getConfig: () => ({ ...endpointConfig }),
    destroy() {
      window.clearInterval(ticker);
      window.removeEventListener("pagehide", onUnload);
      window.removeEventListener("beforeunload", onUnload);
      cleanupFormA11y();
      session.closeWebSocket();
    },
  };
}
