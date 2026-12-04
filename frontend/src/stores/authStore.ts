import { writable } from "svelte/store";

export interface AuthUser {
  id: string;
  name: string;
  username: string;
  email: string;
  profilePicture: string;
  bio?: string;
  joinedAt?: string;
  followersCount?: number;
  followingCount?: number;
  isVerified?: boolean;
  isPrivate?: boolean;
  isAdmin: boolean;
}

export interface AuthState {
  isAuthenticated: boolean;
  user: AuthUser | null;
  isLoading: boolean;
  error: string | null;
}

const initialAuthState: AuthState = {
  isAuthenticated: false,
  user: null,
  isLoading: true,
  error: null,
};

function createAuthStore() {
  const { subscribe, update } = writable<AuthState>(initialAuthState);

  subscribe((newState) => {
    console.log("%c AuthStore Updated:", "color: purple; font-weight: bold;", {
      isLoading: newState.isLoading,
      isAuthenticated: newState.isAuthenticated,
      user: newState.user
        ? { id: newState.user.id, email: newState.user.email }
        : null,
      error: newState.error,
    });
  });

  return {
    subscribe,

    setAuthenticated: (userData: AuthUser) => {
      console.log(
        "%c authStore: setAuthenticated called",
        "color: green; font-weight: bold;",
        userData
      );
      update((state) => ({
        ...state,
        isAuthenticated: true,
        user: userData,
        isLoading: false,
        error: null,
      }));
    },

    setUnauthenticated: (errorMsg: string | null = null) => {
      console.log(
        `%c authStore: setUnauthenticated called. Reason: ${
          errorMsg || "No reason specified."
        }`,
        "color: red;"
      );
      update((state) => ({
        ...state,
        isAuthenticated: false,
        user: null,
        isLoading: false,
        error: errorMsg,
      }));
    },

    setLoading: (loading: boolean) => {
      console.log(
        `%c authStore: setLoading(${loading}) called`,
        "color: orange;"
      );
      update((state) => {
        if (state.isLoading === loading) return state;
        return { ...state, isLoading: loading };
      });
    },
  };
}

export const authStore = createAuthStore();
