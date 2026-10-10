const config = Object.freeze({
  userManagementBaseURL: "https://localhost:8060",
  defaultRoom: "general",
});

const state = {
  selectedRoom: config.defaultRoom,
  accessToken: "",
  refreshToken: "",
  currentUser: null,
  connection: null,
  channelID: null,
  seenMessageIDs: new Set(),
};

const elements = {};

function element(id) {
  const found = document.getElementById(id);
  if (!found) {
    throw new Error(`missing required element #${id}`);
  }
  return found;
}

function cacheElements() {
  const ids = [
    "auth-view", "chat-view", "auth-status", "auth-log",
    "login-tab", "signup-tab", "login-form", "signup-form",
    "login-email", "login-password", "signup-username", "signup-email", "signup-password",
    "user-label", "room-label", "token-status", "connection-status", "access-expiry",
    "room-form", "room-input", "messages", "message-form", "message-input",
    "refresh-button", "reconnect-button", "logout-button",
  ];

  for (const id of ids) {
    elements[id] = element(id);
  }
}

function setText(id, value) {
  elements[id].textContent = value;
}

function setFormBusy(form, busy) {
  for (const control of form.elements) {
    control.disabled = busy;
  }
}

function authLog(message) {
  setText("auth-log", `${new Date().toLocaleTimeString()}  ${message}`);
}

function appendMessage(message, kind = "message") {
  const row = document.createElement("div");
  row.className = `message ${kind}`;
  row.textContent = message;
  elements.messages.appendChild(row);
  elements.messages.scrollTop = elements.messages.scrollHeight;
}

function decodeJwtPayload(token) {
  const payloadSegment = token.split(".")[1];
  if (!payloadSegment) {
    throw new Error("invalid JWT");
  }

  const base64 = payloadSegment.replace(/-/g, "+").replace(/_/g, "/");
  const padded = base64.padEnd(base64.length + (4 - base64.length % 4) % 4, "=");
  return JSON.parse(atob(padded));
}

function tokenExpiry(token) {
  if (!token) {
    return null;
  }

  try {
    const payload = decodeJwtPayload(token);
    return payload.exp ? new Date(payload.exp * 1000) : null;
  } catch {
    return null;
  }
}

function isAccessTokenExpired() {
  const expiry = tokenExpiry(state.accessToken);
  return !expiry || expiry <= new Date();
}

function updateTokenStatus() {
  const expiry = tokenExpiry(state.accessToken);
  if (!expiry) {
    setText("token-status", "token missing");
    setText("access-expiry", "unknown");
    return;
  }

  const expired = expiry <= new Date();
  setText("token-status", expired ? "token expired" : "token valid");
  setText("access-expiry", expiry.toLocaleTimeString());
}

function showChat() {
  elements["auth-view"].classList.add("hidden");
  elements["chat-view"].classList.remove("hidden");
  setText("user-label", `${state.currentUser.userName} <${state.currentUser.email}>`);
  setText("room-label", state.selectedRoom);
  updateTokenStatus();
}

function showAuth() {
  elements["chat-view"].classList.add("hidden");
  elements["auth-view"].classList.remove("hidden");
  setText("auth-status", "offline");
}

async function apiFetch(path, options = {}) {
  const response = await fetch(`${config.userManagementBaseURL}${path}`, {
    mode: "cors",
    ...options,
    headers: {
      "Content-Type": "application/json",
      ...options.headers,
    },
  });

  if (response.status === 204) {
    return null;
  }

  const text = await response.text();
  let data = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = { error: text };
    }
  }

  if (!response.ok) {
    throw new Error(data?.error || response.statusText || `request failed (${response.status})`);
  }

  return data;
}

async function signup(event) {
  event.preventDefault();
  const form = event.currentTarget;
  const body = {
    user_name: elements["signup-username"].value.trim(),
    email: elements["signup-email"].value.trim(),
    password: elements["signup-password"].value,
  };

  setFormBusy(form, true);
  authLog("creating account...");
  try {
    await apiFetch("/api/signup", {
      method: "POST",
      body: JSON.stringify(body),
    });
    authLog("account created. login form filled.");
    elements["login-email"].value = body.email;
    elements["login-password"].value = body.password;
    activateTab("login");
  } catch (error) {
    authLog(error.message);
  } finally {
    setFormBusy(form, false);
  }
}

async function login(event) {
  event.preventDefault();
  const form = event.currentTarget;
  const body = {
    email: elements["login-email"].value.trim(),
    password: elements["login-password"].value,
  };

  setFormBusy(form, true);
  authLog("logging in...");
  try {
    const data = await apiFetch("/api/login", {
      method: "POST",
      body: JSON.stringify(body),
    });

    state.accessToken = data.access_token;
    state.refreshToken = data.refresh_token;
    state.currentUser = {
      id: data.user_id,
      userName: data.user_name,
      email: data.email,
    };

    setText("auth-status", "authenticated");
    showChat();
    connectWebSocket();
  } catch (error) {
    authLog(error.message);
  } finally {
    setFormBusy(form, false);
  }
}

async function refreshAccessToken() {
  if (!state.refreshToken) {
    throw new Error("missing refresh token");
  }

  setText("token-status", "refreshing");
  const data = await apiFetch("/api/refresh", {
    method: "POST",
    headers: { Authorization: `Bearer ${state.refreshToken}` },
  });

  state.accessToken = data.access_token;
  updateTokenStatus();
  appendMessage("access token refreshed", "system");
  return state.accessToken;
}

