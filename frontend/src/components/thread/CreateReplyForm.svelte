<script lang="ts">
  import { createEventDispatcher, onMount } from "svelte";
  import { uploadFile } from "@/lib/utils/uploadFile";
  import { getTokens } from "@/lib/utils/auth";
  import { authStore } from "@/stores/authStore";
  import { notificationStore } from "@/stores/notificationStore";

  export let parentThreadId: string;

  onMount(() => {
    loadInitialData();
  });

  async function loadInitialData() {
    const tokens = getTokens();
    if (!tokens.accessToken) {
      errorMessage = "Session invalid for loading initial data.";
      notificationStore.error(errorMessage);
      return;
    }

    try {
      const authHeaders = {
        Authorization: `Bearer ${tokens.accessToken}`,
        "Content-Type": "application/json",
        Accept: "application/json",
      };

      const apiUrl =
        import.meta.env.VITE_API_BASE_URL || "http://localhost:8000";

      const [catResponse, commResponse] = await Promise.all([
        fetch(`${apiUrl}/categories`, { headers: authHeaders }),
        fetch(`${apiUrl}/communities/joined`, { headers: authHeaders }),
      ]);

      if (catResponse.ok) {
        const catData = await catResponse.json();
        availableCategories = Array.isArray(catData)
          ? catData
          : catData.status === "success" && Array.isArray(catData.data)
            ? catData.data
            : [];
      }

      if (commResponse.ok) {
        const commData = await commResponse.json();
        userCommunities = Array.isArray(commData)
          ? commData
          : commData.status === "success" && Array.isArray(commData.data)
            ? commData.data
            : [];
      }
    } catch (error: any) {}
  }
  interface PollOption {
    id: number;
    text: string;
  }
  interface MediaPreview {
    id: number;
    file: File;
    previewUrl: string;
    type: "image" | "video" | "gif";
    uploadStatus: "pending" | "uploading" | "success" | "error";
    uploadUrl?: string;
    errorMessage?: string;
  }
  interface Community {
    id: string;
    name: string;
  }
  interface Category {
    id: string;
    name: string;
  }

  let content: string = "";
  let selectedMedia: MediaPreview[] = [];
  let nextMediaId: number = 0;
  let isProcessingFiles: boolean = false;
  let isUploading: boolean = false;
  const uploadProgressMap: Map<number, number> = new Map();
  let showPollCreator: boolean = false;
  let pollQuestion: string = "";
  let pollOptions: PollOption[] = [
    { id: 1, text: "" },
    { id: 2, text: "" },
  ];
  let nextPollOptionId: number = 3;
  let pollDurationDays: number = 1;
  let pollDurationHours: number = 0;
  let pollDurationMinutes: number = 0;
  let replySetting: "EVERYONE" | "ACCOUNTS_YOU_FOLLOW" | "VERIFIED_ACCOUNTS" =
    "EVERYONE";
  let isLoading: boolean = false;
  let errorMessage: string = "";
  let showOptionalSections: boolean = false;

  let showScheduler: boolean = false;
  let scheduleDate: string = "";
  let scheduleTime: string = "";
  let selectedCategories: Category[] = [];
  let availableCategories: Category[] = [];
  let showCategorySelector: boolean = false;
  let postTarget: string = "SELF";
  let userCommunities: Community[] = [];

  const MAX_CONTENT_LENGTH: number = 280;
  const dispatch = createEventDispatcher();

  $: userAvatarUrl = $authStore.user?.profilePicture || "/default-avatar.png";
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
    content.trim() !== "" ||
    selectedMedia.length > 0 ||
    (showPollCreator && pollQuestion.trim() !== "");
  $: hasUploadErrors = selectedMedia.some((m) => m.uploadStatus === "error");
  $: isAnyMediaUploading = selectedMedia.some(
    (m) => m.uploadStatus === "uploading"
  );
  $: isSubmitDisabled =
    isLoading ||
    isProcessingFiles ||
    isAnyMediaUploading ||
    !hasContentOrMediaOrPoll ||
    hasUploadErrors ||
    content.length > MAX_CONTENT_LENGTH;
  $: submitButtonText = isLoading ? "Replying..." : "Reply";

  function resetForm(): void {
    content = "";
    selectedMedia.forEach((item) => {
      if (item.previewUrl.startsWith("blob:"))
        URL.revokeObjectURL(item.previewUrl);
    });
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
    isLoading = false;
    errorMessage = "";
    showOptionalSections = false;

    showScheduler = false;
    scheduleDate = "";
    scheduleTime = "";
    selectedCategories = [];
    showCategorySelector = false;
    postTarget = "SELF";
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
    if (!files || files.length === 0) return;

    const fileLimit = 4;
    const currentFileCount = selectedMedia.length;
    if (currentFileCount + files.length > fileLimit) {
      errorMessage = `Maximum ${fileLimit} media files allowed for replies. You have selected ${currentFileCount}.`;
      input.value = "";
      return;
    }

    showOptionalSections = true;
    isProcessingFiles = true;
    errorMessage = "";
    const newMediaItems: MediaPreview[] = [];

    for (let i = 0; i < files.length; i++) {
      const file = files[i];
      const mediaId = nextMediaId++;
      let fileType: MediaPreview["type"] | null = null;

      if (file.type.startsWith("image/gif")) fileType = "gif";
      else if (file.type.startsWith("image/")) fileType = "image";
      else if (file.type.startsWith("video/")) fileType = "video";

      if (!fileType) {
        continue;
      }
      if (file.size > 100 * 1024 * 1024) {
        errorMessage = `${file.name} too large (max 100MB).`;
        continue;
      }

      try {
        const previewUrl = await generatePreviewUrl(file);
        newMediaItems.push({
          id: mediaId,
          file,
          previewUrl,
          type: fileType,
          uploadStatus: "pending",
        });
      } catch (err) {
        errorMessage = `Preview failed for ${file.name}.`;
      }
    }

    selectedMedia = [...selectedMedia, ...newMediaItems];
    isProcessingFiles = false;
    input.value = "";
  }

  function generatePreviewUrl(file: File): Promise<string> {
    return new Promise((resolve, reject) => {
      const reader = new FileReader();
      reader.onload = (e) =>
        typeof e.target?.result === "string"
          ? resolve(e.target.result)
          : reject("Invalid preview result");
      reader.onerror = (err) => reject(err);
      reader.readAsDataURL(file);
    });
  }

  function removeMediaItem(idToRemove: number): void {
    const itemToRemove = selectedMedia.find((item) => item.id === idToRemove);
    if (itemToRemove?.previewUrl.startsWith("blob:"))
      URL.revokeObjectURL(itemToRemove.previewUrl);
    selectedMedia = selectedMedia.filter((item) => item.id !== idToRemove);
  }

  async function uploadSelectedFiles(): Promise<boolean> {
    const filesToUpload = selectedMedia.filter(
      (item) => item.uploadStatus === "pending" || item.uploadStatus === "error"
    );
    if (filesToUpload.length === 0) return true;

    isUploading = true;
    errorMessage = "";
    let allSuccess = true;

    for (const mediaItem of filesToUpload) {
      try {
        selectedMedia = selectedMedia.map((item) =>
          item.id === mediaItem.id
            ? { ...item, uploadStatus: "uploading", errorMessage: undefined }
            : item
        );
        uploadProgressMap.set(mediaItem.id, 0);
        const finalUrl = await uploadFile(mediaItem.file, "threads");
        if (!finalUrl)
          throw new Error(`No URL returned for ${mediaItem.file.name}`);

        selectedMedia = selectedMedia.map((item) =>
          item.id === mediaItem.id
            ? { ...item, uploadStatus: "success", uploadUrl: finalUrl }
            : item
        );
        uploadProgressMap.set(mediaItem.id, 100);
      } catch (error: any) {
        allSuccess = false;
        selectedMedia = selectedMedia.map((item) =>
          item.id === mediaItem.id
            ? {
                ...item,
                uploadStatus: "error",
                errorMessage: error.message || "Upload failed",
              }
            : item
        );
        uploadProgressMap.set(mediaItem.id, 0);
      }
    }
    isUploading = false;
    if (!allSuccess) errorMessage = "Some files failed to upload.";
    return allSuccess;
  }

  function getTotalPollDurationMinutes(): number {
    const days = pollDurationDays ?? 0;
    const hours = pollDurationHours ?? 0;
    const minutes = pollDurationMinutes ?? 0;
    return days * 24 * 60 + hours * 60 + minutes;
  }

  async function submitReply(): Promise<void> {
    errorMessage = "";
    if (isSubmitDisabled) {
      return;
    }

    isLoading = true;
    try {
      if (selectedMedia.some((item) => item.uploadStatus === "pending")) {
        const uploadSuccess = await uploadSelectedFiles();
        if (!uploadSuccess) {
          isLoading = false;
          return;
        }
      }

      const successfulUploadUrls = selectedMedia
        .filter((item) => item.uploadStatus === "success" && item.uploadUrl)
        .map((item) => item.uploadUrl!);
      const apiPayload: any = {
        content: content.trim(),
        mediaUrls: successfulUploadUrls,
        replySetting: replySetting,
        parentThreadID: parentThreadId,
        categoryIds: selectedCategories.map((cat) => cat.id),
      };

      if (showPollCreator && pollQuestion.trim()) {
        const validPollOptions = pollOptions
          .map((opt) => opt.text.trim())
          .filter((text) => text !== "");
        if (validPollOptions.length >= 2) {
          const totalMinutes = getTotalPollDurationMinutes();
          if (totalMinutes > 0) {
            apiPayload.poll = {
              question: pollQuestion.trim(),
              options: validPollOptions,
              durationMinutes: totalMinutes,
            };
          }
        }
      }

      if (showScheduler && scheduleDate && scheduleTime) {
        try {
          const dateTimeString = `${scheduleDate}T${scheduleTime}:00`;
          const scheduledDateObj = new Date(dateTimeString);
          if (
            !isNaN(scheduledDateObj.getTime()) &&
            scheduledDateObj > new Date()
          ) {
            apiPayload.scheduledAt = scheduledDateObj.toISOString();
          } else {
            errorMessage = "Invalid schedule date/time or date is in the past.";
            isLoading = false;
            return;
          }
        } catch (e) {
          errorMessage = "Invalid schedule date/time format.";
          isLoading = false;
          return;
        }
      }

      const tokens = getTokens();
      if (!tokens.accessToken) {
        errorMessage = "Session invalid.";
        isLoading = false;
        return;
      }

      const postHeaders = {
        Authorization: `Bearer ${tokens.accessToken}`,
        "Content-Type": "application/json",
        Accept: "application/json",
      };

      const apiUrl =
        import.meta.env.VITE_API_BASE_URL || "http://localhost:8000";

      const response = await fetch(`${apiUrl}/threads`, {
        method: "POST",
        headers: postHeaders,
        body: JSON.stringify(apiPayload),
      });

      const responseData = await response.json();
      if (!response.ok) {
        throw new Error(
          responseData.error ||
            `Failed to create reply (HTTP ${response.status})`
        );
      }

      if (responseData.status === "success" && responseData.data?.threadId) {
        notificationStore.success("Reply posted successfully!");

        dispatch("replyCreated", {
          parentThreadId,
          replyId: responseData.data.threadId,
          replyCount: responseData.data.replyCount,
        });

        resetForm();
      } else {
        throw new Error(
          responseData.error || "Unexpected API response structure."
        );
      }
    } catch (error: any) {
      errorMessage = error.message || "An error occurred.";
      notificationStore.error(errorMessage);
    } finally {
      isLoading = false;
    }
  }

  function handleTextareaFocus() {
    if (!showOptionalSections) showOptionalSections = true;
  }
  function togglePollSection() {
    showPollCreator = !showPollCreator;
    if (showPollCreator) showOptionalSections = true;
  }

  function toggleSchedulerSection() {
    showScheduler = !showScheduler;
    if (showScheduler) showOptionalSections = true;
  }

  function toggleCategorySection() {
    showCategorySelector = !showCategorySelector;
    if (showCategorySelector) showOptionalSections = true;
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
        errorMessage = "Maximum 3 categories allowed.";
        setTimeout(() => {
          if (errorMessage === "Maximum 3 categories allowed.")
            errorMessage = "";
        }, 3000);
      }
    }
  }
