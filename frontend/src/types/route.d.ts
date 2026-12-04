import type { SvelteComponent } from "svelte";

export interface AppRoute {
  path: string;
  component: typeof SvelteComponent;
  props?: Record<string, any>;
  [key: string]: any;
}
