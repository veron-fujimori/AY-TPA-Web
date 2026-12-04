<script lang="ts">
  import { onMount } from "svelte";
  import { navigate } from "svelte-routing";
  import LeftSidebar from "@/components/home/left-side/LeftSidebar.svelte";
  import RightSidebar from "@/components/home/right-side/RightSidebar.svelte";
  import Thread from "@/components/home/main-side/Thread.svelte";
  import CreateReplyModal from "@/components/home/main-side/CreateReplyModal.svelte";
  import SendThreadModal from "@/components/home/main-side/SendThreadModal.svelte";
  import CreateReplyForm from "@/components/thread/CreateReplyForm.svelte";
  import LoadingSkeleton from "@/components/shared/LoadingSkeleton.svelte";
  import MediaOverlayView from "@/components/home/main-side/MediaOverlayView.svelte";

  import { fetchThreadDetail, fetchThreadReplies } from "@/services/threadApi";
  import {
    isReplyModalOpen,
    replyModalTargetThread,
    isSendThreadModalOpen,
    sendThreadModalTarget,
    isPreviewModalOpen,
    previewModalImage,
  } from "@/stores/uiStore";
  import { notificationStore } from "@/stores/notificationStore";
  import type { ThreadData } from "@/lib/types/thread";

  let isRightSidebarOpen = $state(false);
  let innerWidth = $state(0);

  const isMobile = $derived(innerWidth < 768);
  const isTablet = $derived(innerWidth >= 768 && innerWidth < 1024);
  const isDesktop = $derived(innerWidth >= 1024);

  const { params }: { params: { threadId?: string } } = $props();
  let threadId: string = $state(params?.threadId || "");
  let mainThread: ThreadData | null = $state(null);

  $effect(() => {
    if (params?.threadId && params.threadId !== threadId) {
      threadId = params.threadId;

      replies = [];
      currentPage = 1;
      hasMoreReplies = true;
      replyCount = 0;

      loadThreadDetail();
    }
  });

  let replies: ThreadData[] = $state([]);
  let isLoading = $state(true);
  let isLoadingReplies = $state(false);
  let error: string | null = $state(null);
  let currentPage = $state(1);
  let hasMoreReplies = $state(true);
  let replyCount = $state(0);

  let isMediaOverlayOpen = $state(false);
  let mediaOverlayUrls: string[] = $state([]);
  let mediaOverlayStartIndex = $state(0);
  let mediaOverlayThread: ThreadData | null = $state(null);

  async function loadThreadDetail() {
    if (!threadId) {
      error = "Thread ID is required";
      isLoading = false;
      return;
    }

    try {
      isLoading = true;
      error = null;

      const threadData = await fetchThreadDetail(threadId);

      if (threadData) {
        mainThread = threadData;
        replyCount = threadData.replyCount || 0;

        if (replyCount > 0) {
          await loadReplies(1, true);
        }
      } else {
        error = "Thread not found";
      }
    } catch (err: unknown) {
      error = (err as Error).message || "Failed to load thread";
    } finally {
      isLoading = false;
    }
  }

  async function loadReplies(page = 1, isInitial = false) {
    if (!threadId) return;

    try {
      if (isInitial) {
        isLoadingReplies = true;
      }

      const response = await fetchThreadReplies(threadId, page, 20);

      if (response.status === "success" && response.data) {
        const newReplies = response.data.replies || [];

        if (page === 1) {
          replies = newReplies;
        } else {
          replies = [...replies, ...newReplies];
        }

        hasMoreReplies = response.data.hasMore || false;
        currentPage = page;
      } else {
        if (page === 1) {
          replies = [];
        }
        hasMoreReplies = false;
      }
    } catch (err) {
      notificationStore.error("Failed to load replies", err);
      if (page === 1) {
        replies = [];
      }
      hasMoreReplies = false;
    } finally {
      if (isInitial) {
        isLoadingReplies = false;
      }
    }
  }

  function loadMoreReplies() {
    if (!isLoadingReplies && hasMoreReplies) {
      loadReplies(currentPage + 1);
    }
  }
  function goBack() {
    window.history.back();
  }

  function toggleRightSidebar(event: MouseEvent) {
    event.preventDefault();
    event.stopPropagation();
    isRightSidebarOpen = !isRightSidebarOpen;
  }

  function closeRightSidebar(event?: MouseEvent) {
    if (event) {
      event.preventDefault();
      event.stopPropagation();
    }
    isRightSidebarOpen = false;
  }

  function handleOutsideClick(event: MouseEvent) {
    if (!isRightSidebarOpen) return;

    const target = event.target as HTMLElement;
    if (
      !target.closest(".right-sidebar-wrapper") &&
      !target.closest(".hamburger-menu-btn")
    ) {
      closeRightSidebar();
    }
  }

  function handleReplyModalClose() {
    isReplyModalOpen.set(false);
    replyModalTargetThread.set(null);
  }
  function handleReplyCreated(
    event: CustomEvent<{ parentThreadId: string; replyCount?: number }>
  ) {
    const { parentThreadId, replyCount: newReplyCount } = event.detail;

    if (newReplyCount !== undefined) {
      replyCount = newReplyCount;
    } else {
      replyCount = replyCount + 1;
    }

    if (mainThread && mainThread.id === parentThreadId) {
      mainThread = { ...mainThread, replyCount, hasReplied: true };
    }

    loadReplies(1, true);

    handleReplyModalClose();
  }

  function handleInlineReplyCreated(
    event: CustomEvent<{
      parentThreadId: string;
      replyId: string;
      replyCount?: number;
    }>
  ) {
    const { parentThreadId, replyId, replyCount: newReplyCount } = event.detail;

    if (newReplyCount !== undefined) {
      replyCount = newReplyCount;
    } else {
      replyCount = replyCount + 1;
    }

    if (mainThread && mainThread.id === parentThreadId) {
      mainThread = { ...mainThread, replyCount, hasReplied: true };
    }

    loadReplies(1, true);
  }

  function handleSendModalClose() {
    isSendThreadModalOpen.set(false);
    sendThreadModalTarget.set(null);
  }

  function handleThreadSent(
    event: CustomEvent<{ threadId: string; recipientId: string }>
  ) {
    console.log(
      `Thread ${event.detail.threadId} sent to ${event.detail.recipientId}`
    );
    handleSendModalClose();
  }
  function handleMediaOpen(
    event: CustomEvent<{
      mediaUrls: string[];
      startIndex: number;
      thread?: ThreadData;
    }>
  ) {
    const { mediaUrls, startIndex, thread } = event.detail;
    mediaOverlayUrls = mediaUrls;
    mediaOverlayStartIndex = startIndex;
    mediaOverlayThread = thread || null;
    isMediaOverlayOpen = true;
  }
  function handleMediaOverlayClose() {
    isMediaOverlayOpen = false;
    mediaOverlayUrls = [];
    mediaOverlayStartIndex = 0;
    mediaOverlayThread = null;
  }

  function handleMediaOverlayLikeUpdated(
    event: CustomEvent<{
      threadId: string;
      isLiked: boolean;
      likeCount: number;
    }>
  ) {
    const { threadId: updatedThreadId, isLiked, likeCount } = event.detail;

    if (mainThread && mainThread.id === updatedThreadId) {
      mainThread = { ...mainThread, isLiked, likeCount };
    }

    replies = replies.map((reply) =>
      reply.id === updatedThreadId ? { ...reply, isLiked, likeCount } : reply
    );
  }

  function handleMediaOverlayRepostUpdated(
    event: CustomEvent<{
      threadId: string;
      isReposted: boolean;
      repostCount: number;
    }>
  ) {
    const { threadId: updatedThreadId, isReposted, repostCount } = event.detail;

    if (mainThread && mainThread.id === updatedThreadId) {
      mainThread = { ...mainThread, isReposted, repostCount };
    }

    replies = replies.map((reply) =>
      reply.id === updatedThreadId
        ? { ...reply, isReposted, repostCount }
        : reply
    );
  }

  function handleMediaOverlayBookmarkUpdated(
    event: CustomEvent<{
      threadId: string;
      isBookmarked: boolean;
      bookmarkCount: number;
    }>
  ) {
    const {
      threadId: updatedThreadId,
      isBookmarked,
      bookmarkCount,
    } = event.detail;

    if (mainThread && mainThread.id === updatedThreadId) {
      mainThread = { ...mainThread, isBookmarked, bookmarkCount };
    }

    replies = replies.map((reply) =>
      reply.id === updatedThreadId
        ? { ...reply, isBookmarked, bookmarkCount }
        : reply
    );
  }

  function handleLikeUpdate(
    event: CustomEvent<{
      threadId: string;
      isLiked: boolean;
      likeCount: number;
    }>
  ) {
    const { threadId: updatedThreadId, isLiked, likeCount } = event.detail;

    if (mainThread && mainThread.id === updatedThreadId) {
      mainThread = { ...mainThread, isLiked, likeCount };
    }

    replies = replies.map((reply) =>
      reply.id === updatedThreadId ? { ...reply, isLiked, likeCount } : reply
    );
  }

  function handleRepostUpdate(
    event: CustomEvent<{
      threadId: string;
      isReposted: boolean;
      repostCount: number;
    }>
  ) {
    const { threadId: updatedThreadId, isReposted, repostCount } = event.detail;

    if (mainThread && mainThread.id === updatedThreadId) {
      mainThread = { ...mainThread, isReposted, repostCount };
    }

    replies = replies.map((reply) =>
      reply.id === updatedThreadId
        ? { ...reply, isReposted, repostCount }
        : reply
    );
  }

  function handleBookmarkUpdate(
    event: CustomEvent<{
      threadId: string;
      isBookmarked: boolean;
      bookmarkCount: number;
    }>
  ) {
    const {
      threadId: updatedThreadId,
      isBookmarked,
      bookmarkCount,
    } = event.detail;

    if (mainThread && mainThread.id === updatedThreadId) {
      mainThread = { ...mainThread, isBookmarked, bookmarkCount };
    }

    replies = replies.map((reply) =>
      reply.id === updatedThreadId
        ? { ...reply, isBookmarked, bookmarkCount }
        : reply
    );
  }

  function handleThreadDelete(event: CustomEvent<{ threadId: string }>) {
    const { threadId: deletedThreadId } = event.detail;

    if (mainThread && mainThread.id === deletedThreadId) {
      notificationStore.success("Thread deleted");
      goBack();
      return;
    }

    replies = replies.filter((reply) => reply.id !== deletedThreadId);
    replyCount = Math.max(0, replyCount - 1);

    if (mainThread) {
      mainThread = { ...mainThread, replyCount };
    }
  }

  function handleReplyReplied(event: CustomEvent<{ threadId: string }>) {
    const { threadId: repliedThreadId } = event.detail;

    if (mainThread && mainThread.id === repliedThreadId) {
      mainThread = { ...mainThread, hasReplied: true };
    }

    replies = replies.map((reply) =>
      reply.id === repliedThreadId ? { ...reply, hasReplied: true } : reply
    );
  }
  let scrollContainer: HTMLElement | undefined = $state();

  function handleScroll() {
    if (!scrollContainer || isLoadingReplies || !hasMoreReplies) return;

    const { scrollTop, scrollHeight, clientHeight } = scrollContainer;

    if (scrollTop + clientHeight >= scrollHeight * 0.8) {
      loadMoreReplies();
    }
  }
  onMount(() => {
    loadThreadDetail();

    scrollContainer =
      (document.querySelector(".main-content-area") as HTMLElement) ||
      document.documentElement;

    const handleScrollThrottled = (() => {
      let timeout: number;
      return () => {
        if (timeout) return;
        timeout = window.setTimeout(() => {
          handleScroll();
          timeout = 0;
        }, 100);
      };
    })();

    if (scrollContainer) {
      scrollContainer.addEventListener("scroll", handleScrollThrottled, {
        passive: true,
      });
    }
    function handleResize() {
      innerWidth = window.innerWidth;
      if (!isTablet) {
        isRightSidebarOpen = false;
      }
    }

    innerWidth = window.innerWidth;
    window.addEventListener("resize", handleResize);

    return () => {
      if (scrollContainer) {
        scrollContainer.removeEventListener("scroll", handleScrollThrottled);
      }
      window.removeEventListener("resize", handleResize);
    };
  });
