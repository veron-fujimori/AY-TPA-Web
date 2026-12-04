<script lang="ts">
  import { tick } from "svelte";
  import HomeTabs from "./HomeTabs.svelte";
  import CreateThreadForm from "@/components/home/main-side/CreateThreadForm.svelte";
  import ThreadList from "@/components/home/main-side/ThreadList.svelte";
  import type { ThreadData } from "@/lib/types/thread";
  import MediaOverlayView from "@/components/home/main-side/MediaOverlayView.svelte";

  let threadListRef: ThreadList;
  let activeTab: "for-you" | "following" = "for-you";
  let isMediaOverlayOpen = false;
  let overlayMediaUrls: string[] = [];
  let overlayStartIndex = 0;
  let overlayThread: ThreadData | null = null;

  function handleTabChange(event: CustomEvent<"for-you" | "following">) {
    activeTab = event.detail;
  }
  function handleMediaOpen(
    event: CustomEvent<{
      mediaUrls: string[];
      startIndex: number;
      thread?: ThreadData;
    }>
  ) {
    overlayMediaUrls = event.detail.mediaUrls;
    overlayStartIndex = event.detail.startIndex;
    overlayThread = event.detail.thread || null;
    isMediaOverlayOpen = true;
  }
  function closeMediaOverlay() {
    isMediaOverlayOpen = false;
    overlayMediaUrls = [];
    overlayStartIndex = 0;
    overlayThread = null;
  }

  async function handleInlineThreadCreated(
    event: CustomEvent<{ threadId: string; message?: string }>
  ) {
    const createdEventData = event.detail;
    const newThreadId = createdEventData?.threadId;

    if (!newThreadId) {
      return;
    }

    await tick();
    await tick();
    if (threadListRef) await threadListRef.prependNewThread(createdEventData);

    const mainArea = document.querySelector(".main-content-area");
    if (mainArea) {
      mainArea.scrollTo({ top: 0, behavior: "smooth" });
    }
  }

  function handleMediaOverlayLikeUpdated(
    event: CustomEvent<{
      threadId: string;
      isLiked: boolean;
      likeCount: number;
    }>
  ) {
    if (threadListRef) {
      threadListRef.updateThread(event.detail.threadId, {
        isLiked: event.detail.isLiked,
        likeCount: event.detail.likeCount,
      });
    }
  }

  function handleMediaOverlayRepostUpdated(
    event: CustomEvent<{
      threadId: string;
      isReposted: boolean;
      repostCount: number;
    }>
  ) {
    if (threadListRef) {
      threadListRef.updateThread(event.detail.threadId, {
        isReposted: event.detail.isReposted,
        repostCount: event.detail.repostCount,
      });
    }
  }

  function handleMediaOverlayBookmarkUpdated(
    event: CustomEvent<{
      threadId: string;
      isBookmarked: boolean;
      bookmarkCount: number;
    }>
  ) {
    if (threadListRef) {
      threadListRef.updateThread(event.detail.threadId, {
        isBookmarked: event.detail.isBookmarked,
        bookmarkCount: event.detail.bookmarkCount,
      });
    }
  }
</script>

<div class="main-content-wrapper">
  <header class="home-header-sticky">
    <HomeTabs {activeTab} on:tabChange={handleTabChange} />
  </header>

  <div class="create-thread-section">
    <CreateThreadForm on:threadCreated={handleInlineThreadCreated} />
  </div>

  <section class="feed-content-section" role="region" aria-live="polite">
    {#key activeTab}
      <div class="feed-wrapper" role="feed" aria-label={`Feed ${activeTab}`}>
        <ThreadList
          bind:this={threadListRef}
          feedType={activeTab}
          on:mediaOpen={handleMediaOpen}
        />
      </div>
    {/key}
  </section>
</div>

<MediaOverlayView
  bind:isOpen={isMediaOverlayOpen}
  mediaItems={overlayMediaUrls}
  startIndex={overlayStartIndex}
  thread={overlayThread}
  on:close={closeMediaOverlay}
  on:likeUpdated={handleMediaOverlayLikeUpdated}
  on:repostUpdated={handleMediaOverlayRepostUpdated}
  on:bookmarkUpdated={handleMediaOverlayBookmarkUpdated}
/>

<style lang="scss">
  .main-content-wrapper {
    display: flex;
    flex-direction: column;
    height: 100%;
  }

  .home-header-sticky {
    position: sticky;
    top: 0;
    z-index: 10;
    background-color: var(--bg-primary-alpha, rgba(255, 255, 255, 0.9));
    backdrop-filter: blur(8px);
    border-bottom: 1px solid var(--border-primary);
    width: 100%;
    flex-shrink: 0;
  }

  .create-thread-section {
    border-bottom: 1px solid var(--border-primary);
    flex-shrink: 0;
  }

  .feed-content-section {
    flex-grow: 1;
    min-height: 0;
  }

  .feed-wrapper {
    height: 100%;
  }
</style>
