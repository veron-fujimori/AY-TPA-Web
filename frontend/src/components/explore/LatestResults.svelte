<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import LoadingSpinner from "@/components/common/LoadingSpinner.svelte";
  import Thread from "@/components/home/main-side/Thread.svelte";
  import type { ThreadData } from "../../lib/types/thread";

  export let loading: boolean = false;
  export let threads: ThreadData[] = [];
  export let searchQuery: string = "";
  export let loadingMore: boolean = false;

  const dispatch = createEventDispatcher<{
    navigateToThread: { threadId: string };
  }>();

  function navigateToThread(threadId: string) {
    dispatch("navigateToThread", { threadId });
  }
</script>

<div class="latest-results">
  {#if loading && threads.length === 0}
    <div class="loading-container">
      <LoadingSpinner />
    </div>
  {:else if threads.length > 0}
    <div class="threads-list">
      {#each threads as thread (thread.id)}
        <button
          type="button"
          on:click={() => navigateToThread(thread.id)}
          class="thread-wrapper"
        >
          <Thread {thread} />
        </button>
      {/each}
    </div>

    {#if loadingMore}
      <div class="loading-more">
        <LoadingSpinner />
      </div>
    {/if}
  {:else}
    <div class="empty-content">
      <p>No recent threads found for "{searchQuery}"</p>
    </div>
  {/if}
</div>

<style>
  .latest-results {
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

  .threads-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .thread-wrapper {
    width: 100%;
    background: var(--background-primary);
    border: 1px solid var(--border-color);
    border-radius: 8px;
    padding: 0;
    text-align: left;
    cursor: pointer;
    transition: all 0.2s;
    overflow: hidden;
  }

  .thread-wrapper:hover {
    background: var(--background-hover);
  }

  .loading-more {
    display: flex;
    justify-content: center;
    padding: 20px 0;
  }
</style>
