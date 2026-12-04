<script lang="ts">
  import { navigate } from "svelte-routing";
  import { onMount } from "svelte";
  import { notificationStore } from "@/stores/notificationStore";
  import { authStore } from "@/stores/authStore";
  import ThemeToggle from "@/components/ui/ThemeToggle.svelte";
  let dateOfBirth = "";
  let gender = "";
  let submitting = false;
  let isLoading = true; // Add loading state
  let showForm = false; // Control form visibility
  onMount(() => {
    const profileCompletionFlow = localStorage.getItem("profileCompletionFlow");
    if (profileCompletionFlow) {
      localStorage.removeItem("profileCompletionFlow"); // Clean up
    }

    // Wait for auth store to finish loading before making decisions
    if ($authStore.isLoading) {
      // Subscribe to auth store changes
      const unsubscribe = authStore.subscribe((auth) => {
        if (!auth.isLoading) {
          handleAuthLoad(auth.isAuthenticated);
          unsubscribe();
        }
      });
    } else {
      handleAuthLoad($authStore.isAuthenticated);
    }
  });
  function handleAuthLoad(isAuthenticated: boolean) {
    if (!isAuthenticated) {
      const accessToken = localStorage.getItem("accessToken");

      if (accessToken) {
        fetchUserData(accessToken);
      } else {
        isLoading = false;
        navigate("/login");
      }
      return;
    }

    isLoading = false;
    showForm = true;
  }

  async function fetchUserData(token: string) {
    try {
      const response = await fetch("http://localhost:8000/users/me", {
        method: "GET",
        headers: {
          Authorization: `Bearer ${token}`,
          Accept: "application/json",
        },
      });

      if (response.ok) {
        const data = await response.json();
        if (data?.status === "success" && data.data) {
          authStore.setAuthenticated(data.data);
          isLoading = false;
          showForm = true;
        } else {
          throw new Error("Invalid user data format");
        }
      } else {
        throw new Error(`Failed to fetch user data: ${response.status}`);
      }
    } catch (error) {
      alert(error);
      isLoading = false;
      navigate("/login");
    }
  }
  async function submitProfile() {
    if (!dateOfBirth || !gender) {
      notificationStore.error("Semua field harus diisi");
      return;
    }

    // Validate age (must be at least 13 years old)
    const birthDate = new Date(dateOfBirth);
    const today = new Date();
    let age = today.getFullYear() - birthDate.getFullYear();
    const monthDiff = today.getMonth() - birthDate.getMonth();

    if (
      monthDiff < 0 ||
      (monthDiff === 0 && today.getDate() < birthDate.getDate())
    ) {
      age--;
    }

    if (age < 13) {
      notificationStore.error("Usia minimal untuk mendaftar adalah 13 tahun");
      return;
    }

    submitting = true;
    try {
      // Get token from localStorage instead of authStore
      const accessToken = localStorage.getItem("accessToken");
      if (!accessToken) {
        throw new Error("Token tidak ditemukan. Silakan login ulang.");
      }

      const response = await fetch(
        "http://localhost:8000/complete-google-profile",
        {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
            Authorization: `Bearer ${accessToken}`,
          },
          body: JSON.stringify({
            dateOfBirth: dateOfBirth,
            gender: gender,
          }),
        }
      );

      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.error || "Gagal melengkapi profil");
      }

      notificationStore.success(
        "Profil berhasil dilengkapi! Selamat datang di AY.com"
      );
      navigate("/home");
    } catch (err) {
      const errorMessage =
        err instanceof Error ? err.message : "Gagal melengkapi profil";
      notificationStore.error(errorMessage);
    } finally {
      submitting = false;
    }
  }

  function goToHome() {
    navigate("/home");
  }
</script>

<svelte:head>
  <title>Lengkapi Profil - AY.com</title>
</svelte:head>

