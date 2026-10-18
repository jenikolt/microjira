/// <reference types="vite/client" />

/** The build stamp `build:web` passes to the SPA (Taskfile.yml, 031). */
interface ImportMetaEnv {
  readonly VITE_APP_VERSION?: string;
}
