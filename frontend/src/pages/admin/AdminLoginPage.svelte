<script lang="ts">
  import { navigate } from "svelte-routing";
  import { authStore } from "../../stores/authStore";
  import { onMount } from "svelte";

  let email = "";
  let password = "";
  let isLoading = false;
  let errorMessage = "";

  onMount(() => {
    // Redirect if already logged in as admin
    if ($authStore.isAuthenticated && $authStore.user?.isAdmin) {
      navigate("/admin/dashboard");
    }
  });
  async function handleAdminLogin() {
    if (!email || !password) {
      errorMessage = "Please fill in all fields";
      return;
    }

    isLoading = true;
    errorMessage = "";

    try {
      const response = await fetch("http://localhost:8000/login", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Accept: "application/json",
        },
        body: JSON.stringify({ email, password }),
      });

      const data = await response.json();

      if (response.ok && data.status === "success") {
        // Store auth data
        localStorage.setItem("accessToken", data.data.accessToken);
        if (data.data.refreshToken) {
          localStorage.setItem("refreshToken", data.data.refreshToken);
        }

        // Fetch user data to check admin status
        const userResponse = await fetch("http://localhost:8000/users/me", {
          method: "GET",
          headers: {
            Authorization: `Bearer ${data.data.accessToken}`,
            Accept: "application/json",
          },
        });

        const userData = await userResponse.json();
        if (userResponse.ok && userData.status === "success") {
          // Check if user is admin
          if (userData.data.isAdmin) {
            authStore.setAuthenticated(userData.data);
            navigate("/admin/dashboard");
          } else {
            errorMessage = "Access denied. Admin privileges required.";
            localStorage.removeItem("accessToken");
            localStorage.removeItem("refreshToken");
          }
        } else {
          errorMessage = "Failed to verify admin status";
          localStorage.removeItem("accessToken");
          localStorage.removeItem("refreshToken");
        }
      } else {
        errorMessage = data.error || data.message || "Login failed";
      }
    } catch {
      errorMessage = "Network error. Please try again.";
    } finally {
      isLoading = false;
    }
  }
</script>

<svelte:head>
  <title>Admin Login - TPA</title>
</svelte:head>

