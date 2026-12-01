/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_AUTH_BASE_URL?: string;
  readonly VITE_WS_BASE_URL?: string;
  readonly VITE_DEFAULT_ROOM?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
