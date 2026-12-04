<script lang="ts">
  import { onMount } from "svelte";
  import Thread from "@/components/home/main-side/Thread.svelte";
  import LoadingSkeleton from "@/components/shared/LoadingSkeleton.svelte";
  import { fetchThreads, fetchThreadDetail } from "@/services/threadApi";
  import type { ThreadData } from "@/lib/types/thread";
  import { createEventDispatcher } from "svelte";
  const props = $props<{
    feedType: "for-you" | "following";
  }>();

  let threads = $state<ThreadData[]>([]);
  let isLoading = $state(false);
  let isLoadingInitial = $state(true);
  let hasMore = $state(true);
  let currentPage = $state(1);
  let error = $state<string | null>(null);
  let currentFetchId: number = 0;
  let isPreloading = $state(false);
  let scrollContainer: HTMLElement | null = null;
  const dispatch = createEventDispatcher<{
    mediaOpen: { mediaUrls: string[]; startIndex: number; thread?: ThreadData };
  }>();

  let prevFeedType: string | null = null;
  $effect(() => {
    if (
      prevFeedType !== null &&
      props.feedType &&
      props.feedType !== prevFeedType
    ) {
      restartFeed();
    }

    prevFeedType = props.feedType;
  });

  $effect(() => {
    if (isLoadingInitial) {
      const timer = setTimeout(() => {}, 5000);

      return () => clearTimeout(timer);
    }
  });
  function restartFeed() {
    threads = [];
    currentPage = 1;
    hasMore = true;
    error = null;
    isLoadingInitial = true;
    currentFetchId++;
    loadMoreThreads(true);
  }
  async function loadMoreThreads(isInitialLoad = false) {
    const fetchId = ++currentFetchId;

    let safetyTimeout: number | null = null;

    if (isLoading) {
      return;
    }

    if (isInitialLoad) {
      currentPage = 1;
      hasMore = true;
    }

    isLoading = true;
    if (isInitialLoad) {
      isLoadingInitial = true;
      threads = [];

      safetyTimeout = window.setTimeout(() => {
        if (isLoadingInitial && fetchId === currentFetchId) {
          isLoadingInitial = false;
          isLoading = false;
        }
      }, 10000);
    }

    error = null;

    try {
      const response = await fetchThreads(props.feedType, currentPage, 20);

      if (safetyTimeout) {
        clearTimeout(safetyTimeout);
        safetyTimeout = null;
      }
      if (fetchId !== currentFetchId) {
        return;
      }

      if (isInitialLoad) {
        isLoadingInitial = false;
      }

      if (response && response.threads && response.threads.length > 0) {
        const newThreads = response.threads.filter(
          (newThread) =>
            !threads.some(
              (existingThread) => existingThread.id === newThread.id
            )
        );

        if (newThreads.length > 0) {
          threads = isInitialLoad ? newThreads : [...threads, ...newThreads];
          hasMore = response.hasMore !== false;

          currentPage++;
        } else {
          hasMore = false;
        }
      } else {
        if (isInitialLoad) {
          threads = [];
        }
        hasMore = false;
      }
    } catch (err: any) {
      error =
        err.message ||
        `Failed to load ${props.feedType} feed. Please try again.`;
      hasMore = false;
      if (isInitialLoad) {
        threads = [];
        isLoadingInitial = false;
      }
    } finally {
      if (safetyTimeout) {
        clearTimeout(safetyTimeout);
      }

      if (fetchId === currentFetchId) {
        isLoading = false;
      }
    }
  }
  export async function prependNewThread(createdEventData: {
    threadId: string;
    message?: string;
  }) {
    const newThreadId = createdEventData?.threadId;
    if (!newThreadId) return;

    if (threads.some((t) => t.id === newThreadId)) return;

    isPreloading = true;
    try {
      const fetchedThreadData = await fetchThreadDetail(newThreadId);
      if (fetchedThreadData) {
        if (!threads.some((t) => t.id === fetchedThreadData.id)) {
          threads = [fetchedThreadData, ...threads];
        }
      }
    } catch (error) {
    } finally {
      isPreloading = false;
    }
  }

  export function updateThread(threadId: string, updates: Partial<ThreadData>) {
    threads = threads.map((thread) =>
      thread.id === threadId ? { ...thread, ...updates } : thread
    );
  }
  function handleThreadDelete(event: CustomEvent<{ threadId: string }>) {
    const idToDelete = event.detail.threadId;
    if (!idToDelete) return;
    threads = threads.filter((t) => t.id !== idToDelete);
  }
  function forwardMediaOpen(
    event: CustomEvent<{
      mediaUrls: string[];
      startIndex: number;
      thread?: ThreadData;
    }>
  ) {
    dispatch("mediaOpen", event.detail);
  }
  function handleLikeUpdated(
    event: CustomEvent<{
      threadId: string;
      isLiked: boolean;
      likeCount: number;
    }>
  ) {
    const { threadId, isLiked, likeCount } = event.detail;
    threads = threads.map((thread) =>
      thread.id === threadId ? { ...thread, isLiked, likeCount } : thread
    );
  }
  function handleRepostUpdated(
    event: CustomEvent<{
      threadId: string;
      isReposted: boolean;
      repostCount: number;
    }>
  ) {
    const { threadId, isReposted, repostCount } = event.detail;
    threads = threads.map((thread) => {
      if (thread.id === threadId) {
        return { ...thread, isReposted, repostCount };
      }
      return thread;
    });
  }
  function handleBookmarkUpdated(
    event: CustomEvent<{
      threadId: string;
      isBookmarked: boolean;
      bookmarkCount: number;
    }>
  ) {
    const { threadId, isBookmarked, bookmarkCount } = event.detail;
    threads = threads.map((thread) => {
      if (thread.id === threadId) {
        return { ...thread, isBookmarked, bookmarkCount };
      }
      return thread;
    });
  }
  onMount(() => {
    if (threads.length === 0 && !isLoading) {
      loadMoreThreads(true);
    }

    scrollContainer = document.querySelector(
      ".main-content-area"
    ) as HTMLElement;
    if (!scrollContainer) {
      scrollContainer = document.documentElement;
    }

    const handleScroll = () => {
      if (isLoading) {
        return;
      }

      const isDocumentElement = scrollContainer === document.documentElement;

      const scrollHeight = isDocumentElement
        ? document.documentElement.scrollHeight
        : scrollContainer!.scrollHeight;
      const scrollTop = isDocumentElement
        ? window.pageYOffset || document.documentElement.scrollTop
        : scrollContainer!.scrollTop;
      const clientHeight = isDocumentElement
        ? window.innerHeight
        : scrollContainer!.clientHeight;

      if (
        scrollTop + clientHeight >= scrollHeight * 0.8 &&
        hasMore &&
        !isLoading
      ) {
        loadMoreThreads();
      }
    };

    const handleThreadCreatedFromModal = (event: CustomEvent) => {
      if (event.detail && event.detail.threadId) {
        prependNewThread(event.detail);
      }
    };

    const handleThreadDeleted = (event: CustomEvent) => {
      if (event.detail && event.detail.threadId) {
        const threadIdToDelete = event.detail.threadId;
        threads = threads.filter((thread) => thread.id !== threadIdToDelete);
      }
    };

    window.addEventListener(
      "threadCreatedFromModal",
      handleThreadCreatedFromModal as EventListener
    );
    window.addEventListener(
      "threadDeleted",
      handleThreadDeleted as EventListener
    );

    if (scrollContainer === document.documentElement) {
      window.addEventListener("scroll", handleScroll, { passive: true });
    } else {
      scrollContainer.addEventListener("scroll", handleScroll, {
        passive: true,
      });
    }

    return () => {
      if (scrollContainer === document.documentElement) {
        window.removeEventListener("scroll", handleScroll);
      } else {
        scrollContainer?.removeEventListener("scroll", handleScroll);
      }
      window.removeEventListener(
        "threadCreatedFromModal",
        handleThreadCreatedFromModal as EventListener
      );
      window.removeEventListener(
        "threadDeleted",
        handleThreadDeleted as EventListener
      );
      currentFetchId++;
    };
  });