<main class="admin-login-main">
  <div class="admin-login-container">
    <div class="admin-header">
      <h1>Admin Portal</h1>
      <p>Sign in to access administrative features</p>
    </div>

    {#if errorMessage}
      <div class="error-message">
        <svg
          width="16"
          height="16"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <circle cx="12" cy="12" r="10"></circle>
          <line x1="15" y1="9" x2="9" y2="15"></line>
          <line x1="9" y1="9" x2="15" y2="15"></line>
        </svg>
        {errorMessage}
      </div>
    {/if}

    <form on:submit|preventDefault={handleAdminLogin} class="admin-login-form">
      <div class="form-group">
        <label for="admin-email">Email Address</label>
        <input
          id="admin-email"
          type="email"
          bind:value={email}
          placeholder="Enter your admin email"
          required
          disabled={isLoading}
          autocomplete="email"
        />
      </div>

      <div class="form-group">
        <label for="admin-password">Password</label>
        <input
          id="admin-password"
          type="password"
          bind:value={password}
          placeholder="Enter your password"
          required
          disabled={isLoading}
          autocomplete="current-password"
        />
      </div>

      <div class="form-actions">
        <button type="submit" class="admin-login-btn" disabled={isLoading}>
          {#if isLoading}
            <span class="spinner"></span>
            Signing in...
          {:else}
            Sign In
          {/if}
        </button>
      </div>
    </form>
  </div>
</main>

<style lang="scss">
  @import "../../styles/breakpoints.scss";

  .admin-login-main {
    display: flex;
    flex-direction: column;
    align-items: center;
    min-height: 100vh;
    padding-top: 40px;
    padding-bottom: 40px;
    box-sizing: border-box;
    background-color: var(--background-primary, #f8fafc);
  }

  .admin-login-container {
    position: relative;
    max-width: 400px;
    width: 90%;
    margin: auto;
    padding: 30px 40px;
    background-color: var(--background-secondary, #ffffff);
    border-radius: 8px;
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.1);
    font-family: sans-serif;
    border: 1px solid var(--border-color, #eee);

    @include mobile {
      width: 95%;
      padding: 20px 24px;
      max-width: 350px;
    }

    @include tablet {
      max-width: 420px;
    }
  }

  .admin-header {
    text-align: center;
    margin-bottom: 32px;

    @include mobile {
      margin-bottom: 28px;
    }

    @include tablet-and-desktop {
      margin-bottom: 36px;
    }
  }

  .admin-header h1 {
    margin: 0 0 8px 0;
    font-size: 28px;
    font-weight: 600;
    color: var(--text-primary, #1a1a1a);
    line-height: 1.2;

    @include mobile {
      font-size: 24px;
    }

    @include tablet-and-desktop {
      font-size: 30px;
    }
  }

  .admin-header p {
    margin: 0;
    font-size: 16px;
    color: var(--text-secondary, #666);
    line-height: 1.4;

    @include mobile {
      font-size: 14px;
    }

    @include tablet-and-desktop {
      font-size: 17px;
    }
  }

  .error-message {
    display: flex;
    align-items: center;
    gap: 8px;
    background-color: #fef2f2;
    border: 1px solid #fecaca;
    color: #dc2626;
    padding: 12px 16px;
    border-radius: 6px;
    font-size: 14px;
    margin-bottom: 20px;
    line-height: 1.4;

    svg {
      flex-shrink: 0;
    }

    @include mobile {
      font-size: 13px;
      padding: 10px 14px;
    }

    @include tablet-and-desktop {
      font-size: 15px;
    }
  }

  .admin-login-form {
    margin-bottom: 24px;

    @include mobile {
      margin-bottom: 20px;
    }

    @include tablet-and-desktop {
      margin-bottom: 28px;
    }
  }

  .form-group {
    margin-bottom: 20px;

    @include mobile {
      margin-bottom: 18px;
    }

    @include tablet-and-desktop {
      margin-bottom: 22px;
    }
  }

  .form-group:last-of-type {
    margin-bottom: 24px;

    @include mobile {
      margin-bottom: 20px;
    }

    @include tablet-and-desktop {
      margin-bottom: 28px;
    }
  }

  .form-group label {
    display: block;
    margin-bottom: 6px;
    font-weight: 500;
    color: var(--text-primary, #333);
    font-size: 14px;
    line-height: 1.4;

    @include mobile {
      font-size: 13px;
      margin-bottom: 5px;
    }

    @include tablet-and-desktop {
      font-size: 15px;
      margin-bottom: 7px;
    }
  }

  .form-group input {
    width: 100%;
    padding: 12px 16px;
    border: 1px solid var(--border-color, #ddd);
    border-radius: 6px;
    font-size: 16px;
    line-height: 1.4;
    background-color: var(--background-secondary, #fff);
    color: var(--text-primary, #333);
    transition:
      border-color 0.2s ease,
      box-shadow 0.2s ease;
    box-sizing: border-box;

    @include mobile {
      padding: 11px 14px;
      font-size: 15px;
    }

    @include tablet-and-desktop {
      padding: 13px 18px;
      font-size: 17px;
    }
  }

  .form-group input:focus {
    outline: none;
    border-color: #3b82f6;
    box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.1);
  }

  .form-group input:disabled {
    opacity: 0.6;
    cursor: not-allowed;
    background-color: #f9f9f9;
  }

  .form-group input::placeholder {
    color: var(--text-tertiary, #999);
  }

  .form-actions {
    margin-bottom: 24px;

    @include mobile {
      margin-bottom: 20px;
    }

    @include tablet-and-desktop {
      margin-bottom: 28px;
    }
  }

  .admin-login-btn {
    width: 100%;
    padding: 14px 16px;
    background-color: #3b82f6;
    color: white;
    border: none;
    border-radius: 6px;
    font-size: 16px;
    font-weight: 500;
    cursor: pointer;
    transition:
      background-color 0.2s ease,
      transform 0.1s ease;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;

    @include mobile {
      padding: 12px 14px;
      font-size: 15px;
    }

    @include tablet-and-desktop {
      padding: 15px 18px;
      font-size: 17px;
    }
  }

  .admin-login-btn:hover:not(:disabled) {
    background-color: #2563eb;
    transform: translateY(-1px);
  }

  .admin-login-btn:active:not(:disabled) {
    transform: translateY(0);
  }

  .admin-login-btn:disabled {
    background-color: #9ca3af;
    cursor: not-allowed;
    transform: none;
  }

  .spinner {
    display: inline-block;
    width: 16px;
    height: 16px;
    border: 2px solid rgba(255, 255, 255, 0.3);
    border-radius: 50%;
    border-top-color: #fff;
    animation: spin 0.8s ease-in-out infinite;
    flex-shrink: 0;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
</style>
