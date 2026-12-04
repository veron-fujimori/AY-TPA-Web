<script lang="ts">
  import { navigate } from "svelte-routing";
  import { onMount, onDestroy } from "svelte";
  import { redirectIfLoggedIn } from "@/lib/utils/routeGuard";
  import ThemeToggle from "@/components/ui/ThemeToggle.svelte";

  let email = "";
  let verificationCode = "";
  let message = "";
  let messageType: "info" | "error" | "success" = "info";
  let loadingAction: "sending" | "verifying" | null = null;
  let timer = 300;
  let timerInterval: ReturnType<typeof setInterval> | null = null;
  let canResend = false;
  let isAllowedToView = false;

  onMount(() => {
    isAllowedToView = redirectIfLoggedIn();
    if (isAllowedToView) {
      const storedEmail = localStorage.getItem("registrationEmail");
      if (storedEmail) {
        email = storedEmail;
        startTimer();
      }
    }
    return () => {
      if (timerInterval) clearInterval(timerInterval);
    };
  });

  onDestroy(() => {
    if (timerInterval) clearInterval(timerInterval);
  });

  const startTimer = () => {
    canResend = false;
    if (timerInterval) clearInterval(timerInterval);
    timer = 300;
    timerInterval = setInterval(() => {
      timer--;
      if (timer <= 0) {
        if (timerInterval) clearInterval(timerInterval);
        canResend = true;
        timer = 0;
        if (messageType === "info") {
          message = "Kode sudah kedaluwarsa. Kirim ulang.";
        }
      }
    }, 1000);
  };

  const resendVerificationCode = async () => {
    if (loadingAction || !canResend) return;
    loadingAction = "sending";
    message = "Mengirim ulang kode verifikasi...";
    messageType = "info";

    try {
      const storedEmail = localStorage.getItem("registrationEmail");
      if (!storedEmail) {
        message =
          "Email tidak ditemukan. Silakan kembali ke halaman registrasi.";
        messageType = "error";
        return;
      }

      const response = await fetch(
        "http://localhost:8000/send-verification-code",
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ email: storedEmail }),
        }
      );

      const data = await response.json();
      if (response.ok) {
        message = "Kode verifikasi baru telah dikirim ke email Anda!";
        messageType = "success";
        startTimer();
      } else {
        message = data.error || "Gagal mengirim ulang kode verifikasi.";
        messageType = "error";
      }
    } catch {
      message = "Terjadi kesalahan saat mengirim ulang kode verifikasi.";
      messageType = "error";
    } finally {
      loadingAction = null;
    }
  };

  const verifyCode = async () => {
    if (loadingAction || verificationCode.length !== 6) return;
    loadingAction = "verifying";
    message = "Memeriksa kode...";
    messageType = "info";
    try {
      const storedEmail = localStorage.getItem("registrationEmail");
      const response = await fetch("http://localhost:8000/verify-code", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email: storedEmail, code: verificationCode }),
      });
      const data = await response.json();
      if (response.ok) {
        message = "Sip! Email kamu udah diverifikasi. Mantap!";
        messageType = "success";
        localStorage.removeItem("registrationEmail");
        if (timerInterval) clearInterval(timerInterval);
        setTimeout(() => {
          navigate(data.data.redirectUrl || "/login");
        }, 2500);
      } else {
        message = data.error || "Kode verifikasi salah, mohon periksa kembali.";
        messageType = "error";
      }
    } catch {
      message = "Ups, terjadi kesalahan saat verifikasi kode. Coba lagi.";
      messageType = "error";
    } finally {
      if (messageType !== "success") {
        loadingAction = null;
      }
    }
  };

  const formatTime = (seconds: number) => {
    const minutes = Math.floor(seconds / 60);
    const remainingSeconds = seconds % 60;
    return `${minutes}:${remainingSeconds.toString().padStart(2, "0")}`;
  };

  const goBack = () => {
    navigate("/register");
  };

  $: if (verificationCode.length === 6) {
    verifyCode();
  }
</script>

<svelte:head>
  <title>Verifikasi Email - AY.com</title>
</svelte:head>

