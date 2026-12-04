/// <reference types="svelte" />
/// <reference types="vite/client" />

declare global {
  interface Window {
    parentThreadAuthors?: Map<string, {username: string, name?: string, id?: string}>;
  }
}
