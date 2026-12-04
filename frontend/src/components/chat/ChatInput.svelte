<script lang="ts">
  import { createEventDispatcher } from "svelte";

  export let messageContent: string = "";
  export let isSending: boolean;
  export let onSend: () => void;
  export let isUploading: boolean = false;
  export let uploadProgress: number = 0;
  const dispatch = createEventDispatcher();
  let imageInput: HTMLInputElement;
  let gifInput: HTMLInputElement;
  let videoInput: HTMLInputElement;
  let selectedFile: File | null = null;
  let isEmojiPickerVisible = false;
  let filePreview: string | null = null;
  let previewType: "IMAGE" | "VIDEO" | "GIF" | null = null;
  function handleKeyPress(event: KeyboardEvent) {
    if (event.key === "Enter" && !event.shiftKey) {
      event.preventDefault();
      handleSendWithFile();
    }
  }
  function handleFileSelect(event: Event, fileType: "IMAGE" | "GIF" | "VIDEO") {
    const input = event.target as HTMLInputElement;
    if (input.files && input.files.length > 0) {
      selectedFile = input.files[0];

      const maxSize = 10 * 1024 * 1024;
      if (selectedFile.size > maxSize) {
        alert(
          "File size exceeds the maximum allowed (10MB). Please select a smaller file."
        );
        selectedFile = null;
        input.value = "";
        return;
      }

      createFilePreview(selectedFile, fileType);

      previewType = fileType;
    }
  }

  function createFilePreview(file: File, fileType: "IMAGE" | "VIDEO" | "GIF") {
    previewType = fileType;

    const reader = new FileReader();
    reader.onload = (e) => {
      filePreview = (e.target?.result as string) || null;
    };
    reader.readAsDataURL(file);
  }
  function cancelFileUpload() {
    selectedFile = null;
    filePreview = null;
    previewType = null;
    if (imageInput) imageInput.value = "";
    if (gifInput) gifInput.value = "";
    if (videoInput) videoInput.value = "";
  }

  async function handleSendWithFile() {
    if (selectedFile && previewType) {
      dispatch("fileselect", { file: selectedFile, type: previewType });

      selectedFile = null;
      filePreview = null;
      previewType = null;
      if (imageInput) imageInput.value = "";
      if (gifInput) gifInput.value = "";
      if (videoInput) videoInput.value = "";
    } else if (messageContent.trim()) {
      onSend();
    }
  }

  function openImageUpload() {
    imageInput.click();
  }

  function openGifUpload() {
    gifInput.click();
  }

  function openVideoUpload() {
    videoInput.click();
  }

  function openEmojiPicker() {
    isEmojiPickerVisible = !isEmojiPickerVisible;
  }

  function selectEmoji(emoji: string) {
    messageContent += emoji;
    isEmojiPickerVisible = false;
  }

  const emojiGroups = [
    {
      name: "Smileys",
      emojis: ["😀", "😁", "😂", "🤣", "😃", "😄", "😅", "😆", "😉", "😊"],
    },
    {
      name: "Gestures",
      emojis: ["👍", "👎", "👌", "👏", "🙌", "🤝", "🤲", "🙏", "✌️", "🤞"],
    },
    {
      name: "Hearts",
      emojis: ["❤️", "🧡", "💛", "💚", "💙", "💜", "🖤", "💖", "💘", "💝"],
    },
  ];

  let typingDebounceTimer: ReturnType<typeof setTimeout> | null = null;
  const TYPING_DEBOUNCE = 500;

  function handleInput() {
    if (typingDebounceTimer) {
      clearTimeout(typingDebounceTimer);
    }

    if (messageContent.trim().length > 0) {
      dispatch("input");
    }

    typingDebounceTimer = setTimeout(() => {
      typingDebounceTimer = null;
    }, TYPING_DEBOUNCE);
  }
</script>