<main class="verify-page">
  <!-- Theme Toggle in top-right corner -->
  <div class="theme-toggle-container">
    <ThemeToggle />
  </div>

  {#if isAllowedToView}
    <div class="verify-container">
      <div class="form-header">
        <svg viewBox="0 0 24 24" aria-hidden="true" class="logo-icon"
          ><g
            ><path
              d="M18.244 2.25h3.308l-7.227 8.26 8.502 11.24H16.17l-5.214-6.817L4.99 21.75H1.68l7.73-8.835L1.254 2.25H8.08l4.713 6.231zm-1.161 17.52h1.833L7.084 4.126H5.117z"
            ></path></g
          ></svg
        >
        <h1>Periksa Email Anda</h1>
        <p class="subtitle">
          Masukkan kode 6-digit yang kami kirimkan ke <strong
            >{email || "email Anda"}</strong
          >.
        </p>
      </div>

      {#if message}
        <div
          class="message"
          class:error={messageType === "error"}
          class:success={messageType === "success"}
        >
          {message}
        </div>
      {/if}

      <form on:submit|preventDefault={verifyCode} class="verification-form">
        <div class="form-group">
          <label for="code">Kode Verifikasi</label>
          <input
            type="text"
            id="code"
            bind:value={verificationCode}
            placeholder="------"
            maxlength="6"
            pattern="\d{6}"
            inputmode="numeric"
            required
            class="code-input"
          />
        </div>

        <div class="timer-resend">
          {#if timer > 0 && !canResend}
            <span class="timer-text">
              Kode berlaku untuk: <strong>{formatTime(timer)}</strong>
            </span>
          {:else if canResend}
            <button
              type="button"
              class="resend-btn"
              disabled={loadingAction === "sending"}
              on:click={resendVerificationCode}
            >
              {#if loadingAction === "sending"}
                Mengirim...
              {:else}
                Kirim Ulang Kode
              {/if}
            </button>
          {/if}
        </div>
      </form>

      <div class="navigation">
        <button
          type="button"
          class="text-btn"
          on:click={goBack}
          disabled={loadingAction === "verifying"}>Email salah? Kembali</button
        >
      </div>
    </div>
  {:else if !email}
    <div class="verify-container error-state">
      <h1>Oops!</h1>
      <p>
        Tidak ada email yang ditemukan untuk verifikasi. Silakan kembali ke
        halaman registrasi.
      </p>
      <button
        type="button"
        class="primary-btn mt-2"
        on:click={() => navigate("/register")}>Kembali ke Register</button
      >
    </div>
  {:else}
    <div class="loading-state">Memeriksa sesi atau mengalihkan...</div>
  {/if}
</main>

<style lang="scss">
  .verify-page {
    display: flex;
    justify-content: center;
    align-items: flex-start;
    min-height: 100vh;
    padding: 2rem 1rem;
    background-color: var(--bg-primary);
    position: relative;
  }

  .theme-toggle-container {
    position: absolute;
    top: 1rem;
    right: 1rem;
    z-index: 10;
  }

  .verify-container {
    width: 100%;
    max-width: 450px;
    background-color: var(--bg-card);
    border-radius: var(--border-radius-large);
    padding: 2.5rem;
    border: 1px solid var(--border-primary);
    box-shadow: 0 4px 15px var(--shadow-color);
    text-align: center;

    @media (max-width: var(--breakpoint-mobile)) {
      padding: 1.5rem;
      border: none;
      box-shadow: none;
      background-color: var(--bg-primary);
    }
  }
  .error-state {
    text-align: center;
    h1 {
      color: var(--error-color);
    }
  }

  .form-header {
    margin-bottom: 1.5rem;
    .logo-icon {
      width: 30px;
      height: 30px;
      fill: var(--text-primary);
      margin-bottom: 1rem;
    }
    h1 {
      font-size: 1.6rem;
      font-weight: 700;
      margin-bottom: 0.5rem;
    }
    .subtitle {
      color: var(--text-secondary);
      font-size: 0.95rem;
      line-height: 1.4;
      strong {
        color: var(--text-primary);
        font-weight: 600;
      }
    }
  }

  .message {
    padding: 0.8rem 1rem;
    border-radius: var(--border-radius-medium);
    margin-bottom: 1.5rem;
    text-align: center;
    font-size: 0.9rem;
    border: 1px solid transparent;

    background: rgba(29, 161, 242, 0.1);
    color: var(--text-accent);
    border-color: rgba(29, 161, 242, 0.2);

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

  .verification-form {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .form-group {
    label {
      display: block;
      margin-bottom: 0.5rem;
      font-weight: 600;
      font-size: 0.9rem;
      color: var(--text-secondary);
    }
  }

  .code-input {
    font-size: 2rem;
    text-align: center;
    letter-spacing: 0.8rem;
    font-family: monospace;
    padding: 0.8rem 0.5rem;
    background-color: var(--bg-secondary);

    &:disabled {
      opacity: 0.7;
    }
  }

  .timer-resend {
    margin: 0.5rem 0;
    min-height: 30px;
    display: flex;
    justify-content: center;
    align-items: center;

    .timer-text {
      font-size: 0.9rem;
      color: var(--text-secondary);
    }
    .resend-btn {
      font-size: 0.9rem;
      font-weight: 600;
      padding: 0.3rem 0.6rem;
      color: var(--text-accent);
    }
  }

  .navigation {
    margin-top: 2rem;
    .text-btn {
      font-size: 0.9rem;
      color: var(--text-secondary);
    }
  }
  .loading-state {
    padding: 3rem;
    text-align: center;
    color: var(--text-secondary);
    font-style: italic;
  }
</style>