</script>

<div class="create-reply-form-container">
  <div class="form-body">
    <div class="user-avatar-container">
      <img src={userAvatarUrl} alt="Your Avatar" class="user-avatar" />
    </div>
    <div class="content-input-area">
      <textarea
        bind:value={content}
        on:focus={handleTextareaFocus}
        placeholder="Post your reply!"
        maxlength={MAX_CONTENT_LENGTH + 50}
        rows="1"
        class:error={remainingChars < 0}
        class:expanded={showOptionalSections ||
          content.length > 0 ||
          selectedMedia.length > 0}
        disabled={isLoading || isUploading || isAnyMediaUploading}
        aria-label="Reply content"
        aria-describedby={errorMessage ? "error-message-box" : undefined}
      ></textarea>

      {#if showOptionalSections && selectedMedia.length > 0}
        <div class="media-previews-container" aria-label="Media previews">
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
                  controls={false}
                  class="media-preview-item"
                  aria-label={`Video preview ${item.file.name}`}
                ></video>
              {/if}
              <div class="media-preview-overlay">
                {#if item.uploadStatus === "uploading"}
                  <progress
                    value={uploadProgressMap.get(item.id) || 0}
                    max="100"
                    class="upload-progress-bar"
                    title="Uploading..."
                  ></progress>
                {:else if item.uploadStatus === "error"}
                  <span
                    class="upload-error-icon"
                    title={item.errorMessage ?? "Upload Error"}
                    aria-label="Upload error">⚠️</span
                  >
                {:else if item.uploadStatus === "success"}
                  <span
                    class="upload-success-icon"
                    title="Upload successful"
                    aria-label="Upload success">✔️</span
                  >
                {/if}
                <button
                  type="button"
                  class="remove-media-btn"
                  on:click={() => removeMediaItem(item.id)}
                  title="Remove media"
                  disabled={isLoading || isUploading || isAnyMediaUploading}
                  aria-label={`Remove media ${item.file.name}`}>×</button
                >
              </div>
            </div>
          {/each}
        </div>
      {/if}

      {#if showOptionalSections}
        <div class="optional-sections-container">
          {#if showPollCreator}
            <div class="poll-creator section-divider">
              <h4>
                <span role="img" aria-label="poll icon">📊</span> Create Poll
              </h4>
              <input
                type="text"
                placeholder="Poll Question (required)"
                bind:value={pollQuestion}
                disabled={isLoading}
                class="form-input poll-question"
                aria-label="Poll question"
              />
              {#each pollOptions as option, idx (option.id)}
                <div class="poll-option">
                  <input
                    type="text"
                    placeholder={`Choice ${idx + 1} (required)`}
                    bind:value={option.text}
                    disabled={isLoading}
                    class="form-input poll-choice-input"
                    aria-label={`Poll choice ${idx + 1}`}
                  />
                  {#if pollOptions.length > 2}
                    <button
                      type="button"
                      class="remove-option-btn"
                      on:click={() => removePollOption(option.id)}
                      disabled={isLoading}
                      aria-label={`Remove choice ${idx + 1}`}>×</button
                    >
                  {/if}
                </div>
              {/each}
              {#if pollOptions.length < 4}
                <button
                  type="button"
                  class="add-option-btn text-btn"
                  on:click={addPollOption}
                  disabled={isLoading}>+ Add choice</button
                >
              {/if}
              <fieldset class="poll-duration">
                <legend>Poll length (Min 5 min)</legend>
                <label
                  >Days: <input
                    type="number"
                    min="0"
                    max="7"
                    step="1"
                    bind:value={pollDurationDays}
                    disabled={isLoading}
                    aria-label="Poll duration days"
                  /></label
                >
                <label
                  >Hours: <input
                    type="number"
                    min="0"
                    max="23"
                    step="1"
                    bind:value={pollDurationHours}
                    disabled={isLoading}
                    aria-label="Poll duration hours"
                  /></label
                >
                <label
                  >Minutes: <input
                    type="number"
                    min="0"
                    max="59"
                    step="1"
                    bind:value={pollDurationMinutes}
                    disabled={isLoading}
                    aria-label="Poll duration minutes"
                  /></label
                >
              </fieldset>
            </div>
          {/if}

          {#if showScheduler}
            <div class="scheduler section-divider">
              <h4>
                <span role="img" aria-label="schedule icon">🗓️</span> Schedule Reply
              </h4>
              <div class="schedule-inputs">
                <input
                  type="date"
                  bind:value={scheduleDate}
                  disabled={isLoading}
                  class="form-input"
                  aria-label="Schedule date"
                />
                <input
                  type="time"
                  bind:value={scheduleTime}
                  disabled={isLoading}
                  class="form-input"
                  aria-label="Schedule time"
                />
              </div>
              {#if scheduleDate && scheduleTime}
                <p class="schedule-preview">
                  Will be posted around: {new Date(
                    `${scheduleDate}T${scheduleTime}`
                  ).toLocaleString()}
                </p>
              {/if}
            </div>
          {/if}

          {#if showCategorySelector}
            <div class="category-selector section-divider">
              <h4>
                <span role="img" aria-label="category icon">🏷️</span> Select Categories
                (Max 3)
              </h4>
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
                  <p class="no-categories-msg">No categories available.</p>
                {/if}
              </div>
            </div>
          {/if}
        </div>
      {/if}

      {#if showOptionalSections}
        <div class="reply-setting-selector">
          <label
            for="reply-setting-select-{nextMediaId}"
            class="visually-hidden">Who can reply</label
          >
          <select
            id="reply-setting-select-{nextMediaId}"
            bind:value={replySetting}
            disabled={isLoading || isUploading || isAnyMediaUploading}
          >
            <option value="EVERYONE">🌐 Everyone can reply</option>
            <option value="ACCOUNTS_YOU_FOLLOW">👥 Accounts you follow</option>
            <option value="VERIFIED_ACCOUNTS">✔️ Verified accounts</option>
          </select>
        </div>
      {/if}
    </div>
  </div>

  {#if errorMessage}
    <div class="error-message-box" id="error-message-box" role="alert">
      {errorMessage}
    </div>
  {/if}

  <div class="form-footer">
    <div class="action-icons" role="toolbar" aria-label="Reply actions">
      <label
        class="icon-button"
        title="Add Media (Max 4)"
        class:disabled={selectedMedia.length >= 4 ||
          isLoading ||
          isUploading ||
          isAnyMediaUploading}
      >
        <span role="img" aria-label="add media">🖼️</span>
        <input
          type="file"
          accept="image/*,video/mp4,video/quicktime,image/gif"
          multiple
          on:change={handleFileSelection}
          style="display: none;"
          disabled={selectedMedia.length >= 4 ||
            isLoading ||
            isUploading ||
            isAnyMediaUploading}
        />
      </label>
      <button
        type="button"
        class="icon-button"
        title="Add Poll"
        aria-label="Add poll"
        class:active={showPollCreator}
        on:click={togglePollSection}
        disabled={isLoading || isUploading || isAnyMediaUploading}
      >
        <span role="img" aria-hidden="true">📊</span>
      </button>
      <button
        type="button"
        class="icon-button"
        title={showScheduler ? "Remove schedule" : "Schedule reply"}
        aria-label={showScheduler ? "Remove schedule" : "Schedule reply"}
        class:active={showScheduler}
        on:click={toggleSchedulerSection}
        disabled={isLoading || isUploading || isAnyMediaUploading}
      >
        <span role="img" aria-hidden="true">🗓️</span>
      </button>
      <button
        type="button"
        class="icon-button"
        title="Add Categories"
        aria-label="Add categories"
        class:active={showCategorySelector}
        on:click={toggleCategorySection}
        disabled={isLoading || isUploading || isAnyMediaUploading}
      >
        <span role="img" aria-hidden="true">🏷️</span>
      </button>
    </div>
    <div class="footer-right">
      {#if content.length > 0 || showPollCreator}
        <div
          class="word-counter"
          title={`${remainingChars} characters remaining`}
          aria-label={`${remainingChars} characters remaining`}
        >
          <svg viewBox="0 0 36 36" class="circular-chart" aria-hidden="true">
            <path
              class="circle-bg"
              d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
            />
            <path
              class="circle"
              style:stroke-dasharray={progressStrokeDasharray}
              stroke={counterColor}
              d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
            />
            {#if remainingChars <= 20 && remainingChars >= 0}
              <text x="18" y="21" class="percentage" fill={counterColor}
                >{remainingChars}</text
              >
            {:else if remainingChars < 0}
              <text x="18" y="21" class="percentage error" fill={counterColor}
                >{remainingChars}</text
              >
            {/if}
          </svg>
        </div>
      {/if}
      <button
        type="button"
        class="reply-button primary-btn"
        on:click={submitReply}
        disabled={isSubmitDisabled}
      >
        {submitButtonText}
      </button>
    </div>
  </div>
</div>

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

  .create-reply-form-container {
    border-bottom: 1px solid var(--border-primary);
    padding: 0.75rem 1rem;
    display: flex;
    flex-direction: column;
    background-color: var(--bg-primary);
  }

  .form-body {
    display: flex;
    gap: 0.8rem;
  }

  .user-avatar-container {
    flex-shrink: 0;
    padding-top: 0.3rem;
  }

  .user-avatar {
    border-radius: 50%;
    width: 40px;
    height: 40px;
    object-fit: cover;
    background-color: var(--border-secondary);
  }

  .content-input-area {
    flex-grow: 1;
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  textarea {
    width: 100%;
    border: none;
    background-color: transparent;
    color: var(--text-primary);
    font-size: 1.1rem;
    line-height: 1.4;
    resize: none;
    min-height: 28px;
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
      border-radius: 4px;
    }

    &.expanded {
      min-height: 60px;
    }

    &:disabled {
      opacity: 0.7;
    }
  }

  .media-previews-container {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(80px, 1fr));
    gap: 0.5rem;
    margin-top: 0.8rem;
    max-height: 200px;
    overflow-y: auto;
    padding-bottom: 0.5rem;
    border: 1px solid var(--border-secondary);
    border-radius: var(--border-radius-medium);
    padding: 0.5rem;
  }

  .media-preview-wrapper {
    position: relative;
    width: 100%;
    padding-top: 100%;
    border-radius: var(--border-radius-medium);
    overflow: hidden;
    background-color: var(--bg-secondary);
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
    cursor: help;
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

    &:hover:not(:disabled) {
      background: white;
    }

    &:disabled {
      opacity: 0.5;
      cursor: not-allowed;
    }
  }

  .optional-sections-container {
    margin-top: 0.8rem;
    border-top: 1px dashed var(--border-secondary);
    padding-top: 0.5rem;
    display: flex;
    flex-direction: column;
    gap: 0.8rem;
  }

  .section-divider {
    padding: 0.5rem;
    border: 1px solid var(--border-secondary);
    border-radius: var(--border-radius-medium);

    h4 {
      font-size: 0.85rem;
      font-weight: bold;
      margin: 0 0 0.6rem 0;
      display: flex;
      align-items: center;
      gap: 0.3rem;
      color: var(--text-primary);
    }
  }

  .poll-creator {
    .form-input {
      width: 100%;
      margin-bottom: 0.4rem;
    }

    .poll-option {
      display: flex;
      align-items: center;
      gap: 0.5rem;
      margin-bottom: 0.4rem;
    }

    .poll-option input {
      flex-grow: 1;
    }

    .remove-option-btn {
      background: none;
      border: none;
      color: var(--error-color);
      font-size: 1.2rem;
      cursor: pointer;
      padding: 0.2rem;
      flex-shrink: 0;

      &:hover:not(:disabled) {
        opacity: 0.7;
      }

      &:disabled {
        opacity: 0.5;
      }
    }

    .add-option-btn {
      font-size: 0.8rem;
      font-weight: 600;
      align-self: flex-start;
      margin-top: 0.2rem;
      color: var(--text-accent);
    }

    .poll-duration {
      margin-top: 0.6rem;
      padding-top: 0.4rem;
      border-top: 1px dashed var(--border-secondary);

      legend {
        font-size: 0.75rem;
        font-weight: 600;
        margin-bottom: 0.3rem;
        color: var(--text-secondary);
      }

      display: flex;
      gap: 0.4rem;
      align-items: center;
      flex-wrap: wrap;

      label {
        font-size: 0.8rem;
        color: var(--text-secondary);
        display: flex;
        align-items: center;
        gap: 0.2rem;
      }
      input[type="number"] {
        width: 50px;
        padding: 0.25rem;
        font-size: 0.85rem;
        border: 1px solid var(--border-secondary);
        border-radius: 4px;
      }
    }
  }

  .scheduler {
    .schedule-inputs {
      display: flex;
      gap: 1rem;
      flex-wrap: wrap;
    }

    .schedule-inputs input[type="date"],
    .schedule-inputs input[type="time"] {
      padding: 0.5rem;
      font-size: 0.9rem;
      flex-grow: 1;
    }

    .schedule-preview {
      font-size: 0.8rem;
      color: var(--text-secondary);
      margin-top: 0.5rem;
      font-style: italic;
    }
  }

  .category-selector {
    .category-tags {
      display: flex;
      flex-wrap: wrap;
      gap: 0.5rem;
    }

    .category-tag {
      font-size: 0.8rem;
      font-weight: 600;
      padding: 0.3rem 0.8rem;
      border-radius: 99px;
      border: 1px solid var(--border-secondary);
      background-color: transparent;
      color: var(--text-secondary);
      cursor: pointer;
      transition: all 0.2s ease;

      &:hover:not(:disabled) {
        background-color: var(--bg-secondary);
        color: var(--text-primary);
      }

      &.selected {
        background-color: var(--text-accent);
        color: white;
        border-color: var(--text-accent);
      }

      &:disabled {
        opacity: 0.6;
        cursor: not-allowed;
      }
    }

    .no-categories-msg {
      font-size: 0.8rem;
      color: var(--text-secondary);
      margin-top: 0.5rem;
      text-align: center;
    }
  }

  .reply-setting-selector {
    margin-top: 0.6rem;
    align-self: flex-start;
    border-top: 1px solid var(--border-primary);
    padding-top: 0.6rem;
    width: 100%;

    select {
      font-size: 0.8rem;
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

  .error-message-box {
    padding: 0.4rem 0.8rem;
    margin: 0.6rem 0 0.2rem 0;
    background-color: rgba(220, 53, 69, 0.1);
    color: var(--error-color);
    border: 1px solid rgba(220, 53, 69, 0.3);
    border-radius: var(--border-radius-medium);
    font-size: 0.85rem;
    text-align: center;
  }

  .form-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0.4rem 0 0 0;
    margin-top: 0.6rem;
    border-top: 1px solid var(--border-primary);
  }

  .action-icons {
    display: flex;
    flex-wrap: wrap;
    gap: 0.1rem;

    .icon-button,
    label.icon-button {
      background: none;
      border: none;
      color: var(--text-accent);
      font-size: 1.1rem;
      cursor: pointer;
      padding: 0.4rem;
      border-radius: 50%;
      transition: background-color 0.2s ease;
      display: inline-flex;
      align-items: center;
      justify-content: center;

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

      span[role="img"] {
        font-size: 1em;
      }
    }
  }

  .footer-right {
    display: flex;
    align-items: center;
    gap: 0.6rem;
  }

  .word-counter {
    width: 24px;
    height: 24px;
    position: relative;

    svg {
      display: block;
      width: 100%;
      height: 100%;
    }

    .circle-bg {
      fill: none;
      stroke: var(--border-primary);
      stroke-width: 2;
    }

    .circle {
      fill: none;
      stroke-width: 2;
      stroke-linecap: round;
      transform: rotate(-90deg);
      transform-origin: 50% 50%;
      transition: stroke-dasharray 0.1s linear;
    }

    .percentage {
      fill: var(--text-secondary);
      font-size: 8px;
      text-anchor: middle;
      font-weight: bold;

      &.error {
        fill: var(--error-color);
      }
    }
  }

  .reply-button {
    min-width: 60px;
    padding: 0.4rem 0.8rem;
    font-size: 0.85rem;
    font-weight: 600;

    &:disabled {
      opacity: 0.6;
      cursor: not-allowed;
    }
  }

  .form-input {
    display: block;
    width: 100%;
    padding: 0.4rem 0.6rem;
    font-size: 0.9rem;
    line-height: 1.4;
    color: var(--text-primary);
    background-color: var(--bg-secondary);
    background-clip: padding-box;
    border: 1px solid var(--border-secondary);
    appearance: none;
    border-radius: var(--border-radius-medium);
    transition:
      border-color 0.15s ease-in-out,
      box-shadow 0.15s ease-in-out;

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

  .text-btn {
    background: none;
    border: none;
    color: var(--text-accent);
    cursor: pointer;
    padding: 0.2rem;

    &:hover:not(:disabled) {
      text-decoration: underline;
    }

    &:disabled {
      opacity: 0.6;
    }
  }
</style>
