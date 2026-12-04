import type { SvelteComponent } from "svelte";

interface BasicRouteDefinition {
  path: string;
  component: typeof SvelteComponent;
  props?: Record<string, any>;
  [key: string]: any;
}

export function protectRoute(
  path: string,
  component: typeof SvelteComponent,
  wrapperComponent: typeof SvelteComponent
): BasicRouteDefinition {
  if (!path || typeof path !== "string") {
    throw new Error("protectRoute requires a valid string path.");
  }
  if (!component) {
    throw new Error(
      `protectRoute for path "${path}" requires a valid component.`
    );
  }
  if (!wrapperComponent) {
    throw new Error(
      `protectRoute for path "${path}" requires a valid wrapperComponent.`
    );
  }

  const routeProps = {
    component: component,
  };

  return {
    path: path,
    component: wrapperComponent,
    props: routeProps,
  };
}