</script>

<svelte:head>
  <title>
    {mainThread ? `${mainThread.author.name} on AY Forum` : "Thread - AY Forum"}
  </title>
</svelte:head>

<svelte:window bind:innerWidth onclick={handleOutsideClick} />

<!-- Modals -->
<CreateReplyModal
  isOpen={$isReplyModalOpen}
  targetThreadForReply={$replyModalTargetThread}
  on:close={handleReplyModalClose}
  on:replyCreated={handleReplyCreated}
/>

<SendThreadModal on:close={handleSendModalClose} on:sent={handleThreadSent} />

<MediaOverlayView
  isOpen={isMediaOverlayOpen}
  mediaItems={mediaOverlayUrls}
  startIndex={mediaOverlayStartIndex}
  thread={mediaOverlayThread}
  on:close={handleMediaOverlayClose}
  on:likeUpdated={handleMediaOverlayLikeUpdated}
  on:repostUpdated={handleMediaOverlayRepostUpdated}
  on:bookmarkUpdated={handleMediaOverlayBookmarkUpdated}
/>

<!-- Layout Structure -->
<div class="authenticated-layout-container">
  <!-- Right Sidebar Overlay for Tablet -->
  {#if isTablet && isRightSidebarOpen}
    <div class="right-sidebar-overlay" onclick={closeRightSidebar}>
      <div
        class="right-sidebar-content"
        role="dialog"
        aria-modal="true"
        onclick={(e) => e.stopPropagation()}
        onkeydown={(e) => {
          if (e.key === "Escape") closeRightSidebar();
        }}
        tabindex="-1"
      >
        <RightSidebar />
      </div>
    </div>
  {/if}

  <aside class="left-sidebar-wrapper">
    <LeftSidebar />
  </aside>

  <main class="main-content-area">
    <!-- Header with back button -->
    <header class="thread-detail-header">
      <div class="header-content">
        <button
          type="button"
          class="back-btn"
          onclick={goBack}
          aria-label="Go back"
        >
          <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
            <path
              d="M20 11H7.83l5.59-5.59L12 4l-8 8 8 8 1.42-1.41L7.83 13H20v-2z"
            />
          </svg>
          Thread
        </button>

        <!-- Hamburger menu for tablet view (right sidebar) -->
        {#if isTablet}
          <button
            type="button"
            class="hamburger-menu-btn"
            onclick={toggleRightSidebar}
            aria-label="Toggle right sidebar"
            aria-expanded={isRightSidebarOpen}
          >
            <svg width="24" height="24" viewBox="0 0 24 24" fill="currentColor">
              <path d="M3 18h18v-2H3v2zm0-5h18v-2H3v2zm0-7v2h18V6H3z" />
            </svg>
          </button>
        {/if}
      </div>
    </header>

    <!-- Content -->
    <div class="thread-detail-content">
      {#if isLoading}
        <div class="loading-container">
          <LoadingSkeleton variant="thread" />
        </div>
      {:else if error}
        <div class="error-container">
          <h2>Oops! Something went wrong</h2>
          <p>{error}</p>
          <button type="button" class="retry-btn" onclick={loadThreadDetail}>
            Try Again
          </button>
        </div>
      {:else if mainThread}
        <!-- Main Thread -->
        <div class="main-thread-container">
          <Thread
            thread={mainThread}
            isDetailView={true}
            on:likeUpdated={handleLikeUpdate}
            on:repostUpdated={handleRepostUpdate}
            on:bookmarkUpdated={handleBookmarkUpdate}
            on:threadDeleted={handleThreadDelete}
            on:replied={handleReplyReplied}
            on:mediaOpen={handleMediaOpen}
          />
        </div>
        <!-- Reply Form -->
        <div class="reply-form-container">
          <!-- Enhanced Reply Form -->
          <CreateReplyForm
            parentThreadId={mainThread.id}
            on:replyCreated={handleInlineReplyCreated}
          />
        </div>

        <!-- Replies Section -->
        {#if replyCount > 0 || replies.length > 0}
          <div class="replies-section">
            <div class="replies-header">
              <h3>Replies ({replyCount})</h3>
            </div>
            {#if isLoadingReplies && replies.length === 0}
              <div class="loading-replies">
                <LoadingSkeleton variant="thread" />
                <LoadingSkeleton variant="thread" />
                <LoadingSkeleton variant="thread" />
              </div>
            {:else if replies.length > 0}
              <div class="replies-list">
                {#each replies as reply (reply.id)}
                  <div class="reply-item">
                    <Thread
                      thread={reply}
                      isDetailView={false}
                      on:likeUpdated={handleLikeUpdate}
                      on:repostUpdated={handleRepostUpdate}
                      on:bookmarkUpdated={handleBookmarkUpdate}
                      on:threadDeleted={handleThreadDelete}
                      on:replied={handleReplyReplied}
                      on:mediaOpen={handleMediaOpen}
                    />
                  </div>
                {/each}
              </div>
              {#if hasMoreReplies}
                <div class="load-more-container">
                  <button
                    type="button"
                    class="load-more-btn"
                    onclick={loadMoreReplies}
                    disabled={isLoadingReplies}
                  >
                    {#if isLoadingReplies}
                      Loading more replies...
                    {:else}
                      Load more replies
                    {/if}
                  </button>
                </div>
              {/if}{#if isLoadingReplies && replies.length > 0}
                <div class="loading-more-replies">
                  <LoadingSkeleton variant="thread" />
                  <LoadingSkeleton variant="thread" />
                </div>
              {/if}
            {:else if replyCount > 0}
              <div class="empty-replies">
                <p>No replies found. They might have been deleted.</p>
              </div>
            {/if}
          </div>
        {:else}
          <div class="no-replies">
            <p>No replies yet. Be the first to reply!</p>
          </div>
        {/if}
      {:else}
        <div class="not-found">
          <h2>Thread not found</h2>
          <p>This thread may have been deleted or doesn't exist.</p>
          <button type="button" class="back-btn" onclick={goBack}>
            Go back
          </button>
        </div>
      {/if}
    </div>
  </main>

  <aside class="right-sidebar-wrapper">
    <RightSidebar />
  </aside>
</div>

<style lang="scss">
  @import "@/styles/breakpoints.scss";
  .authenticated-layout-container {
    display: grid;
    grid-template-columns: 275px minmax(0, 1fr) 350px;
    max-width: 1300px;
    margin: 0 auto;
    height: 100vh;
    overflow: hidden;
    gap: 10px;
    position: relative;
  }

  .left-sidebar-wrapper,
  .main-content-area,
  .right-sidebar-wrapper {
    height: 100vh;
    overflow-y: auto;
    scrollbar-width: none;
    -ms-overflow-style: none;
  }

  .left-sidebar-wrapper::-webkit-scrollbar,
  .main-content-area::-webkit-scrollbar,
  .right-sidebar-wrapper::-webkit-scrollbar {
    display: none;
  }

  .main-content-area {
    border-left: 1px solid var(--border-color, #eee);
    border-right: 1px solid var(--border-color, #eee);
  }
  /* Header */
  .thread-detail-header {
    position: sticky;
    top: 0;
    z-index: 100;
    background: var(--bg-primary);
    border-bottom: 1px solid var(--border-color);
    padding: 12px 16px;
  }
  .header-content {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .hamburger-menu-btn {
    display: none;
    background: none;
    border: none;
    color: var(--text-primary);
    cursor: pointer;
    padding: 8px;
    border-radius: 50%;
    transition: background-color 0.2s ease;
    margin-left: auto;
  }

  .hamburger-menu-btn:hover {
    background: var(--bg-secondary);
  }

  .back-btn {
    display: flex;
    align-items: center;
    gap: 12px;
    background: none;
    border: none;
    color: var(--text-primary);
    font-size: 20px;
    font-weight: 700;
    cursor: pointer;
    padding: 8px 0;
    transition: color 0.2s ease;
  }

  .back-btn:hover {
    color: var(--accent-color);
  }

  .back-btn svg {
    transition: transform 0.2s ease;
  }

  .back-btn:hover svg {
    transform: translateX(-2px);
  }

  /* Content */
  .thread-detail-content {
    min-height: calc(100vh - 73px);
  }
  .main-thread-container {
    border-bottom: 1px solid var(--border-color);
  }
  /* Reply Form */
  .reply-form-container {
    background: var(--bg-primary);
    border-bottom: 1px solid var(--border-color);
    position: sticky;
    top: 72px; /* Stick below header */
    z-index: 50; /* Below header but above content */
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  }

  /* Loading and Error States */
  .loading-container,
  .error-container,
  .not-found {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 400px;
    padding: 40px 20px;
    text-align: center;
  }

  .error-container h2,
  .not-found h2 {
    margin: 0 0 16px 0;
    color: var(--text-primary);
    font-size: 24px;
  }

  .error-container p,
  .not-found p {
    margin: 0 0 24px 0;
    color: var(--text-secondary);
    font-size: 16px;
  }

  .retry-btn {
    padding: 12px 24px;
    background: var(--accent-color);
    color: white;
    border: none;
    border-radius: 20px;
    cursor: pointer;
    font-weight: 600;
    transition: background-color 0.2s ease;
  }

  .retry-btn:hover {
    background: var(--accent-color-hover);
  }

  /* Replies Section */
  .replies-section {
    border-top: 1px solid var(--border-color);
  }
  .replies-header {
    padding: 16px 16px 8px 16px;
    border-bottom: 1px solid var(--border-color);
    background: var(--bg-primary);
    position: sticky;
    top: 144px; /* Stick below reply form */
    z-index: 40;
  }

  .replies-header h3 {
    margin: 0;
    font-size: 20px;
    font-weight: 700;
    color: var(--text-primary);
  } /* Reply Items */
  .reply-item {
    border-bottom: 1px solid var(--border-color);
  }

  .reply-item:last-child {
    border-bottom: none;
  }

  /* Loading States */
  .loading-replies,
  .loading-more-replies {
    padding: 16px;
  }

  /* Load More */
  .load-more-container {
    padding: 16px;
    text-align: center;
    border-bottom: 1px solid var(--border-color);
  }

  .load-more-btn {
    padding: 12px 24px;
    background: var(--bg-secondary);
    color: var(--text-primary);
    border: 1px solid var(--border-color);
    border-radius: 20px;
    cursor: pointer;
    font-weight: 600;
    transition: all 0.2s ease;
  }

  .load-more-btn:hover:not(:disabled) {
    background: var(--bg-tertiary);
    border-color: var(--accent-color);
  }

  .load-more-btn:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
  /* Empty States */
  .empty-replies,
  .no-replies {
    padding: 40px 20px;
    text-align: center;
    color: var(--text-secondary);
  }
  .empty-replies p,
  .no-replies p {
    margin: 0;
    font-size: 16px;
  }
  /* Right Sidebar Overlay for Tablet */
  .right-sidebar-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(0, 0, 0, 0.5);
    z-index: 1000;
    display: none;
  }

  .right-sidebar-content {
    position: fixed;
    top: 0;
    right: 0;
    width: 350px;
    height: 100vh;
    background: var(--bg-primary);
    border-left: 1px solid var(--border-color);
    overflow-y: auto;
    transform: translateX(0);
    transition: transform 0.3s ease;
    scrollbar-width: none;
    -ms-overflow-style: none;
  }

  .right-sidebar-content::-webkit-scrollbar {
    display: none;
  } /* Responsive Design - HomePage Pattern */
  @media (min-width: 1024px) {
    .authenticated-layout-container {
      grid-template-columns: 275px minmax(0, 1fr) 350px;
    }
  }

  @media (min-width: 768px) and (max-width: 1023px) {
    .authenticated-layout-container {
      grid-template-columns: 70px minmax(0, 1fr);
      gap: 0;
    }

    .left-sidebar-wrapper {
      width: 70px;
      border-right: 1px solid var(--border-color);
    }

    .right-sidebar-wrapper {
      display: none;
    }

    .main-content-area {
      border-left: none;
      border-right: none;
    }

    .hamburger-menu-btn {
      display: flex;
    }

    .right-sidebar-overlay {
      display: block;
    }

    .header-content {
      gap: 8px;
    }

    .back-btn {
      font-size: 18px;
    }
  }

  @media (max-width: 767px) {
    .authenticated-layout-container {
      grid-template-columns: minmax(0, 1fr);
      gap: 0;
    }

    .left-sidebar-wrapper,
    .right-sidebar-wrapper {
      display: none;
    }

    .main-content-area {
      border-left: none;
      border-right: none;
    }

    .thread-detail-header {
      padding: 12px 16px;
    }

    .back-btn {
      font-size: 18px;
      gap: 8px;
    }

    .back-btn svg {
      width: 18px;
      height: 18px;
    }

    /* Mobile-optimized content spacing */
    .thread-detail-content {
      min-height: calc(100vh - 61px);
    }

    .replies-header {
      padding: 12px 16px 6px 16px;
      top: 132px; /* Adjust for mobile header height */
    }

    .replies-header h3 {
      font-size: 18px;
    }

    .loading-container,
    .error-container,
    .not-found {
      min-height: 300px;
      padding: 30px 20px;
    }

    .error-container h2,
    .not-found h2 {
      font-size: 20px;
      margin-bottom: 12px;
    }

    .error-container p,
    .not-found p {
      font-size: 14px;
      margin-bottom: 20px;
    }

    .retry-btn {
      padding: 10px 20px;
      font-size: 14px;
    }

    .load-more-btn {
      padding: 10px 20px;
      font-size: 14px;
    }
  }
</style>
