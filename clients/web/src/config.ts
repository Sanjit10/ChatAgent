import type { EndpointConfig } from "./types.ts";

const STORAGE_KEY = "musak.endpoints.v1";

export const MAX_MESSAGE_UTF8_BYTES = 4096;

export function normalizeOrigin(raw: string): string {
  return raw.trim().replace(/\/+$/, "");
}

function resolveDefaultAuthBaseUrl(): string {
  if (import.meta.env?.VITE_AUTH_BASE_URL) {
    return normalizeOrigin(import.meta.env.VITE_AUTH_BASE_URL);
  }
  if (import.meta.env?.MODE === "development" && typeof window !== "undefined") {
    return normalizeOrigin(window.location.origin);
  }
  return "https://localhost:8060";
}

function resolveDefaultWsBaseUrl(): string {
  if (import.meta.env?.VITE_WS_BASE_URL) {
    return normalizeOrigin(import.meta.env.VITE_WS_BASE_URL);
  }
  if (import.meta.env?.MODE === "development" && typeof window !== "undefined") {
    const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    return normalizeOrigin(`${protocol}//${window.location.host}`);
  }
  return "wss://localhost:8080";
}

export const DEFAULT_CONFIG: Readonly<EndpointConfig> = Object.freeze({
  authBaseUrl: resolveDefaultAuthBaseUrl(),
  wsBaseUrl: resolveDefaultWsBaseUrl(),
  defaultRoom: (import.meta.env?.VITE_DEFAULT_ROOM ?? "general").trim() || "general",
});

export function validateEndpointUrl(raw: string, allowedProtocols: readonly string[]): string {
  const trimmed = normalizeOrigin(raw);
  let parsed: URL;
  try {
    parsed = new URL(trimmed);
  } catch (cause) {
    throw new Error(`Invalid URL: "${raw}"`, { cause });
  }

  if (!allowedProtocols.includes(parsed.protocol)) {
    throw new Error(
      `URL "${raw}" must use one of: ${allowedProtocols.join(", ")}`,
    );
  }

  return normalizeOrigin(parsed.origin + parsed.pathname);
}

export function loadEndpointConfig(storage?: Pick<Storage, "getItem">): EndpointConfig {
  if (!storage) {
    return { ...DEFAULT_CONFIG };
  }

  try {
    const raw = storage.getItem(STORAGE_KEY);
    if (!raw) {
      return { ...DEFAULT_CONFIG };
    }
    const parsed = JSON.parse(raw) as Partial<EndpointConfig>;
    return {
      authBaseUrl: parsed.authBaseUrl
        ? validateEndpointUrl(parsed.authBaseUrl, ["https:", "http:"])
        : DEFAULT_CONFIG.authBaseUrl,
      wsBaseUrl: parsed.wsBaseUrl
        ? validateEndpointUrl(parsed.wsBaseUrl, ["wss:", "ws:"])
        : DEFAULT_CONFIG.wsBaseUrl,
      defaultRoom: parsed.defaultRoom?.trim() || DEFAULT_CONFIG.defaultRoom,
    };
  } catch {
    return { ...DEFAULT_CONFIG };
  }
}

export function saveEndpointConfig(
  config: EndpointConfig,
  storage?: Pick<Storage, "setItem">,
): EndpointConfig {
  const validated: EndpointConfig = {
    authBaseUrl: validateEndpointUrl(config.authBaseUrl, ["https:", "http:"]),
    wsBaseUrl: validateEndpointUrl(config.wsBaseUrl, ["wss:", "ws:"]),
    defaultRoom: config.defaultRoom.trim() || DEFAULT_CONFIG.defaultRoom,
  };

  storage?.setItem(STORAGE_KEY, JSON.stringify(validated));
  return validated;
}

export function resetEndpointConfig(storage?: Pick<Storage, "removeItem">): EndpointConfig {
  storage?.removeItem(STORAGE_KEY);
  return { ...DEFAULT_CONFIG };
}
