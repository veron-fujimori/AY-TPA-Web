<script lang="ts">
  import { createEventDispatcher, onMount } from "svelte";
  import { uploadFile } from "@/lib/utils/uploadFile";
  import { getTokens } from "@/lib/utils/auth";
  import { notificationStore } from "@/stores/notificationStore";

  export let isOpen = false;
  export let userAvatarUrl: string = "/default-avatar.png";

  interface PollOption {
    id: number;
    text: string;
  }
  interface Community {
    id: string;
    name: string;
  }
  interface Category {
    id: string;
    name: string;
  }
  interface MediaPreview {
    id: number;
    file: File;
    previewUrl: string;
    type: "image" | "video" | "gif" | "other";
    uploadStatus: "pending" | "uploading" | "success" | "error";
    uploadUrl?: string;
    errorMessage?: string;
  }

  let content = "";
  let selectedMedia: MediaPreview[] = [];
  let nextMediaId = 0;
  let isProcessingFiles = false;
  let isUploading = false;
  const uploadProgressMap = new Map<number, number>();
  let showPollCreator = false;
  let pollQuestion = "";
  let pollOptions: PollOption[] = [
    { id: 1, text: "" },
    { id: 2, text: "" },
  ];
  let nextPollOptionId = 3;
  let pollDurationDays: number = 1;
  let pollDurationHours: number = 0;
  let pollDurationMinutes: number = 0;
  let replySetting: "EVERYONE" | "ACCOUNTS_YOU_FOLLOW" | "VERIFIED_ACCOUNTS" =
    "EVERYONE";
  let showScheduler = false;
  let scheduleDate = "";
  let scheduleTime = "";
  let selectedCategories: Category[] = [];
  let availableCategories: Category[] = [];
  let showCategorySelector = false;
  let postTarget: "SELF" | string = "SELF";
  let userCommunities: Community[] = [];
  let isLoading = false;
  let errorMessage = "";

  const MAX_CONTENT_LENGTH = 280;
  const dispatch = createEventDispatcher();

  $: remainingChars = MAX_CONTENT_LENGTH - content.length;
  $: progressPercent = Math.max(
    0,
    Math.min(100, (content.length / MAX_CONTENT_LENGTH) * 100)
  );
  $: progressStrokeDasharray = `${progressPercent} 100`;
  $: counterColor =
    remainingChars < 0
      ? "var(--error-color)"
      : remainingChars <= 20
        ? "orange"
        : "var(--text-accent)";
  $: hasContentOrMediaOrPoll =
    content.trim() !== "" || selectedMedia.length > 0 || showPollCreator;
  $: hasUploadErrors = selectedMedia.some((m) => m.uploadStatus === "error");
  $: isSubmitDisabled =
    isLoading ||
    isProcessingFiles ||
    !hasContentOrMediaOrPoll ||
    hasUploadErrors ||
    content.length > MAX_CONTENT_LENGTH;

  function closeModal(): void {
    resetForm();
    dispatch("close");
  }

  function resetForm(): void {
    content = "";
    selectedMedia = [];
    nextMediaId = 0;
    isProcessingFiles = false;
    isUploading = false;
    uploadProgressMap.clear();
    showPollCreator = false;
    pollQuestion = "";
    pollOptions = [
      { id: 1, text: "" },
      { id: 2, text: "" },
    ];
    nextPollOptionId = 3;
    pollDurationDays = 1;
    pollDurationHours = 0;
    pollDurationMinutes = 0;
    replySetting = "EVERYONE";
    showScheduler = false;
    scheduleDate = "";
    scheduleTime = "";
    selectedCategories = [];
    showCategorySelector = false;
    postTarget = "SELF";
    isLoading = false;
    errorMessage = "";
  }

  function addPollOption(): void {
    if (pollOptions.length < 4) {
      pollOptions = [...pollOptions, { id: nextPollOptionId++, text: "" }];
    }
  }

  function removePollOption(idToRemove: number): void {
    if (pollOptions.length > 2) {
      pollOptions = pollOptions.filter((option) => option.id !== idToRemove);
    }
  }

  async function handleFileSelection(event: Event): Promise<void> {
    const input = event.target as HTMLInputElement;
    const files = input.files;
    if (!files || files.length === 0) {
      return;
    }

    const fileLimit = 10;
    const currentFileCount = selectedMedia.length;
    if (currentFileCount + files.length > fileLimit) {
      errorMessage = `Maksimal ${fileLimit} file media. Anda sudah memilih ${currentFileCount}.`;
      input.value = "";
      return;
    }

    isProcessingFiles = true;
    errorMessage = "";
    const newMediaItems: MediaPreview[] = [];

    for (let i = 0; i < files.length; i++) {
      const file = files[i];
      const mediaId = nextMediaId++;
      let fileType: MediaPreview["type"] = "other";
      if (file.type.startsWith("image/gif")) {
        fileType = "gif";
      } else if (file.type.startsWith("image/")) {
        fileType = "image";
      } else if (file.type.startsWith("video/")) {
        fileType = "video";
      }

      if (fileType === "other") {
        continue;
      }

      try {
        const previewUrl = await generatePreviewUrl(file);
        newMediaItems.push({
          id: mediaId,
          file: file,
          previewUrl: previewUrl,
          type: fileType,
          uploadStatus: "pending",
        });
      } catch {
        errorMessage = `Gagal membuat preview untuk ${file.name}.`;
      }
    }

    selectedMedia = [...selectedMedia, ...newMediaItems];
    isProcessingFiles = false;
    input.value = "";
  }

  function generatePreviewUrl(file: File): Promise<string> {
    return new Promise((resolve, reject) => {
      const reader = new FileReader();
      reader.onload = (e) => {
        if (typeof e.target?.result === "string") {
          resolve(e.target.result);
        } else {
          reject(new Error("FileReader result is not a string"));
        }
      };
      reader.onerror = (err) => reject(err);
      reader.readAsDataURL(file);
    });
  }

  function removeMediaItem(idToRemove: number): void {
    selectedMedia = selectedMedia.filter((item) => item.id !== idToRemove);
  }

  async function uploadSelectedFiles(): Promise<boolean> {
    const filesToUpload = selectedMedia.filter(
      (item) => item.uploadStatus === "pending"
    );
    if (filesToUpload.length === 0) {
      return true;
    }

    isUploading = true;
    errorMessage = "";
    uploadProgressMap.clear();

    const uploadPromises = filesToUpload.map(async (mediaItem) => {
      try {
        mediaItem.uploadStatus = "uploading";
        selectedMedia = selectedMedia;

        uploadProgressMap.set(mediaItem.id, 0);

        const finalUrl = await uploadFile(mediaItem.file, "threads");

        if (finalUrl) {
          mediaItem.uploadStatus = "success";
          mediaItem.uploadUrl = finalUrl;
          uploadProgressMap.set(mediaItem.id, 100);
        } else {
          throw new Error(`URL not returned for ${mediaItem.file.name}`);
        }
      } catch (error) {
        if (error instanceof Error) {
          mediaItem.uploadStatus = "error";
          mediaItem.errorMessage = error.message;
        } else {
          mediaItem.uploadStatus = "error";
          mediaItem.errorMessage = "Upload gagal";
        }
        uploadProgressMap.set(mediaItem.id, 0);
      } finally {
        selectedMedia = selectedMedia;
      }
    });

    await Promise.all(uploadPromises);
    isUploading = false;

    const uploadFailedCount = selectedMedia.filter(
      (item) => item.uploadStatus === "error"
    ).length;
    if (uploadFailedCount > 0) {
      errorMessage = `${uploadFailedCount} file gagal diupload. Coba hapus atau ulangi.`;
      return false;
    }

    return true;
  }

  function getTotalPollDurationMinutes(): number {
    const days = pollDurationDays ?? 0;
    const hours = pollDurationHours ?? 0;
    const minutes = pollDurationMinutes ?? 0;
    return days * 24 * 60 + hours * 60 + minutes;
  }

  async function submitThread(): Promise<void> {
    errorMessage = "";
    if (content.length > MAX_CONTENT_LENGTH) {
      errorMessage = `Konten terlalu panjang (${content.length}/${MAX_CONTENT_LENGTH}).`;
      return;
    }
    if (
      content.trim() === "" &&
      selectedMedia.length === 0 &&
      !showPollCreator
    ) {
      errorMessage = "Thread tidak boleh kosong.";
      return;
    }
    if (isProcessingFiles || isUploading) {
      errorMessage = "Tunggu proses file selesai.";
      return;
    }

    isLoading = true;
    if (selectedMedia.some((item) => item.uploadStatus === "pending")) {
      const uploadSuccess = await uploadSelectedFiles();
      if (!uploadSuccess) {
        isLoading = false;
        return;
      }
    } else if (selectedMedia.some((item) => item.uploadStatus === "error")) {
      errorMessage = "Ada file yang gagal diupload. Hapus atau coba lagi.";
      isLoading = false;
      return;
    }

    const successfulUploadUrls = selectedMedia
      .filter((item) => item.uploadStatus === "success" && item.uploadUrl)
      .map((item) => item.uploadUrl as string);

    const payload: {
      content: string;
      mediaUrls: string[];
      replySetting: typeof replySetting;
      categoryIds: string[];
      communityId: string | null;
      [key: string]: unknown;
    } = {
      content: content,
      mediaUrls: successfulUploadUrls,
      replySetting: replySetting,
      categoryIds: selectedCategories.map((cat) => cat.id),
      communityId: postTarget === "SELF" ? null : postTarget,
    };

    const validPollOptions = pollOptions
      .map((opt) => opt.text.trim())
      .filter((text) => text !== "");

    if (
      showPollCreator &&
      pollQuestion.trim() &&
      validPollOptions.length >= 2
    ) {
      const totalMinutes = getTotalPollDurationMinutes();
      if (totalMinutes > 0) {
        payload.poll = {
          question: pollQuestion.trim(),
          options: validPollOptions,
          durationMinutes: totalMinutes,
        };
      } else {
        errorMessage = "Durasi polling tidak valid.";
        isLoading = false;
        return;
      }
    } else if (showPollCreator) {
      errorMessage = "Polling tidak lengkap.";
      isLoading = false;
      return;
    }

    if (showScheduler && scheduleDate && scheduleTime) {
      try {
        const dateTimeString = `${scheduleDate}T${scheduleTime}:00`;
        const scheduledDateObj = new Date(dateTimeString);
        payload.scheduledAt = scheduledDateObj.toISOString();
        if (
          !isNaN(scheduledDateObj.getTime()) &&
          scheduledDateObj > new Date()
        ) {
          payload.scheduledAt = scheduledDateObj.toISOString();
        } else {
          errorMessage = "Tanggal/waktu jadwal tidak valid atau sudah lewat.";
          isLoading = false;
          return;
        }
      } catch {
        errorMessage = "Format tanggal/waktu jadwal tidak valid.";
        isLoading = false;
        return;
      }
    }
    const tokens = getTokens();
    const accessToken = tokens.accessToken;
    if (!accessToken) {
      errorMessage = "Sesi tidak valid. Silakan login ulang.";
      isLoading = false;
      return;
    }

    const postHeaders = {
      Authorization: `Bearer ${accessToken}`,
      "Content-Type": "application/json",
      Accept: "application/json",
    };
    try {
      const response = await fetch("http://localhost:8000/threads", {
        method: "POST",
        headers: postHeaders,
        body: JSON.stringify(payload),
      });
      const responseData = await response.json();

      if (!response.ok) {
        throw new Error(
          responseData.error || `Gagal membuat thread (HTTP ${response.status})`
        );
      }
      if (responseData.status === "success" && responseData.data?.threadId) {
        dispatch("threadCreated", responseData.data);
        notificationStore.success("Thread successfully created!");

        window.dispatchEvent(
          new CustomEvent("threadCreatedFromModal", {
            detail: responseData.data,
          })
        );

        closeModal();
      } else {
        throw new Error(responseData.error || "Respon server tidak sesuai.");
      }
    } catch (error) {
      errorMessage =
        error instanceof Error ? error.message : "Terjadi kesalahan.";
      notificationStore.error("Thread cant created!");
    } finally {
      isLoading = false;
    }
  }

  function handleKeydown(event: KeyboardEvent): void {
    if (event.key === "Escape") {
      closeModal();
    }
  }

  function toggleCategory(category: Category): void {
    const index = selectedCategories.findIndex((c) => c.id === category.id);
    if (index > -1) {
      selectedCategories.splice(index, 1);
      selectedCategories = selectedCategories;
    } else {
      if (selectedCategories.length < 3) {
        selectedCategories = [...selectedCategories, category];
      } else {
        errorMessage = "Maksimal 3 kategori.";
        setTimeout(() => {
          if (errorMessage === "Maksimal 3 kategori.") errorMessage = "";
        }, 3000);
      }
    }
  }
  onMount(async () => {
    const tokens = getTokens();
    const accessToken = tokens.accessToken;

    if (!accessToken) {
      errorMessage = "Sesi tidak valid untuk mengambil data.";

      return;
    }

    const authHeaders = {
      Authorization: `Bearer ${accessToken}`,
      Accept: "application/json",
    };
    try {
      isLoading = true;
      errorMessage = "";

      const catResponse = await fetch("http://localhost:8000/categories", {
        method: "GET",
        headers: authHeaders,
      });
      const commResponse = await fetch(
        "http://localhost:8000/communities/joined",
        {
          method: "GET",
          headers: authHeaders,
        }
      );

      if (!catResponse.ok) {
        let catErrorMsg = `Gagal mengambil kategori (Status: ${catResponse.status})`;
        const errData = await catResponse.json().catch(() => undefined);
        if (errData && errData.error) catErrorMsg = errData.error;
        throw new Error(catErrorMsg);
      }
      const catData = await catResponse.json();

      if (Array.isArray(catData)) {
        availableCategories = catData;
      } else if (catData.status === "success" && Array.isArray(catData.data)) {
        availableCategories = catData.data;
      }

      if (!commResponse.ok) {
        let commErrorMsg = `Gagal mengambil komunitas (Status: ${commResponse.status})`;
        const errData = await commResponse.json().catch(() => undefined);
        if (errData && errData.error) commErrorMsg = errData.error;
        throw new Error(commErrorMsg);
      }
      const commData = await commResponse.json();

      if (Array.isArray(commData)) {
        userCommunities = commData;
      } else if (
        commData.status === "success" &&
        commData.data &&
        Array.isArray(commData.data.communities)
      ) {
        userCommunities = commData.data.communities;
      } else if (
        commData.status === "success" &&
        Array.isArray(commData.data)
      ) {
        userCommunities = commData.data;
      }
    } catch (error) {
      errorMessage =
        error instanceof Error
          ? `Gagal memuat data: ${error.message}`
          : "Gagal memuat data";
    } finally {
      isLoading = false;
    }
  });
