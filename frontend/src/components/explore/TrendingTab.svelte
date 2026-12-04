<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import LoadingSpinner from "@/components/common/LoadingSpinner.svelte";
  import Thread from "@/components/home/main-side/Thread.svelte";
  import type { TrendingHashtag } from "../../types/explore";
  import type { ThreadData } from "../../lib/types/thread";

  export let trendingHashtags: TrendingHashtag[] = [];
  export let trendingLoading: boolean = false;
  export let hashtagThreads: ThreadData[] = [];
  export let selectedHashtag: string = "";
  export let hashtagLoading: boolean = false;

  const dispatch = createEventDispatcher<{
    hashtagClick: { hashtag: string };
    navigateToThread: { threadId: string };
    backToTrending: void;
    likeUpdated: { threadId: string; isLiked: boolean; likeCount: number };
    repostUpdated: {
      threadId: string;
      isReposted: boolean;
      repostCount: number;
    };
    bookmarkUpdated: {
      threadId: string;
      isBookmarked: boolean;
      bookmarkCount: number;
    };
    replied: { threadId: string };
  }>();
  function handleHashtagClick(hashtag: string) {
    dispatch("hashtagClick", { hashtag });
  }

  function backToTrending() {
    dispatch("backToTrending");
  }
</script>

<div class="trending-content">
  {#if selectedHashtag}
    <!-- Hashtag Threads View -->
    <div class="hashtag-threads">
      <div class="hashtag-header">
        <button type="button" class="back-btn" on:click={backToTrending}>
          <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
            <path
              d="M20 11H7.83l5.59-5.59L12 4l-8 8 8 8 1.42-1.41L7.83 13H20v-2z"
            />
          </svg>
          Back
        </button>
        <h2>#{selectedHashtag}</h2>
      </div>

      {#if hashtagLoading}
        <div class="loading-container">
          <LoadingSpinner />
        </div>
      {:else if hashtagThreads && hashtagThreads.length > 0}
        <div class="threads-list">
          {#each hashtagThreads as thread (thread.id)}
            <Thread
              {thread}
              disableNavigation={true}
              on:likeUpdated={(event) => dispatch("likeUpdated", event.detail)}
              on:repostUpdated={(event) =>
                dispatch("repostUpdated", event.detail)}
              on:bookmarkUpdated={(event) =>
                dispatch("bookmarkUpdated", event.detail)}
              on:replied={(event) => dispatch("replied", event.detail)}
            />
          {/each}
        </div>
      {:else}
        <div class="empty-content">
          <p>No threads found for this hashtag.</p>
        </div>
      {/if}
    </div>
  {:else}
    <!-- Trending Hashtags List -->
    <div class="trending-hashtags">
      <h2>Trending Hashtags</h2>
      {#if trendingLoading}
        <div class="loading-container">
          <LoadingSpinner />
        </div>
      {:else if trendingHashtags && trendingHashtags.length > 0}
        <div class="hashtags-list">
          {#each trendingHashtags as hashtag, index (hashtag.tag)}
            <button
              type="button"
              class="hashtag-item"
              on:click={() => handleHashtagClick(hashtag.tag)}
            >
              <div class="hashtag-rank">#{index + 1}</div>
              <div class="hashtag-info">
                <div class="hashtag-name">#{hashtag.tag}</div>
                <div class="hashtag-stats">{hashtag.threadCount} threads</div>
              </div>
              <svg
                class="chevron-icon"
                width="20"
                height="20"
                viewBox="0 0 24 24"
                fill="currentColor"
              >
                <path d="M10 6L8.59 7.41 13.17 12l-4.58 4.59L10 18l6-6z" />
              </svg>
            </button>
          {/each}
        </div>
      {:else}
        <div class="empty-content">
          <p>No trending hashtags found.</p>
        </div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .trending-content {
    background: var(--background-secondary);
    border-radius: 12px;
    padding: 16px;
  }

  h2 {
    margin-top: 0;
    margin-bottom: 16px;
    font-size: 24px;
    color: var(--text-primary);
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

  /* Trending Hashtags */
  .hashtags-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .hashtag-item {
    display: flex;
    align-items: center;
    background: var(--background-primary);
    border: 1px solid var(--border-color);
    border-radius: 8px;
    padding: 16px;
    text-align: left;
    cursor: pointer;
    transition: all 0.2s;
  }

  .hashtag-item:hover {
    background: var(--background-hover);
  }

  .hashtag-rank {
    font-size: 18px;
    font-weight: 700;
    color: var(--accent-color);
    width: 40px;
  }

  .hashtag-info {
    flex: 1;
  }

  .hashtag-name {
    font-weight: 600;
    font-size: 16px;
    color: var(--text-primary);
  }

  .hashtag-stats {
    font-size: 14px;
    color: var(--text-secondary);
    margin-top: 4px;
  }

  .chevron-icon {
    color: var(--text-secondary);
  }

  /* Hashtag Threads */
  .hashtag-header {
    display: flex;
    align-items: center;
    gap: 16px;
    margin-bottom: 20px;
  }

  .back-btn {
    display: flex;
    align-items: center;
    gap: 4px;
    background: none;
    border: none;
    color: var(--text-primary);
    font-weight: 600;
    padding: 8px 12px;
    border-radius: 16px;
    cursor: pointer;
    transition: background 0.2s;
  }

  .back-btn:hover {
    background: var(--background-hover);
  }
  .threads-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
</style>
