export interface JwtPayload {
  exp?: number;
  sub?: string;
  [key: string]: unknown;
}

export function decodeJwtPayload(token: string): JwtPayload {
  const segments = token.split(".");
  const payloadSegment = segments[1];
  if (!payloadSegment) {
    throw new Error("Invalid JWT format");
  }

  const base64 = payloadSegment.replace(/-/g, "+").replace(/_/g, "/");
  const padLength = (4 - (base64.length % 4)) % 4;
  const padded = base64.padEnd(base64.length + padLength, "=");

  const binary = atob(padded);
  const bytes = Uint8Array.from(binary, (char) => char.charCodeAt(0));
  const json = new TextDecoder().decode(bytes);
  return JSON.parse(json) as JwtPayload;
}

export function getTokenExpiry(token: string): Date | null {
  if (!token) {
    return null;
  }

  try {
    const payload = decodeJwtPayload(token);
    return typeof payload.exp === "number" ? new Date(payload.exp * 1000) : null;
  } catch {
    return null;
  }
}

export function isTokenExpired(token: string, now: Date = new Date()): boolean {
  const expiry = getTokenExpiry(token);
  return !expiry || expiry.getTime() <= now.getTime();
}

export function formatRemainingDuration(expiry: Date, now: Date = new Date()): string {
  const diffSeconds = Math.floor((expiry.getTime() - now.getTime()) / 1000);
  if (diffSeconds <= 0) {
    return "expired";
  }

  const hours = Math.floor(diffSeconds / 3600);
  const minutes = Math.floor((diffSeconds % 3600) / 60);
  const seconds = diffSeconds % 60;

  if (hours > 0) {
    return `${hours}h ${minutes}m`;
  }
  if (minutes > 0) {
    return `${minutes}m ${seconds}s`;
  }
  return `${seconds}s`;
}
