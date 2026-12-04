<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import { authStore } from "@/stores/authStore";
  import FileUploader from "@/components/shared/FileUploader.svelte";
  import { uploadFile } from "@/lib/utils/uploadFile";

  const dispatch = createEventDispatcher();

  let content = "";
  let mediaFiles = [];
  let mediaUrls = [];
  let isUploading = false;

  async function handleMediaUpload(event) {
    const file = event.detail.file;
    if (!file) return;

    try {
      isUploading = true;
      const uploadedUrl = await uploadFile(file, "media");

      if (uploadedUrl) {
        mediaUrls = [...mediaUrls, uploadedUrl];
        mediaFiles = [...mediaFiles, { url: uploadedUrl, file }];
      }
    } catch (error) {
    } finally {
      isUploading = false;
    }
  }

  function removeMedia(index) {
    mediaUrls = mediaUrls.filter((_, i) => i !== index);
    mediaFiles = mediaFiles.filter((_, i) => i !== index);
  }

  function submitReply() {
    if (!content.trim() && mediaUrls.length === 0) return;

    dispatch("submit", {
      content: content.trim(),
      mediaUrls: mediaUrls,
    });

    content = "";
    mediaUrls = [];
    mediaFiles = [];
  }

  function cancelReply() {
    dispatch("cancel");
  }
</script>

<div class="reply-composer">
  <div class="composer-header">
    <h3>Reply</h3>
    <button type="button" class="close-button" onclick={cancelReply}>
      <svg viewBox="0 0 24 24" width="24" height="24">
        <path
          fill="currentColor"
          d="M18.3 5.71a.996.996 0 00-1.41 0L12 10.59 7.11 5.7A.996.996 0 105.7 7.11L10.59 12 5.7 16.89a.996.996 0 101.41 1.41L12 13.41l4.89 4.89a.996.996 0 101.41-1.41L13.41 12l4.89-4.89c.38-.38.38-1.02 0-1.4z"
        />
      </svg>
    </button>
  </div>

  <div class="composer-content">
    <div class="user-avatar">
      <img
        src={$authStore.user?.profilePicture || "/default-avatar.png"}
        alt="Your avatar"
      />
    </div>

    <div class="composer-input-area">
      <textarea
        bind:value={content}
        placeholder="Write your reply"
        rows="3"
        disabled={isUploading}
      ></textarea>

      {#if mediaFiles.length > 0}
        <div class="media-previews">
          {#each mediaFiles as media, index}
            <div class="media-preview-item">
              <img src={media.url} alt="Media preview" />
              <button
                type="button"
                class="remove-media-btn"
                onclick={() => removeMedia(index)}
                disabled={isUploading}
              >
                ×
              </button>
            </div>
          {/each}
        </div>
      {/if}
    </div>
  </div>

  <div class="composer-actions">
    <div class="media-upload">
      <FileUploader
        accept="image/*,video/*"
        maxSize={5 * 1024 * 1024}
        buttonIcon="🖼️"
        buttonText=""
        on:fileSelected={handleMediaUpload}
        disabled={isUploading || mediaFiles.length >= 4}
      />
    </div>

    <div class="reply-button-container">
      {#if isUploading}
        <span class="uploading-text">Uploading...</span>
      {/if}
      <button
        type="button"
        class="reply-button"
        onclick={submitReply}
        disabled={(!content.trim() && mediaUrls.length === 0) || isUploading}
      >
        Reply
      </button>
    </div>
  </div>
</div>

<style lang="scss">
  .reply-composer {
    background-color: var(--color-background);
    border-radius: 16px;
    border: 1px solid var(--border-color);
    overflow: hidden;
  }

  .composer-header {
    padding: 12px 16px;
    display: flex;
    justify-content: space-between;
    align-items: center;
    border-bottom: 1px solid var(--border-color);

    h3 {
      font-size: 16px;
      font-weight: 700;
      margin: 0;
    }

    .close-button {
      background: none;
      border: none;
      color: var(--color-text-secondary);
      cursor: pointer;
      padding: 4px;
      border-radius: 50%;

      &:hover {
        background-color: var(--color-background-secondary);
      }
    }
  }

  .composer-content {
    padding: 16px;
    display: flex;
    gap: 12px;

    .user-avatar {
      width: 48px;
      height: 48px;
      flex-shrink: 0;

      img {
        width: 100%;
        height: 100%;
        border-radius: 50%;
        object-fit: cover;
      }
    }

    .composer-input-area {
      flex-grow: 1;

      textarea {
        width: 100%;
        border: none;
        resize: none;
        font-size: 16px;
        outline: none;
        padding: 8px 0;

        &:disabled {
          background-color: transparent;
          color: var(--color-text-secondary);
        }
      }
    }
  }

  .media-previews {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 12px;

    .media-preview-item {
      width: 100px;
      height: 100px;
      position: relative;
      border-radius: 16px;
      overflow: hidden;

      img {
        width: 100%;
        height: 100%;
        object-fit: cover;
      }

      .remove-media-btn {
        position: absolute;
        top: 4px;
        right: 4px;
        width: 24px;
        height: 24px;
        border-radius: 50%;
        background-color: rgba(0, 0, 0, 0.5);
        color: white;
        border: none;
        display: flex;
        align-items: center;
        justify-content: center;
        font-size: 16px;
        cursor: pointer;

        &:hover {
          background-color: rgba(0, 0, 0, 0.7);
        }

        &:disabled {
          opacity: 0.5;
        }
      }
    }
  }

  .composer-actions {
    padding: 8px 16px 16px;
    display: flex;
    justify-content: space-between;
    align-items: center;

    .media-upload {
      button {
        color: var(--color-primary);
        background: none;
        border: none;
        cursor: pointer;
        padding: 8px;
        border-radius: 50%;

        &:hover {
          background-color: var(--color-background-secondary);
        }

        &:disabled {
          opacity: 0.5;
          cursor: not-allowed;
        }
      }
    }

    .reply-button-container {
      display: flex;
      align-items: center;
      gap: 12px;

      .uploading-text {
        font-size: 14px;
        color: var(--color-text-secondary);
      }

      .reply-button {
        padding: 8px 16px;
        background-color: var(--color-primary);
        color: white;
        border: none;
        border-radius: 20px;
        font-weight: 600;
        cursor: pointer;

        &:hover:not(:disabled) {
          background-color: var(--color-primary-dark);
        }

        &:disabled {
          opacity: 0.5;
          cursor: not-allowed;
        }
      }
    }
  }
</style>