<div class="message-input-container">
  <!-- File preview (appears above input) -->
  {#if filePreview && previewType}
    <div class="file-preview">
      {#if previewType === "IMAGE" || previewType === "GIF"}
        <img src={filePreview} alt="Selected file preview" />
      {:else if previewType === "VIDEO"}
        <video controls aria-label="Video preview">
          <source src={filePreview} type={selectedFile?.type} />
          <track kind="captions" src="" label="English captions" default />
          Your browser doesn't support video preview.
        </video>
      {/if}
      <button
        type="button"
        class="cancel-preview"
        on:click={cancelFileUpload}
        aria-label="Cancel file upload"
      >
        <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor">
          <path
            d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"
          />
        </svg>
      </button>
    </div>
  {/if}

  <!-- Upload progress -->
  {#if isUploading && uploadProgress > 0}
    <div class="upload-progress-container">
      <div
        class="upload-progress-bar"
        class:full-width={uploadProgress >= 100}
      ></div>
      <div class="upload-progress-text">{uploadProgress}% Uploaded</div>
    </div>
  {/if}

  <!-- Main input area -->
  <div class="input-row">
    <!-- Text input -->
    <textarea
      bind:value={messageContent}
      placeholder="What's happening?"
      on:keydown={handleKeyPress}
      on:input={handleInput}
      disabled={isSending || isUploading}
    ></textarea>

    <!-- Media tools and send button container -->
    <div class="input-actions">
      <div class="message-tools">
        <button
          type="button"
          class="tool-button"
          on:click={openImageUpload}
          title="Media"
          aria-label="Upload Image"
        >
          <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
            <path
              d="M21 19V5c0-1.1-.9-2-2-2H5c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2zM8.5 13.5l2.5 3.01L14.5 12l4.5 6H5l3.5-4.5z"
            />
          </svg>
        </button>
        <button
          type="button"
          class="tool-button"
          on:click={openGifUpload}
          title="GIF"
          aria-label="Upload GIF"
        >
          <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
            <rect
              x="2"
              y="4"
              width="20"
              height="16"
              rx="2"
              ry="2"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
            />
            <path d="M8 12h2v4H8zm4-2h2v6h-2zm4-1h2v8h-2z" />
            <text x="6" y="9" font-size="6" font-weight="bold">GIF</text>
          </svg>
        </button>
        <button
          type="button"
          class="tool-button"
          on:click={openVideoUpload}
          title="Video"
          aria-label="Upload Video"
        >
          <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
            <path
              d="M17 10.5V7c0-.55-.45-1-1-1H4c-.55 0-1 .45-1 1v10c0 .55.45 1 1 1h12c.55 0 1-.45 1-1v-3.5l4 4v-11l-4 4z"
            />
          </svg>
        </button>
        <button
          type="button"
          class="tool-button"
          on:click={openEmojiPicker}
          title="Emoji"
          aria-label="Insert Emoji"
        >
          <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
            <circle
              cx="12"
              cy="12"
              r="10"
              stroke="currentColor"
              stroke-width="2"
              fill="none"
            />
            <circle cx="8" cy="10" r="1.5" fill="currentColor" />
            <circle cx="16" cy="10" r="1.5" fill="currentColor" />
            <path
              d="M8 14s1.5 2 4 2 4-2 4-2"
              stroke="currentColor"
              stroke-width="2"
              fill="none"
              stroke-linecap="round"
            />
          </svg>
        </button>
      </div>
      <!-- Send button -->
      <button
        type="button"
        class="send-button"
        on:click={handleSendWithFile}
        disabled={(!messageContent.trim() && !selectedFile) || isSending}
      >
        {#if isSending}
          <svg
            width="16"
            height="16"
            viewBox="0 0 24 24"
            fill="currentColor"
            class="loading-spinner"
          >
            <path d="M12,4V2A10,10 0 0,0 2,12H4A8,8 0 0,1 12,4Z" />
          </svg>
        {:else}
          <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
            <path d="M2.01 21L23 12 2.01 3 2 10l15 2-15 2z" />
          </svg>
        {/if}
      </button>
    </div>
  </div>

  <!-- Emoji picker -->
  {#if isEmojiPickerVisible}
    <div class="emoji-picker">
      <div class="emoji-groups">
        {#each emojiGroups as group (group.name)}
          <div class="emoji-group">
            <div class="emoji-group-title">{group.name}</div>
            <div class="emoji-list">
              {#each group.emojis as emoji (emoji)}
                <button
                  type="button"
                  class="emoji-item"
                  on:click={() => selectEmoji(emoji)}
                >
                  {emoji}
                </button>
              {/each}
            </div>
          </div>
        {/each}
      </div>
    </div>
  {/if}

  <!-- Hidden file inputs -->
  <input
    type="file"
    accept="image/jpeg,image/jpg,image/png,image/webp,image/bmp"
    class="hidden-input"
    bind:this={imageInput}
    on:change={(e) => handleFileSelect(e, "IMAGE")}
  />

  <input
    type="file"
    accept="image/gif"
    class="hidden-input"
    bind:this={gifInput}
    on:change={(e) => handleFileSelect(e, "GIF")}
  />

  <input
    type="file"
    accept="video/mp4,video/mov,video/avi,video/mkv,video/webm"
    class="hidden-input"
    bind:this={videoInput}
    on:change={(e) => handleFileSelect(e, "VIDEO")}
  />
</div>

<style>
  .message-input-container {
    padding: 16px 20px;
    border-top: 1px solid var(--border-primary, #e4e9f0);
    background: var(--bg-primary, #ffffff);
    display: flex;
    flex-direction: column;
    position: relative;
    border-radius: 0;
    box-shadow: 0 -1px 3px rgba(0, 0, 0, 0.05);
    min-height: 64px; /* Reduced from 80px to 64px */
    flex-shrink: 0; /* Prevent shrinking */
    width: 100%; /* Ensure full width */
    box-sizing: border-box; /* Include padding in width */
    margin-top: auto;
  }
  .input-row {
    display: flex;
    align-items: flex-end;
    gap: 12px;
    width: 100%;
    background: var(--bg-secondary, #f8f9fa);
    border: 2px solid var(--border-secondary, #e9ecef);
    border-radius: 24px;
    padding: 10px 16px; /* Reduced padding from 12px to 10px */
    transition: all 0.2s ease;
    min-height: 44px; /* Reduced from 48px to 44px */
    max-height: 120px; /* Keep max height for multi-line */
  }

  .input-row:focus-within {
    border-color: var(--accent-primary, #1d9bf0);
    box-shadow: 0 0 0 3px rgba(29, 155, 240, 0.1);
    background: var(--bg-primary, #ffffff);
  }
  .input-actions {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-shrink: 0;
  }

  .message-tools {
    display: flex;
    align-items: center;
    gap: 4px;
    position: relative;
    flex-shrink: 0;
  }
  .tool-button {
    background: transparent;
    border: none;
    color: var(--text-secondary, #536471);
    width: 36px;
    height: 36px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: all 0.2s ease;
    font-size: 16px;
    padding: 0;
    position: relative;
  }

  .tool-button:hover {
    background: var(--bg-hover, rgba(29, 155, 240, 0.1));
    color: var(--accent-primary, #1d9bf0);
    transform: scale(1.05);
  }

  .tool-button:active {
    background: var(--bg-active, rgba(29, 155, 240, 0.15));
    transform: scale(0.95);
  }

  .tool-button:focus {
    outline: none;
    background: var(--bg-hover, rgba(29, 155, 240, 0.1));
    color: var(--accent-primary, #1d9bf0);
  }
  .message-input-container textarea {
    flex: 1;
    background: transparent;
    border: none;
    border-radius: 0;
    padding: 10px 0;
    resize: none;
    min-height: 24px;
    max-height: 120px;
    font-family: var(
      --font-family-sans,
      "Inter",
      -apple-system,
      BlinkMacSystemFont,
      "Segoe UI",
      Roboto,
      Helvetica,
      Arial,
      sans-serif
    );
    font-size: 16px;
    font-weight: 400;
    color: var(--text-primary, #1a1d1f);
    line-height: 1.5;
    transition: none;
    outline: none;
    overflow-y: auto;
    word-wrap: break-word;
    overflow-wrap: break-word;
    -webkit-appearance: none;
    -moz-appearance: none;
    appearance: none;
  }

  .message-input-container textarea:focus {
    border: none;
    box-shadow: none;
    outline: none;
    color: var(--text-primary, #1a1d1f);
  }

  .message-input-container textarea::placeholder {
    color: var(--text-tertiary, #77808f);
    font-size: 16px;
    font-weight: 400;
    opacity: 1;
  }

  .message-input-container textarea:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
  .send-button {
    background: var(--accent-primary, #1d9bf0);
    color: var(--button-primary-text, #ffffff);
    border: none;
    width: 36px;
    height: 36px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: all 0.2s ease;
    font-size: 16px;
    flex-shrink: 0;
    opacity: 1;
    box-shadow: 0 2px 8px rgba(29, 155, 240, 0.3);
  }

  .send-button:hover:not(:disabled) {
    background: var(--accent-primary-hover, #1a8cd8);
    transform: scale(1.05);
    box-shadow: 0 4px 12px rgba(29, 155, 240, 0.4);
  }

  .send-button:active:not(:disabled) {
    transform: scale(0.95);
  }

  .send-button:disabled {
    background: var(--bg-tertiary, #f1f3f4);
    color: var(--text-tertiary, #77808f);
    cursor: not-allowed;
    transform: none;
    opacity: 0.6;
    box-shadow: none;
  }

  /* Dark mode support */
  @media (prefers-color-scheme: dark) {
    .message-input-container {
      border-top-color: var(--border-primary, #2f3336);
      background: var(--bg-primary, #000000);
    }

    .input-row {
      background: var(--bg-secondary, #16181c);
      border-color: var(--border-secondary, #2f3336);
    }

    .input-row:focus-within {
      background: var(--bg-primary, #000000);
    }

    .message-input-container textarea {
      color: var(--text-primary, #e7e9ea);
    }

    .message-input-container textarea::placeholder {
      color: var(--text-tertiary, #71767b);
    }
  }

  /* Mobile responsive */
  @media (max-width: 768px) {
    .message-input-container {
      padding: 12px 16px;
    }

    .input-row {
      padding: 10px 14px;
      gap: 8px;
    }

    .tool-button {
      width: 32px;
      height: 32px;
    }

    .send-button {
      width: 32px;
      height: 32px;
    }

    .message-input-container textarea {
      font-size: 16px; /* Prevent zoom on iOS */
    }
  }

  .file-preview {
    position: absolute;
    bottom: 100%;
    left: 0;
    right: 0;
    margin-bottom: 12px;
    border-radius: 16px;
    overflow: hidden;
    max-width: 280px;
    border: 1px solid var(--border-primary, #e4e9f0);
    background-color: var(--bg-primary, #ffffff);
    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
  }

  .file-preview img,
  .file-preview video {
    width: 100%;
    max-height: 200px;
    object-fit: cover;
    display: block;
  }

  .cancel-preview {
    position: absolute;
    top: 8px;
    right: 8px;
    width: 32px;
    height: 32px;
    border-radius: 50%;
    background: rgba(0, 0, 0, 0.75);
    color: white;
    border: none;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    z-index: 2;
    font-size: 14px;
    transition: all 0.2s ease;
  }

  .cancel-preview:hover {
    background: rgba(239, 68, 68, 0.9);
    transform: scale(1.1);
  }
  .upload-progress-container {
    width: 100%;
    height: 4px;
    background-color: var(--bg-tertiary, #f0f2f5);
    border-radius: 2px;
    overflow: hidden;
    margin-top: 8px;
    position: relative;
  }
  .upload-progress-bar {
    height: 100%;
    background: var(--accent-color, #0066ff);
    transition: width 0.3s ease;
    border-radius: 2px;
  }
  .upload-progress-text {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    font-size: 10px;
    color: var(--text-primary, #1a1d1f);
    text-shadow: 0 0 2px rgba(255, 255, 255, 0.8);
    font-weight: 600;
  }
  .emoji-picker {
    position: absolute;
    bottom: 60px;
    left: 0;
    width: 320px;
    max-height: 280px;
    background: var(--bg-primary, #ffffff);
    border: 1px solid var(--border-primary, #e4e9f0);
    border-radius: 16px;
    box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
    z-index: 1000;
    overflow-y: auto;
    padding: 16px;
  }

  .emoji-groups {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .emoji-group-title {
    font-size: 14px;
    font-weight: 600;
    margin-bottom: 8px;
    color: #ffffff;
  }

  .emoji-list {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
  }

  .emoji-item {
    font-size: 18px;
    width: 36px;
    height: 36px;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    border: none;
    background: transparent;
    border-radius: 8px;
    transition: all 0.2s ease;
  }
  .emoji-item:hover {
    background: rgba(29, 155, 240, 0.1);
    transform: scale(1.1);
  }

  .loading-spinner {
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    from {
      transform: rotate(0deg);
    }
    to {
      transform: rotate(360deg);
    }
  }
  .hidden-input {
    display: none;
  }
</style>