</script>

<svelte:window on:keydown={handleKeydown} />

{#if isOpen}
  <div
    class="modal-backdrop"
    role="presentation"
    aria-label="Close modal"
    on:click|self={closeModal}
    on:keydown={(e) => e.key === "Enter" && closeModal()}
  >
    <div
      class="modal-content"
      role="dialog"
      aria-modal="true"
      aria-labelledby="modal-title"
    >
      <div class="modal-header">
        <button
          type="button"
          class="close-button"
          on:click={closeModal}
          aria-label="Tutup">×</button
        >
        <span id="modal-title" class="modal-title-text">Buat Thread Baru</span>
      </div>

      <div class="modal-body">
        <div class="user-avatar-container">
          <img src={userAvatarUrl} alt="Avatar" class="user-avatar" />
        </div>
        <div class="content-input-area">
          <select
            class="post-target-select"
            bind:value={postTarget}
            disabled={isLoading || isUploading}
          >
            <option value="SELF">Post sebagai Diri Sendiri</option>
            {#each userCommunities as community (community.id)}
              <option value={community.id}>{community.name}</option>
            {/each}
          </select>

          <textarea
            bind:value={content}
            placeholder={postTarget === "SELF"
              ? "Apa yang lagi rame?"
              : `Post di ${userCommunities.find((c) => c.id === postTarget)?.name ?? "Komunitas"}...`}
            maxlength={MAX_CONTENT_LENGTH + 50}
            rows="4"
            class:error={remainingChars < 0}
            disabled={isLoading || isUploading}
            aria-label="Konten thread"
          ></textarea>

          {#if selectedMedia.length > 0}
            <div class="media-previews-container">
              {#each selectedMedia as item (item.id)}
                <div class="media-preview-wrapper">
                  {#if item.type === "image" || item.type === "gif"}
                    <img
                      src={item.previewUrl}
                      alt={`Preview ${item.file.name}`}
                      class="media-preview-item"
                    />
                  {:else if item.type === "video"}
                    <video
                      src={item.previewUrl}
                      muted
                      playsinline
                      class="media-preview-item"
                    ></video>
                  {/if}
                  <div class="media-preview-overlay">
                    {#if item.uploadStatus === "uploading" || isUploading}
                      <progress
                        value={uploadProgressMap.get(item.id) || 0}
                        max="100"
                        class="upload-progress-bar"
                      ></progress>
                    {:else if item.uploadStatus === "error"}
                      <span
                        class="upload-error-icon"
                        title={item.errorMessage ?? "Error"}>⚠️</span
                      >
                    {:else if item.uploadStatus === "success"}
                      <span class="upload-success-icon">✔️</span>
                    {/if}
                    <button
                      type="button"
                      class="remove-media-btn"
                      on:click={() => removeMediaItem(item.id)}
                      title="Hapus media"
                      disabled={isLoading || isUploading}
                      aria-label={`Hapus media ${item.file.name}`}>×</button
                    >
                  </div>
                </div>
              {/each}
            </div>
          {/if}

          <div class="reply-setting-selector">
            <label for="reply-setting-select" class="visually-hidden"
              >Siapa yang bisa membalas</label
            >
            <select
              id="reply-setting-select"
              bind:value={replySetting}
              disabled={isLoading || isUploading}
            >
              <option value="EVERYONE">🌐 Semua orang bisa balas</option>
              <option value="ACCOUNTS_YOU_FOLLOW"
                >👥 Hanya akun yang kamu ikuti</option
              >
              <option value="VERIFIED_ACCOUNTS"
                >✔️ Hanya akun terverifikasi</option
              >
            </select>
          </div>
        </div>
      </div>

      <div class="optional-sections-scroller">
        {#if showPollCreator}
          <div class="poll-creator section-divider">
            <h4>Buat Polling</h4>
            <input
              type="text"
              placeholder="Pertanyaan polling"
              bind:value={pollQuestion}
              disabled={isLoading}
              class="form-input"
              aria-label="Pertanyaan polling"
            />
            {#each pollOptions as option (option.id)}
              <div class="poll-option">
                <input
                  type="text"
                  placeholder={`Pilihan ${option.id}`}
                  bind:value={option.text}
                  disabled={isLoading}
                  class="form-input"
                  aria-label={`Pilihan polling ${option.id}`}
                />
                {#if pollOptions.length > 2}
                  <button
                    type="button"
                    class="remove-option-btn"
                    on:click={() => removePollOption(option.id)}
                    disabled={isLoading}
                    aria-label={`Hapus pilihan ${option.id}`}>×</button
                  >
                {/if}
              </div>
            {/each}
            {#if pollOptions.length < 4}
              <button
                type="button"
                class="add-option-btn text-btn"
                on:click={addPollOption}
                disabled={isLoading}>+ Tambah Pilihan</button
              >
            {/if}
            <fieldset class="poll-duration">
              <legend>Durasi Polling</legend>
              <label
                >Hari: <input
                  type="number"
                  min="0"
                  max="7"
                  bind:value={pollDurationDays}
                  disabled={isLoading}
                  aria-label="Durasi polling hari"
                /></label
              >
              <label
                >Jam: <input
                  type="number"
                  min="0"
                  max="23"
                  bind:value={pollDurationHours}
                  disabled={isLoading}
                  aria-label="Durasi polling jam"
                /></label
              >
              <label
                >Menit: <input
                  type="number"
                  min="0"
                  max="59"
                  bind:value={pollDurationMinutes}
                  disabled={isLoading}
                  aria-label="Durasi polling menit"
                /></label
              >
            </fieldset>
          </div>
        {/if}

        {#if showScheduler}
          <div class="scheduler section-divider">
            <h4>Jadwalkan Post</h4>
            <div class="schedule-inputs">
              <input
                type="date"
                bind:value={scheduleDate}
                disabled={isLoading}
                class="form-input"
                aria-label="Tanggal jadwal"
              />
              <input
                type="time"
                bind:value={scheduleTime}
                disabled={isLoading}
                class="form-input"
                aria-label="Waktu jadwal"
              />
            </div>
            {#if scheduleDate && scheduleTime}
              <p class="schedule-preview">
                Akan diposting sekitar: {new Date(
                  `${scheduleDate}T${scheduleTime}`
                ).toLocaleString()}
              </p>
            {/if}
          </div>
        {/if}

        {#if showCategorySelector}
          <div class="category-selector section-divider">
            <h4>Pilih Kategori (Max 3)</h4>
            <div class="category-tags">
              {#each availableCategories as category (category.id)}
                <button
                  type="button"
                  class="category-tag"
                  class:selected={selectedCategories.some(
                    (c) => c.id === category.id
                  )}
                  on:click={() => toggleCategory(category)}
                  disabled={isLoading}
                >
                  {category.name}
                </button>
              {/each}
              {#if availableCategories.length === 0}
                <p class="no-categories-msg">Kategori tidak tersedia.</p>
              {/if}
            </div>
          </div>
        {/if}
      </div>

      {#if errorMessage}
        <div class="error-message-box">{errorMessage}</div>
      {/if}

      <div class="modal-footer">
        <div class="action-icons">
          <label
            class="icon-button"
            title="Tambah Media (Max 4)"
            class:disabled={selectedMedia.length >= 4 ||
              isLoading ||
              isUploading}
          >
            🖼️
            <input
              type="file"
              id="media-upload-input"
              accept="image/*,video/*"
              multiple
              on:change={handleFileSelection}
              class="media-upload-input"
              hidden
            />
          </label>
          <button
            type="button"
            class="icon-button"
            title="Buat Polling"
            class:active={showPollCreator}
            on:click={() => (showPollCreator = !showPollCreator)}
            disabled={isLoading || isUploading}>📊</button
          >
          <button
            type="button"
            class="icon-button"
            title={showScheduler ? "Hapus Jadwal" : "Jadwalkan"}
            class:active={showScheduler}
            on:click={() => (showScheduler = !showScheduler)}
            disabled={isLoading || isUploading}>🗓️</button
          >
          <button
            type="button"
            class="icon-button"
            title="Tambah Kategori"
            class:active={showCategorySelector}
            on:click={() => (showCategorySelector = !showCategorySelector)}
            disabled={isLoading || isUploading}>🏷️</button
          >
        </div>
        <div class="footer-right">
          {#if content.length > 0 || showPollCreator}
            <div
              class="word-counter"
              title={`${remainingChars} karakter tersisa`}
            >
              <svg
                class="progress-ring"
                width="32"
                height="32"
                viewBox="0 0 36 36"
                fill="none"
                xmlns="http://www.w3.org/2000/svg"
              >
                <circle
                  class="progress-ring-bg"
                  cx="18"
                  cy="18"
                  r="16"
                  stroke="#e5e7eb"
                  stroke-width="4"
                  fill="none"
                />
                <circle
                  class="progress-ring-bar"
                  cx="18"
                  cy="18"
                  r="16"
                  stroke={counterColor}
                  stroke-width="4"
                  fill="none"
                  stroke-dasharray={progressStrokeDasharray}
                  stroke-linecap="round"
                />
              </svg>
            </div>
          {/if}
          <button
            type="button"
            class="post-button primary-btn"
            on:click={submitThread}
            disabled={isSubmitDisabled}
          >
            {#if isLoading}
              Memproses...
            {:else if showScheduler && scheduleDate && scheduleTime}
              Jadwalkan
            {:else}
              Post
            {/if}
          </button>
        </div>
      </div>
    </div>
  </div>
{/if}

<style lang="scss">
  .visually-hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    padding: 0;
    margin: -1px;
    overflow: hidden;
    clip: rect(0, 0, 0, 0);
    white-space: nowrap;
    border: 0;
  }
  .modal-backdrop {
    position: fixed;
    inset: 0;
    background-color: rgba(0, 0, 0, 0.5);
    backdrop-filter: blur(4px);
    display: flex;
    justify-content: center;
    align-items: flex-start;
    padding-top: 5vh;
    z-index: 1050;
    overflow-y: auto;
    transition: background-color 0.3s var(--animation-curve);
  }
  .modal-content {
    background-color: var(--bg-primary);
    color: var(--text-primary);
    border-radius: var(--border-radius-large);
    width: 90%;
    max-width: 600px;
    box-shadow: var(--shadow-elevation-high);
    display: flex;
    flex-direction: column;
    max-height: 90vh;
    overflow: hidden;
    animation: modalSlideIn 0.3s var(--animation-curve);
    border: 1px solid var(--border-primary);
  }

  @keyframes modalSlideIn {
    from {
      opacity: 0;
      transform: translateY(-30px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }
  .modal-header {
    display: flex;
    align-items: center;
    padding: 0 1rem;
    height: 53px;
    border-bottom: 1px solid var(--border-primary);
    flex-shrink: 0;
    position: relative;
  }
  .modal-title-text {
    position: absolute;
    left: 50%;
    transform: translateX(-50%);
    font-weight: bold;
    max-width: calc(100% - 110px);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .close-button {
    position: relative;
    margin-right: auto;
    height: 36px;
    width: 36px;
    display: flex;
    align-items: center;
    justify-content: center;
    background: none;
    border: none;
    font-size: 1.4rem;
    line-height: 1;
    color: var(--text-primary);
    cursor: pointer;
    padding: 0;
    border-radius: 50%;
    flex-shrink: 0;
    &:hover {
      background-color: var(--button-secondary-hover-bg);
    }
  }
  .modal-body {
    padding: 0.5rem 1rem 0 1rem;
    display: flex;
    gap: 0.8rem;
    overflow: hidden;
    flex-grow: 1;
  }
  .user-avatar-container {
    flex-shrink: 0;
    padding-top: 0.5rem;
  }
  .user-avatar {
    border-radius: 50%;
    width: 40px;
    height: 40px;
    object-fit: cover;
    background-color: var(--border-primary);
  }
  .content-input-area {
    flex-grow: 1;
    display: flex;
    flex-direction: column;
    min-height: 0;
  }
  .post-target-select {
    align-self: flex-start;
    font-size: 0.9rem;
    font-weight: 600;
    color: var(--text-accent);
    border: 1px solid var(--border-primary);
    background-color: transparent;
    padding: 0.2rem 0.5rem;
    border-radius: 99px;
    margin-bottom: 0.8rem;
    &:focus {
      outline: none;
      border-color: var(--text-accent);
    }
  }
  textarea {
    width: 100%;
    border: none;
    background-color: transparent;
    color: var(--text-primary);
    font-size: 1.2rem;
    line-height: 1.4;
    resize: none;
    min-height: 80px;
    max-height: 30vh;
    padding: 0.5rem 0;
    overflow-y: auto;
    &:focus {
      outline: none;
    }
    &::placeholder {
      color: var(--text-secondary);
    }
    &.error {
      outline: 1px solid var(--error-color);
    }
  }
  .media-previews-container {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(100px, 1fr));
    gap: 0.5rem;
    margin-top: 0.8rem;
    max-height: 200px;
    overflow-y: auto;
    padding-bottom: 0.5rem;
  }
  .media-preview-wrapper {
    position: relative;
    width: 100%;
    padding-top: 100%;
    border-radius: var(--border-radius-medium);
    overflow: hidden;
    border: 1px solid var(--border-primary);
  }
  .media-preview-item {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  .media-preview-overlay {
    position: absolute;
    top: 0;
    right: 0;
    display: flex;
    align-items: center;
    gap: 0.3rem;
    padding: 0.3rem;
    background-color: rgba(0, 0, 0, 0.6);
    border-bottom-left-radius: var(--border-radius-medium);
  }
  .upload-progress-bar {
    height: 4px;
    width: 30px;
    appearance: none;
    border: none;
    background-color: rgba(255, 255, 255, 0.3);
    border-radius: 2px;
    overflow: hidden;
    &::-webkit-progress-bar {
      background-color: rgba(255, 255, 255, 0.3);
    }
    &::-webkit-progress-value {
      background-color: var(--text-accent);
    }
    &::-moz-progress-bar {
      background-color: var(--text-accent);
    }
  }
  .upload-error-icon,
  .upload-success-icon {
    font-size: 0.9rem;
    color: white;
  }
  .upload-error-icon {
    color: var(--error-color);
  }
  .upload-success-icon {
    color: var(--success-color);
  }
  .remove-media-btn {
    background: rgba(255, 255, 255, 0.7);
    border: none;
    color: black;
    font-size: 0.8rem;
    font-weight: bold;
    cursor: pointer;
    padding: 0;
    width: 18px;
    height: 18px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    line-height: 1;
    &:hover {
      background: white;
    }
  }
  .reply-setting-selector {
    margin-top: 0.8rem;
    align-self: flex-start;
    border-top: 1px solid var(--border-primary);
    padding-top: 0.8rem;
    width: 100%;
    select {
      font-size: 0.85rem;
      font-weight: 600;
      border: none;
      background-color: transparent;
      color: var(--text-accent);
      cursor: pointer;
      padding: 0.2rem 0;
      &:focus {
        outline: none;
      }
    }
  }
  .optional-sections-scroller {
    max-height: 25vh;
    overflow-y: auto;
    flex-shrink: 0;
    border-top: 1px solid var(--border-primary);
    margin-top: 0.5rem;
  }
  .section-divider {
    padding: 1rem 1rem 0.5rem 1rem;
  }
  .section-divider h4 {
    font-size: 0.9rem;
    font-weight: bold;
    margin-bottom: 0.8rem;
    color: var(--text-primary);
  }
  .form-input {
    margin-bottom: 0.8rem;
  }
  .poll-creator .poll-option {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    margin-bottom: 0.5rem;
  }
  .poll-creator .poll-option input {
    flex-grow: 1;
  }
  .poll-creator .remove-option-btn {
    background: none;
    border: none;
    color: var(--error-color);
    font-size: 1.3rem;
    cursor: pointer;
    padding: 0.2rem;
    flex-shrink: 0;
    &:hover {
      opacity: 0.7;
    }
  }
  .poll-creator .add-option-btn {
    font-size: 0.85rem;
    font-weight: 600;
    align-self: flex-start;
  }
  .poll-creator .poll-duration {
    margin-top: 0.8rem;
    legend {
      font-size: 0.8rem;
      font-weight: 600;
      margin-bottom: 0.3rem;
      color: var(--text-secondary);
    }
    display: flex;
    gap: 0.5rem;
    align-items: center;
    flex-wrap: wrap;
  }
  .poll-creator .poll-duration label {
    font-size: 0.85rem;
    color: var(--text-secondary);
    display: flex;
    align-items: center;
    gap: 0.2rem;
  }
  .poll-creator .poll-duration input[type="number"] {
    width: 60px;
    padding: 0.3rem;
    font-size: 0.9rem;
  }
  .scheduler .schedule-inputs {
    display: flex;
    gap: 1rem;
    flex-wrap: wrap;
  }
  .scheduler .schedule-inputs input[type="date"],
  .scheduler .schedule-inputs input[type="time"] {
    padding: 0.5rem;
    font-size: 0.9rem;
    flex-grow: 1;
  }
  .scheduler .schedule-preview {
    font-size: 0.8rem;
    color: var(--text-secondary);
    margin-top: 0.5rem;
    text-align: center;
  }
  .category-selector .category-tags {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
  }
  .category-selector .category-tag {
    font-size: 0.8rem;
    font-weight: 600;
    padding: 0.3rem 0.8rem;
    border-radius: 99px;
    border: 1px solid var(--border-secondary);
    background-color: transparent;
    color: var(--text-secondary);
    cursor: pointer;
    transition: all 0.2s ease;
    &:hover {
      background-color: var(--button-secondary-hover-bg);
      color: var(--text-primary);
    }
    &.selected {
      background-color: var(--text-accent);
      color: white;
      border-color: var(--text-accent);
    }
  }
  .category-selector .no-categories-msg {
    font-size: 0.85rem;
    color: var(--text-secondary);
    font-style: italic;
  }
  .error-message-box {
    padding: 0.8rem 1rem;
    margin: 0.5rem 1rem 0.5rem 1rem;
    background-color: rgba(220, 53, 69, 0.1);
    color: var(--error-color);
    border: 1px solid rgba(220, 53, 69, 0.3);
    border-radius: var(--border-radius-medium);
    font-size: 0.9rem;
    text-align: center;
  }
  .modal-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0.5rem 1rem;
    border-top: 1px solid var(--border-primary);
    flex-shrink: 0;
  }
  .action-icons {
    display: flex;
    flex-wrap: wrap;
    gap: 0.1rem;
  }
  .action-icons .icon-button {
    background: none;
    border: none;
    color: var(--text-accent);
    font-size: 1.2rem;
    cursor: pointer;
    padding: 0.5rem;
    border-radius: 50%;
    transition: background-color 0.2s ease;
    &:hover:not(.disabled) {
      background-color: rgba(29, 161, 242, 0.1);
    }
    &.disabled {
      opacity: 0.5;
      cursor: not-allowed;
    }
    &.active {
      background-color: rgba(29, 161, 242, 0.15);
    }
  }
  .footer-right {
    display: flex;
    align-items: center;
    gap: 0.8rem;
  }
  .word-counter {
    width: 28px;
    height: 28px;
    position: relative;
  }
  .word-counter svg {
    display: block;
    width: 100%;
    height: 100%;
  }
  .post-button {
    min-width: 70px;
    padding: 0.5rem 1rem;
    font-size: 0.9rem;
    font-weight: 700;
  }
</style>