</script>

<div
  class="thread-list-container"
  id="{props.feedType}-feed-list"
  aria-busy={isLoading}
>
  {#if isLoadingInitial}
    <div class="skeletons-initial-load" aria-label="Loading threads...">
      {#each { length: 5 } as _, i}
        <div class="skeleton-wrapper" style:animation-delay="{i * 0.12}s">
          <LoadingSkeleton variant="thread" showMedia={i % 2 === 0} />
        </div>
      {/each}
    </div>
  {:else if error && threads.length === 0}
    <div class="message error-message initial-error">
      <span role="img" aria-label="warning" style="font-size: 1.5em;">⚠️</span>
      <p><strong>Oops! Could not load the feed.</strong></p>
      <p>{error}</p>
      <button
        type="button"
        class="retry-button"
        onclick={() => loadMoreThreads(true)}
        disabled={isLoading}
      >
        {#if isLoading}
          Checking...
        {:else}
          Try Again
        {/if}
      </button>
    </div>
  {:else}
    {#if threads.length > 0}
      {#each threads as thread, i (thread.id)}
        <Thread
          {thread}
          on:delete={handleThreadDelete}
          on:mediaOpen={forwardMediaOpen}
          on:likeUpdated={handleLikeUpdated}
          on:repostUpdated={handleRepostUpdated}
          on:bookmarkUpdated={handleBookmarkUpdated}
        />
      {/each}
    {:else if !isLoading && !error}
      <div class="message empty-feed">
        {#if props.feedType === "following"}
          <h3>It's quiet here...</h3>
          <p>Threads from accounts you follow will show up here.</p>
        {:else if props.feedType === "for-you"}
          <h3>Welcome!</h3>
          <p>Your feed is empty for now. Follow people or create a thread!</p>
        {/if}
      </div>
    {/if}

    {#if isLoading && !isLoadingInitial}
      <div class="loading-more" aria-label="Loading more threads...">
        <LoadingSkeleton />
      </div>
    {/if}
    {#if error && threads.length > 0}
      <div class="message error-message bottom-error">
        <p>Could not load more: {error}</p>
        <button
          type="button"
          class="retry-button"
          onclick={() => loadMoreThreads()}
          disabled={isLoading}
        >
          {#if isLoading}
            Retrying...
          {:else}
            Retry
          {/if}
        </button>
      </div>
    {/if}
  {/if}
</div>

<style lang="scss">
  .thread-list-container {
    display: flex;
    flex-direction: column;
    min-height: 300px;
    position: relative;
  }

  .skeletons-initial-load {
    padding-top: 1rem;
  }

  .skeleton-wrapper {
    opacity: 0;
    animation:
      fadeIn 0.6s ease-out forwards,
      pulse 1.5s ease-in-out infinite;
    border-bottom: 1px solid var(--border-primary);
    margin-bottom: 12px;
    padding-bottom: 12px;
    &:last-child {
      border-bottom: none;
    }
  }

  @keyframes fadeIn {
    0% {
      opacity: 0;
      transform: translateY(10px);
    }
    100% {
      opacity: 1;
      transform: translateY(0);
    }
  }

  @keyframes pulse {
    0% {
      opacity: 0.6;
    }
    50% {
      opacity: 0.9;
    }
    100% {
      opacity: 0.6;
    }
  }

  .loading-more {
    opacity: 0.9;
    padding: 1rem 0;
    margin-top: 1rem;
    display: flex;
    justify-content: center;
    border-top: 1px solid var(--border-secondary);
    animation: pulseSubtle 1.5s ease-in-out infinite;
  }

  @keyframes pulseSubtle {
    0% {
      opacity: 0.7;
    }
    50% {
      opacity: 0.9;
    }
    100% {
      opacity: 0.7;
    }
  }
  .message {
    padding: 2rem 1.5rem;
    text-align: center;
    color: var(--text-secondary);
    font-size: 0.95rem;
    border-top: 1px solid var(--border-secondary);
    margin-top: 1.5rem;
    line-height: 1.5;
    h3 {
      margin-top: 0;
      margin-bottom: 0.5rem;
      color: var(--text-primary);
      font-size: 1.2rem;
      font-weight: 700;
    }
    p {
      margin-bottom: 1rem;
      max-width: 400px;
      margin-left: auto;
      margin-right: auto;
    }
    button {
      margin-top: 0.5rem;
    }
  }
  .empty-feed {
    border-top: none;
    margin-top: 3rem;
  }

  .error-message {
    color: var(--error-color, #dc3545);
    border-color: var(--error-color-border, rgba(220, 53, 69, 0.4));
    background-color: var(--error-color-bg, rgba(220, 53, 69, 0.05));
    border-radius: var(--border-radius-medium);
    margin: 1rem;
    border-style: solid;
    p {
      color: inherit;
      margin-bottom: 0.5rem;
      max-width: none;
    }
    strong {
      display: block;
      margin-bottom: 0.5rem;
      font-size: 1.1em;
    }
  }
  .initial-error {
    margin: 2rem 1rem;
  }
  .bottom-error {
    margin: 1.5rem 0 0 0;
    padding: 1rem 1.5rem;
    border-radius: 0;
    border-left: none;
    border-right: none;
    border-bottom: none;
    border-top-style: dashed;
  }

  .retry-button {
    padding: 0.5rem 1rem;
    font-size: 0.9rem;
    font-weight: 600;
    border: 1px solid var(--text-accent);
    color: var(--text-accent);
    background-color: transparent;
    border-radius: 99px;
    cursor: pointer;
    transition:
      background-color 0.2s,
      color 0.2s;
    &:hover:not(:disabled) {
      background-color: var(--text-accent-hover-bg, rgba(29, 161, 242, 0.1));
    }
    &:active:not(:disabled) {
      background-color: var(--text-accent-active-bg, rgba(29, 161, 242, 0.2));
    }
    &:disabled {
      opacity: 0.6;
      cursor: not-allowed;
    }
  }
</style>