<main class="complete-profile-page">
  <!-- Theme Toggle in top-right corner -->
  <div class="theme-toggle-container">
    <ThemeToggle />
  </div>

  <div class="complete-profile-container">
    <div class="form-header">
      <svg viewBox="0 0 24 24" aria-hidden="true" class="logo-icon">
        <g>
          <path
            d="M18.244 2.25h3.308l-7.227 8.26 8.502 11.24H16.17l-5.214-6.817L4.99 21.75H1.68l7.73-8.835L1.254 2.25H8.08l4.713 6.231zm-1.161 17.52h1.833L7.084 4.126H5.117z"
          ></path>
        </g>
      </svg>
      <h1 class="mb-1">Selamat Datang!</h1>
      <p class="subtitle">Lengkapi profil Anda untuk melanjutkan</p>
    </div>

    {#if isLoading}
      <div class="loading-state">
        <p>Memuat data, harap tunggu...</p>
      </div>
    {:else if showForm}
      <form
        on:submit|preventDefault={submitProfile}
        class="complete-profile-form"
      >
        <div class="form-group">
          <label for="dateOfBirth">Tanggal Lahir</label>
          <input
            type="date"
            id="dateOfBirth"
            bind:value={dateOfBirth}
            required
            disabled={submitting}
          />
        </div>
        <div class="form-group">
          <label for="gender">Jenis Kelamin</label>
          <select
            id="gender"
            bind:value={gender}
            required
            disabled={submitting}
          >
            <option value="" disabled>Pilih jenis kelamin...</option>
            <option value="male">Laki-laki</option>
            <option value="female">Perempuan</option>
          </select>
        </div>

        <div class="form-actions">
          <button
            type="button"
            on:click={goToHome}
            class="text-btn"
            disabled={submitting}
          >
            Lewati
          </button>
          <button type="submit" class="primary-btn" disabled={submitting}>
            {#if submitting}
              Menyimpan...
            {:else}
              Lengkapi Profil
            {/if}
          </button>
        </div>
      </form>
    {:else}
      <p>Terjadi kesalahan, silakan coba lagi nanti.</p>
    {/if}
  </div>
</main>

<style lang="scss">
  .complete-profile-page {
    display: flex;
    justify-content: center;
    align-items: center;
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

  .complete-profile-container {
    width: 100%;
    max-width: 500px;
    background-color: var(--bg-card);
    border-radius: var(--border-radius-large);
    padding: 2rem;
    border: 1px solid var(--border-primary);
    box-shadow: 0 4px 15px var(--shadow-color);

    @media (max-width: var(--breakpoint-mobile)) {
      padding: 1.5rem;
      border: none;
      box-shadow: none;
      background-color: var(--bg-primary);
    }
  }

  .form-header {
    text-align: center;
    margin-bottom: 2rem;

    .logo-icon {
      width: 30px;
      height: 30px;
      fill: var(--text-primary);
      margin-bottom: 1rem;
    }

    h1 {
      font-size: 1.8rem;
      font-weight: 700;
      color: var(--text-primary);
    }

    .subtitle {
      color: var(--text-secondary);
      font-size: 0.95rem;
    }
  }

  .complete-profile-form {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .form-group {
    label {
      display: block;
      margin-bottom: 0.4rem;
      font-weight: 600;
      font-size: 0.9rem;
      color: var(--text-secondary);
    }

    input,
    select {
      width: 100%;
      padding: 0.75rem 1rem;
      border: 1px solid var(--border-secondary);
      border-radius: var(--border-radius-medium);
      background-color: var(--bg-secondary);
      color: var(--text-primary);
      font-size: 1rem;
      transition: all 0.3s ease;

      &:focus {
        outline: none;
        border-color: var(--text-accent);
        background-color: var(--bg-primary);
      }
      &:disabled {
        opacity: 0.6;
        cursor: not-allowed;
      }
    }
  }

  .form-actions {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-top: 1.5rem;
    padding-top: 1.5rem;
    border-top: 1px solid var(--border-primary);
  }

  .text-btn {
    background: none;
    border: none;
    color: var(--text-secondary);
    font-size: 0.9rem;
    cursor: pointer;
    padding: 0.5rem 1rem;
    border-radius: var(--border-radius-small);
    transition: color 0.3s ease;

    &:hover:not(:disabled) {
      color: var(--text-primary);
    }

    &:disabled {
      opacity: 0.6;
      cursor: not-allowed;
    }
  }

  .primary-btn {
    background-color: var(--text-accent);
    color: white;
    border: none;
    padding: 0.75rem 1.5rem;
    border-radius: var(--border-radius-medium);
    font-size: 1rem;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.3s ease;
    min-width: 140px;

    &:hover:not(:disabled) {
      background-color: var(--text-accent-hover);
      transform: translateY(-1px);
    }

    &:disabled {
      opacity: 0.6;
      cursor: not-allowed;
      transform: none;
    }
  }

  .mb-1 {
    margin-bottom: 0.5rem;
  }

  .loading-state {
    text-align: center;
    padding: 2rem;
    font-size: 1.1rem;
    color: var(--text-secondary);
  }
</style>
