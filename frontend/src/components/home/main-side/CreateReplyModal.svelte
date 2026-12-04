<script lang="ts">
  import { createEventDispatcher, onMount, onDestroy } from "svelte";
  import { formatDistanceToNowStrict } from "date-fns";
  import idLocale from "date-fns/locale/id";
  import { fade } from "svelte/transition";
  import { isReplyModalOpen, replyModalTargetThread } from "@/stores/uiStore";

  import { authStore } from "@/stores/authStore";
  import { notificationStore } from "@/stores/notificationStore";

  import { uploadFile } from "@/lib/utils/uploadFile";
  import { getTokens } from "@/lib/utils/auth";

  interface MediaPreview {
    id: number;
    file: File;
    previewUrl: string;
    type: "image" | "video" | "gif" | "other";
    uploadStatus: "pending" | "uploading" | "success" | "error";
    uploadUrl?: string;
    errorMessage?: string;
  }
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
  interface TargetThread {
    id: string;
    author: { name: string; username: string; profilePicture?: string };
    content?: string;
    mediaUrls?: string[];
    publishedAt?: string;
    createdAt: string;
  }

  export let mode: "create" | "reply" = "create";
  export let isOpen = false;
  export let targetThreadForReply: TargetThread | null = null;

  const dispatch = createEventDispatcher();

  let content: string = "";
  let selectedMediaInternal: MediaPreview[] = [];
  let nextMediaId: number = 0;
  let isProcessingFiles: boolean = false;
  let isUploadingInternal: boolean = false;
  const uploadProgressMap = new Map<number, number>();
  let isLoadingInternal: boolean = false;
  let errorMessageInternal: string = "";

  const MEDIA_LIMIT = 4;
  const MAX_CONTENT_LENGTH = 280;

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
  let replySetting: "EVERYONE" | "FOLLOWERS_ONLY" = "EVERYONE";
  let showScheduler = false;
  let scheduleDate = "";
  let scheduleTime = "";
  let selectedCategories: Category[] = [];
  let availableCategories: Category[] = [];
  let showCategorySelector = false;
  let postTarget: string = "SELF";
  let userCommunities: Community[] = [];

  $: isOpen = $isReplyModalOpen;
  $: targetThread = $replyModalTargetThread;

  $: currentUserAvatar =
    $authStore.user?.profilePicture || "/default-avatar.png";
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
  $: hasContentOrMedia =
    content.trim() !== "" || selectedMediaInternal.length > 0;
  $: hasContentOrMediaOrPollForCreate =
    mode === "create" &&
    (content.trim() !== "" ||
      selectedMediaInternal.length > 0 ||
      (showPollCreator && pollQuestion.trim() !== ""));
  $: hasUploadErrors = selectedMediaInternal.some(
    (m) => m.uploadStatus === "error"
  );
  $: isAnyMediaUploading = selectedMediaInternal.some(
    (m) => m.uploadStatus === "uploading"
  );
  $: isSubmitDisabled =
    isLoadingInternal ||
    isProcessingFiles ||
    isAnyMediaUploading ||
    (mode === "create"
      ? !hasContentOrMediaOrPollForCreate
      : !hasContentOrMedia) ||
    hasUploadErrors ||
    content.length > MAX_CONTENT_LENGTH;

  function closeModalInternal(): void {
    dispatch("close");
  }

  function resetFormInternal(): void {
    content = "";
    selectedMediaInternal.forEach((item) => {
      if (item.previewUrl.startsWith("blob:"))
        URL.revokeObjectURL(item.previewUrl);
    });
    selectedMediaInternal = [];
    nextMediaId = 0;
    isProcessingFiles = false;
    isUploadingInternal = false;
    uploadProgressMap.clear();
    isLoadingInternal = false;
    errorMessageInternal = "";

    if (mode === "create") {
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
    }
  }

  async function handleFileSelectionInternal(event: Event): Promise<void> {
    const input = event.target as HTMLInputElement;
    const files = input.files;
    if (!files || files.length === 0) return;

    if (selectedMediaInternal.length + files.length > MEDIA_LIMIT) {
      errorMessageInternal = `Maksimal ${MEDIA_LIMIT} file media.`;
      if (input) input.value = "";
      return;
    }

    isProcessingFiles = true;
    errorMessageInternal = "";
    const newMediaItems: MediaPreview[] = [];

    for (
      let i = 0;
      i < files.length &&
      selectedMediaInternal.length + newMediaItems.length < MEDIA_LIMIT;
      i++
    ) {
      const file = files[i];
      const mediaId = nextMediaId++;
      let fileType: MediaPreview["type"] = "other";

      if (file.type.startsWith("image/gif")) fileType = "gif";
      else if (file.type.startsWith("image/")) fileType = "image";
      else if (file.type.startsWith("video/")) fileType = "video";

      if (
        fileType === "other" &&
        mode === "create" &&
        !["image/gif", "image/", "video/"].some((p) => file.type.startsWith(p))
      ) {
        continue;
      }

      try {
        const previewUrl = await generatePreviewUrlInternal(file);
        newMediaItems.push({
          id: mediaId,
          file: file,
          previewUrl: previewUrl,
          type: fileType,
          uploadStatus: "pending",
        });
      } catch (err) {
        errorMessageInternal = `Gagal membuat preview untuk ${file.name}.`;
      }
    }

    selectedMediaInternal = [...selectedMediaInternal, ...newMediaItems];
    isProcessingFiles = false;
    if (input) input.value = "";
  }

  function generatePreviewUrlInternal(file: File): Promise<string> {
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

  function removeMediaItemInternal(idToRemove: number): void {
    const item = selectedMediaInternal.find((i) => i.id === idToRemove);
    if (item?.previewUrl.startsWith("blob:"))
      URL.revokeObjectURL(item.previewUrl);
    selectedMediaInternal = selectedMediaInternal.filter(
      (item) => item.id !== idToRemove
    );
  }

  async function uploadSelectedFilesInternal(): Promise<string[]> {
    const filesToUpload = selectedMediaInternal.filter(
      (item) => item.uploadStatus === "pending" || item.uploadStatus === "error"
    );
    const alreadyUploadedUrls = selectedMediaInternal
      .filter((i) => i.uploadStatus === "success" && i.uploadUrl)
      .map((i) => i.uploadUrl!);

    if (filesToUpload.length === 0) {
      return alreadyUploadedUrls;
    }

    isUploadingInternal = true;

    const successfulUrlsFromThisBatch: string[] = [];

    const uploadPromises = filesToUpload.map(async (mediaItem) => {
      try {
        selectedMediaInternal = selectedMediaInternal.map((item) =>
          item.id === mediaItem.id
            ? { ...item, uploadStatus: "uploading", errorMessage: undefined }
            : item
        );
        uploadProgressMap.set(mediaItem.id, 0);

        const uploadContext = mode === "create" ? "threads" : "replies";
        const finalUrl = await uploadFile(mediaItem.file, uploadContext);

        if (finalUrl) {
          selectedMediaInternal = selectedMediaInternal.map((item) =>
            item.id === mediaItem.id
              ? { ...item, uploadStatus: "success", uploadUrl: finalUrl }
              : item
          );
          uploadProgressMap.set(mediaItem.id, 100);
          successfulUrlsFromThisBatch.push(finalUrl);
        } else {
          throw new Error(
            `URL tidak dikembalikan untuk ${mediaItem.file.name}`
          );
        }
      } catch (error: any) {
        selectedMediaInternal = selectedMediaInternal.map((item) =>
          item.id === mediaItem.id
            ? {
                ...item,
                uploadStatus: "error",
                errorMessage: error.message || "Upload gagal",
              }
            : item
        );
        uploadProgressMap.set(mediaItem.id, 0);
      }
    });

    await Promise.all(uploadPromises);
    isUploadingInternal = false;

    const finalSuccessfulUrls = [
      ...alreadyUploadedUrls,
      ...successfulUrlsFromThisBatch,
    ];

    if (selectedMediaInternal.some((item) => item.uploadStatus === "error")) {
      errorMessageInternal =
        "Beberapa file gagal diunggah. Coba hapus atau unggah ulang.";
    }
    return finalSuccessfulUrls;
  }

  function addPollOption(): void {
    if (mode === "create" && pollOptions.length < 4)
      pollOptions = [...pollOptions, { id: nextPollOptionId++, text: "" }];
  }
  function removePollOption(idToRemove: number): void {
    if (mode === "create" && pollOptions.length > 2)
      pollOptions = pollOptions.filter((option) => option.id !== idToRemove);
  }
  function getTotalPollDurationMinutes(): number {
    if (mode !== "create") return 0;
    const days = pollDurationDays ?? 0;
    const hours = pollDurationHours ?? 0;
    const minutes = pollDurationMinutes ?? 0;
    return days * 24 * 60 + hours * 60 + minutes;
  }
  function toggleCategory(category: Category): void {
    if (mode !== "create") return;
    const index = selectedCategories.findIndex((c) => c.id === category.id);
    if (index > -1) {
      selectedCategories.splice(index, 1);
    } else {
      if (selectedCategories.length < 3) {
        selectedCategories = [...selectedCategories, category];
      } else {
        errorMessageInternal = "Maksimal 3 kategori.";
        setTimeout(() => {
          if (errorMessageInternal === "Maksimal 3 kategori.")
            errorMessageInternal = "";
        }, 3000);
      }
    }
    selectedCategories = selectedCategories;
  }

  async function submitPostInternal(): Promise<void> {
    if (isSubmitDisabled) {
      if (content.length > MAX_CONTENT_LENGTH)
        errorMessageInternal = "Konten terlalu panjang.";
      else if (
        mode === "create"
          ? !hasContentOrMediaOrPollForCreate
          : !hasContentOrMedia
      )
        errorMessageInternal = "Post tidak boleh kosong.";
      else if (hasUploadErrors)
        errorMessageInternal =
          "Ada file yang gagal diunggah. Harap perbaiki atau hapus.";
      return;
    }
    isLoadingInternal = true;
    errorMessageInternal = "";

    const uploadedMediaUrls = await uploadSelectedFilesInternal();
    if (selectedMediaInternal.some((item) => item.uploadStatus === "error")) {
      errorMessageInternal =
        "Ada file yang gagal diunggah. Harap perbaiki atau hapus.";
      isLoadingInternal = false;
      return;
    }

    const tokens = getTokens();
    if (!tokens.accessToken) {
      errorMessageInternal = "Sesi tidak valid. Silakan login ulang.";
      isLoadingInternal = false;
      notificationStore.error(errorMessageInternal);
      return;
    }
    const postHeaders = {
      Authorization: `Bearer ${tokens.accessToken}`,
      "Content-Type": "application/json",
      Accept: "application/json",
    };

    let endpoint = "";
    let payload: any = {};

    if (mode === "create") {
      endpoint = "http://localhost:8000/threads";
      payload = {
        content: content.trim(),
        mediaUrls: uploadedMediaUrls,
        replySetting: replySetting,
        categoryIds: selectedCategories.map((cat) => cat.id),
        communityId: postTarget === "SELF" ? null : postTarget,
        parentThreadId: targetThread?.id || null,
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
        if (totalMinutes > 0)
          payload.poll = {
            question: pollQuestion.trim(),
            options: validPollOptions,
            durationMinutes: totalMinutes,
          };
        else {
          errorMessageInternal = "Durasi polling tidak valid.";
          isLoadingInternal = false;
          return;
        }
      } else if (showPollCreator) {
        errorMessageInternal = "Polling tidak lengkap.";
        isLoadingInternal = false;
        return;
      }

      if (showScheduler && scheduleDate && scheduleTime) {
        try {
          const scheduledDateObj = new Date(
            `${scheduleDate}T${scheduleTime}:00`
          );
          if (
            isNaN(scheduledDateObj.getTime()) ||
            scheduledDateObj <= new Date()
          ) {
            errorMessageInternal =
              "Tanggal/waktu jadwal tidak valid atau sudah lewat.";
            isLoadingInternal = false;
            return;
          }
          payload.scheduledAt = scheduledDateObj.toISOString();
        } catch (e) {
          errorMessageInternal = "Format tanggal/waktu jadwal tidak valid.";
          isLoadingInternal = false;
          return;
        }
      }
    } else if (mode === "reply" && targetThreadForReply) {
      endpoint = `http://localhost:8000/threads/${targetThreadForReply.id}/replies`;
      payload = {
        content: content.trim(),
        mediaUrls: uploadedMediaUrls,
        parentThreadId: targetThreadForReply.id,
      };
    } else {
      errorMessageInternal = "Mode tidak valid atau target tidak ada.";
      isLoadingInternal = false;
      notificationStore.error(errorMessageInternal);
      return;
    }

    try {
      let responseData: any;
      if (mode === "create") {
        const response = await fetch(endpoint, {
          method: "POST",
          headers: postHeaders,
          body: JSON.stringify(payload),
        });
        responseData = await response.json();
        if (!response.ok)
          throw new Error(
            responseData.error ||
              responseData.message ||
              `Gagal membuat thread (HTTP ${response.status})`
          );
      } else if (mode === "reply" && targetThreadForReply) {
        const response = await fetch(endpoint, {
          method: "POST",
          headers: postHeaders,
          body: JSON.stringify(payload),
        });
        responseData = await response.json();
        if (!response.ok)
          throw new Error(
            responseData.error ||
              responseData.message ||
              `Gagal membuat balasan (HTTP ${response.status})`
          );
      }

      if (
        responseData &&
        (responseData.status === "success" || !responseData.status)
      ) {
        if (mode === "create") {
          dispatch("threadCreated", responseData.data || responseData);
          notificationStore.success("Thread berhasil dibuat!");
        } else if (mode === "reply") {
          dispatch("replyCreated", {
            parentThreadId: targetThreadForReply!.id,
            replyData: responseData.data || responseData,
            replyCount: undefined,
          });
          notificationStore.success("Balasan berhasil dikirim!");
        }
        closeModalInternal();
      } else {
        throw new Error(
          responseData.error ||
            responseData.message ||
            "Respon server tidak sesuai."
        );
      }
    } catch (error: any) {
      errorMessageInternal =
        error.message || "Terjadi kesalahan saat mengirim.";
      notificationStore.error(errorMessageInternal);
    } finally {
      isLoadingInternal = false;
    }
  }

  function handleKeydownInternal(event: KeyboardEvent): void {
    if (event.key === "Escape") {
      closeModalInternal();
    }
  }

  onMount(async () => {
    if (mode === "create") {
      const tokens = getTokens();
      if (!tokens.accessToken) {
        errorMessageInternal = "Sesi tidak valid untuk mengambil data awal.";
        notificationStore.error(errorMessageInternal);
        return;
      }
      isLoadingInternal = true;
      const authHeaders = {
        Authorization: `Bearer ${tokens.accessToken}`,
        Accept: "application/json",
      };
      try {
        const [catResponse, commResponse] = await Promise.all([
          fetch("http://localhost:8000/categories", { headers: authHeaders }),
          fetch("http://localhost:8000/communities/joined", {
            headers: authHeaders,
          }),
        ]);

        if (catResponse.ok) {
          const data = await catResponse.json();
          availableCategories = Array.isArray(data)
            ? data
            : data.status === "success" && Array.isArray(data.data)
              ? data.data
              : [];
        }

        if (commResponse.ok) {
          const data = await commResponse.json();
          userCommunities = Array.isArray(data)
            ? data
            : data.status === "success" && Array.isArray(data.data)
              ? data.data
              : [];
        }
      } catch (error: any) {
        errorMessageInternal = `Gagal memuat data: ${error.message}`;
        notificationStore.error(errorMessageInternal);
      } finally {
        isLoadingInternal = false;
      }
    }
  });

  $: if (isOpen) {
    resetFormInternal();
    setTimeout(() => {
      const textarea = document.querySelector<HTMLTextAreaElement>(
        ".modal-content textarea"
      );
      if (textarea) textarea.focus();
    }, 50);
  }

  onDestroy(() => {
    selectedMediaInternal.forEach((item) => {
      if (item.previewUrl.startsWith("blob:"))
        URL.revokeObjectURL(item.previewUrl);
    });
  });
</script>

<svelte:window on:keydown={handleKeydownInternal} />

{#if isOpen}
  <div
    class="modal-backdrop"
    on:click|self={closeModalInternal}
    transition:fade={{ duration: 150 }}
  >
    <div
      class="modal-content"
      role="dialog"
      aria-modal="true"
      aria-labelledby="modal-title-main"
    >
      <div class="modal-header">
        <button
          type="button"
          class="close-button"
          on:click={closeModalInternal}
          aria-label="Tutup">×</button
        >
        <span id="modal-title-main" class="modal-title-text">
          {#if mode === "create"}Buat Thread Baru
          {:else if mode === "reply"}Balas Thread
          {/if}
        </span>
      </div>

      <div class="modal-body">
        {#if targetThread}
          <div class="original-thread-reply-preview">
            <div class="original-author-avatar">
              <img
                src={targetThread.author.profilePicture ||
                  "/default-avatar.png"}
                alt={`Avatar ${targetThread.author.name}`}
              />
              <div class="thread-line"></div>
            </div>
            <div class="original-thread-content">
              <div class="original-author-info">
                <span class="author-name">{targetThread.author.name}</span>
                <span class="author-username"
                  >@{targetThread.author.username}</span
                >
                <span class="dot">·</span>
                <span class="timestamp"
                  >{formatDistanceToNowStrict(
                    new Date(
                      targetThread.publishedAt || targetThread.createdAt
                    ),
                    { locale: idLocale }
                  )}</span
                >
              </div>
              {#if targetThread.content}
                <p class="original-text">{targetThread.content}</p>
              {/if}
              {#if targetThread.mediaUrls && targetThread.mediaUrls.length > 0}
                <span class="original-media-indicator"
                  >[{targetThread.mediaUrls.length} Media]</span
                >
              {/if}
              <p class="replying-to">
                Membalas <a
                  href="/profile/{targetThread.author.username}"
                  on:click|preventDefault>@{targetThread.author.username}</a
                >
              </p>
            </div>
          </div>
        {/if}

        <div
          class={mode === "reply"
            ? "reply-input-section"
            : "main-input-section"}
        >
          <div class="user-avatar-container">
            <img
              src={currentUserAvatar}
              alt="Avatar Anda"
              class="user-avatar"
            />
          </div>
          <div class="content-input-area">
            <textarea
              bind:value={content}
              placeholder={mode === "create"
                ? postTarget === "SELF"
                  ? "Apa yang sedang terjadi?"
                  : `Post di ${userCommunities.find((c) => c.id === postTarget)?.name ?? "Komunitas"}...`
                : "Kirim balasan Anda..."}
              maxlength={MAX_CONTENT_LENGTH + 50}
              rows={mode === "create" ? 4 : 3}
              class:error={remainingChars < 0}
              disabled={isLoadingInternal ||
                isUploadingInternal ||
                isProcessingFiles}
              aria-label="Konten post"
            ></textarea>

            {#if selectedMediaInternal.length > 0}
              <div class="media-previews-container">
                {#each selectedMediaInternal as item (item.id)}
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
                        controls={false}
                        muted
                        playsinline
                        class="media-preview-item"
                      ></video>
                    {/if}
                    <div class="media-preview-overlay">
                      {#if item.uploadStatus === "uploading" || isUploadingInternal}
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
                        on:click={() => removeMediaItemInternal(item.id)}
                        title="Hapus media"
                        disabled={isLoadingInternal ||
                          isUploadingInternal ||
                          isProcessingFiles}
                        aria-label={`Hapus media ${item.file.name}`}>×</button
                      >
                    </div>
                  </div>
                {/each}
              </div>
            {/if}
          </div>
        </div>
      </div>

      {#if mode === "create"}
        <div class="optional-sections-scroller">
          {#if showPollCreator}
            <div class="poll-creator section-divider">
              <h4>Buat Polling</h4>
              <input
                type="text"
                placeholder="Pertanyaan polling"
                bind:value={pollQuestion}
                disabled={isLoadingInternal}
                class="form-input"
                aria-label="Pertanyaan polling"
              />
              {#each pollOptions as option (option.id)}
                <div class="poll-option">
                  <input
                    type="text"
                    placeholder={`Pilihan ${option.id}`}
                    bind:value={option.text}
                    disabled={isLoadingInternal}
                    class="form-input"
                    aria-label={`Pilihan polling ${option.id}`}
                  />
                  {#if pollOptions.length > 2}
                    <button
                      type="button"
                      class="remove-option-btn"
                      on:click={() => removePollOption(option.id)}
                      disabled={isLoadingInternal}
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
                  disabled={isLoadingInternal}>+ Tambah Pilihan</button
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
                    disabled={isLoadingInternal}
                    aria-label="Durasi polling hari"
                  /></label
                >
                <label
                  >Jam: <input
                    type="number"
                    min="0"
                    max="23"
                    bind:value={pollDurationHours}
                    disabled={isLoadingInternal}
                    aria-label="Durasi polling jam"
                  /></label
                >
                <label
                  >Menit: <input
                    type="number"
                    min="0"
                    max="59"
                    bind:value={pollDurationMinutes}
                    disabled={isLoadingInternal}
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
                  disabled={isLoadingInternal}
                  class="form-input"
                  aria-label="Tanggal jadwal"
                />
                <input
                  type="time"
                  bind:value={scheduleTime}
                  disabled={isLoadingInternal}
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
                    disabled={isLoadingInternal}>{category.name}</button
                  >
                {/each}
                {#if availableCategories.length === 0 && !isLoadingInternal}
                  <p class="no-categories-msg">Kategori tidak tersedia.</p>
                {/if}
              </div>
            </div>
          {/if}
        </div>
      {/if}

      {#if errorMessageInternal}
        <div class="error-message-box">{errorMessageInternal}</div>
      {/if}

      <div class="modal-footer">
        <div class="action-icons">
          <label
            class="icon-button"
            title="Tambah Media (Max {MEDIA_LIMIT})"
            class:disabled={selectedMediaInternal.length >= MEDIA_LIMIT ||
              isLoadingInternal ||
              isUploadingInternal ||
              isProcessingFiles}
          >
            🖼️
            <input
              type="file"
              accept="image/*,video/*,image/gif"
              multiple
              on:change={handleFileSelectionInternal}
              style="display: none;"
              disabled={selectedMediaInternal.length >= MEDIA_LIMIT ||
                isLoadingInternal ||
                isUploadingInternal ||
                isProcessingFiles}
            />
          </label>
          {#if mode === "create"}
            <button
              type="button"
              class="icon-button"
              title="Buat Polling"
              class:active={showPollCreator}
              on:click={() => (showPollCreator = !showPollCreator)}
              disabled={isLoadingInternal || isUploadingInternal}>📊</button
            >
            <button
              type="button"
              class="icon-button"
              title={showScheduler ? "Hapus Jadwal" : "Jadwalkan"}
              class:active={showScheduler}
              on:click={() => (showScheduler = !showScheduler)}
              disabled={isLoadingInternal || isUploadingInternal}>🗓️</button
            >
            <button
              type="button"
              class="icon-button"
              title="Tambah Kategori"
              class:active={showCategorySelector}
              on:click={() => (showCategorySelector = !showCategorySelector)}
              disabled={isLoadingInternal || isUploadingInternal}>🏷️</button
            >
          {/if}
        </div>
        <div class="footer-right">
          {#if content.length > 0 || (mode === "create" && showPollCreator)}
            <div
              class="word-counter"
              title={`${remainingChars} karakter tersisa`}
            >
              <svg viewBox="0 0 36 36" class="circular-chart">
                <path
                  class="circle-bg"
                  d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
                />
                <path
                  class="circle"
                  style="stroke-dasharray: {progressStrokeDasharray};"
                  stroke={counterColor}
                  d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
                />
                {#if remainingChars <= 20 && remainingChars >= 0}
                  <text x="18" y="21" class="percentage" fill={counterColor}
                    >{remainingChars}</text
                  >
                {:else if remainingChars < 0}
                  <text
                    x="18"
                    y="21"
                    class="percentage error"
                    fill={counterColor}>{remainingChars}</text
                  >
                {/if}
              </svg>
            </div>
          {/if}
          <button
            type="button"
            class="post-button primary-btn"
            on:click={submitPostInternal}
            disabled={isSubmitDisabled}
          >
            {#if isLoadingInternal}
              Memproses...
            {:else if mode === "create" && showScheduler && scheduleDate && scheduleTime}
              Jadwalkan
            {:else if mode === "create"}
              Post
            {:else if mode === "reply"}
              Balas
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
    background-color: rgba(91, 112, 131, 0.4);
    display: flex;
    justify-content: center;
    align-items: flex-start;
    padding-top: 5vh;
    z-index: 1050;
    overflow-y: auto;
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
    padding: 0.8rem 1rem;
    flex-grow: 1;
    overflow-y: auto;
  }

  .main-input-section {
    display: flex;
    gap: 0.8rem;
  }

  .reply-input-section {
    display: flex;
    gap: 0.8rem;
    padding-top: 0.8rem;
    border-top: 1px solid var(--border-secondary);
    margin-top: 0.8rem;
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

  .content-input-area textarea {
    width: 100%;
    border: none;
    background-color: transparent;
    color: var(--text-primary);
    line-height: 1.4;
    resize: none;
    padding: 0.5rem 0;
    font-size: 1.15rem;
    min-height: 70px;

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

  .media-previews-container {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(80px, 1fr));
    gap: 0.5rem;
    margin-top: 0.8rem;
    max-height: 150px;
    overflow-y: auto;
    padding-bottom: 0.5rem;
  }

  .media-preview-wrapper {
    position: relative;
    width: 100%;
    padding-top: 100%;
    border-radius: var(--border-radius-medium);
    overflow: hidden;
    background-color: var(--bg-secondary);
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

    progress {
      height: 4px;
    }

    span {
      font-size: 0.9rem;
      color: white;
    }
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
    cursor: pointer;
    width: 18px;
    height: 18px;
    border-radius: 50%;
    line-height: 1;
    display: flex;
    align-items: center;
    justify-content: center;

    &:hover:not(:disabled) {
      background: white;
    }

    &:disabled {
      opacity: 0.5;
      cursor: not-allowed;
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
    display: block;
    width: 100%;
    padding: 0.5rem 0.75rem;
    font-size: 1rem;
    line-height: 1.5;
    color: var(--text-primary);
    background-color: var(--bg-secondary);
    background-clip: padding-box;
    border: 1px solid var(--border-secondary);
    appearance: none;
    border-radius: var(--border-radius-medium);
    transition:
      border-color 0.15s ease-in-out,
      box-shadow 0.15s ease-in-out;
    margin-bottom: 0.8rem;

    &:focus {
      border-color: var(--text-accent);
      outline: 0;
      box-shadow: 0 0 0 0.2rem rgba(29, 161, 242, 0.25);
    }

    &:disabled {
      background-color: var(--bg-disabled);
      opacity: 0.7;
    }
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
    display: flex;
    gap: 0.5rem;
    align-items: center;
    flex-wrap: wrap;

    legend {
      font-size: 0.8rem;
      font-weight: 600;
      margin-bottom: 0.3rem;
      color: var(--text-secondary);
    }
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

  .modal-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0.5rem 1rem;
    border-top: 1px solid var(--border-primary);
    flex-shrink: 0;
    background-color: var(--bg-primary);
  }

  .action-icons {
    display: flex;
    flex-wrap: wrap;
    gap: 0.1rem;
  }

  .action-icons .icon-button,
  .action-icons label.icon-button {
    background: none;
    border: none;
    color: var(--text-accent);
    font-size: 1.2rem;
    cursor: pointer;
    padding: 0.5rem;
    border-radius: 50%;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    transition: background-color 0.2s ease;

    svg {
      width: 20px;
      height: 20px;
    }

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

  .word-counter .circle-bg {
    fill: none;
    stroke: var(--border-primary);
    stroke-width: 2;
  }

  .word-counter .circle {
    fill: none;
    stroke-width: 2;
    stroke-linecap: round;
    transform: rotate(-90deg);
    transform-origin: 50% 50%;
    transition: stroke-dasharray 0.1s linear;
  }

  .word-counter .percentage {
    fill: var(--text-secondary);
    font-size: 9px;
    text-anchor: middle;
    font-weight: bold;

    &.error {
      fill: var(--error-color);
    }
  }

  .primary-btn {
    padding: 0.5rem 1rem;
    font-size: 0.9rem;
    font-weight: 700;

    &:disabled {
      opacity: 0.6;
      cursor: not-allowed;
    }
  }

  .error-message-box {
    background-color: rgba(220, 53, 69, 0.1);
    color: var(--error-color);
    border: 1px solid rgba(220, 53, 69, 0.3);
    border-radius: var(--border-radius-medium);
    padding: 0.5rem 1rem;
    font-size: 0.85rem;
    margin-top: 0.8rem;
    text-align: center;
  }

  .original-thread-reply-preview {
    display: flex;
    gap: 0.8rem;
    padding-bottom: 1rem;
    position: relative;
  }

  .original-author-avatar {
    flex-shrink: 0;
    position: relative;

    img {
      width: 40px;
      height: 40px;
      border-radius: 50%;
    }
  }

  .thread-line {
    position: absolute;
    left: calc(20px - 1px);
    top: 45px;
    bottom: -0.8rem;
    width: 2px;
    background-color: var(--border-secondary);
  }

  .original-thread-content {
    flex-grow: 1;
    font-size: 0.95rem;
    padding-top: 0.1rem;
  }

  .original-author-info {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 0.3rem;
    margin-bottom: 0.2rem;
    line-height: 1.2;

    .author-name {
      font-weight: 600;
    }

    .author-username,
    .dot,
    .timestamp {
      color: var(--text-secondary);
      font-size: 0.9em;
    }
  }

  .original-text {
    margin: 0 0 0.3rem 0;
    line-height: 1.4;
    word-wrap: break-word;
    color: var(--text-secondary);
    display: -webkit-box;
    -webkit-line-clamp: 3;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .original-media-indicator {
    font-size: 0.8rem;
    color: var(--text-secondary);
    font-style: italic;
  }

  .replying-to {
    color: var(--text-secondary);
    font-size: 0.9rem;
    margin-top: 0.5rem;

    a {
      color: var(--text-accent);
    }
  }
</style>
