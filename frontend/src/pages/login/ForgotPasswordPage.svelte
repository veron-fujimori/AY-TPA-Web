<script lang="ts">
  import { navigate } from "svelte-routing";
  import { onMount } from "svelte";
  import { redirectIfLoggedIn } from "@/lib/utils/routeGuard";
  import ThemeToggle from "@/components/ui/ThemeToggle.svelte";

  let isAllowedToView = false;
  let currentStep: "email" | "question" | "password" | "success" = "email";
  let email = "";
  let securityQuestion = "";
  let securityAnswer = "";
  let newPassword = "";
  let confirmPassword = "";

  let isLoading = false;
  let message = "";
  let messageType: "info" | "error" | "success" = "info";
  let passwordMismatchError = "";

  onMount(() => {
    isAllowedToView = redirectIfLoggedIn();
  });

  async function findAccount() {
    if (!email || isLoading) return;
    isLoading = true;
    message = "";
    messageType = "info";

    try {
      const response = await fetch(
        "http://localhost:8000/find-forgotten-account",
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ email }),
        }
      );
      const responseData = await response.json();

      if (!response.ok) {
        throw new Error(
          responseData.error || "Gagal menemukan akun atau email tidak valid."
        );
      }

      if (
        responseData.status === "success" &&
        responseData.data &&
        responseData.data.securityQuestionText
      ) {
        securityQuestion = responseData.data.securityQuestionText;
        currentStep = "question";
        message = "Akun ditemukan! Jawab pertanyaan keamanan di bawah ini.";
        messageType = "info";
      } else {
        throw new Error(
          "Gagal mendapatkan data pertanyaan keamanan dari server."
        );
      }
    } catch (err) {
      const errorMessage =
        err instanceof Error
          ? err.message
          : "Terjadi kesalahan saat mencari akun.";
      message = errorMessage;
      messageType = "error";
    } finally {
      isLoading = false;
    }
  }

  async function verifyAnswer() {
    if (!securityAnswer || isLoading) return;
    isLoading = true;
    message = "";
    messageType = "info";

    try {
      const response = await fetch(
        "http://localhost:8000/verify-security-answer",
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ email, securityAnswer }),
        }
      );
      const responseData = await response.json();

      if (!response.ok) {
        throw new Error(
          responseData.error || "Jawaban keamanan salah atau terjadi kesalahan."
        );
      }

      if (
        responseData.status === "success" &&
        responseData.data &&
        responseData.data.success
      ) {
        currentStep = "password";
        message =
          responseData.data.message ||
          "Jawaban benar! Silakan masukkan password baru kamu.";
        messageType = "info";
      } else {
        message = responseData.data?.message || "Jawaban keamanan salah.";
        messageType = "error";
      }
    } catch (err) {
      const errorMessage =
        err instanceof Error
          ? err.message
          : "Terjadi kesalahan saat verifikasi jawaban.";
      message = errorMessage;
      messageType = "error";
    } finally {
      isLoading = false;
    }
  }

  function validateConfirmPassword() {
    if (newPassword && confirmPassword && newPassword !== confirmPassword) {
      passwordMismatchError = "Password baru dan konfirmasinya gak cocok!";
    } else {
      passwordMismatchError = "";
    }
  }

  async function resetPassword() {
    validateConfirmPassword();
    if (passwordMismatchError || !newPassword || isLoading) return;
    isLoading = true;
    message = "";
    messageType = "info";

    try {
      const response = await fetch(
        "http://localhost:8000/reset-forgotten-password",
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ email, securityAnswer, newPassword }),
        }
      );
      const responseData = await response.json();

      if (!response.ok) {
        throw new Error(responseData.error || "Gagal mereset password.");
      }

      if (
        responseData.status === "success" &&
        responseData.data &&
        responseData.data.success
      ) {
        currentStep = "success";
        message =
          responseData.data.message ||
          "Password berhasil direset! Kamu bisa login sekarang.";
        messageType = "success";
      } else {
        message =
          responseData.data?.message ||
          "Gagal mereset password (respon tidak sesuai).";
        messageType = "error";
      }
    } catch (err) {
      const errorMessage =
        err instanceof Error
          ? err.message
          : "Terjadi kesalahan saat mereset password.";
      message = errorMessage;
      messageType = "error";
    } finally {
      isLoading = false;
    }
  }

  function goToLanding() {
    navigate("/");
  }

  function goToLogin() {
    navigate("/login");
  }

  function goBackToEmail() {
    currentStep = "email";
    securityQuestion = "";
    securityAnswer = "";
    message = "";
    messageType = "info";
  }
