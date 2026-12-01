import { describe, expect, it } from "vitest";
import {
  decodeJwtPayload,
  formatRemainingDuration,
  getTokenExpiry,
  isTokenExpired,
} from "../src/jwt.ts";

function makeJwt(payload: Record<string, unknown>): string {
  const encode = (obj: Record<string, unknown>) =>
    Buffer.from(JSON.stringify(obj)).toString("base64url");
  return `${encode({ alg: "HS256", typ: "JWT" })}.${encode(payload)}.signature`;
}

describe("jwt helpers", () => {
  it("decodes UTF-8 base64url JWT payloads", () => {
    const token = makeJwt({ sub: "user-1", name: "Ålice 🚀", exp: 1_900_000_000 });
    expect(decodeJwtPayload(token)).toEqual({
      sub: "user-1",
      name: "Ålice 🚀",
      exp: 1_900_000_000,
    });
  });

  it("returns null expiry for empty or malformed tokens", () => {
    expect(getTokenExpiry("")).toBeNull();
    expect(getTokenExpiry("not-a-jwt")).toBeNull();
    expect(getTokenExpiry("a.!!!.c")).toBeNull();
  });

  it("evaluates token expiry relative to current time", () => {
    const now = new Date("2026-10-10T12:00:00Z");
    const future = makeJwt({ exp: Math.floor(now.getTime() / 1000) + 120 });
    const past = makeJwt({ exp: Math.floor(now.getTime() / 1000) - 5 });

    expect(isTokenExpired(future, now)).toBe(false);
    expect(isTokenExpired(past, now)).toBe(true);
    expect(isTokenExpired("", now)).toBe(true);
  });

  it("formats remaining durations cleanly", () => {
    const now = new Date("2026-10-10T12:00:00Z");
    expect(formatRemainingDuration(new Date(now.getTime() - 1000), now)).toBe("expired");
    expect(formatRemainingDuration(new Date(now.getTime() + 45_000), now)).toBe("45s");
    expect(formatRemainingDuration(new Date(now.getTime() + 125_000), now)).toBe("2m 5s");
    expect(formatRemainingDuration(new Date(now.getTime() + 3_720_000), now)).toBe("1h 2m");
  });
});