async function revokeAndLogout() {
  const token = state.refreshToken;
  closeWebSocket();
  state.accessToken = "";
  state.refreshToken = "";
  state.currentUser = null;
  state.channelID = null;
  state.seenMessageIDs.clear();
  elements.messages.replaceChildren();
  showAuth();

  if (!token) {
    authLog("logged out.");
    return;
  }

  try {
    await apiFetch("/api/revoke", {
      method: "POST",
      headers: { Authorization: `Bearer ${token}` },
    });
    authLog("refresh token revoked.");
  } catch (error) {
    authLog(`logout local; revoke failed: ${error.message}`);
  }
}

function closeWebSocket() {
  const connection = state.connection;
  state.connection = null;
  if (connection) {
    connection.close();
  }
  setText("connection-status", "ws closed");
}

async function connectWebSocket(hasRetried = false) {
  if (!("WebSocket" in window)) {
    appendMessage("browser does not support websockets", "error");
    return;
  }

  if (isAccessTokenExpired()) {
    try {
      await refreshAccessToken();
      await connectWebSocket(true);
    } catch (error) {
      appendMessage(error.message, "error");
    }
    return;
  }

  closeWebSocket();
  setText("connection-status", "ws connecting");

  const socket = new WebSocket(`wss://${window.location.host}/ws?token=${encodeURIComponent(state.accessToken)}`);
  state.connection = socket;
  let opened = false;

  socket.addEventListener("open", () => {
    if (state.connection !== socket) return;
    opened = true;
    setText("connection-status", "ws open");
    appendMessage(`connected as ${state.currentUser.userName}`, "system");
    changeRoom();
  });

  socket.addEventListener("close", async () => {
    if (state.connection !== socket) return;
    state.connection = null;
    setText("connection-status", "ws closed");

    if (!opened && !hasRetried) {
      appendMessage("websocket rejected token; refreshing", "system");
      try {
        await refreshAccessToken();
        await connectWebSocket(true);
      } catch (error) {
        appendMessage(error.message, "error");
      }
    }
  });

  socket.addEventListener("error", () => {
    if (state.connection === socket) {
      setText("connection-status", "ws error");
    }
  });

  socket.addEventListener("message", (event) => {
    if (state.connection !== socket) return;
    try {
      routeEvent(JSON.parse(event.data));
    } catch {
      appendMessage("received malformed websocket event", "error");
    }
  });
}

function routeEvent(event) {
  switch (event.type) {
    case "new_message": {
      if (state.seenMessageIDs.has(event.payload.message_id)) return;
      state.seenMessageIDs.add(event.payload.message_id);
      const sent = new Date(event.payload.sent_at).toLocaleTimeString();
      appendMessage(`${sent}  ${event.payload.sender_name}: ${event.payload.content}`);
      break;
    }
    case "room_changed":
      state.selectedRoom = event.payload.name;
      state.channelID = event.payload.channel_id;
      setText("room-label", state.selectedRoom);
      appendMessage(`joined ${state.selectedRoom}`, "system");
      break;
    case "message_accepted":
      appendMessage(`message accepted: ${event.payload.event_id}`, "system");
      break;
    case "error":
      appendMessage(event.payload.message, "error");
      break;
    default:
      appendMessage(`unsupported event: ${event.type}`, "error");
  }
}

function sendEvent(type, payload) {
  if (!state.connection || state.connection.readyState !== WebSocket.OPEN) {
    appendMessage("websocket is not connected", "error");
    return false;
  }

  state.connection.send(JSON.stringify({ type, payload }));
  return true;
}

function changeRoom(event) {
  event?.preventDefault();
  const name = elements["room-input"].value.trim() || config.defaultRoom;
  sendEvent("change_room", { name });
}

function sendMessage(event) {
  event.preventDefault();
  const message = elements["message-input"].value.trim();
  if (!message) return;

  if (new TextEncoder().encode(message).length > 4096) {
    appendMessage("message exceeds 4096 UTF-8 bytes", "error");
    return;
  }
  const sent = sendEvent("send_message", { message });
  if (sent) {
    elements["message-input"].value = "";
    elements["message-input"].focus();
  }
}

function activateTab(name) {
  const loginActive = name === "login";
  elements["login-tab"].classList.toggle("active", loginActive);
  elements["signup-tab"].classList.toggle("active", !loginActive);
  elements["login-tab"].setAttribute("aria-selected", String(loginActive));
  elements["signup-tab"].setAttribute("aria-selected", String(!loginActive));
  elements["login-form"].classList.toggle("active", loginActive);
  elements["signup-form"].classList.toggle("active", !loginActive);
  elements["login-form"].hidden = !loginActive;
  elements["signup-form"].hidden = loginActive;
}

function bindEvents() {
  elements["login-tab"].addEventListener("click", () => activateTab("login"));
  elements["signup-tab"].addEventListener("click", () => activateTab("signup"));
  elements["login-form"].addEventListener("submit", login);
  elements["signup-form"].addEventListener("submit", signup);
  elements["room-form"].addEventListener("submit", changeRoom);
  elements["message-form"].addEventListener("submit", sendMessage);
  elements["refresh-button"].addEventListener("click", async () => {
    try {
      await refreshAccessToken();
    } catch (error) {
      appendMessage(error.message, "error");
    }
  });
  elements["reconnect-button"].addEventListener("click", () => connectWebSocket());
  elements["logout-button"].addEventListener("click", revokeAndLogout);
  window.addEventListener("beforeunload", closeWebSocket);
}

function init() {
  cacheElements();
  bindEvents();
  activateTab("login");
  updateTokenStatus();
  window.setInterval(updateTokenStatus, 1000);
}

init();
