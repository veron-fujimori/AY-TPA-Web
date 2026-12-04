<script lang="ts">
  import { isPreviewModalOpen, previewModalImage } from "@/stores/uiStore";
  import { fade, scale } from "svelte/transition";
  import FileUploader from "@/components/shared/FileUploader.svelte";
  import { uploadFile } from "@/lib/utils/uploadFile";
  import { notificationStore } from "@/stores/notificationStore";
  import { createEventDispatcher } from "svelte";

  const dispatch = createEventDispatcher();

  export let imageType: "profile" | "banner" = "profile";

  export let allowUpload = false;

  let isUploading = false;

  function closeModal() {
    isPreviewModalOpen.set(false);
  }

  function handleBackdropClick(event) {
    if (event.target === event.currentTarget) {
      closeModal();
    }
  }

  function handleKeydown(event) {
    if (event.key === "Escape") {
      closeModal();
    }
  }

  async function handleFileSelected(event) {
    const file = event.detail.file;
    if (!file) return;

    try {
      isUploading = true;

      const bucketName = imageType === "profile" ? "profiles" : "banners";

      const uploadedUrl = await uploadFile(file, bucketName);

      if (uploadedUrl) {
        previewModalImage.set(uploadedUrl);

        notificationStore.success(
          `${imageType === "profile" ? "Profile picture" : "Banner"} uploaded successfully`
        );

        dispatch("imageUploaded", { imageUrl: uploadedUrl, imageType });
      } else {
        throw new Error(`Failed to upload ${imageType} image`);
      }
    } catch (error) {
      notificationStore.error(`Failed to upload image: ${error.message}`);
    } finally {
      isUploading = false;
    }
  }
</script>

{#if $isPreviewModalOpen}
  <div
    class="image-preview-modal-backdrop"
    on:click={handleBackdropClick}
    on:keydown={handleKeydown}
    role="dialog"
    aria-modal="true"
    tabindex="-1"
    transition:fade={{ duration: 200 }}
  >
    <div
      class="image-preview-container"
      transition:scale={{ duration: 300, start: 0.8 }}
    >
      <button
        type="button"
        class="close-button"
        on:click={closeModal}
        aria-label="Close preview"
      >
        ✕
      </button>
      {#if $previewModalImage}
        <div class="image-wrapper">
          <img src={$previewModalImage} alt="Preview" class="preview-image" />

          <!-- Upload new image button overlay - only visible in edit mode -->
          {#if allowUpload}
            <div class="upload-overlay">
              <FileUploader
                accept="image/*"
                maxSize={5 * 1024 * 1024}
                buttonText={isUploading ? "Uploading..." : "Change Image"}
                buttonClass="upload-overlay-btn"
                disabled={isUploading}
                on:fileSelected={handleFileSelected}
              />
            </div>
          {/if}
        </div>
      {:else}
        <p class="no-image">No image to display</p>
      {/if}
    </div>
  </div>
{/if}

<style>
  .image-preview-modal-backdrop {
    position: fixed;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background-color: rgba(0, 0, 0, 0.9);
    display: flex;
    justify-content: center;
    align-items: center;
    z-index: 9999;
    padding: 20px;
    box-sizing: border-box;
  }
  .image-preview-container {
    position: relative;
    max-width: 95%;
    max-height: 95%;
    background-color: transparent;
    box-shadow: 0 4px 20px rgba(0, 0, 0, 0.3);
  }
  .preview-image {
    display: block;
    max-width: 100%;
    max-height: 95vh;
    min-height: 60vh;
    min-width: 300px;
    object-fit: contain;
    border-radius: 4px;
    box-shadow: 0 5px 30px rgba(0, 0, 0, 0.5);
    transition: transform 0.3s ease;
  }
  .image-wrapper {
    display: flex;
    justify-content: center;
    align-items: center;
    width: 100%;
    height: 100%;
    min-width: 400px;
    min-height: 400px;
    padding: 5px;
    background-color: transparent;
    border-radius: 8px;
    overflow: hidden;
    position: relative;
  }
  .close-button {
    position: absolute;
    top: -45px;
    right: -5px;
    background: rgba(0, 0, 0, 0.6);
    border: 2px solid rgba(255, 255, 255, 0.5);
    color: white;
    font-size: 28px;
    cursor: pointer;
    width: 40px;
    height: 40px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 0;
    line-height: 1;
    z-index: 10000;
    transition:
      background-color 0.2s,
      transform 0.2s;
  }

  .close-button:hover {
    background-color: rgba(29, 161, 242, 0.8);
    transform: scale(1.1);
  }
  /* Upload overlay styles */
  .upload-overlay {
    position: absolute;
    bottom: 20px;
    left: 50%;
    transform: translateX(-50%);
    opacity: 0;
    transition: opacity 0.3s ease;
    z-index: 10001;
  }

  .image-wrapper:hover .upload-overlay {
    opacity: 1;
  }

  .upload-overlay-btn {
    background-color: rgba(29, 161, 242, 0.9) !important;
    padding: 12px 24px !important;
    border-radius: 30px !important;
    font-weight: bold !important;
    box-shadow: 0 4px 15px rgba(0, 0, 0, 0.4) !important;
    transition:
      transform 0.2s ease,
      background-color 0.2s ease !important;
  }

  .upload-overlay-btn:hover {
    transform: translateY(-2px) !important;
    background-color: rgba(29, 161, 242, 1) !important;
  }

  .no-image {
    color: white;
    padding: 20px;
    text-align: center;
  }
</style>
