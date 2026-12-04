import { navigate } from "svelte-routing";
import { get } from "svelte/store";
import { authStore } from "../../stores/authStore";

export async function requireAuth(): Promise<boolean> {
  const currentStoreState = get(authStore);

  if (currentStoreState.isLoading) {
    return false;
  }

  if (currentStoreState.isAuthenticated) {
    return true;
  }

  navigate("/login", { replace: true });
  return false;
}

export function redirectIfLoggedIn(): boolean {
  const currentStoreState = get(authStore);

  if (currentStoreState.isLoading) {
    return true;
  }

  if (currentStoreState.isAuthenticated) {
    navigate("/home", { replace: true });
    return false;
  }

  return true;
}
