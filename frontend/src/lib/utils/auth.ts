import { navigate } from "svelte-routing";
import { authStore, type AuthUser } from "../../stores/authStore";

const ACCESS_TOKEN_KEY = "accessToken";
const REFRESH_TOKEN_KEY = "refreshToken";
export const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL || "http://localhost:8000";

function performLogoutActions(
  reason: string = "Sesi tidak valid atau logout."
): void {
  localStorage.removeItem(ACCESS_TOKEN_KEY);
  localStorage.removeItem(REFRESH_TOKEN_KEY);

  authStore.setUnauthenticated(reason);
}

export function storeTokens(
  accessToken: string | null,
  refreshToken: string | null
): void {
  if (accessToken) localStorage.setItem(ACCESS_TOKEN_KEY, accessToken);
  else localStorage.removeItem(ACCESS_TOKEN_KEY);
  if (refreshToken) localStorage.setItem(REFRESH_TOKEN_KEY, refreshToken);
  else localStorage.removeItem(REFRESH_TOKEN_KEY);
}

export function getTokens(): {
  accessToken: string | null;
  refreshToken: string | null;
} {
  return {
    accessToken: localStorage.getItem(ACCESS_TOKEN_KEY),
    refreshToken: localStorage.getItem(REFRESH_TOKEN_KEY),
  };
}

export async function checkAuthSession(): Promise<boolean> {
  authStore.setLoading(true);
  const accessToken = localStorage.getItem(ACCESS_TOKEN_KEY);

  if (!accessToken) {
    authStore.setUnauthenticated("Tidak ada sesi aktif.");
    return false;
  }

  try {
    const response = await fetch(`${API_BASE_URL}/validate-token`, {
      method: "POST",
      headers: {
        Authorization: `Bearer ${accessToken}`,
        Accept: "application/json",
      },
    });

    if (response.ok) {
      const data = await response.json();
      if (data.status === "success" && data.data?.user) {
        authStore.setAuthenticated(data.data.user as AuthUser);
        return true;
      } else {
        authStore.setUnauthenticated("Format data sesi tidak valid.");
        return false;
      }
    } else if (response.status === 401) {
      const refreshSuccess = await refreshAuthToken();
      return refreshSuccess;
    } else {
      const errorText = await response
        .text()
        .catch(() => `Status ${response.status}`);
      console.error(
        `checkAuthSession: Backend validation failed (Status: ${response.status}). Error: ${errorText}`
      );
      authStore.setUnauthenticated(
        `Gagal validasi sesi (Server Error ${response.status})`
      );
      return false;
    }
  } catch (error: unknown) {
    console.error(
      "checkAuthSession: Network/Fetch error during validation:",
      error
    );
    authStore.setUnauthenticated("Gagal validasi sesi (Network Error).");
    return false;
  }
}

export async function refreshAuthToken(): Promise<boolean> {
  const refreshToken = localStorage.getItem(REFRESH_TOKEN_KEY);

  if (!refreshToken) {
    performLogoutActions("Tidak ada refresh token.");
    return false;
  }

  try {
    const response = await fetch(`${API_BASE_URL}/refresh-token`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Accept: "application/json",
      },
      body: JSON.stringify({ refreshToken }),
    });

    if (!response.ok) {
      const errorText = await response
        .text()
        .catch(() => `Status ${response.status}`);
      console.log(
        `refreshAuthToken: Refresh failed (Status: ${response.status}). Error: ${errorText}. Logging out.`
      );
      performLogoutActions(`Sesi berakhir (refresh gagal: ${response.status})`);
      return false;
    } else {
      const data = await response.json();
      if (
        data.status === "success" &&
        data.data?.accessToken &&
        data.data?.user
      ) {
        console.log(
          "refreshAuthToken: Refresh successful. Storing new tokens, setting authenticated."
        );
        storeTokens(data.data.accessToken, data.data.refreshToken);
        authStore.setAuthenticated(data.data.user as AuthUser);
        return true;
      } else {
        console.warn(
          "refreshAuthToken: Refresh OK, but invalid data format from server. Logging out.",
          data
        );
        performLogoutActions("Format data refresh tidak valid.");
        return false;
      }
    }
  } catch (error: unknown) {
    console.error(
      "refreshAuthToken: Network/Fetch error during refresh:",
      error
    );

    authStore.setUnauthenticated("Gagal refresh sesi (Network Error).");
    return false;
  }
}

export function initializeAuth(): void {
  checkAuthSession();
}

export function logoutUser(): void {
  performLogoutActions("Pengguna keluar.");
  navigate("/login", { replace: true });
}