</script>

<div class="page-wrapper">
  <main class="forgot-password-page">
    <!-- Theme Toggle in top-right corner -->
    <div class="theme-toggle-container">
      <ThemeToggle />
    </div>

    {#if isAllowedToView}
      <div class="forgot-password-container">
        <div class="form-header">
          <h1>Forgot Password</h1>
        </div>

        {#if message}
          <div
            class="message mb-3"
            class:error={messageType === "error"}
            class:success={messageType === "success"}
          >
            {message}
          </div>
        {/if}

        {#if currentStep === "email"}
          <p class="subtitle mb-3">Masukkan Email Anda</p>
          <form on:submit|preventDefault={findAccount}>
            <div class="form-group">
              <label for="email">Email</label>
              <input
                type="email"
                id="email"
                bind:value={email}
                placeholder="contoh@domain.com"
                required
                disabled={isLoading}
              />
            </div>
            <button
              type="submit"
              class="primary-btn mt-2 w-full"
              disabled={isLoading || !email}
            >
              {#if isLoading}
                Mencari...
              {:else}
                Cari Akun
              {/if}
            </button>
          </form>
          <div class="navigation-links mt-3">
            <button type="button" class="text-btn" on:click={goToLanding}
              >Kembali ke Halaman Awal</button
            >
          </div>
        {:else if currentStep === "question"}
          <p class="subtitle mb-1">Jawab pertanyaan keamanan untuk:</p>
          <p class="email-display mb-3">{email}</p>
          <form on:submit|preventDefault={verifyAnswer}>
            <div class="form-group">
              <label for="securityQuestion">Pertanyaan Keamanan</label>
              <p class="question-display">{securityQuestion}</p>
            </div>
            <div class="form-group">
              <label for="securityAnswer">Jawaban Kamu</label>
              <input
                type="text"
                id="securityAnswer"
                bind:value={securityAnswer}
                placeholder="Masukkan jawabanmu di sini"
                required
                disabled={isLoading}
              />
            </div>
            <button
              type="submit"
              class="primary-btn mt-2 w-full"
              disabled={isLoading || !securityAnswer}
            >
              {#if isLoading}
                Memverifikasi...
              {:else}
                Verifikasi Jawaban
              {/if}
            </button>
          </form>
          <div class="navigation-links mt-3">
            <button
              type="button"
              class="text-btn"
              on:click={goBackToEmail}
              disabled={isLoading}>Bukan akun ini? / Kembali</button
            >
          </div>
        {:else if currentStep === "password"}
          <p class="subtitle mb-1">Masukkan password baru untuk:</p>
          <p class="email-display mb-3">{email}</p>
          <form on:submit|preventDefault={resetPassword}>
            <div class="form-group">
              <label for="newPassword">Password Baru</label>
              <input
                type="password"
                id="newPassword"
                bind:value={newPassword}
                placeholder="Minimal 8 karakter"
                required
                minlength="8"
                on:input={validateConfirmPassword}
                disabled={isLoading}
              />
            </div>
            <div class="form-group">
              <label for="confirmPassword">Konfirmasi Password Baru</label>
              <input
                type="password"
                id="confirmPassword"
                bind:value={confirmPassword}
                placeholder="Ulangi password baru"
                required
                on:input={validateConfirmPassword}
                disabled={isLoading}
              />
              {#if passwordMismatchError}
                <p class="error-message mt-1">{passwordMismatchError}</p>
              {/if}
            </div>
            <button
              type="submit"
              class="primary-btn mt-2 w-full"
              disabled={isLoading ||
                !newPassword ||
                !confirmPassword ||
                !!passwordMismatchError}
            >
              {#if isLoading}
                Mereset...
              {:else}
                Atur Ulang Password
              {/if}
            </button>
          </form>
          <div class="navigation-links mt-3">
            <button
              type="button"
              class="text-btn"
              on:click={goBackToEmail}
              disabled={isLoading}>Batal / Kembali ke Awal</button
            >
          </div>
        {:else if currentStep === "success"}
          <div class="success-message">
            <svg
              xmlns="http://www.w3.org/2000/svg"
              width="48"
              height="48"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
              class="success-icon"
              ><path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"></path><polyline
                points="22 4 12 14.01 9 11.01"
              ></polyline></svg
            >
            <h2>Berhasil!</h2>
            <p>{message}</p>
            <button type="button" class="primary-btn mt-3" on:click={goToLogin}>
              Ke Halaman Login
            </button>
          </div>
        {/if}
      </div>
    {:else}
      <div class="loading-state">Mengalihkan atau memeriksa sesi...</div>
    {/if}
  </main>
</div>

<style lang="scss">
  @import "../../styles/breakpoints.scss";

  .page-wrapper {
    position: relative;
    min-height: 100vh;
  }
  .forgot-password-page {
    display: flex;
    justify-content: center;
    align-items: flex-start;
    min-height: 100vh;
    padding: 3rem 1rem;
    background-color: var(--bg-primary);
    position: relative;

    @include mobile {
      padding: 1rem 0.5rem;
      align-items: center;
    }

    @include tablet {
      padding: 2rem 1rem;
    }

    @include desktop {
      padding: 3rem 1rem;
    }
  }

  .forgot-password-container {
    width: 100%;
    max-width: 480px;
    background-color: var(--bg-card);
    border-radius: var(--border-radius-large);
    padding: 2rem;
    border: 1px solid var(--border-primary);
    box-shadow: 0 4px 15px var(--shadow-color);

    @include mobile {
      max-width: 100%;
      padding: 1.2rem;
      border: none;
      box-shadow: none;
      background-color: var(--bg-primary);
      border-radius: var(--border-radius-medium);
    }

    @include tablet {
      max-width: 450px;
      padding: 1.8rem;
    }

    @include desktop {
      max-width: 480px;
      padding: 2rem;
    }
  }

  .form-header {
    text-align: center;
    margin-bottom: 1.5rem;

    @include mobile {
      margin-bottom: 1.2rem;
    }

    @include tablet-and-desktop {
      margin-bottom: 1.8rem;
    }

    h1 {
      font-size: 2rem;
      font-weight: 700;
      color: var(--text-primary);

      @include mobile {
        font-size: 1.6rem;
      }

      @include tablet {
        font-size: 1.8rem;
      }

      @include desktop {
        font-size: 2rem;
      }
    }
  }

  .subtitle {
    text-align: center;
    color: var(--text-secondary);
    font-size: 0.95rem;
    line-height: 1.4;

    @include mobile {
      font-size: 0.85rem;
      line-height: 1.3;
    }

    @include tablet-and-desktop {
      font-size: 1rem;
      line-height: 1.4;
    }
  }

  .message {
    padding: 0.8rem 1rem;
    border-radius: var(--border-radius-medium);
    text-align: center;
    font-size: 0.9rem;
    border: 1px solid transparent;
    background: rgba(29, 161, 242, 0.1);
    color: var(--text-accent);
    border-color: rgba(29, 161, 242, 0.2);

    @include mobile {
      padding: 0.6rem 0.8rem;
      font-size: 0.8rem;
    }

    @include tablet-and-desktop {
      padding: 0.9rem 1.2rem;
      font-size: 0.95rem;
    }

    &.error {
      background: rgba(220, 53, 69, 0.1);
      color: var(--error-color);
      border-color: rgba(220, 53, 69, 0.2);
    }

    &.success {
      background: rgba(23, 191, 99, 0.1);
      color: var(--success-color);
      border-color: rgba(23, 191, 99, 0.2);
    }
  }

  form {
    margin-top: 1.5rem;

    @include mobile {
      margin-top: 1.2rem;
    }

    @include tablet-and-desktop {
      margin-top: 1.8rem;
    }
  }

  .form-group {
    margin-bottom: 1.2rem;

    @include mobile {
      margin-bottom: 1rem;
    }

    @include tablet-and-desktop {
      margin-bottom: 1.4rem;
    }

    label {
      display: block;
      margin-bottom: 0.4rem;
      font-weight: 600;
      font-size: 0.9rem;
      color: var(--text-secondary);

      @include mobile {
        font-size: 0.85rem;
        margin-bottom: 0.3rem;
      }

      @include tablet-and-desktop {
        font-size: 0.95rem;
        margin-bottom: 0.5rem;
      }
    }
  }

  .email-display,
  .question-display {
    font-weight: 600;
    color: var(--text-primary);
    background-color: var(--bg-secondary);
    padding: 0.8rem 1rem;
    border-radius: var(--border-radius-medium);
    border: 1px solid var(--border-primary);
    word-break: break-all;

    @include mobile {
      padding: 0.6rem 0.8rem;
      font-size: 0.9rem;
    }

    @include tablet-and-desktop {
      padding: 1rem 1.2rem;
      font-size: 1rem;
    }
  }

  .question-display {
    font-style: italic;
    text-align: center;
    min-height: 40px;
    display: flex;
    align-items: center;
    justify-content: center;

    @include mobile {
      min-height: 35px;
      padding: 0.8rem;
    }

    @include tablet-and-desktop {
      min-height: 45px;
    }
  }

  .error-message {
    color: var(--error-color);
    font-size: 0.85rem;

    @include mobile {
      font-size: 0.8rem;
    }

    @include tablet-and-desktop {
      font-size: 0.9rem;
    }
  }

  .navigation-links {
    text-align: center;

    .text-btn {
      font-size: 0.9rem;
      color: var(--text-secondary);

      @include mobile {
        font-size: 0.85rem;
      }

      @include tablet-and-desktop {
        font-size: 0.95rem;
      }
    }
  }

  .success-message {
    text-align: center;
    padding: 1rem 0;

    @include mobile {
      padding: 0.8rem 0;
    }

    @include tablet-and-desktop {
      padding: 1.2rem 0;
    }

    .success-icon {
      color: var(--success-color);
      margin-bottom: 1rem;

      @include mobile {
        width: 40px;
        height: 40px;
        margin-bottom: 0.8rem;
      }

      @include tablet-and-desktop {
        width: 48px;
        height: 48px;
        margin-bottom: 1.2rem;
      }
    }

    h2 {
      font-size: 1.5rem;
      font-weight: 700;
      color: var(--success-color);
      margin-bottom: 0.5rem;

      @include mobile {
        font-size: 1.3rem;
        margin-bottom: 0.4rem;
      }

      @include tablet-and-desktop {
        font-size: 1.6rem;
        margin-bottom: 0.6rem;
      }
    }

    p {
      color: var(--text-secondary);
      margin-bottom: 1.5rem;

      @include mobile {
        font-size: 0.9rem;
        margin-bottom: 1.2rem;
      }

      @include tablet-and-desktop {
        font-size: 1rem;
        margin-bottom: 1.8rem;
      }
    }
  }

  .loading-state {
    padding: 3rem;
    text-align: center;
    color: var(--text-secondary);
    font-style: italic;
    width: 100%;

    @include mobile {
      padding: 2rem 1rem;
      font-size: 0.9rem;
    }

    @include tablet-and-desktop {
      padding: 3rem;
      font-size: 1rem;
    }
  }

  .w-full {
    width: 100%;
  }

  .mt-1 {
    margin-top: 0.3rem;

    @include mobile {
      margin-top: 0.25rem;
    }
  }

  .mt-2 {
    margin-top: 1rem;

    @include mobile {
      margin-top: 0.8rem;
    }

    @include tablet-and-desktop {
      margin-top: 1.2rem;
    }
  }

  .mt-3 {
    margin-top: 1.5rem;

    @include mobile {
      margin-top: 1.2rem;
    }

    @include tablet-and-desktop {
      margin-top: 1.8rem;
    }
  }

  .mb-1 {
    margin-bottom: 0.5rem;

    @include mobile {
      margin-bottom: 0.4rem;
    }
  }

  .mb-3 {
    margin-bottom: 1.5rem;

    @include mobile {
      margin-bottom: 1.2rem;
    }

    @include tablet-and-desktop {
      margin-bottom: 1.8rem;
    }
  }

  .theme-toggle-container {
    position: absolute;
    top: 1rem;
    right: 1rem;
    z-index: 10;

    @include mobile {
      top: 0.8rem;
      right: 0.8rem;
    }

    @include tablet-and-desktop {
      top: 1rem;
      right: 1rem;
    }
  }
</style>
