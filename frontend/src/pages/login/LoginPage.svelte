<script lang="ts">
  import { onMount, onDestroy } from "svelte";
  import { get } from "svelte/store";
  import { navigate } from "svelte-routing";
  import { link } from "svelte-routing";
  import Recaptcha from "@/components/login-register/Recaptcha.svelte";
  import ThemeToggle from "@/components/ui/ThemeToggle.svelte";
  import { authStore, type AuthUser } from "../../stores/authStore";
  import { storeTokens } from "@/lib/utils/auth";

  let email = "";
  let password = "";
  let isProcessing = false;
  let isFetchingUser = false;
  let error = "";
  let recaptchaVerified = false;
  const siteKey = "6LdTciYrAAAAAIAhC1KaKV01PqyO1faZphQsfuM3";

  let storeIsLoading = true;
  let formDisabled = false;
  const unsubscribe = authStore.subscribe((value) => {
    storeIsLoading = value.isLoading;

    if (value.isAuthenticated && value.user && !isProcessing) {
      navigate("/home");
    }
  });
  async function handleOAuthCallback() {
    if (
      !storeIsLoading &&
      !isProcessing &&
      (window.location.hash.includes("access_token") ||
        window.location.hash.includes("error"))
    ) {
      isProcessing = true;
      error = "";
      const params = new URLSearchParams(window.location.hash.substring(1));
      const accessToken = params.get("access_token");
      const refreshToken = params.get("refresh_token");
      const callbackError = params.get("error");
      const needsProfileCompletion = params.get("needs_profile_completion");

      window.history.replaceState(
        {},
        document.title,
        window.location.pathname + window.location.search
      );

      if (callbackError) {
        error = `Login Google gagal: ${decodeURIComponent(callbackError)}`;
        authStore.setUnauthenticated(error);
        isProcessing = false;
      } else if (accessToken) {
        try {
          storeTokens(accessToken, refreshToken);

          if (needsProfileCompletion === "true") {
            localStorage.setItem("profileCompletionFlow", "true");

            setTimeout(() => {
              window.location.href = "/complete-profile";
            }, 100);

            isProcessing = false;
            return;
          } else {
            await fetchUserDataAfterAuth();
          }
        } catch {
          error = "Terjadi kesalahan saat memproses login Google.";
          authStore.setUnauthenticated(error);
          isProcessing = false;
        }
      } else {
        error = "Callback Google tidak valid (token hilang).";
        authStore.setUnauthenticated(error);
        isProcessing = false;
      }
    }
  }
  async function fetchUserDataAfterAuth(): Promise<void> {
    if (!isProcessing) isProcessing = true;
    isFetchingUser = true;
    error = "";
    const token = localStorage.getItem("accessToken");

    if (!token) {
      error = "Gagal mengambil token untuk fetch data user.";
      isProcessing = false;
      isFetchingUser = false;
      authStore.setUnauthenticated(error);
      return;
    }

    try {
      const response = await fetch("http://localhost:8000/users/me", {
        method: "GET",
        headers: {
          Authorization: `Bearer ${token}`,
          Accept: "application/json",
        },
      });
      let responseData;
      try {
        responseData = await response.json();
      } catch {
        if (!response.ok)
          throw new Error(
            `Gagal mengambil data user (Status: ${response.status}, Respon non-JSON)`
          );
        responseData = null;
      }
      if (!response.ok) {
        let fetchErrorMsg = `Gagal mengambil data user (Status: ${response.status})`;
        fetchErrorMsg =
          responseData?.error || responseData?.message || fetchErrorMsg;
        if (response.status === 401 || response.status === 403) {
          authStore.setUnauthenticated("Sesi telah berakhir");
        } else {
          if (get(authStore).isAuthenticated) {
            authStore.setUnauthenticated(fetchErrorMsg);
          }
        }
        throw new Error(fetchErrorMsg);
      }
      if (responseData?.status === "success" && responseData.data) {
        authStore.setAuthenticated(responseData.data as AuthUser);
        isProcessing = false;
        isFetchingUser = false;
        navigate("/home");
        return;
      } else {
        throw new Error(
          responseData?.error || "Format data user tidak valid dari /users/me."
        );
      }
    } catch (err) {
      const errorMessage =
        err instanceof Error
          ? err.message
          : "Gagal memuat data pengguna setelah login.";
      error = errorMessage;
      isProcessing = false;
      isFetchingUser = false;
      if (get(authStore).isAuthenticated) {
        authStore.setUnauthenticated(error);
      }
    } finally {
      if (!get(authStore).isAuthenticated) {
        isProcessing = false;
        isFetchingUser = false;
      }
    }
  }

  onMount(() => {
    handleOAuthCallback();
  });

  onDestroy(() => {
    unsubscribe();
  });

  async function handleLogin(): Promise<void> {
    error = "";
    if (!recaptchaVerified) {
      error = "Mohon verifikasi reCAPTCHA.";
      return;
    }

    isProcessing = true;
    isFetchingUser = false;
    try {
      const response = await fetch("http://localhost:8000/login", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Accept: "application/json",
        },
        body: JSON.stringify({ email, password }),
      });

      let data;
      try {
        data = await response.json();
      } catch {
        if (!response.ok)
          throw new Error(
            `Login gagal (Status: ${response.status}, Respon non-JSON)`
          );
        data = null;
      }

      if (!response.ok) {
        let errorMessage = `Login gagal (Status: ${response.status})`;
        errorMessage = data?.error || data?.message || errorMessage;
        throw new Error(errorMessage);
      }

      if (data?.status === "success" && data.data?.accessToken) {
        storeTokens(data.data.accessToken, data.data.refreshToken);
        await fetchUserDataAfterAuth();
      } else {
        throw new Error(data?.error || "Format respons login tidak valid");
      }
    } catch (err) {
      const errorMessage =
        err instanceof Error ? err.message : "Terjadi kesalahan saat login";
      error = errorMessage;
      authStore.setUnauthenticated(error);
      isProcessing = false;
      isFetchingUser = false;
    }
  }

  function handleGoogleLogin(): void {
    error = "";
    isProcessing = true;
    window.location.href = "http://localhost:8000/google/login";
  }

  function handleRecaptchaVerified(event: CustomEvent): void {
    recaptchaVerified = !!event.detail?.success;
    if (recaptchaVerified) error = "";
  }

  function goToForgottenAccount(): void {
    navigate("/forgot-password");
  }

  function goToLanding(): void {
    navigate("/");
  }

  $: formDisabled = isProcessing;
