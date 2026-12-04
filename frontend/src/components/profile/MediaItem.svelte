<script lang="ts">
  import { createEventDispatcher } from "svelte";

  export let item;

  const dispatch = createEventDispatcher();

  function getFileExtensionFromUrl(url: string): string {
    try {
      const urlObject = new URL(url);
      const pathname = urlObject.pathname;
      const parts = pathname.split(".");
      return parts.length > 1 ? parts[parts.length - 1].toLowerCase() : "";
    } catch {
      const parts = url.split(".");
      const extension =
        parts.length > 1 ? parts[parts.length - 1].toLowerCase() : "";

      return extension.split("?")[0].split("#")[0];
    }
  }

  function isVideoFile(url: string): boolean {
    if (!url) return false;
    const ext = getFileExtensionFromUrl(url);
    const videoExtensions = [
      "mp4",
      "mov",
      "webm",
      "avi",
      "mkv",
      "flv",
      "wmv",
      "m4v",
    ];
    return videoExtensions.includes(ext);
  }

  function isImageFile(url: string): boolean {
    if (!url) return false;
    const ext = getFileExtensionFromUrl(url);
    const imageExtensions = [
      "jpeg",
      "jpg",
      "png",
      "gif",
      "webp",
      "avif",
      "svg",
      "bmp",
      "tiff",
      "ico",
    ];
    return imageExtensions.includes(ext);
  }

  $: isImage = item.mediaUrl && isImageFile(item.mediaUrl);
  $: isVideo = item.mediaUrl && isVideoFile(item.mediaUrl);
  $: isGif = item.mediaUrl && getFileExtensionFromUrl(item.mediaUrl) === "gif";

  $: timestamp = item.createdAt
    ? new Date(item.createdAt).toLocaleDateString()
    : "";
  function handleClick() {
    dispatch("click", { threadId: item.threadId });
  }

  function handleKeyDown(e) {
    if (e.key === "Enter" || e.key === " ") {
      handleClick();
    }
  }

  function handleImageError(event) {
    console.error("Media failed to load:", {
      mediaUrl: item.mediaUrl,
      threadId: item.threadId,
      event: event,
      error: event.target?.error || "Unknown error",
    });
  }

  function handleImageLoad(event) {
    console.log("Media loaded successfully:", {
      mediaUrl: item.mediaUrl,
      threadId: item.threadId,
    });
  }
</script>

<div
  class="media-item"
  on:click={handleClick}
  on:keydown={handleKeyDown}
  role="button"
  tabindex="0"
>
  {#if isImage}
    <img
      src={item.mediaUrl}
      alt={item.description || "Media content"}
      loading="lazy"
      class="media-content"
    />
  {:else if isVideo}
    <div class="video-container">
      <video>
        <source
          src={item.mediaUrl}
          type="video/{item.mediaUrl.split('.').pop()}"
        />
      </video>
      <div class="play-icon">
        <svg viewBox="0 0 24 24" fill="white" width="24" height="24">
          <path d="M8 5v14l11-7z" />
        </svg>
      </div>
    </div>
  {/if}

  <div class="media-overlay">
    {#if item.threadContent}
      <p class="thread-excerpt">
        {item.threadContent.substring(0, 50)}{item.threadContent.length > 50
          ? "..."
          : ""}
      </p>
    {/if}

    {#if isGif}
      <span class="gif-badge">GIF</span>
    {/if}
  </div>
</div>

<style lang="scss">
  .media-item {
    position: relative;
    width: 100%;
    padding-top: 100%; /* 1:1 aspect ratio */
    overflow: hidden;
    background-color: var(--color-background-secondary, #f5f5f5);
    cursor: pointer;
    border-radius: 4px;
    transition:
      transform 0.2s ease,
      box-shadow 0.2s ease;

    &:hover {
      transform: scale(1.02);
      box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);

      .media-overlay {
        opacity: 1;
      }
    }

    &:focus {
      outline: 2px solid var(--color-primary, #007acc);
      outline-offset: 2px;
    }

    @media (max-width: 768px) {
      border-radius: 2px;

      &:hover {
        transform: none;
        box-shadow: none;
      }
    }
  }

  .media-content {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .video-container {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;

    video {
      width: 100%;
      height: 100%;
      object-fit: cover;
    }
    .play-icon {
      position: absolute;
      top: 50%;
      left: 50%;
      transform: translate(-50%, -50%);
      width: 48px;
      height: 48px;
      background-color: rgba(0, 0, 0, 0.8);
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;
      z-index: 2;
      transition: all 0.2s ease;

      svg {
        width: 20px;
        height: 20px;
        margin-left: 2px; /* Slight offset for visual balance */
      }

      @media (max-width: 768px) {
        width: 40px;
        height: 40px;

        svg {
          width: 16px;
          height: 16px;
        }
      }
    }
  }
  .media-overlay {
    position: absolute;
    bottom: 0;
    left: 0;
    right: 0;
    background: linear-gradient(
      to top,
      rgba(0, 0, 0, 0.8) 0%,
      rgba(0, 0, 0, 0.4) 60%,
      rgba(0, 0, 0, 0) 100%
    );
    padding: 12px 8px 8px;
    opacity: 0;
    transition: opacity 0.3s ease;

    @media (max-width: 768px) {
      opacity: 0.9;
      background: linear-gradient(
        to top,
        rgba(0, 0, 0, 0.7) 0%,
        rgba(0, 0, 0, 0) 100%
      );
    }

    .thread-excerpt {
      color: white;
      margin: 0;
      font-size: 12px;
      line-height: 1.3;
      overflow: hidden;
      text-overflow: ellipsis;
      display: -webkit-box;
      -webkit-line-clamp: 2;
      -webkit-box-orient: vertical;
      text-shadow: 0 1px 2px rgba(0, 0, 0, 0.7);

      @media (max-width: 768px) {
        font-size: 11px;
        -webkit-line-clamp: 1;
      }
    }

    .gif-badge {
      position: absolute;
      top: 8px;
      left: 8px;
      background-color: rgba(0, 0, 0, 0.8);
      color: white;
      padding: 3px 8px;
      border-radius: 6px;
      font-size: 11px;
      font-weight: 700;
      letter-spacing: 0.5px;
      text-transform: uppercase;

      @media (max-width: 768px) {
        font-size: 10px;
        padding: 2px 6px;
      }
    }
  }
</style>
