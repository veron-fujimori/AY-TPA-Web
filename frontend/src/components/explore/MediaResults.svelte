<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import LoadingSpinner from "@/components/common/LoadingSpinner.svelte";
  import type { MediaItem } from "../../types/explore";

  export let media: MediaItem[] = [];
  export let loading: boolean = false;
  export let searchQuery: string = "";
  export let loadingMore: boolean = false;

  const dispatch = createEventDispatcher<{
    navigateToThread: { threadId: string };
  }>();

  function navigateToThread(threadId: string) {
    dispatch("navigateToThread", { threadId });
  }

  function handleKeydown(event: KeyboardEvent, threadId: string) {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      navigateToThread(threadId);
    }
  }
</script>

<div class="media-results">
  {#if loading && media.length === 0}
    <div class="loading-container">
      <LoadingSpinner />
    </div>
  {:else if media.length > 0}
    <div class="media-grid">
      {#each media as item (item.id || item.url)}
        <div
          class="media-item"
          on:click={() => navigateToThread(item.threadId)}
          on:keydown={(e) => handleKeydown(e, item.threadId)}
          role="button"
          tabindex="0"
        >
          {#if item.type === "image"}
            <img
              src={item.url}
              alt="Media content"
              class="media-content"
              loading="lazy"
            />
          {:else if item.type === "video"}
            <video class="media-content" poster={item.thumbnail}>
              <source src={item.url} type="video/mp4" />
              <track kind="captions" srclang="en" label="English captions" />
            </video>
            <div class="video-overlay">
              <svg
                class="play-icon"
                width="32"
                height="32"
                viewBox="0 0 24 24"
                fill="white"
              >
                <path d="M8 5v14l11-7z" />
              </svg>
            </div>
          {:else if item.type === "gif"}
            <img
              src={item.url}
              alt="GIF content"
              class="media-content"
              loading="lazy"
            />
            <div class="gif-label">GIF</div>
          {/if}
          <div class="media-author">
            <span>@{item.author.username}</span>
          </div>
        </div>
      {/each}
    </div>

    {#if loadingMore}
      <div class="loading-more">
        <LoadingSpinner />
      </div>
    {/if}
  {:else}
    <div class="empty-content">
      <p>No media found for "{searchQuery}"</p>
    </div>
  {/if}
</div>

<style>
  .media-results {
    background: var(--background-secondary);
    border-radius: 12px;
    padding: 16px;
  }

  .loading-container {
    display: flex;
    justify-content: center;
    padding: 40px 0;
  }

  .empty-content {
    padding: 32px;
    text-align: center;
    color: var(--text-secondary);
  }

  .media-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
    gap: 12px;
  }

  .media-item {
    position: relative;
    aspect-ratio: 1 / 1;
    border-radius: 8px;
    overflow: hidden;
    cursor: pointer;
  }

  .media-content {
    width: 100%;
    height: 100%;
    object-fit: cover;
    transition: transform 0.3s;
  }

  .media-item:hover .media-content {
    transform: scale(1.05);
  }

  .video-overlay {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    display: flex;
    justify-content: center;
    align-items: center;
    background: rgba(0, 0, 0, 0.3);
  }

  .play-icon {
    filter: drop-shadow(0 0 2px rgba(0, 0, 0, 0.5));
  }

  .gif-label {
    position: absolute;
    top: 8px;
    left: 8px;
    background: rgba(0, 0, 0, 0.6);
    color: white;
    padding: 2px 6px;
    border-radius: 4px;
    font-size: 12px;
    font-weight: 600;
  }

  .media-author {
    position: absolute;
    bottom: 0;
    left: 0;
    right: 0;
    padding: 8px;
    background: linear-gradient(transparent, rgba(0, 0, 0, 0.7));
    color: white;
    font-size: 12px;
  }

  .loading-more {
    display: flex;
    justify-content: center;
    padding: 20px 0;
    margin-top: 16px;
  }
</style>
