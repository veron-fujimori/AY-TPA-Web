<script lang="ts">
  import { navigate } from "svelte-routing";
  import { authStore } from "@/stores/authStore";
  import AuthenticatedLayout from "@/components/shared/AuthenticatedLayout.svelte";
  import {
    premiumService,
    type PremiumVerificationFormData,
    type PremiumVerificationSuccessResponse,
    type FaceVerificationApiResponse,
    type ApiErrorResponse,
  } from "@/services/premiumServiceApi";
  import { uploadFile } from "@/lib/utils/uploadFile";
  import { notificationStore } from "@/stores/notificationStore";

  let nik = $state("");
  let reason = $state("");
  let facePictureFile = $state<File | null>(null);
  let facePreviewUrl = $state<string | null>(null);
  let isVerifyingFace = $state(false);
  let isSubmittingPremium = $state(false);
  let faceVerificationMessage = $state<string | null>(null);
  let verifiedFaceFileReady = $state<boolean>(false);
  let formErrorMessage = $state<string | null>(null);
  let formSuccessMessage = $state<string | null>(null);
  let isAuthenticated = $derived($authStore.isAuthenticated);

  function resetImageState() {
    if (facePreviewUrl) URL.revokeObjectURL(facePreviewUrl);
    facePictureFile = null;
    facePreviewUrl = null;
    faceVerificationMessage = null;
    verifiedFaceFileReady = false;
  }

  async function handleFileChange(event: Event) {
    const target = event.target as HTMLInputElement;
    resetImageState();
    formErrorMessage = null;
    formSuccessMessage = null;

    if (target.files && target.files.length > 0) {
      const file = target.files[0];
      if (file.size > 5 * 1024 * 1024) {
        faceVerificationMessage = "Ukuran file terlalu besar (maks 5MB).";
        (event.target as HTMLInputElement).value = "";
        return;
      }
      if (!["image/jpeg", "image/png", "image/webp"].includes(file.type)) {
        faceVerificationMessage =
          "Format file tidak didukung (hanya JPG, PNG, WEBP).";
        (event.target as HTMLInputElement).value = "";
        return;
      }
      facePictureFile = file;
      facePreviewUrl = URL.createObjectURL(file);
      isVerifyingFace = true;
      faceVerificationMessage = "Memverifikasi wajah, mohon tunggu...";
      const verificationResponse =
        await premiumService.verifyFaceWithFlask(file);
      isVerifyingFace = false;
      if ("success" in verificationResponse && !verificationResponse.success) {
        faceVerificationMessage = `Verifikasi Wajah Gagal: ${(verificationResponse as ApiErrorResponse).message}`;
        verifiedFaceFileReady = false;
        return;
      }
      const flaskResult = verificationResponse as FaceVerificationApiResponse;
      if (flaskResult.is_human) {
        if (flaskResult.confidence > 0.7) {
          faceVerificationMessage = `Wajah terdeteksi (Keyakinan: ${(flaskResult.confidence * 100).toFixed(0)}%).`;
          verifiedFaceFileReady = true;
        } else {
          faceVerificationMessage = `Wajah terdeteksi, namun tingkat keyakinan rendah (${(flaskResult.confidence * 100).toFixed(0)}%). Coba foto yang lebih jelas.`;
          verifiedFaceFileReady = false;
        }
      } else {
        faceVerificationMessage = `Wajah tidak terdeteksi sebagai manusia (Keyakinan: ${(flaskResult.confidence * 100).toFixed(0)}%). Coba foto lain.`;
        verifiedFaceFileReady = false;
      }
    }
  }

  async function handleSubmit(event: Event) {
    event.preventDefault();
    if (!isAuthenticated) {
      formErrorMessage = "Anda harus login untuk mengajukan permintaan.";
      return;
    }
    if (!verifiedFaceFileReady || !facePictureFile) {
      formErrorMessage =
        "Foto wajah belum berhasil diverifikasi atau file tidak valid.";
      return;
    }
    if (!nik.match(/^\d{16}$/)) {
      formErrorMessage = "NIK harus terdiri dari 16 digit angka.";
      return;
    }
    if (reason.trim().length < 10) {
      formErrorMessage = "Alasan permintaan harus diisi (minimal 10 karakter).";
      return;
    }
    isSubmittingPremium = true;
    formErrorMessage = null;
    const uploadedUrl = await uploadFile(facePictureFile, "premium-face");
    if (!uploadedUrl) {
      formErrorMessage = "Gagal mengunggah gambar wajah.";
      isSubmittingPremium = false;
      return;
    }
    const formData: PremiumVerificationFormData = {
      national_identity_number: nik,
      reason: reason.trim(),
      face_picture_url: uploadedUrl,
    };
    const response = await premiumService.requestVerification(formData);
    if (
      "data" in response &&
      typeof response.data === "object" &&
      response.data &&
      "success" in response.data
    ) {
      if (response.data.success) {
        const successData = response as PremiumVerificationSuccessResponse;
        formSuccessMessage = successData.message;
        nik = "";
        reason = "";
        resetImageState();
        notificationStore.success(
          "Permintaan verifikasi berhasil diajukan. Silakan tunggu konfirmasi dari tim kami."
        );
      } else if (
        "message" in response.data &&
        typeof response.data.message === "string"
      ) {
        formErrorMessage = response.data.message;
      } else {
        formErrorMessage = "Terjadi kesalahan saat memproses permintaan";
      }
    } else {
      formErrorMessage = "Format respons tidak valid";
    }
    isSubmittingPremium = false;
  }

  function goHome() {
    navigate("/home");
  }