</script>

{#if storeIsLoading}
  <div class="global-loading">Memeriksa sesi...</div>
{:else}
  <main class="login-page-main">
    <!-- Theme Toggle in top-right corner -->
    <div class="theme-toggle-container">
      <ThemeToggle />
    </div>

    <div class="login-container">
      {#if isProcessing}
        <div class="loading-overlay">
          <span class="spinner large"></span>
          {#if isFetchingUser}<span>Mengambil data user...</span>
          {:else if window.location.href.includes("/google/login")}<span
              >Mengarahkan ke Google...</span
            >
          {:else}<span>Memproses login...</span>{/if}
        </div>
      {/if}
      <h1>Masuk ke AY.com</h1>
      {#if error && !isProcessing}<div class="error-message">{error}</div>{/if}

      <form
        on:submit|preventDefault={handleLogin}
        class={formDisabled ? "form-disabled" : ""}
      >
        <div class="form-group">
          <label for="email">Email</label>
          <input
            type="email"
            id="email"
            bind:value={email}
            placeholder="Email Anda"
            required
            disabled={isProcessing}
          />
        </div>
        <div class="form-group">
          <label for="password">Password</label>
          <input
            type="password"
            id="password"
            bind:value={password}
            placeholder="Password Anda"
            required
            disabled={isProcessing}
          />
        </div>
        <div class="form-group recaptcha">
          <Recaptcha {siteKey} on:verified={handleRecaptchaVerified} />
        </div>
        <div class="forgotten-account">
          <a
            href="/forgot-password"
            use:link
            on:click|preventDefault={goToForgottenAccount}>Forgot Password?</a
          >
        </div>
        <div class="form-actions">
          <button type="submit" class="login-btn">
            {#if isProcessing && !isFetchingUser}<span class="spinner"></span> Memproses...{:else}Masuk{/if}
          </button>
        </div>
      </form>
      <div class="divider"><span>atau</span></div>
      <div class="google-auth">
        <button
          type="button"
          class="google-btn"
          on:click={handleGoogleLogin}
          disabled={isProcessing}
        >
          <svg
            width="18"
            height="18"
            xmlns="http://www.w3.org/2000/svg"
            viewBox="0 0 48 48"
            class="google-icon"
            ><path
              fill="#FFC107"
              d="M43.611,20.083H42V20H24v8h11.303c-1.649,4.657-6.08,8-11.303,8c-6.627,0-12-5.373-12-12c0-6.627,5.373-12,12-12c3.059,0,5.842,1.154,7.961,3.039l5.657-5.657C34.046,6.053,29.268,4,24,4C12.955,4,4,12.955,4,24c0,11.045,8.955,20,20,20c11.045,0,20-8.955,20-20C44,22.659,43.862,21.35,43.611,20.083z"
            ></path><path
              fill="#FF3D00"
              d="M6.306,14.691l6.571,4.819C14.655,15.108,18.961,12,24,12c3.059,0,5.842,1.154,7.961,3.039l5.657-5.657C34.046,6.053,29.268,4,24,4C16.318,4,9.656,8.337,6.306,14.691z"
            ></path><path
              fill="#4CAF50"
              d="M24,44c5.166,0,9.86-1.977,13.409-5.192l-6.19-5.238C29.211,35.091,26.715,36,24,36c-5.202,0-9.619-3.317-11.283-7.946l-6.522,5.025C9.505,39.556,16.227,44,24,44z"
            ></path><path
              fill="#1976D2"
              d="M43.611,20.083H42V20H24v8h11.303c-0.792,2.237-2.231,4.166-4.087,5.571c0.001-0.001,0.002-0.001,0.003-0.002l6.19,5.238C36.971,39.205,44,34,44,24C44,22.659,43.862,21.35,43.611,20.083z"
            ></path></svg
          >
          {#if isProcessing}<span class="spinner google"></span> Memproses...{:else}Lanjutkan
            dengan Google{/if}
        </button>
      </div>
      <div class="back-to-landing">
        <a href="/" use:link on:click|preventDefault={goToLanding}
          >Back to Landing Page</a
        >
      </div>
    </div>
  </main>
{/if}

<style lang="scss">
  @import "../../styles/breakpoints.scss";

  .global-loading {
    padding: 50px;
    text-align: center;
    font-size: 1.2em;
    color: #555;
    min-height: 100vh;
    display: flex;
    align-items: center;
    justify-content: center;
    font-style: italic;
  }

  .login-page-main {
    display: flex;
    flex-direction: column;
    align-items: center;
    min-height: 100vh;
    padding-top: 40px;
    padding-bottom: 40px;
    box-sizing: border-box;
    position: relative;
  }

  .login-container {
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
      padding: 35px 45px;
    }

    @include desktop {
      max-width: 450px;
      padding: 40px 50px;
    }
  }

  .loading-overlay {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(255, 255, 255, 0.85);
    backdrop-filter: blur(2px);
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    font-size: 1.1em;
    font-weight: 500;
    z-index: 10;
    color: #333;
    border-radius: 8px;
    text-align: center;
    padding: 20px;
  }

  .loading-overlay span:not(.spinner) {
    margin-top: 15px;
  }

  h1 {
    text-align: center;
    margin-bottom: 30px;
    color: var(--text-primary, #333);
    font-weight: 600;

    @include mobile {
      font-size: 1.6rem;
      margin-bottom: 24px;
    }

    @include tablet {
      font-size: 1.8rem;
      margin-bottom: 28px;
    }

    @include desktop {
      font-size: 2rem;
      margin-bottom: 32px;
    }
  }

  .form-group {
    margin-bottom: 20px;

    @include mobile {
      margin-bottom: 16px;
    }

    @include tablet-and-desktop {
      margin-bottom: 22px;
    }
  }

  label {
    display: block;
    margin-bottom: 8px;
    font-weight: 500;
    color: var(--text-secondary, #555);
    font-size: 0.95em;

    @include mobile {
      font-size: 0.9em;
      margin-bottom: 6px;
    }

    @include tablet-and-desktop {
      font-size: 1em;
      margin-bottom: 8px;
    }
  }

  input[type="email"],
  input[type="password"] {
    width: 100%;
    padding: 12px 15px;
    border: 1px solid var(--border-color, #ddd);
    border-radius: 6px;
    font-size: 16px;
    box-sizing: border-box;
    transition:
      border-color 0.3s ease,
      box-shadow 0.3s ease;
    background-color: var(--background-input, #fff);
    color: var(--text-input, #333);

    @include mobile {
      padding: 10px 12px;
      font-size: 16px;
    }

    @include tablet-and-desktop {
      padding: 14px 16px;
      font-size: 16px;
    }
  }

  input:focus {
    border-color: #4285f4;
    box-shadow: 0 0 0 3px rgba(66, 133, 244, 0.2);
    outline: none;
  }

  input:disabled {
    background-color: var(--background-disabled, #f5f5f5);
    cursor: not-allowed;
  }

  .form-group.recaptcha {
    display: flex;
    justify-content: center;
    margin-bottom: 15px;
    transform: scale(0.95);
    transform-origin: center;

    @include mobile {
      transform: scale(0.85);
      margin-bottom: 12px;
    }

    @include tablet-and-desktop {
      transform: scale(1);
      margin-bottom: 18px;
    }
  }

  .error-message {
    color: #d93025;
    padding: 12px 15px;
    background-color: #fce8e6;
    border-radius: 6px;
    margin-bottom: 20px;
    font-size: 14px;
    text-align: center;
    border: 1px solid #f5c6cb;

    @include mobile {
      padding: 10px 12px;
      font-size: 13px;
      margin-bottom: 16px;
    }

    @include tablet-and-desktop {
      padding: 14px 16px;
      font-size: 15px;
      margin-bottom: 22px;
    }
  }

  .forgotten-account {
    text-align: right;
    margin-top: -10px;
    margin-bottom: 15px;
    font-size: 14px;

    @include mobile {
      font-size: 13px;
      margin-bottom: 12px;
    }

    @include tablet-and-desktop {
      font-size: 15px;
      margin-bottom: 18px;
    }
  }

  .forgotten-account a {
    color: #4285f4;
    text-decoration: none;
    transition: color 0.2s ease;
  }

  .forgotten-account a:hover {
    color: #357ae8;
    text-decoration: underline;
  }

  .form-actions {
    margin-top: 25px;
    margin-bottom: 25px;

    @include mobile {
      margin-top: 20px;
      margin-bottom: 20px;
    }

    @include tablet-and-desktop {
      margin-top: 28px;
      margin-bottom: 28px;
    }
  }

  .login-btn,
  .google-btn {
    width: 100%;
    padding: 12px;
    border-radius: 6px;
    font-size: 16px;
    font-weight: 600;
    cursor: pointer;
    transition:
      background-color 0.3s ease,
      box-shadow 0.3s ease,
      opacity 0.3s ease;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border: none;
    box-sizing: border-box;
    line-height: 1.5;

    @include mobile {
      padding: 11px;
      font-size: 15px;
    }

    @include tablet-and-desktop {
      padding: 14px;
      font-size: 17px;
    }
  }

  .login-btn {
    background-color: #4285f4;
    color: white;
  }

  .login-btn:hover:not(:disabled) {
    background-color: #357ae8;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  }

  .google-btn {
    background-color: #fff;
    color: #555;
    border: 1px solid #ddd;
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
  }

  .google-btn:hover:not(:disabled) {
    background-color: #f8f8f8;
    border-color: #ccc;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  }

  .login-btn:disabled,
  .google-btn:disabled {
    background-color: #e0e0e0;
    color: #a0a0a0;
    border-color: #d0d0d0;
    cursor: not-allowed;
    opacity: 0.7;
    box-shadow: none;
  }

  .divider {
    text-align: center;
    margin: 30px 0;
    position: relative;

    @include mobile {
      margin: 24px 0;
    }

    @include tablet-and-desktop {
      margin: 32px 0;
    }
  }

  .divider::before {
    content: "";
    position: absolute;
    top: 50%;
    left: 0;
    right: 0;
    height: 1px;
    background-color: var(--border-color, #ddd);
    z-index: 0;
  }

  .divider span {
    background-color: var(--background-secondary, #fff);
    padding: 0 15px;
    position: relative;
    color: #777;
    font-size: 14px;
    z-index: 1;

    @include mobile {
      font-size: 13px;
      padding: 0 12px;
    }

    @include tablet-and-desktop {
      font-size: 15px;
      padding: 0 16px;
    }
  }

  .google-auth {
    margin-bottom: 25px;

    @include mobile {
      margin-bottom: 20px;
    }

    @include tablet-and-desktop {
      margin-bottom: 28px;
    }
  }

  .google-icon {
    margin-right: 12px;

    @include mobile {
      margin-right: 10px;
    }

    @include tablet-and-desktop {
      margin-right: 14px;
    }
  }

  .back-to-landing {
    text-align: center;
    margin-top: 30px;

    @include mobile {
      margin-top: 24px;
    }

    @include tablet-and-desktop {
      margin-top: 32px;
    }
  }

  .back-to-landing a {
    color: var(--text-secondary, #555);
    text-decoration: none;
    font-size: 14px;
    transition: color 0.2s ease;

    @include mobile {
      font-size: 13px;
    }

    @include tablet-and-desktop {
      font-size: 15px;
    }
  }

  .back-to-landing a:hover {
    color: var(--text-primary, #333);
    text-decoration: underline;
  }

  .spinner {
    display: inline-block;
    width: 16px;
    height: 16px;
    border: 2px solid rgba(255, 255, 255, 0.5);
    border-radius: 50%;
    border-top-color: #fff;
    animation: spin 0.8s ease-in-out infinite;
    margin-right: 8px;
    vertical-align: middle;
    flex-shrink: 0;
  }

  .spinner.google {
    border-color: rgba(0, 0, 0, 0.2);
    border-top-color: #555;
  }

  .spinner.large {
    width: 32px;
    height: 32px;
    border-width: 3px;
    border-color: rgba(0, 0, 0, 0.2);
    border-top-color: #4285f4;
    margin-right: 0;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }

  .form-disabled {
    opacity: 0.5;
    pointer-events: none;
    transition: opacity 0.3s ease-in-out;
  }

  .theme-toggle-container {
    position: absolute;
    top: 1rem;
    right: 1rem;
    z-index: 10;
  }
</style>
