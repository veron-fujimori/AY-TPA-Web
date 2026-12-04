<script lang="ts">
  import { navigate } from "svelte-routing";
  import { uploadFile } from "../../lib/utils/uploadFile";
  import Recaptcha from "@/components/login-register/Recaptcha.svelte";
  import ThemeToggle from "@/components/ui/ThemeToggle.svelte";
  import { redirectIfLoggedIn } from "@/lib/utils/routeGuard";
  import { onMount } from "svelte";
  import { notificationStore } from "@/stores/notificationStore";

  let isAllowedToView = false;
  onMount(() => {
    isAllowedToView = redirectIfLoggedIn();
  });

  let name = "";
  let username = "";
  let email = "";
  let password = "";
  let confirmPassword = "";
  let gender = "";
  let profilePic = "";
  let banner = "";
  let dateOfBirth = "";
  let securityQuestion = "";
  let securityAnswer = "";
  let newsletter = false;
  const securityQuestions = [
    "Apa nama hewan peliharaan pertama Anda?",
    "Di kota mana Anda dilahirkan?",
    "Apa game favorit Anda?",
    "Apa nama sekolah pertama Anda?",
    "Apa nama panggilan masa kecil Anda?",
  ];
  const errors: { recaptcha?: string; password?: string } = {};
  let uploadingProfile = false;
  let uploadingBanner = false;
  let submitting = false;

  async function handleFileChange(event: Event, type: "profile" | "banner") {
    const input = event.target as HTMLInputElement;
    const file = input?.files?.[0];
    if (!file) return;

    const isProfile = type === "profile";
    if (isProfile) {
      profilePic = URL.createObjectURL(file);
      uploadingProfile = true;
    } else {
      banner = URL.createObjectURL(file);
      uploadingBanner = true;
    }

    try {
      const folder = isProfile ? "profiles" : "banners";
      const uploadedUrl = await uploadFile(file, folder);
      if (uploadedUrl) {
        if (isProfile) profilePic = uploadedUrl;
        else banner = uploadedUrl;
      } else {
        throw new Error("Upload URL not returned");
      }
    } catch {
      alert(
        `Oops, gagal mengupload ${isProfile ? "foto profil" : "banner"}. Coba gambar lain.`
      );
      if (isProfile) profilePic = "";
      else banner = "";
    } finally {
      if (isProfile) uploadingProfile = false;
      else uploadingBanner = false;
    }
  }
  function validatePasswords() {
    if (password && confirmPassword && password !== confirmPassword) {
      errors.password = "Password dan Konfirmasi Password harus sama!";
    } else {
      errors.password = undefined;
    }
  }

  const sendVerificationCode = async () => {
    try {
      const response = await fetch(
        "http://localhost:8000/send-verification-code",
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ email }),
        }
      );
      const data = await response.json();
      if (response.ok) {
        notificationStore.success(
          "Kode verifikasi telah dikirim ke email Anda"
        );
      } else {
        notificationStore.error(data.message);
      }
    } catch {
      notificationStore.error(
        "Gagal mengirim kode verifikasi, coba lagi nanti."
      );
    }
  };
  async function submitForm() {
    validatePasswords();
    if (errors.password) {
      alert(errors.password);
      return;
    }

    // Validate age (must be at least 13 years old)
    if (dateOfBirth) {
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
    }

    if (uploadingProfile || uploadingBanner) {
      notificationStore.error("Please wait, images are still uploading...");
      return;
    }
    if (recaptchaVerified === false) {
      notificationStore.error("Please verify that you are not a robot");
      return;
    }

    submitting = true;
    try {
      const response = await fetch("http://localhost:8000/register", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          name,
          username,
          email,
          password,
          confirmPassword,
          gender,
          profilePicture: profilePic,
          banner,
          dateOfBirth: dateOfBirth ? new Date(dateOfBirth) : null,
          securityQuestion,
          securityAnswer,
          isSubscribe: newsletter,
        }),
      });

      const data = await response.json();

      if (!response.ok) {
        throw new Error(
          data.error || "Registration failed, please check your details"
        );
      }
      sendVerificationCode();
      localStorage.setItem("registrationEmail", email);
      navigate("/register/verify");
    } catch (err) {
      const errorMessage =
        err instanceof Error
          ? err.message
          : "Registrasi gagal, coba lagi nanti";
      notificationStore.error(errorMessage);
    } finally {
      submitting = false;
    }
  }

  let recaptchaVerified = false;
  const siteKey = "6LdTciYrAAAAAIAhC1KaKV01PqyO1faZphQsfuM3";
  function handleRecaptchaVerified(event: CustomEvent) {
    recaptchaVerified = event.detail.success;
    errors.recaptcha = recaptchaVerified
      ? undefined
      : "Verifikasi reCAPTCHA diperlukan.";
  }

  function goToLanding() {
    navigate("/");
  }
