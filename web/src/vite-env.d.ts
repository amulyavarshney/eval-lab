/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_DEMO?: string
  readonly VITE_PAGES?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
