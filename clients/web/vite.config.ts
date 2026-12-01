import fs from "node:fs";
import path from "node:path";
import { defineConfig, loadEnv } from "vite";

function resolveDevHttps(env: Record<string, string>) {
  if (env.VITE_DEV_HTTPS === "false") {
    return undefined;
  }

  const certPath = path.resolve(
    process.cwd(),
    env.VITE_TLS_CERT_FILE || "../ChatServer/secrets/server.crt",
  );
  const keyPath = path.resolve(
    process.cwd(),
    env.VITE_TLS_KEY_FILE || "../ChatServer/secrets/server.key",
  );

  if (fs.existsSync(certPath) && fs.existsSync(keyPath)) {
    return {
      cert: fs.readFileSync(certPath),
      key: fs.readFileSync(keyPath),
    };
  }

  return undefined;
}

const securityHeaders = {
  "X-Content-Type-Options": "nosniff",
  "Referrer-Policy": "strict-origin-when-cross-origin",
  "Permissions-Policy": "camera=(), geolocation=(), microphone=()",
};

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), "");
  const https = resolveDevHttps(env);
  const authTarget = env.VITE_AUTH_PROXY_TARGET || env.VITE_AUTH_BASE_URL || "https://localhost:8060";
  const wsTarget = env.VITE_WS_PROXY_TARGET || env.VITE_WS_BASE_URL || "wss://localhost:8080";

  return {
    build: {
      target: "esnext",
    },
    server: {
      host: "localhost",
      port: Number(env.VITE_DEV_PORT || 5173),
      strictPort: true,
      https,
      headers: securityHeaders,
      proxy: {
        "/api": {
          target: authTarget,
          secure: false,
          changeOrigin: false,
        },
        "/ws": {
          target: wsTarget,
          ws: true,
          secure: false,
          changeOrigin: false,
        },
      },
    },
    preview: {
      host: "localhost",
      port: Number(env.VITE_PREVIEW_PORT || 4173),
      strictPort: true,
      https,
      headers: securityHeaders,
    },
  };
});