</script>

<svelte:head>
  <title>Buat Akun - AY.com</title>
</svelte:head>

<main class="register-page">
  <!-- Theme Toggle in top-right corner -->
  <div class="theme-toggle-container">
    <ThemeToggle />
  </div>

  {#if isAllowedToView}
    <div class="register-container">
      <div class="form-header">
        <svg viewBox="0 0 24 24" aria-hidden="true" class="logo-icon"
          ><g
            ><path
              d="M18.244 2.25h3.308l-7.227 8.26 8.502 11.24H16.17l-5.214-6.817L4.99 21.75H1.68l7.73-8.835L1.254 2.25H8.08l4.713 6.231zm-1.161 17.52h1.833L7.084 4.126H5.117z"
            ></path></g
          ></svg
        >
        <h1 class="mb-1">Buat Akun Anda</h1>
        <p class="subtitle">Langkah 1 dari 2: Isi detail Anda</p>
      </div>

      <form on:submit|preventDefault={submitForm} class="register-form">
        <div class="form-group">
          <label for="name">Nama Lengkap</label>
          <input
            type="text"
            id="name"
            bind:value={name}
            placeholder="Siapa nama Anda?"
            required
            disabled={submitting}
          />
        </div>

        <div class="form-group">
          <label for="username">Username</label>
          <input
            type="text"
            id="username"
            bind:value={username}
            placeholder="Pilih username yang unik"
            required
            disabled={submitting}
          />
        </div>

        <div class="form-group">
          <label for="email">Email</label>
          <input
            type="email"
            id="email"
            bind:value={email}
            placeholder="contoh@domain.com"
            required
            disabled={submitting}
          />
        </div>

        <div class="form-group">
          <label for="password">Password</label>
          <input
            type="password"
            id="password"
            bind:value={password}
            placeholder="Minimal 8 karakter"
            required
            minlength="8"
            on:input={validatePasswords}
            disabled={submitting}
          />
        </div>

        <div class="form-group">
          <label for="confirmPassword">Confirm Password</label>
          <input
            type="password"
            id="confirmPassword"
            bind:value={confirmPassword}
            placeholder="Ulangi password di atas"
            required
            on:input={validatePasswords}
            disabled={submitting}
          />
          {#if errors.password}<p class="error-message">
              {errors.password}
            </p>{/if}
        </div>

        <div class="inline-group">
          <div class="form-group">
            <label for="gender">Jenis Kelamin</label>
            <select
              id="gender"
              bind:value={gender}
              required
              disabled={submitting}
            >
              <option value="" disabled>Pilih...</option>
              <option value="male">Laki-laki</option>
              <option value="female">Perempuan</option>
            </select>
          </div>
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
        </div>

        <div class="form-group file-group">
          <label for="profilePic">Profile Picture</label>
          <div class="image-upload-container">
            <div class="image-preview-wrapper profile-preview-wrapper">
              {#if profilePic && !uploadingProfile}
                <img
                  src={profilePic}
                  alt="Profile preview"
                  class="preview-image"
                />
              {:else if uploadingProfile}
                <div class="loading-spinner">
                  <div class="spinner"></div>
                </div>
              {:else}
                <div class="empty-preview">
                  <span class="preview-icon">👤</span>
                </div>
              {/if}
            </div>
            <div class="upload-control">
              <label for="profilePic" class="upload-button">
                {profilePic ? "Change Photo" : "Choose Photo"}
              </label>
              <input
                type="file"
                id="profilePic"
                accept="image/*"
                on:change={(e) => handleFileChange(e, "profile")}
                disabled={submitting || uploadingProfile}
                class="hidden-input"
              />
              {#if profilePic && !uploadingProfile}
                <button
                  type="button"
                  class="remove-image"
                  on:click={() => (profilePic = "")}
                  disabled={submitting || uploadingProfile}
                >
                  Remove
                </button>
              {/if}
            </div>
          </div>
        </div>

        <div class="form-group file-group">
          <label for="banner">Banner Image</label>
          <div class="image-upload-container">
            <div class="image-preview-wrapper banner-preview-wrapper">
              {#if banner && !uploadingBanner}
                <img src={banner} alt="Banner preview" class="preview-image" />
              {:else if uploadingBanner}
                <div class="loading-spinner">
                  <div class="spinner"></div>
                </div>
              {:else}
                <div class="empty-preview">
                  <span class="preview-icon">🖼️</span>
                </div>
              {/if}
            </div>
            <div class="upload-control">
              <label for="banner" class="upload-button">
                {banner ? "Change Banner" : "Choose Banner"}
              </label>
              <input
                type="file"
                id="banner"
                accept="image/*"
                on:change={(e) => handleFileChange(e, "banner")}
                disabled={submitting || uploadingBanner}
                class="hidden-input"
              />
              {#if banner && !uploadingBanner}
                <button
                  type="button"
                  class="remove-image"
                  on:click={() => (banner = "")}
                  disabled={submitting || uploadingBanner}
                >
                  Remove
                </button>
              {/if}
            </div>
          </div>
        </div>

        <div class="form-group">
          <label for="securityQuestion">Pertanyaan Keamanan</label>
          <select
            id="securityQuestion"
            bind:value={securityQuestion}
            required
            disabled={submitting}
          >
            <option value="" disabled>Pilih pertanyaan...</option>
            {#each securityQuestions as question (question)}
              <option value={question}>{question}</option>
            {/each}
          </select>
          <input
            type="text"
            placeholder="Jawaban Anda di sini"
            bind:value={securityAnswer}
            class="security-answer mt-1"
            required={!!securityQuestion}
            disabled={submitting}
          />
        </div>

        <div class="form-group checkbox-group">
          <input
            type="checkbox"
            id="newsletter"
            bind:checked={newsletter}
            disabled={submitting}
          />
          <label for="newsletter"
            >Saya ingin menerima berita & promosi dari AY.com</label
          >
        </div>

        <div class="form-group recaptcha-container">
          <Recaptcha {siteKey} on:verified={handleRecaptchaVerified} />
          {#if errors.recaptcha}<p class="error-message mt-1">
              {errors.recaptcha}
            </p>{/if}
        </div>

        <div class="form-actions">
          <button
            type="button"
            on:click={goToLanding}
            class="text-btn"
            disabled={submitting}>Batal</button
          >
          <button
            type="submit"
            class="primary-btn next-btn"
            disabled={submitting ||
              uploadingProfile ||
              uploadingBanner ||
              !recaptchaVerified ||
              !!errors.password}
          >
            {#if submitting}
              Memproses...
            {:else}
              Selanjutnya
            {/if}
          </button>
        </div>
      </form>
    </div>
  {:else}
    <div class="loading-state">Mengalihkan atau memeriksa sesi...</div>
  {/if}
</main>

<style lang="scss">
  @import "../../styles/breakpoints.scss";

  .register-page {
    display: flex;
    justify-content: center;
    align-items: flex-start;
    min-height: 100vh;
    padding: 1rem;
    background-color: var(--bg-primary);
    position: relative;

    @include tablet {
      padding: 1.5rem;
    }

    @include desktop {
      padding: 2rem 1rem;
    }
  }

  .register-container {
    width: 100%;
    max-width: 400px;
    background-color: var(--bg-card);
    border-radius: var(--border-radius-large);
    padding: 1.25rem;
    border: 1px solid var(--border-primary);
    box-shadow: 0 4px 15px var(--shadow-color);

    @include tablet {
      max-width: 500px;
      padding: 1.75rem;
    }

    @include desktop {
      max-width: 600px;
      padding: 2rem;
    }

    @include mobile {
      padding: 1rem;
      border: none;
      box-shadow: none;
      background-color: var(--bg-primary);
      border-radius: 0;
    }
  }
  .form-header {
    text-align: center;
    margin-bottom: 1.5rem;

    @include tablet {
      margin-bottom: 1.75rem;
    }

    @include desktop {
      margin-bottom: 2rem;
    }

    .logo-icon {
      width: 24px;
      height: 24px;
      fill: var(--text-primary);
      margin-bottom: 0.75rem;

      @include tablet {
        width: 28px;
        height: 28px;
        margin-bottom: 0.875rem;
      }

      @include desktop {
        width: 30px;
        height: 30px;
        margin-bottom: 1rem;
      }
    }

    h1 {
      font-size: 1.5rem;
      font-weight: 700;
      color: var(--text-primary);

      @include tablet {
        font-size: 1.65rem;
      }

      @include desktop {
        font-size: 1.8rem;
      }
    }

    .subtitle {
      color: var(--text-secondary);
      font-size: 0.875rem;

      @include tablet {
        font-size: 0.9rem;
      }

      @include desktop {
        font-size: 0.95rem;
      }
    }
  }
  .register-form {
    display: flex;
    flex-direction: column;
    gap: 1rem;

    @include tablet {
      gap: 1.1rem;
    }

    @include desktop {
      gap: 1.2rem;
    }
  }

  .form-group {
    label {
      display: block;
      margin-bottom: 0.35rem;
      font-weight: 600;
      font-size: 0.85rem;
      color: var(--text-secondary);

      @include tablet {
        margin-bottom: 0.375rem;
        font-size: 0.875rem;
      }

      @include desktop {
        margin-bottom: 0.4rem;
        font-size: 0.9rem;
      }
    }

    input,
    select {
      width: 100%;
      padding: 0.75rem;
      border: 1px solid var(--border-secondary);
      border-radius: var(--border-radius-medium);
      background-color: var(--bg-secondary);
      color: var(--text-primary);
      font-size: 0.9rem;
      transition: all 0.2s ease;

      @include tablet {
        padding: 0.8rem;
        font-size: 0.925rem;
      }

      @include desktop {
        padding: 0.85rem;
        font-size: 0.95rem;
      }

      &:focus {
        outline: none;
        border-color: var(--text-accent);
        box-shadow: 0 0 0 2px rgba(var(--text-accent-rgb, 0, 102, 255), 0.1);
      }

      &:disabled {
        opacity: 0.6;
        cursor: not-allowed;
      }

      &::placeholder {
        color: var(--text-tertiary);
      }
    }

    &.checkbox-group {
      display: flex;
      align-items: center;
      gap: 0.5rem;

      @include tablet {
        gap: 0.55rem;
      }

      @include desktop {
        gap: 0.6rem;
      }

      input[type="checkbox"] {
        width: 16px;
        height: 16px;
        accent-color: var(--text-accent);

        @include tablet {
          width: 17px;
          height: 17px;
        }

        @include desktop {
          width: 18px;
          height: 18px;
        }
      }

      label {
        margin-bottom: 0;
        font-weight: normal;
        font-size: 0.875rem;
        color: var(--text-primary);

        @include tablet {
          font-size: 0.9rem;
        }

        @include desktop {
          font-size: 0.95rem;
        }
      }
    }
  }
  .inline-group {
    display: flex;
    flex-direction: column;
    gap: 1rem;

    @include tablet {
      display: grid;
      grid-template-columns: 1fr 1fr;
      gap: 1rem;
    }

    @include desktop {
      display: grid;
      grid-template-columns: 1fr 1fr;
      gap: 1rem;
    }
  }

  @keyframes pulse {
    0%,
    100% {
      opacity: 0.6;
    }
    50% {
      opacity: 1;
    }
  }
  .error-message {
    color: var(--error-color);
    font-size: 0.8rem;
    margin-top: 0.3rem;

    @include tablet {
      font-size: 0.825rem;
    }

    @include desktop {
      font-size: 0.85rem;
    }
  }

  .recaptcha-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    margin-top: 0.75rem;
    margin-bottom: 0.5rem;

    @include tablet {
      margin-top: 0.875rem;
    }

    @include desktop {
      margin-top: 1rem;
    }
  }

  .form-actions {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    margin-top: 1.25rem;
    padding-top: 1.25rem;
    border-top: 1px solid var(--border-primary);

    @include tablet {
      flex-direction: row;
      justify-content: space-between;
      align-items: center;
      gap: 0;
      margin-top: 1.375rem;
      padding-top: 1.375rem;
    }

    @include desktop {
      margin-top: 1.5rem;
      padding-top: 1.5rem;
    }

    .text-btn {
      padding: 0.6rem 1.2rem;
      background: transparent;
      color: var(--text-secondary);
      border: none;
      border-radius: var(--border-radius-medium);
      cursor: pointer;
      font-size: 0.9rem;
      font-weight: 500;
      transition: all 0.2s ease;
      order: 2;

      @include tablet {
        order: 1;
      }

      &:hover {
        color: var(--text-primary);
        background-color: var(--bg-secondary);
      }

      &:disabled {
        opacity: 0.6;
        cursor: not-allowed;
      }
    }

    .next-btn {
      min-width: 100px;
      padding: 0.75rem 1.5rem;
      background-color: var(--text-accent);
      color: white;
      border: none;
      border-radius: var(--border-radius-medium);
      cursor: pointer;
      font-size: 0.9rem;
      font-weight: 600;
      transition: all 0.2s ease;
      order: 1;

      @include tablet {
        order: 2;
        padding: 0.8rem 1.6rem;
        font-size: 0.925rem;
      }

      @include desktop {
        padding: 0.85rem 1.7rem;
        font-size: 0.95rem;
      }

      &:hover:not(:disabled) {
        background-color: var(--text-accent-hover, #0056b3);
        transform: translateY(-2px);
        box-shadow: var(--shadow-md);
      }

      &:disabled {
        opacity: 0.6;
        cursor: not-allowed;
        transform: none;
      }
    }
  }

  .loading-state {
    padding: 2rem;
    text-align: center;
    color: var(--text-secondary);
    font-style: italic;
    font-size: 0.9rem;

    @include tablet {
      padding: 2.5rem;
      font-size: 0.925rem;
    }

    @include desktop {
      padding: 3rem;
      font-size: 0.95rem;
    }
  }

  // Add the hidden input class back
  .hidden-input {
    display: none;
  }

  // Utility classes with responsive variants
  .mb-1 {
    margin-bottom: 0.375rem;

    @include tablet {
      margin-bottom: 0.4375rem;
    }

    @include desktop {
      margin-bottom: 0.5rem;
    }
  }

  .mt-1 {
    margin-top: 0.375rem;

    @include tablet {
      margin-top: 0.4375rem;
    }

    @include desktop {
      margin-top: 0.5rem;
    }
  }

  // Security answer input styling
  .security-answer {
    margin-top: 0.5rem;

    @include tablet {
      margin-top: 0.625rem;
    }

    @include desktop {
      margin-top: 0.75rem;
    }
  }

  // Loading spinner responsive updates
  .loading-spinner {
    display: flex;
    justify-content: center;
    align-items: center;
    width: 40px;
    height: 40px;

    @include tablet {
      width: 45px;
      height: 45px;
    }

    @include desktop {
      width: 50px;
      height: 50px;
    }
  }

  .spinner {
    width: 24px;
    height: 24px;
    border: 2px solid rgba(var(--text-accent-rgb, 0, 102, 255), 0.2);
    border-top-color: var(--text-accent);
    border-radius: 50%;
    animation: spin 0.8s linear infinite;

    @include tablet {
      width: 27px;
      height: 27px;
      border-width: 2.5px;
    }

    @include desktop {
      width: 30px;
      height: 30px;
      border-width: 3px;
    }
  }

  .image-upload-container {
    display: flex;
    flex-direction: column;
    gap: 0.6rem;

    @include tablet {
      gap: 0.7rem;
    }

    @include desktop {
      gap: 0.8rem;
    }
  }

  .image-preview-wrapper {
    position: relative;
    width: 100%;
    overflow: hidden;
    background-color: var(--bg-secondary);
    border-radius: var(--border-radius-medium);
    border: 1px dashed var(--border-secondary);
    transition: all 0.3s ease;
    display: flex;
    justify-content: center;
    align-items: center;
    box-shadow: var(--shadow-sm);
  }

  .profile-preview-wrapper {
    height: 120px;
    width: 120px;
    border-radius: 50%;
    margin: 0 auto;

    @include tablet {
      height: 140px;
      width: 140px;
    }

    @include desktop {
      height: 160px;
      width: 160px;
    }
  }

  .banner-preview-wrapper {
    height: 100px;
    border-radius: var(--border-radius-medium);

    @include tablet {
      height: 120px;
    }

    @include desktop {
      height: 140px;
    }
  }

  .preview-image {
    width: 100%;
    height: 100%;
    object-fit: cover;
    transition: transform 0.3s ease;
  }

  .profile-preview-wrapper .preview-image {
    border-radius: 50%;
  }

  .image-preview-wrapper:hover .preview-image {
    transform: scale(1.05);
  }
  .loading-spinner {
    display: flex;
    justify-content: center;
    align-items: center;
    width: 40px;
    height: 40px;

    @include tablet {
      width: 45px;
      height: 45px;
    }

    @include desktop {
      width: 50px;
      height: 50px;
    }
  }

  .spinner {
    width: 24px;
    height: 24px;
    border: 2px solid rgba(var(--text-accent-rgb, 0, 102, 255), 0.2);
    border-top-color: var(--text-accent);
    border-radius: 50%;
    animation: spin 0.8s linear infinite;

    @include tablet {
      width: 27px;
      height: 27px;
      border-width: 2.5px;
    }

    @include desktop {
      width: 30px;
      height: 30px;
      border-width: 3px;
    }
  }

  @keyframes spin {
    from {
      transform: rotate(0deg);
    }
    to {
      transform: rotate(360deg);
    }
  }

  .empty-preview {
    display: flex;
    justify-content: center;
    align-items: center;
    width: 100%;
    height: 100%;
    background-color: var(--bg-tertiary);
    color: var(--text-secondary);
    opacity: 0.8;
  }
  .preview-icon {
    font-size: 2rem;
    opacity: 0.7;
    filter: grayscale(30%);

    @include tablet {
      font-size: 2.25rem;
    }

    @include desktop {
      font-size: 2.5rem;
    }
  }

  .upload-control {
    display: flex;
    flex-direction: column;
    gap: 0.6rem;
    align-items: center;
    justify-content: center;
    margin-top: 0.5rem;

    @include tablet {
      flex-direction: row;
      gap: 0.7rem;
    }

    @include desktop {
      flex-direction: row;
      gap: 0.8rem;
    }
  }

  .upload-button {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 0.5rem 1rem;
    background-color: var(--button-secondary-bg);
    color: var(--text-primary);
    border: 1px solid var(--border-secondary);
    border-radius: var(--border-radius-medium);
    cursor: pointer;
    font-size: 0.85rem;
    font-weight: 600;
    transition: all 0.2s ease;
    width: 100%;
    max-width: 200px;

    @include tablet {
      padding: 0.55rem 1.1rem;
      font-size: 0.875rem;
      width: auto;
      max-width: none;
    }

    @include desktop {
      padding: 0.6rem 1.2rem;
      font-size: 0.9rem;
    }

    &:hover {
      background-color: var(--button-secondary-hover-bg);
      transform: translateY(-2px);
      box-shadow: var(--shadow-md);
    }
  }

  .remove-image {
    padding: 0.5rem 1rem;
    background-color: rgba(var(--error-color-rgb, 255, 59, 59), 0.1);
    color: var(--error-color);
    border: 1px solid var(--error-color);
    border-radius: var(--border-radius-medium);
    cursor: pointer;
    font-size: 0.85rem;
    font-weight: 600;
    transition: all 0.2s ease;
    width: 100%;
    max-width: 200px;

    @include tablet {
      padding: 0.55rem 1.1rem;
      font-size: 0.875rem;
      width: auto;
      max-width: none;
    }

    @include desktop {
      padding: 0.6rem 1.2rem;
      font-size: 0.9rem;
    }

    &:hover {
      background-color: var(--error-color);
      color: white;
      transform: translateY(-2px);
    }
  }

  // New styles for theme toggle
  .theme-toggle-container {
    position: absolute;
    top: 1rem;
    right: 1rem;
    z-index: 10;

    @include tablet {
      top: 1.25rem;
      right: 1.25rem;
    }

    @include desktop {
      top: 1.5rem;
      right: 1.5rem;
    }
  }
</style>