</script>

<svelte:head>
  <title>Permintaan Verifikasi Premium - AY</title>
</svelte:head>

<AuthenticatedLayout showLeftSidebar={false} showRightSidebar={false}>
  <div class="premium-request-container card animate-fade">
    <button
      type="button"
      onclick={goHome}
      class="close-button"
      aria-label="Kembali ke halaman utama"
    >
      X
    </button>

    <h1 class="page-title">Ajukan Verifikasi Premium</h1>
    <p class="page-subtitle">
      Dapatkan tanda centang biru dan tingkatkan kredibilitas akun Anda.
      Pastikan data yang Anda berikan valid.
    </p>
    <form onsubmit={handleSubmit} class="premium-form">
      {#if formSuccessMessage}
        <div class="success message animate-slide-up">
          <p>{formSuccessMessage}</p>
        </div>
      {/if}

      <fieldset class="form-fieldset">
        <legend class="fieldset-legend">
          <span class="step-number">1</span> Foto Wajah Anda
        </legend>
        <div class="form-group file-upload-group">
          <label
            for="facePictureFile"
            class="file-upload-label {facePictureFile
              ? verifiedFaceFileReady
                ? 'file-chosen is-human s-FsIqEEwS7Dlz'
                : 'file-chosen not-human s-FsIqEEwS7Dlz'
              : ''}"
          >
            {#if facePictureFile}
              {#if verifiedFaceFileReady}
                <span
                  >Wajah Terverifikasi ({(facePictureFile.size / 1024).toFixed(
                    1
                  )} KB)</span
                >
              {:else}
                <span
                  >{facePictureFile.name} ({(
                    facePictureFile.size / 1024
                  ).toFixed(1)} KB)</span
                >
              {/if}
            {:else}
              <span>Pilih atau Tarik File Foto Wajah</span>
            {/if}
          </label>
          <input
            type="file"
            id="facePictureFile"
            name="facePictureFile"
            class="file-input-hidden"
            accept="image/jpeg, image/png, image/webp"
            onchange={handleFileChange}
            disabled={isVerifyingFace || isSubmittingPremium}
          />
          {#if facePreviewUrl}
            <div class="image-preview-wrapper">
              <img
                src={facePreviewUrl}
                alt="Preview Foto Wajah"
                class="image-preview"
              />
            </div>
          {/if}
          {#if faceVerificationMessage}
            <div
              class="message verification-status {isVerifyingFace
                ? 'info'
                : verifiedFaceFileReady
                  ? 'success'
                  : 'error'} animate-slide-up"
            >
              {#if isVerifyingFace}
                <svg class="spinner" viewBox="0 0 50 50"
                  ><circle
                    class="path"
                    cx="25"
                    cy="25"
                    r="20"
                    fill="none"
                    stroke-width="5"
                  ></circle></svg
                >
              {/if}
              <span>{faceVerificationMessage}</span>
            </div>
          {/if}
          <small class="input-hint"
            >Pastikan wajah terlihat jelas, menghadap ke depan, dan pencahayaan
            baik.</small
          >
        </div>
      </fieldset>

      <fieldset
        class="form-fieldset"
        disabled={!verifiedFaceFileReady || isSubmittingPremium}
      >
        <legend class="fieldset-legend">
          <span class="step-number">2</span> Data Pribadi & Alasan
        </legend>
        <div class="form-group">
          <label for="nik">Nomor Induk Kependudukan (NIK)</label>
          <input
            type="text"
            id="nik"
            name="nik"
            bind:value={nik}
            minlength="16"
            maxlength="16"
            title="NIK harus terdiri dari 16 digit angka."
          />
          <small class="input-hint"
            >NIK Anda akan dijaga kerahasiaannya dan hanya digunakan untuk
            verifikasi.</small
          >
        </div>

        <div class="form-group">
          <label for="reason">Alasan Permintaan Verifikasi</label>
          <textarea
            id="reason"
            name="reason"
            bind:value={reason}
            rows="5"
            placeholder="Jelaskan mengapa akun Anda perlu mendapatkan status premium/terverifikasi..."
            required
          ></textarea>
          <small class="input-hint"
            >Berikan alasan yang jelas dan relevan.</small
          >
        </div>
      </fieldset>

      {#if formErrorMessage}
        <div class="error-message-container animate-slide-up">
          <p>{formErrorMessage}</p>
        </div>
      {/if}

      <div class="form-actions">
        <button
          type="submit"
          class="primary-btn submit-button"
          disabled={isVerifyingFace ||
            isSubmittingPremium ||
            !verifiedFaceFileReady ||
            !nik ||
            !reason}
        >
          {#if isSubmittingPremium}
            <svg class="spinner mini" viewBox="0 0 50 50"
              ><circle
                class="path"
                cx="25"
                cy="25"
                r="20"
                fill="none"
                stroke-width="5"
              ></circle></svg
            >
            <span>Mengirim Permintaan...</span>
          {:else}
            Submit
          {/if}
        </button>
      </div>
    </form>
  </div>
</AuthenticatedLayout>

<style lang="scss">
  .premium-request-container {
    max-width: 900px; /* Increased from 650px to use more width */
    margin: 0 auto;
    padding: 2rem;
    position: relative;
    width: 100%; /* Ensure it uses available width */
  }
  .close-button {
    position: absolute;
    top: 1rem;
    left: 1rem;
    padding: 0.5rem;
    line-height: 0;
    background: none;
    border: 1px solid var(--border-color);
    border-radius: 50%;
    color: var(--text-secondary);
    cursor: pointer;
    transition: all 0.2s ease;
    width: 40px;
    height: 40px;
    display: flex;
    align-items: center;
    justify-content: center;

    &:hover {
      color: var(--text-primary);
      background-color: var(--background-hover);
    }
  }

  .page-title {
    font-size: 2rem;
    font-weight: 700;
    text-align: center;
    margin-bottom: 0.5rem;
    color: var(--text-primary);
  }

  .page-subtitle {
    font-size: 1rem;
    text-align: center;
    color: var(--text-secondary);
    margin-bottom: 2.5rem;
    max-width: 80%;
    margin-left: auto;
    margin-right: auto;
  }
  .form-fieldset {
    border: 1px solid var(--border-color, #e1e8ed);
    border-radius: var(--border-radius-medium, 8px);
    padding: 1.5rem;
    margin-bottom: 2rem;
    transition: opacity 0.3s ease;
    background: var(--background-primary, #fff);

    &:disabled {
      opacity: 0.6;
      pointer-events: none;
    }
  }

  .fieldset-legend {
    font-size: 1.125rem;
    font-weight: 600;
    color: var(--text-primary);
    padding: 0 0.5rem;
    margin-left: -0.5rem;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }
  .step-number {
    background-color: var(--accent-color, #1d9bf0);
    color: var(--background-primary, #fff);
    border-radius: var(--border-radius-round, 50%);
    width: 1.75rem;
    height: 1.75rem;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    font-size: 0.875rem;
    font-weight: 700;
  }

  .form-group {
    margin-bottom: 1.5rem;
    &:last-child {
      margin-bottom: 0;
    }

    label {
      display: block;
      font-weight: 500;
      margin-bottom: 0.6rem;
      color: var(--text-secondary);
      font-size: 0.95rem;
    }
  }
  .file-upload-label {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 2rem 1rem;
    border: 2px dashed var(--border-input, #ccc);
    border-radius: var(--border-radius-medium, 8px);
    background-color: var(--background-secondary, #f8f9fa);
    color: var(--text-secondary, #666);
    cursor: pointer;
    transition:
      border-color 0.3s ease,
      background-color 0.3s ease;
    text-align: center;
    min-height: 120px;

    &:hover {
      border-color: var(--accent-color, #1d9bf0);
      background-color: var(--background-hover, #f0f8ff);
    }

    &.file-chosen {
      border-style: solid;
      border-color: var(--success-color, #00c48c);
      background-color: rgba(0, 196, 140, 0.05);
      color: var(--success-color, #00c48c);
    }

    &.is-human {
      border-color: var(--success-color, #00c48c);
      background-color: rgba(0, 196, 140, 0.1);
    }

    &.not-human {
      border-color: var(--error-color, #f4212e);
      background-color: rgba(244, 33, 46, 0.1);
    }
  }
  .file-input-hidden {
    display: none;
  }
  .image-preview-wrapper {
    margin-top: 1rem;
    text-align: center;
  }

  .image-preview {
    max-width: 180px;
    max-height: 180px;
    border-radius: var(--border-radius-medium);
    border: 1px solid var(--border-primary);
    object-fit: cover;
    box-shadow: var(--shadow-sm);
  }
  .verification-status {
    margin-top: 1rem;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .input-hint {
    display: block;
    font-size: 0.8rem;
    color: var(--text-tertiary);
    margin-top: 0.4rem;
  }
  .form-actions {
    margin-top: 2rem;
    text-align: right;
  }

  .submit-button {
    padding: 0.8rem 2rem;
    font-size: 1rem;
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    min-width: 200px;
    justify-content: center;
    background: var(--accent-color, #1d9bf0);
    color: white;
    border: none;
    border-radius: 9999px;
    cursor: pointer;
    transition: all 0.2s ease;
    font-weight: 600;

    &:hover:not(:disabled) {
      background: var(--accent-color-hover, #1a8cd8);
      transform: translateY(-1px);
      box-shadow: 0 4px 12px rgba(29, 155, 240, 0.3);
    }

    &:focus {
      outline: none;
      box-shadow: 0 0 0 3px rgba(29, 155, 240, 0.3);
    }

    &:active:not(:disabled) {
      transform: translateY(0);
    }

    &:disabled {
      opacity: 0.6;
      cursor: not-allowed;
      transform: none;
      box-shadow: none;
    }
  }

  .message {
    text-align: left;
    p {
      margin: 0;
    }

    &.success {
      background-color: rgba(0, 196, 140, 0.1);
      border: 1px solid var(--success-color, #00c48c);
      border-radius: var(--border-radius-medium, 8px);
      padding: 1.2rem;
      color: var(--success-color, #00c48c);
      text-align: center;

      p {
        font-size: 1.1rem;
        font-weight: 500;
      }
    }

    &.info {
      background-color: rgba(29, 155, 240, 0.1);
      border: 1px solid var(--accent-color, #1d9bf0);
      border-radius: var(--border-radius-medium, 8px);
      padding: 1rem;
      color: var(--accent-color, #1d9bf0);
    }
    &.error {
      background-color: rgba(244, 33, 46, 0.1);
      border: 1px solid var(--error-color, #f4212e);
      border-radius: var(--border-radius-medium, 8px);
      padding: 1rem;
      color: var(--error-color, #f4212e);
    }
  }

  .error-message-container {
    background-color: rgba(244, 33, 46, 0.1);
    border: 1px solid var(--error-color, #f4212e);
    border-radius: var(--border-radius-medium, 8px);
    padding: 1.2rem;
    margin-top: 1.5rem;
    margin-bottom: 1.5rem;
    color: var(--error-color, #f4212e);
    text-align: center;

    p {
      margin: 0;
      font-size: 1.1rem;
      font-weight: 500;
    }
  }

  .animate-slide-up {
    animation: slideUp 0.3s ease-out forwards;
  }

  .spinner {
    animation: rotate 2s linear infinite;
    width: 1.2em;
    height: 1.2em;
    display: inline-block;

    &.mini {
      width: 1em;
      height: 1em;
      stroke: currentColor;
    }

    .path {
      stroke: var(--accent-color, #1d9bf0);
      stroke-linecap: round;
      animation: dash 1.5s ease-in-out infinite;
    }
  }

  @keyframes rotate {
    100% {
      transform: rotate(360deg);
    }
  }
  @keyframes dash {
    0% {
      stroke-dasharray: 1, 150;
      stroke-dashoffset: 0;
    }
    50% {
      stroke-dasharray: 90, 150;
      stroke-dashoffset: -35;
    }
    100% {
      stroke-dasharray: 90, 150;
      stroke-dashoffset: -124;
    }
  }

  @keyframes slideUp {
    0% {
      opacity: 0;
      transform: translateY(15px);
    }
    100% {
      opacity: 1;
      transform: translateY(0);
    }
  }

  /* Input Styles */
  input[type="text"],
  textarea {
    width: 100%;
    padding: 0.75rem;
    border: 1px solid var(--border-input);
    border-radius: var(--border-radius-medium);
    background-color: var(--background-secondary);
    color: var(--text-primary);
    font-size: 16px; /* Prevents iOS zoom */
    transition: border-color var(--transition-speed) ease;

    &:focus {
      outline: none;
      border-color: var(--accent-color);
      box-shadow: 0 0 0 3px rgba(var(--accent-color-rgb), 0.1);
    }

    &:disabled {
      opacity: 0.6;
      cursor: not-allowed;
    }
  }

  textarea {
    resize: vertical;
    min-height: 120px;
  }

  /* Desktop and Large Screens: Full width usage without sidebars */
  @media (min-width: 1024px) {
    .premium-request-container {
      max-width: 1000px; /* Even wider for large screens */
      padding: 3rem;
    }

    .page-title {
      font-size: 2.25rem;
    }

    .form-fieldset {
      padding: 2rem;
    }
  }

  /* Tablet: Responsive design for medium screens */
  @media (min-width: 768px) and (max-width: 1023px) {
    .premium-request-container {
      max-width: 100%;
      padding: 1.5rem;
    }

    .page-title {
      font-size: 1.75rem;
    }

    .page-subtitle {
      max-width: 90%;
    }
  }

  /* Mobile: Hide both sidebars, hide hamburger menu */
  @media (max-width: 767px) {
    .premium-request-container {
      max-width: 100%;
      padding: 1rem;
      margin: 0;
    }

    .close-button {
      top: 0.5rem;
      left: 0.5rem;
      width: 36px;
      height: 36px;
    }

    .page-title {
      font-size: 1.5rem;
      margin-bottom: 0.5rem;
    }

    .page-subtitle {
      font-size: 0.9rem;
      max-width: 100%;
      margin-bottom: 2rem;
    }

    .form-fieldset {
      padding: 1rem;
      margin-bottom: 1.5rem;
    }

    .fieldset-legend {
      font-size: 1rem;
    }

    .step-number {
      width: 1.5rem;
      height: 1.5rem;
      font-size: 0.75rem;
    }
    .file-upload-label {
      padding: 1.5rem 0.75rem;
      font-size: 0.9rem;
      min-height: 100px;
    }

    .image-preview {
      max-width: 150px;
      max-height: 150px;
    }

    .form-group {
      margin-bottom: 1.25rem;

      label {
        font-size: 0.9rem;
        margin-bottom: 0.5rem;
      }
    }

    input[type="text"],
    textarea {
      padding: 0.625rem;
      font-size: 16px;
      border-radius: 8px;
    }

    textarea {
      min-height: 100px;
    }

    .submit-button {
      width: 100%;
      padding: 0.875rem 1.5rem;
      min-width: auto;
      font-size: 1rem;
      min-height: 48px; /* Better touch target */
    }

    .form-actions {
      margin-top: 1.5rem;
      text-align: center;
    }

    .input-hint {
      font-size: 0.75rem;
    }

    .close-button {
      width: 40px;
      height: 40px;
      min-height: 40px; /* Ensure touch target */
    }
  }

  /* Very small screens */
  @media (max-width: 480px) {
    .premium-request-container {
      padding: 0.75rem;
    }

    .page-title {
      font-size: 1.25rem;
      line-height: 1.3;
    }

    .page-subtitle {
      font-size: 0.85rem;
      line-height: 1.4;
    }

    .form-fieldset {
      padding: 0.75rem;
      margin-bottom: 1rem;
    }

    .fieldset-legend {
      font-size: 0.9rem;
    }

    .step-number {
      width: 1.4rem;
      height: 1.4rem;
      font-size: 0.7rem;
    }

    .file-upload-label {
      padding: 1rem 0.5rem;
      min-height: 80px;
      font-size: 0.85rem;
    }

    .image-preview {
      max-width: 120px;
      max-height: 120px;
    }

    .form-group {
      margin-bottom: 1rem;
    }

    input[type="text"],
    textarea {
      padding: 0.75rem;
      font-size: 16px;
    }

    .submit-button {
      padding: 1rem 1.5rem;
      font-size: 1rem;
      min-height: 50px;
    }

    .close-button {
      width: 36px;
      height: 36px;
      top: 0.25rem;
      left: 0.25rem;
    }
  }
</style>
