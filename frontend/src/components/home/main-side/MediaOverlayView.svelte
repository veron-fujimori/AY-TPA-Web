<script lang="ts">
  import {
    createEventDispatcher,
    afterUpdate,
    beforeUpdate,
    onMount,
  } from "svelte";
  import { fade } from "svelte/transition";
  import { formatDistanceToNowStrict } from "date-fns";
  import idLocale from "date-fns/locale/id";
  import { link, navigate } from "svelte-routing";
  import { notificationStore } from "@/stores/notificationStore";
  import { formatContentWithRichText } from "@/lib/formatUtils";
  import type { ThreadData } from "@/lib/types/thread";
  import {
    likeThreadApi,
    unlikeThreadApi,
    repostThreadApi,
    unrepostThreadApi,
    bookmarkThreadApi,
    unbookmarkThreadApi,
    fetchThreadReplies,
  } from "@/services/threadApi";
  import CreateReplyForm from "@/components/thread/CreateReplyForm.svelte";
  import CreateReplyModal from "./CreateReplyModal.svelte";
  import SendThreadModal from "./SendThreadModal.svelte";

  export let isOpen = false;
  export let mediaItems: string[] = [];
  export let startIndex = 0;
  export let thread: ThreadData | null = null;
  let currentIndex = 0;
  let previousIsOpen = isOpen;
  let backdropElement: HTMLDivElement | null = null;

  let threadReplies: ThreadData[] = [];
  let isLoadingReplies = false;
  let isLoadingMoreReplies = false;
  let hasMoreReplies = false;
  let repliesPage = 1;

  let localReplyModalOpen = false;
  let localSendModalOpen = false;
  let localReplyTarget: ThreadData | null = null;
  let localSendTarget: ThreadData | null = null;

  const dispatch = createEventDispatcher<{
    close: void;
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
    replyCreated: {
      parentThreadId: string;
      replyId: string;
      replyCount?: number;
    };
  }>();

  function closeModal(): void {
    dispatch("close");
  }

  function prevMedia(): void {
    if (mediaItems.length <= 1) return;
    const oldIndex = currentIndex;
    currentIndex = (currentIndex - 1 + mediaItems.length) % mediaItems.length;
  }

  function nextMedia(): void {
    if (mediaItems.length <= 1) return;
    const oldIndex = currentIndex;
    currentIndex = (currentIndex + 1) % mediaItems.length;
  }

  async function toggleLike(event: MouseEvent): Promise<void> {
    if (!thread) return;
    event.stopPropagation();

    try {
      const button = (event.currentTarget as HTMLElement).querySelector(
        ".interaction-ripple"
      );
      if (button) {
        button.classList.add("animate");
        setTimeout(() => button.classList.remove("animate"), 600);
      }

      const buttonElement = event.currentTarget as HTMLElement;
      buttonElement.classList.add("pending");

      const wasLiked = thread.isLiked;
      const newLikeCount = wasLiked
        ? Math.max(0, thread.likeCount - 1)
        : thread.likeCount + 1;

      if (wasLiked) {
        await unlikeThreadApi(thread.id);
      } else {
        await likeThreadApi(thread.id);
      }

      buttonElement.classList.remove("pending");

      thread = { ...thread, isLiked: !wasLiked, likeCount: newLikeCount };

      dispatch("likeUpdated", {
        threadId: thread.id,
        isLiked: !wasLiked,
        likeCount: newLikeCount,
      });
    } catch (error) {
      alert(error);
      const buttonElement = event.currentTarget as HTMLElement;
      buttonElement.classList.remove("pending");
      notificationStore.error("Failed to update like");
    }
  }

  async function toggleRepost(event: MouseEvent): Promise<void> {
    if (!thread) return;
    event.stopPropagation();

    try {
      const button = (event.currentTarget as HTMLElement).querySelector(
        ".interaction-ripple"
      );
      if (button) {
        button.classList.add("animate");
        setTimeout(() => button.classList.remove("animate"), 600);
      }

      const buttonElement = event.currentTarget as HTMLElement;
      buttonElement.classList.add("pending");

      const wasReposted = thread.isReposted;
      const newRepostCount = wasReposted
        ? Math.max(0, thread.repostCount - 1)
        : thread.repostCount + 1;

      if (wasReposted) {
        await unrepostThreadApi(thread.id);
      } else {
        await repostThreadApi(thread.id);
      }

      buttonElement.classList.remove("pending");

      thread = {
        ...thread,
        isReposted: !wasReposted,
        repostCount: newRepostCount,
      };

      dispatch("repostUpdated", {
        threadId: thread.id,
        isReposted: !wasReposted,
        repostCount: newRepostCount,
      });
    } catch (error) {
      alert(error);
      const buttonElement = event.currentTarget as HTMLElement;
      buttonElement.classList.remove("pending");
      notificationStore.error("Failed to update repost");
    }
  }

  async function toggleBookmark(event: MouseEvent): Promise<void> {
    if (!thread) return;
    event.stopPropagation();

    try {
      const button = (event.currentTarget as HTMLElement).querySelector(
        ".interaction-ripple"
      );
      if (button) {
        button.classList.add("animate");
        setTimeout(() => button.classList.remove("animate"), 600);
      }

      const buttonElement = event.currentTarget as HTMLElement;
      buttonElement.classList.add("pending");

      const wasBookmarked = thread.isBookmarked;
      const newBookmarkCount = wasBookmarked
        ? Math.max(0, thread.bookmarkCount - 1)
        : thread.bookmarkCount + 1;

      if (wasBookmarked) {
        await unbookmarkThreadApi(thread.id);
        notificationStore.success("Removed from bookmarks");
      } else {
        await bookmarkThreadApi(thread.id);
        notificationStore.success("Added to bookmarks");
      }

      buttonElement.classList.remove("pending");

      thread = {
        ...thread,
        isBookmarked: !wasBookmarked,
        bookmarkCount: newBookmarkCount,
      };

      dispatch("bookmarkUpdated", {
        threadId: thread.id,
        isBookmarked: !wasBookmarked,
        bookmarkCount: newBookmarkCount,
      });
    } catch (error) {
      alert(error);

      const buttonElement = event.currentTarget as HTMLElement;
      buttonElement.classList.remove("pending");
      notificationStore.error("Failed to update bookmark");
    }
  }
  function openReplyModal(event: MouseEvent): void {
    if (!thread) return;
    event.stopPropagation();

    const button = (event.currentTarget as HTMLElement).querySelector(
      ".interaction-ripple"
    );
    if (button) {
      button.classList.add("animate");
      setTimeout(() => button.classList.remove("animate"), 600);
    }

    const buttonElement = event.currentTarget as HTMLElement;
    buttonElement.classList.add("pending");

    setTimeout(() => buttonElement.classList.remove("pending"), 300);

    localReplyTarget = thread;
    localReplyModalOpen = true;
  }

  function openSendModal(event: MouseEvent): void {
    if (!thread) return;
    event.stopPropagation();

    const button = (event.currentTarget as HTMLElement).querySelector(
      ".interaction-ripple"
    );
    if (button) {
      button.classList.add("animate");
      setTimeout(() => button.classList.remove("animate"), 600);
    }

    const buttonElement = event.currentTarget as HTMLElement;
    buttonElement.classList.add("pending");

    setTimeout(() => buttonElement.classList.remove("pending"), 300);

    localSendTarget = thread;
    localSendModalOpen = true;
  }

  function handleLocalReplyModalClose(): void {
    localReplyModalOpen = false;
    localReplyTarget = null;
  }

  function handleLocalReplyCreated(
    event: CustomEvent<{
      parentThreadId: string;
      replyId: string;
      replyCount?: number;
    }>
  ): void {
    const { parentThreadId, replyCount } = event.detail;

    if (thread && thread.id === parentThreadId && replyCount !== undefined) {
      thread = { ...thread, replyCount, hasReplied: true };
    }

    if (threadReplies.length > 0) {
      loadThreadReplies();
    }

    handleLocalReplyModalClose();

    window.dispatchEvent(
      new CustomEvent("replyPosted", { detail: { parentThreadId, replyCount } })
    );
  }

  function handleLocalSendModalClose(): void {
    localSendModalOpen = false;
    localSendTarget = null;
  }

  function handleLocalThreadSent(
    event: CustomEvent<{ threadId: string; recipientId: string }>
  ): void {
    handleLocalSendModalClose();
  }
  function handleReplyClick(replyId: string, event: MouseEvent): void {
    const target = event.target as HTMLElement;
    if (target.closest("button") || target.closest("a")) return;

    closeModal();

    setTimeout(() => {
      navigate(`/thread/${replyId}`);
    }, 200);
  }

  async function toggleReplyLike(
    reply: ThreadData,
    event: MouseEvent
  ): Promise<void> {
    event.stopPropagation();

    try {
      const button = (event.currentTarget as HTMLElement).querySelector(
        ".interaction-ripple"
      );
      if (button) {
        button.classList.add("animate");
        setTimeout(() => button.classList.remove("animate"), 600);
      }

      const buttonElement = event.currentTarget as HTMLElement;
      buttonElement.classList.add("pending");

      const wasLiked = reply.isLiked;

      if (wasLiked) {
        await unlikeThreadApi(reply.id);
      } else {
        await likeThreadApi(reply.id);
      }

      buttonElement.classList.remove("pending");

      const replyIndex = threadReplies.findIndex((r) => r.id === reply.id);
      if (replyIndex !== -1) {
        threadReplies[replyIndex] = {
          ...reply,
          isLiked: !wasLiked,
          likeCount: wasLiked
            ? Math.max(0, reply.likeCount - 1)
            : reply.likeCount + 1,
        };
        threadReplies = [...threadReplies];
      }
    } catch (error) {
      alert(error);

      const buttonElement = event.currentTarget as HTMLElement;
      buttonElement.classList.remove("pending");
      notificationStore.error("Failed to update like");
    }
  }

  async function toggleReplyRepost(
    reply: ThreadData,
    event: MouseEvent
  ): Promise<void> {
    event.stopPropagation();

    try {
      const button = (event.currentTarget as HTMLElement).querySelector(
        ".interaction-ripple"
      );
      if (button) {
        button.classList.add("animate");
        setTimeout(() => button.classList.remove("animate"), 600);
      }

      const buttonElement = event.currentTarget as HTMLElement;
      buttonElement.classList.add("pending");

      const wasReposted = reply.isReposted;

      if (wasReposted) {
        await unrepostThreadApi(reply.id);
      } else {
        await repostThreadApi(reply.id);
      }

      buttonElement.classList.remove("pending");

      const replyIndex = threadReplies.findIndex((r) => r.id === reply.id);
      if (replyIndex !== -1) {
        threadReplies[replyIndex] = {
          ...reply,
          isReposted: !wasReposted,
          repostCount: wasReposted
            ? Math.max(0, reply.repostCount - 1)
            : reply.repostCount + 1,
        };
        threadReplies = [...threadReplies];
      }
    } catch (error) {
      alert(error);

      const buttonElement = event.currentTarget as HTMLElement;
      buttonElement.classList.remove("pending");
      notificationStore.error("Failed to update repost");
    }
  }

  async function toggleReplyBookmark(
    reply: ThreadData,
    event: MouseEvent
  ): Promise<void> {
    event.stopPropagation();

    try {
      const button = (event.currentTarget as HTMLElement).querySelector(
        ".interaction-ripple"
      );
      if (button) {
        button.classList.add("animate");
        setTimeout(() => button.classList.remove("animate"), 600);
      }

      const buttonElement = event.currentTarget as HTMLElement;
      buttonElement.classList.add("pending");

      const wasBookmarked = reply.isBookmarked;

      if (wasBookmarked) {
        await unbookmarkThreadApi(reply.id);
      } else {
        await bookmarkThreadApi(reply.id);
      }

      buttonElement.classList.remove("pending");

      const replyIndex = threadReplies.findIndex((r) => r.id === reply.id);
      if (replyIndex !== -1) {
        threadReplies[replyIndex] = {
          ...reply,
          isBookmarked: !wasBookmarked,
          bookmarkCount: wasBookmarked
            ? Math.max(0, reply.bookmarkCount - 1)
            : reply.bookmarkCount + 1,
        };
        threadReplies = [...threadReplies];
      }
    } catch (error) {
      alert(error);

      const buttonElement = event.currentTarget as HTMLElement;
      buttonElement.classList.remove("pending");
      notificationStore.error("Failed to update bookmark");
    }
  }
  function openReplyToReplyModal(reply: ThreadData, event: MouseEvent): void {
    event.stopPropagation();
    localReplyTarget = reply;
    localReplyModalOpen = true;
  }

  function openSendReplyModal(reply: ThreadData, event: MouseEvent): void {
    event.stopPropagation();
    localSendTarget = reply;
    localSendModalOpen = true;
  }

  function handleKeydown(event: KeyboardEvent): void {
    if (!isOpen) return;

    switch (event.key) {
      case "Escape":
        closeModal();
        break;
      case "ArrowLeft":
        prevMedia();
        break;
      case "ArrowRight":
        nextMedia();
        break;
    }
  }

  beforeUpdate(() => {
    if (isOpen && !previousIsOpen) {
      if (startIndex >= 0 && startIndex < mediaItems.length) {
        currentIndex = startIndex;
      } else {
        currentIndex = 0;
      }
    }
    previousIsOpen = isOpen;
  });

  afterUpdate(() => {
    if (isOpen && backdropElement) {
      const closeButton =
        backdropElement.querySelector<HTMLElement>(".overlay-close-btn");
      setTimeout(() => closeButton?.focus(), 50);
    }
  });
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

  function getMediaType(url: string): "video" | "image" | "unknown" {
    if (isVideoFile(url)) return "video";
    if (isImageFile(url)) return "image";
    return "unknown";
  }

  let mediaLoadErrors = new Set<number>();

  function handleMediaError(index: number) {
    mediaLoadErrors.add(index);
    mediaLoadErrors = new Set(mediaLoadErrors);
  }

  function handleMediaLoad(index: number) {
    if (mediaLoadErrors.has(index)) {
      mediaLoadErrors.delete(index);
      mediaLoadErrors = new Set(mediaLoadErrors);
    }
  }

  $: if (mediaItems) {
    mediaLoadErrors.clear();
    if (isOpen && currentIndex >= mediaItems.length) {
      currentIndex = 0;
    }
  }

  async function loadThreadReplies(): Promise<void> {
    if (!thread) return;

    isLoadingReplies = true;
    repliesPage = 1;
    try {
      const response = await fetchThreadReplies(thread.id, repliesPage);

      if (response && response.data && Array.isArray(response.data.replies)) {
        threadReplies = response.data.replies;
        hasMoreReplies = response.data.hasMore || false;
      } else {
        threadReplies = [];
        hasMoreReplies = false;
      }
    } catch (error) {
      alert(error);

      notificationStore.error("Failed to load replies");
      threadReplies = [];
      hasMoreReplies = false;
    } finally {
      isLoadingReplies = false;
    }
  }

  async function loadMoreReplies(): Promise<void> {
    if (!thread || isLoadingMoreReplies) return;

    isLoadingMoreReplies = true;
    repliesPage++;
    try {
      const response = await fetchThreadReplies(thread.id, repliesPage);

      if (response && response.data && Array.isArray(response.data.replies)) {
        threadReplies = [...threadReplies, ...response.data.replies];
        hasMoreReplies = response.data.hasMore || false;
      }
    } catch (error) {
      notificationStore.error("Failed to load more replies");
      repliesPage--;
    } finally {
      isLoadingMoreReplies = false;
    }
  }

  $: if (thread && isOpen) {
    threadReplies = [];
    hasMoreReplies = false;
    repliesPage = 1;

    if (thread.replyCount > 0) {
      loadThreadReplies();
    }
  }

  function handleReplyCreated(
    event: CustomEvent<{
      parentThreadId: string;
      replyId: string;
      replyCount?: number;
    }>
  ) {
    if (!thread) return;

    const { replyCount: newReplyCount } = event.detail;

    if (newReplyCount !== undefined) {
      thread = { ...thread, replyCount: newReplyCount, hasReplied: true };
    } else {
      thread = {
        ...thread,
        replyCount: (thread.replyCount || 0) + 1,
        hasReplied: true,
      };
    }

    if (threadReplies.length > 0) {
      loadThreadReplies();
    }

    dispatch("replyCreated", event.detail);
  }
</script>

<svelte:window on:keydown={handleKeydown} />

{#if isOpen && mediaItems && mediaItems.length > 0}
  <div
    bind:this={backdropElement}
    class="media-overlay-backdrop"
    on:click|self={closeModal}
    transition:fade={{ duration: 150 }}
    role="dialog"
    aria-modal="true"
    aria-labelledby="media-overlay-title"
  >
    <h2 id="media-overlay-title" class="visually-hidden">
      Media Viewer ({currentIndex + 1} of {mediaItems.length})
    </h2>
    <button
      type="button"
      class="overlay-close-btn"
      on:click={closeModal}
      aria-label="Close media viewer">×</button
    >

    <div class="overlay-main-content">
      <!-- Media Display Section -->
      <div class="media-section">
        <div class="overlay-content-wrapper" on:click|stopPropagation>
          {#if mediaItems.length > 1}
            <button
              type="button"
              class="overlay-nav-btn prev"
              on:click|stopPropagation={prevMedia}
              aria-label="Previous media"
            >
              <svg viewBox="0 0 24 24" fill="currentColor"
                ><path d="M15.41 7.41L14 6l-6 6 6 6 1.41-1.41L10.83 12z"
                ></path></svg
              >
            </button>
          {/if}
          <div class="media-display-container">
            {#key currentIndex}
              {@const currentUrl = mediaItems[currentIndex]}
              {@const mediaType = getMediaType(currentUrl)}
              {@const hasError = mediaLoadErrors.has(currentIndex)}

              {#if hasError}
                <div class="media-error">
                  <div class="error-icon">⚠️</div>
                  <div class="error-message">Failed to load media</div>
                  <div class="error-url">{currentUrl}</div>
                  <button
                    type="button"
                    class="retry-btn"
                    on:click={() => {
                      mediaLoadErrors.delete(currentIndex);
                      mediaLoadErrors = new Set(mediaLoadErrors);
                    }}
                  >
                    Retry
                  </button>
                </div>
              {:else if mediaType === "video"}
                <video
                  src={currentUrl}
                  controls
                  autoplay
                  playsinline
                  class="overlay-media-item video"
                  aria-label="Video {currentIndex + 1} of {mediaItems.length}"
                  on:error={() => handleMediaError(currentIndex)}
                  on:loadstart={() => handleMediaLoad(currentIndex)}
                />
              {:else if mediaType === "image"}
                <img
                  src={currentUrl}
                  alt="Image {currentIndex + 1} of {mediaItems.length}"
                  class="overlay-media-item image"
                  on:error={() => handleMediaError(currentIndex)}
                  on:load={() => handleMediaLoad(currentIndex)}
                />
              {:else}
                <!-- Unknown type: try as image first, fallback to error if it fails -->
                <img
                  src={currentUrl}
                  alt="Media {currentIndex + 1} of {mediaItems.length}"
                  class="overlay-media-item image"
                  on:error={() => handleMediaError(currentIndex)}
                  on:load={() => handleMediaLoad(currentIndex)}
                />
              {/if}
            {/key}
          </div>

          {#if mediaItems.length > 1}
            <button
              type="button"
              class="overlay-nav-btn next"
              on:click|stopPropagation={nextMedia}
              aria-label="Next media"
            >
              <svg viewBox="0 0 24 24" fill="currentColor"
                ><path d="M10 6L8.59 7.41 13.17 12l-4.58 4.59L10 18l6-6z"
                ></path></svg
              >
            </button>
          {/if}
        </div>

        {#if mediaItems.length > 1}
          <div class="overlay-page-indicator" aria-live="polite">
            {currentIndex + 1} / {mediaItems.length}
          </div>
        {/if}
      </div>

      <!-- Thread Context Panel (if thread is provided) -->
      {#if thread}
        <div class="thread-context-panel">
          <div class="thread-context-header">
            <h3>Thread</h3>
          </div>

          <div class="thread-context-content">
            <!-- Thread Detail Section -->
            <div class="thread-detail-section">
              <!-- Thread Author Info -->
              <div class="thread-author">
                <div class="author-avatar">
                  <a href="/profile/{thread.author.username}" use:link>
                    <img
                      src={thread.author.profilePicture ||
                        "/default-avatar.png"}
                      alt={thread.author.name}
                      class="avatar"
                    />
                  </a>
                </div>
                <div class="author-details">
                  <div class="author-name-row">
                    <a
                      href="/profile/{thread.author.username}"
                      use:link
                      class="author-name"
                    >
                      {thread.author.name}
                      {#if thread.author.isVerified}
                        <span class="verified-badge">✔️</span>
                      {/if}
                    </a>
                  </div>
                  <div class="author-username-row">
                    <a
                      href="/profile/{thread.author.username}"
                      use:link
                      class="author-username"
                    >
                      @{thread.author.username}
                    </a>
                    <span class="dot">·</span>
                    <time class="timestamp">
                      {formatDistanceToNowStrict(
                        new Date(thread.publishedAt || thread.createdAt),
                        { locale: idLocale }
                      )}
                    </time>
                  </div>
                </div>
              </div>

              <!-- Thread Content -->
              {#if thread.content}
                <div class="thread-text">
                  {@html formatContentWithRichText(thread.content)}
                </div>
              {/if}

              <!-- Interaction Buttons -->
              <div class="thread-interactions">
                <button
                  class="interact-btn reply"
                  class:has-interaction={thread.hasReplied}
                  on:click={openReplyModal}
                  type="button"
                >
                  <span class="interaction-icon">
                    <svg
                      xmlns="http://www.w3.org/2000/svg"
                      viewBox="0 0 24 24"
                      width="20"
                      height="20"
                    >
                      <path
                        d="M1.751 10c0-4.42 3.584-8 8.005-8h4.366C19.165 2 23 5.835 23 10.62s-3.835 8.62-8.878 8.62H9.757L1.751 23V10z"
                        stroke="currentColor"
                        stroke-width="2"
                        fill="none"
                      />
                    </svg>
                  </span>
                  <span class="count">{thread.replyCount || ""}</span>
                  <div class="interaction-ripple"></div>
                </button>

                <button
                  class="interact-btn repost"
                  class:active={thread.isReposted}
                  on:click={toggleRepost}
                  type="button"
                >
                  <span class="interaction-icon">
                    <svg
                      xmlns="http://www.w3.org/2000/svg"
                      viewBox="0 0 24 24"
                      fill="currentColor"
                      width="20"
                      height="20"
                    >
                      <path
                        d="M4 4v7h7"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        fill="none"
                      />
                      <path
                        d="M4 11l7-7"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        fill="none"
                      />
                      <path
                        d="M20 20v-7h-7"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        fill="none"
                      />
                      <path
                        d="M20 13l-7 7"
                        stroke="currentColor"
                        stroke-width="2"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                        fill="none"
                      />
                    </svg>
                  </span>
                  <span class="count">{thread.repostCount || ""}</span>
                  <div class="interaction-ripple"></div>
                </button>

                <button
                  class="interact-btn like"
                  class:active={thread.isLiked}
                  on:click={toggleLike}
                  type="button"
                >
                  <span class="interaction-icon">
                    <svg
                      xmlns="http://www.w3.org/2000/svg"
                      viewBox="0 0 24 24"
                      width="20"
                      height="20"
                    >
                      {#if thread.isLiked}
                        <path
                          d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"
                          fill="#e91e63"
                        />
                      {:else}
                        <path
                          d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"
                          stroke="currentColor"
                          stroke-width="2"
                          stroke-linecap="round"
                          stroke-linejoin="round"
                        />
                      {/if}
                    </svg>
                  </span>
                  <span class="count">{thread.likeCount || ""}</span>
                  <div class="interaction-ripple"></div>
                </button>

                <button
                  class="interact-btn bookmark"
                  class:active={thread.isBookmarked}
                  on:click={toggleBookmark}
                  type="button"
                >
                  <span class="interaction-icon">
                    {#if thread.isBookmarked}
                      <svg
                        xmlns="http://www.w3.org/2000/svg"
                        viewBox="0 0 24 24"
                        fill="currentColor"
                        width="20"
                        height="20"
                      >
                        <path
                          stroke-linecap="round"
                          stroke-linejoin="round"
                          d="M5 5a2 2 0 012-2h10a2 2 0 012 2v16l-7-3.5L5 21V5z"
                          fill="#1d9bf0"
                        />
                      </svg>
                    {:else}
                      <svg
                        xmlns="http://www.w3.org/2000/svg"
                        viewBox="0 0 24 24"
                        fill="none"
                        width="20"
                        height="20"
                      >
                        <path
                          stroke-linecap="round"
                          stroke-linejoin="round"
                          d="M5 5a2 2 0 012-2h10a2 2 0 012 2v16l-7-3.5L5 21V5z"
                          stroke="currentColor"
                          stroke-width="2"
                        />
                      </svg>
                    {/if}
                  </span>
                  <span class="count">{thread.bookmarkCount || ""}</span>
                  <div class="interaction-ripple"></div>
                </button>

                <button
                  class="interact-btn send"
                  on:click={openSendModal}
                  aria-label="Send thread via message"
                  title="Send thread via message"
                  type="button"
                >
                  <span class="interaction-icon">
                    <svg
                      xmlns="http://www.w3.org/2000/svg"
                      viewBox="0 0 24 24"
                      width="20"
                      height="20"
                    >
                      <path
                        d="M2.01 21L23 12 2.01 3 2 10l15 2-15 2z"
                        stroke="currentColor"
                        stroke-width="2"
                        fill="none"
                      />
                    </svg>
                  </span>
                  <div class="interaction-ripple"></div>
                </button>
              </div>
            </div>
            <!-- Reply Form Section -->
            <div class="reply-form-section">
              <h4 class="section-title">Reply</h4>
              {#if thread}
                <CreateReplyForm
                  parentThreadId={thread.id}
                  on:replyCreated={handleReplyCreated}
                />
              {/if}
            </div>

            <!-- Replies Section -->
            {#if thread.replyCount > 0}
              <div class="replies-section">
                <h4 class="section-title">Replies ({thread.replyCount})</h4>
                {#if isLoadingReplies && !threadReplies.length}
                  <div class="loading-replies">
                    <div class="loading-spinner"></div>
                    <span>Loading replies...</span>
                  </div>
                {:else if threadReplies.length}
                  <div class="replies-list">
                    {#each threadReplies as reply (reply.id)}
                      <div
                        class="reply-item"
                        on:click={(e) => handleReplyClick(reply.id, e)}
                      >
                        <div class="reply-author">
                          <a
                            href="/profile/{reply.author.username}"
                            class="reply-avatar-link"
                          >
                            <img
                              src={reply.author.profilePicture ||
                                "/default-avatar.png"}
                              alt={reply.author.name}
                              class="reply-avatar"
                            />
                          </a>
                          <div class="reply-author-info">
                            <div class="reply-author-name-row">
                              <a
                                href="/profile/{reply.author.username}"
                                class="reply-author-name"
                              >
                                {reply.author.name}
                                {#if reply.author.isVerified}
                                  <span class="verified-badge">✔️</span>
                                {/if}
                              </a>
                              <span class="reply-time">
                                {formatDistanceToNowStrict(
                                  new Date(
                                    reply.publishedAt || reply.createdAt
                                  ),
                                  { locale: idLocale, addSuffix: false }
                                )}
                              </span>
                            </div>
                            <a
                              href="/profile/{reply.author.username}"
                              class="reply-author-username"
                            >
                              @{reply.author.username}
                            </a>
                          </div>
                        </div>
                        <div class="reply-content">
                          {@html formatContentWithRichText(reply.content)}
                        </div>

                        {#if reply.mediaUrls && reply.mediaUrls.length > 0}
                          <div
                            class="reply-media-container {reply.mediaUrls
                              .length === 1
                              ? 'single-media'
                              : reply.mediaUrls.length === 2
                                ? 'two-media'
                                : reply.mediaUrls.length === 3
                                  ? 'three-media'
                                  : 'four-media'}"
                          >
                            {#each reply.mediaUrls.slice(0, 4) as mediaUrl, index}
                              <div class="reply-media-item">
                                {#if mediaUrl.endsWith(".mp4") || mediaUrl.endsWith(".mov") || mediaUrl.endsWith(".webm")}
                                  <video
                                    src={mediaUrl}
                                    controls
                                    preload="metadata"
                                    class="reply-media"
                                  ></video>
                                {:else}
                                  <img
                                    src={mediaUrl}
                                    alt="Reply media"
                                    class="reply-media"
                                  />
                                {/if}
                              </div>
                            {/each}
                          </div>
                        {/if}
                        <div class="reply-actions">
                          <button
                            class="interact-btn reply"
                            class:has-interaction={reply.hasReplied}
                            on:click={(e) => openReplyToReplyModal(reply, e)}
                            type="button"
                          >
                            <span class="interaction-icon">
                              <svg
                                xmlns="http://www.w3.org/2000/svg"
                                viewBox="0 0 24 24"
                                width="18"
                                height="18"
                              >
                                <path
                                  d="M1.751 10c0-4.42 3.584-8 8.005-8h4.366C19.165 2 23 5.835 23 10.62s-3.835 8.62-8.878 8.62H9.757L1.751 23V10z"
                                  stroke="currentColor"
                                  stroke-width="2"
                                  fill="none"
                                />
                              </svg>
                            </span>
                            <span class="count">{reply.replyCount || ""}</span>
                            <div class="interaction-ripple"></div>
                          </button>

                          <button
                            class="interact-btn repost"
                            class:active={reply.isReposted}
                            on:click={(e) => toggleReplyRepost(reply, e)}
                            type="button"
                          >
                            <span class="interaction-icon">
                              <svg
                                xmlns="http://www.w3.org/2000/svg"
                                viewBox="0 0 24 24"
                                fill="currentColor"
                                width="18"
                                height="18"
                              >
                                <path
                                  d="M4 4v7h7"
                                  stroke="currentColor"
                                  stroke-width="2"
                                  stroke-linecap="round"
                                  stroke-linejoin="round"
                                  fill="none"
                                />
                                <path
                                  d="M4 11l7-7"
                                  stroke="currentColor"
                                  stroke-width="2"
                                  stroke-linecap="round"
                                  stroke-linejoin="round"
                                  fill="none"
                                />
                                <path
                                  d="M20 20v-7h-7"
                                  stroke="currentColor"
                                  stroke-width="2"
                                  stroke-linecap="round"
                                  stroke-linejoin="round"
                                  fill="none"
                                />
                                <path
                                  d="M20 13l-7 7"
                                  stroke="currentColor"
                                  stroke-width="2"
                                  stroke-linecap="round"
                                  stroke-linejoin="round"
                                  fill="none"
                                />
                              </svg>
                            </span>
                            <span class="count">{reply.repostCount || ""}</span>
                            <div class="interaction-ripple"></div>
                          </button>

                          <button
                            class="interact-btn like"
                            class:active={reply.isLiked}
                            on:click={(e) => toggleReplyLike(reply, e)}
                            type="button"
                          >
                            <span class="interaction-icon">
                              <svg
                                xmlns="http://www.w3.org/2000/svg"
                                viewBox="0 0 24 24"
                                width="18"
                                height="18"
                              >
                                {#if reply.isLiked}
                                  <path
                                    d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"
                                    fill="#e91e63"
                                  />
                                {:else}
                                  <path
                                    d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"
                                    stroke="currentColor"
                                    stroke-width="2"
                                    stroke-linecap="round"
                                    stroke-linejoin="round"
                                  />
                                {/if}
                              </svg>
                            </span>
                            <span class="count">{reply.likeCount || ""}</span>
                            <div class="interaction-ripple"></div>
                          </button>

                          <button
                            class="interact-btn bookmark"
                            class:active={reply.isBookmarked}
                            on:click={(e) => toggleReplyBookmark(reply, e)}
                            type="button"
                          >
                            <span class="interaction-icon">
                              {#if reply.isBookmarked}
                                <svg
                                  xmlns="http://www.w3.org/2000/svg"
                                  viewBox="0 0 24 24"
                                  fill="currentColor"
                                  width="18"
                                  height="18"
                                >
                                  <path
                                    stroke-linecap="round"
                                    stroke-linejoin="round"
                                    d="M5 5a2 2 0 012-2h10a2 2 0 012 2v16l-7-3.5L5 21V5z"
                                    fill="#1d9bf0"
                                  />
                                </svg>
                              {:else}
                                <svg
                                  xmlns="http://www.w3.org/2000/svg"
                                  viewBox="0 0 24 24"
                                  fill="none"
                                  width="18"
                                  height="18"
                                >
                                  <path
                                    stroke-linecap="round"
                                    stroke-linejoin="round"
                                    d="M5 5a2 2 0 012-2h10a2 2 0 012 2v16l-7-3.5L5 21V5z"
                                    stroke="currentColor"
                                    stroke-width="2"
                                  />
                                </svg>
                              {/if}
                            </span>
                            <span class="count"
                              >{reply.bookmarkCount || ""}</span
                            >
                            <div class="interaction-ripple"></div>
                          </button>

                          <button
                            class="interact-btn send"
                            on:click={(e) => openSendReplyModal(reply, e)}
                            aria-label="Send reply via message"
                            title="Send reply via message"
                            type="button"
                          >
                            <span class="interaction-icon">
                              <svg
                                xmlns="http://www.w3.org/2000/svg"
                                viewBox="0 0 24 24"
                                width="18"
                                height="18"
                              >
                                <path
                                  d="M2.01 21L23 12 2.01 3 2 10l15 2-15 2z"
                                  stroke="currentColor"
                                  stroke-width="2"
                                  fill="none"
                                />
                              </svg>
                            </span>
                            <div class="interaction-ripple"></div>
                          </button>
                        </div>
                      </div>
                    {/each}
                  </div>

                  <!-- Load more button -->
                  {#if hasMoreReplies && !isLoadingMoreReplies}
                    <button
                      type="button"
                      class="load-more-replies-btn"
                      on:click={loadMoreReplies}
                    >
                      Load more replies
                    </button>
                  {:else if isLoadingMoreReplies}
                    <div class="loading-more-replies">
                      <div class="loading-spinner"></div>
                      <span>Loading more replies...</span>
                    </div>
                  {/if}
                {/if}
              </div>
            {/if}
          </div>
        </div>
      {/if}
    </div>
  </div>
{/if}

<!-- Reply Modal within MediaOverlay (local state) -->
{#if localReplyModalOpen}
  <div class="modal-overlay-wrapper">
    <CreateReplyModal
      mode="reply"
      isOpen={localReplyModalOpen}
      targetThreadForReply={localReplyTarget}
      on:close={handleLocalReplyModalClose}
      on:replyCreated={handleLocalReplyCreated}
    />
  </div>
{/if}

<!-- Send Thread Modal within MediaOverlay (local state) -->
{#if localSendModalOpen}
  <div class="modal-overlay-wrapper">
    <SendThreadModal
      isOpen={localSendModalOpen}
      targetThread={localSendTarget}
      on:close={handleLocalSendModalClose}
      on:sent={handleLocalThreadSent}
    />
  </div>
{/if}

<style lang="scss">
  .visually-hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    padding: 0;
    margin: -1px;
    overflow: hidden;
    clip: rect(0, 0, 0, 0);
    white-space: nowrap;
    border: 0;
  }

  .media-overlay-backdrop {
    position: fixed;
    inset: 0;
    background-color: rgba(15, 20, 25, 0.92);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1100;
    cursor: pointer;
    padding: 1rem;
    box-sizing: border-box;
  }

  .overlay-close-btn {
    position: fixed;
    top: 1.5rem;
    right: 1.5rem;
    z-index: 1103;
    background: rgba(40, 40, 40, 0.7);
    color: white;
    border: none;
    font-size: 1.5rem;
    line-height: 1;
    width: 44px;
    height: 44px;
    border-radius: 50%;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: background-color 0.2s;

    &:hover {
      background: rgba(60, 60, 60, 0.9);
    }
  }

  .overlay-main-content {
    display: flex;
    width: 100%;
    height: 100%;
    max-width: 95vw;
    max-height: 95vh;
    cursor: default;
    gap: 2rem;
  }

  .media-section {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    position: relative;
  }
  .overlay-content-wrapper {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 100%;
    height: 100%;
    cursor: default;
    position: relative;
    box-sizing: border-box;
  }

  .overlay-nav-btn {
    position: fixed;
    top: 50%;
    transform: translateY(-50%);
    z-index: 1102;
    background: rgba(30, 30, 30, 0.5);
    color: white;
    border: none;
    border-radius: 50%;
    width: 52px;
    height: 52px;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition:
      background-color 0.2s,
      opacity 0.2s;

    svg {
      width: 32px;
      height: 32px;
    }

    &:hover {
      background: rgba(50, 50, 50, 0.8);
    }

    &:disabled {
      opacity: 0.3;
      cursor: not-allowed;
    }

    &.prev {
      left: 1.5rem;
    }

    &.next {
      right: 24rem;
    }
  }

  .media-display-container {
    width: 100%;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    overflow: hidden;
  }

  .overlay-media-item {
    display: block;
    max-width: 100%;
    max-height: 100%;
    object-fit: contain;
    border-radius: var(--border-radius-small, 4px);
    box-shadow: 0 8px 25px rgba(0, 0, 0, 0.4);
    animation: scaleIn 0.2s ease-out;
  }

  @keyframes scaleIn {
    from {
      transform: scale(0.95);
      opacity: 0.7;
    }
    to {
      transform: scale(1);
      opacity: 1;
    }
  }
  .unsupported-media {
    color: #ccc;
    padding: 3rem;
    text-align: center;
    border: 1px dashed #555;
  }

  .media-error {
    color: #ccc;
    padding: 2rem;
    text-align: center;
    border: 1px dashed #555;
    background: rgba(255, 255, 255, 0.05);
    border-radius: 8px;
    max-width: 400px;

    .error-icon {
      font-size: 2rem;
      margin-bottom: 1rem;
    }

    .error-message {
      font-size: 1.1rem;
      font-weight: 600;
      margin-bottom: 0.5rem;
      color: #f56565;
    }

    .error-url {
      font-size: 0.8rem;
      color: #999;
      margin-bottom: 1rem;
      word-break: break-all;
      opacity: 0.7;
    }

    .retry-btn {
      background: rgba(29, 161, 242, 0.8);
      color: white;
      border: none;
      padding: 0.5rem 1rem;
      border-radius: 4px;
      cursor: pointer;
      font-size: 0.9rem;
      transition: background-color 0.2s;

      &:hover {
        background: rgba(29, 161, 242, 1);
      }
    }
  }

  .overlay-page-indicator {
    position: absolute;
    bottom: 1.5rem;
    left: 50%;
    transform: translateX(-50%);
    background-color: rgba(0, 0, 0, 0.7);
    color: white;
    padding: 0.4rem 1rem;
    border-radius: 1rem;
    font-size: 0.9rem;
    z-index: 1101;
    pointer-events: none;
  }

  .thread-context-panel {
    width: 350px;
    background: var(--bg-primary, #ffffff);
    border-radius: 16px;
    display: flex;
    flex-direction: column;
    height: 100%;
    box-shadow: 0 8px 25px rgba(0, 0, 0, 0.4);
    overflow: hidden;
  }

  .thread-context-header {
    padding: 1rem 1.5rem;
    border-bottom: 1px solid var(--border-primary, #e1e8ed);
    background: var(--bg-primary, #ffffff);

    h3 {
      margin: 0;
      font-size: 1.25rem;
      font-weight: 700;
      color: var(--text-primary, #0f1419);
    }
  }

  .thread-context-content {
    flex: 1;
    padding: 1.5rem;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .thread-author {
    display: flex;
    gap: 12px;
    align-items: flex-start;
  }

  .author-avatar {
    flex-shrink: 0;

    .avatar {
      width: 48px;
      height: 48px;
      border-radius: 50%;
      object-fit: cover;
    }
  }

  .author-details {
    flex: 1;
    min-width: 0;
  }

  .author-name-row {
    display: flex;
    align-items: center;
    gap: 4px;

    .author-name {
      font-weight: 700;
      color: var(--text-primary, #0f1419);
      text-decoration: none;
      font-size: 15px;

      &:hover {
        text-decoration: underline;
      }
    }

    .verified-badge {
      font-size: 16px;
      color: #1d9bf0;
    }
  }

  .author-username-row {
    display: flex;
    align-items: center;
    gap: 4px;
    font-size: 15px;
    color: var(--text-secondary, #536471);

    .author-username {
      color: var(--text-secondary, #536471);
      text-decoration: none;

      &:hover {
        text-decoration: underline;
      }
    }

    .dot {
      margin: 0 2px;
    }

    .timestamp {
      color: var(--text-secondary, #536471);
    }
  }

  .thread-text {
    color: var(--text-primary, #0f1419);
    font-size: 15px;
    line-height: 1.5;
    white-space: pre-wrap;
    word-wrap: break-word;
  }

  .thread-interactions {
    display: flex;
    justify-content: space-between;
    margin-top: auto;
    padding-top: 1rem;
    border-top: 1px solid var(--border-primary, #e1e8ed);
    gap: 8px;
  }

  .interact-btn {
    display: flex;
    align-items: center;
    gap: 8px;
    background: none;
    border: none;
    padding: 8px;
    border-radius: 50%;
    cursor: pointer;
    transition: all 0.2s ease;
    color: var(--text-secondary, #536471);
    position: relative;
    min-width: 40px;
    justify-content: center;

    &:hover {
      background-color: var(--bg-hover, #f7f9fa);
    }

    &.pending {
      opacity: 0.6;
      cursor: not-allowed;
    }

    &.active {
      color: var(--color-primary, #1d9bf0);
    }

    &.reply {
      &:hover {
        background-color: rgba(29, 155, 240, 0.1);
        color: #1d9bf0;
      }

      &.has-interaction {
        color: #1d9bf0;
      }
    }

    &.repost {
      &:hover {
        background-color: rgba(0, 186, 124, 0.1);
        color: #00ba7c;
      }

      &.active {
        color: #00ba7c;
      }
    }

    &.like {
      &:hover {
        background-color: rgba(249, 24, 128, 0.1);
        color: #f91880;
      }

      &.active {
        color: #f91880;
      }
    }

    &.bookmark {
      &:hover {
        background-color: rgba(29, 155, 240, 0.1);
        color: #1d9bf0;
      }

      &.active {
        color: #1d9bf0;
      }
    }

    &.send {
      &:hover {
        background-color: rgba(29, 155, 240, 0.1);
        color: #1d9bf0;
      }
    }

    .interaction-icon {
      display: flex;
      align-items: center;
      justify-content: center;
    }

    .count {
      font-size: 13px;
      font-weight: 400;
      min-width: 12px;
      text-align: left;
    }

    .interaction-ripple {
      position: absolute;
      inset: 0;
      border-radius: 50%;
      pointer-events: none;

      &.animate {
        animation: ripple 0.6s ease-out;
      }
    }
  }
  @keyframes ripple {
    0% {
      transform: scale(1);
      box-shadow: 0 0 0 0 rgba(29, 155, 240, 0.4);
    }
    70% {
      transform: scale(1);
      box-shadow: 0 0 0 20px rgba(29, 155, 240, 0);
    }
    100% {
      transform: scale(1);
      box-shadow: 0 0 0 0 rgba(29, 155, 240, 0);
    }
  }

  .section-title {
    font-size: 1.1rem;
    font-weight: 600;
    margin: 0 0 0.75rem 0;
    color: var(--text-primary, #0f1419);
  }

  .reply-form-section,
  .replies-section {
    padding-top: 1rem;
    border-top: 1px solid var(--border-primary, #e1e8ed);
  }

  .reply-form {
    background: var(--bg-primary, #ffffff);
    border-radius: 8px;
    overflow: hidden;

    .form-body {
      display: flex;
      gap: 12px;
      padding: 12px;

      .user-avatar-container {
        flex-shrink: 0;

        .user-avatar {
          width: 40px;
          height: 40px;
          border-radius: 50%;
          object-fit: cover;
        }
      }

      .content-input-area {
        flex: 1;
        min-width: 0;

        .reply-textarea {
          width: 100%;
          border: none;
          resize: none;
          padding: 8px 0;
          font-size: 15px;
          background: transparent;
          color: var(--text-primary, #0f1419);

          &:focus {
            outline: none;
          }

          &::placeholder {
            color: var(--text-tertiary, #8899a6);
          }
        }
      }
    }

    .form-footer {
      display: flex;
      justify-content: space-between;
      align-items: center;
      padding: 8px 12px;
      border-top: 1px solid var(--border-light, #f0f3f5);

      .action-icons {
        display: flex;
        gap: 12px;

        .icon-button {
          width: 32px;
          height: 32px;
          border-radius: 50%;
          display: flex;
          align-items: center;
          justify-content: center;
          cursor: pointer;
          color: var(--color-primary, #1d9bf0);
          transition: background-color 0.2s;

          &:hover {
            background-color: rgba(29, 155, 240, 0.1);
          }
        }
      }

      .post-button {
        padding: 6px 16px;
        border-radius: 999px;
        font-weight: 600;
        font-size: 14px;
        background: var(--color-primary, #1d9bf0);
        color: white;
        border: none;
        cursor: pointer;
        transition: background-color 0.2s;

        &:hover:not(:disabled) {
          background: var(--color-primary-dark, #1a8cd8);
        }

        &:disabled {
          opacity: 0.5;
          cursor: not-allowed;
        }
      }
    }
  }

  .media-previews {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 8px;

    .media-preview-item {
      position: relative;
      width: 80px;
      height: 80px;
      border-radius: 8px;
      overflow: hidden;

      .preview-image {
        width: 100%;
        height: 100%;
        object-fit: cover;
      }

      .remove-media-btn {
        position: absolute;
        top: 4px;
        right: 4px;
        width: 20px;
        height: 20px;
        border-radius: 50%;
        background: rgba(0, 0, 0, 0.7);
        color: white;
        border: none;
        display: flex;
        align-items: center;
        justify-content: center;
        font-size: 10px;
        cursor: pointer;
        padding: 0;

        &:hover {
          background: rgba(0, 0, 0, 0.9);
        }
      }
    }
  }

  .replies-section {
    margin-top: 1rem;

    .load-replies-btn,
    .load-more-replies-btn {
      width: 100%;
      padding: 8px;
      border-radius: 999px;
      background: var(--bg-secondary, #f7f9fa);
      color: var(--color-primary, #1d9bf0);
      border: none;
      font-weight: 600;
      cursor: pointer;
      transition: background-color 0.2s;

      &:hover:not(:disabled) {
        background: rgba(29, 155, 240, 0.1);
      }

      &:disabled {
        opacity: 0.5;
        cursor: not-allowed;
      }
    }
    .loading-replies,
    .loading-more-replies {
      display: flex;
      align-items: center;
      justify-content: center;
      padding: 1rem;
      color: var(--text-secondary, #536471);
      gap: 8px;
    }

    .loading-spinner {
      width: 20px;
      height: 20px;
      border: 2px solid rgba(29, 155, 240, 0.2);
      border-top-color: var(--color-primary, #1d9bf0);
      border-radius: 50%;
      animation: spin 1s infinite linear;

      &.small {
        width: 14px;
        height: 14px;
        border-width: 1.5px;
      }
    }

    @keyframes spin {
      to {
        transform: rotate(360deg);
      }
    }

    .replies-list {
      display: flex;
      flex-direction: column;
      gap: 16px;
    }
    .reply-item {
      border-bottom: 1px solid var(--border-primary, #e1e8ed);
      padding-bottom: 16px;
      cursor: pointer;
      transition: background-color 0.2s ease;
      border-radius: 8px;
      padding: 12px;
      margin: -12px -12px 4px -12px;

      &:hover {
        background-color: var(--bg-hover, rgba(0, 0, 0, 0.03));
      }

      &:last-child {
        border-bottom: none;
      }
    }

    .reply-author {
      display: flex;
      gap: 12px;
      margin-bottom: 0.5rem;

      .reply-avatar-link {
        flex-shrink: 0;
        text-decoration: none;

        .reply-avatar {
          width: 40px;
          height: 40px;
          border-radius: 50%;
          object-fit: cover;
        }
      }

      .reply-author-info {
        flex: 1;
        min-width: 0;
      }

      .reply-author-name-row {
        display: flex;
        align-items: center;
        gap: 8px;
        justify-content: space-between;

        .reply-author-name {
          font-weight: 700;
          color: var(--text-primary, #0f1419);
          font-size: 15px;
          text-decoration: none;

          &:hover {
            text-decoration: underline;
          }

          .verified-badge {
            font-size: 14px;
            color: var(--color-primary, #1d9bf0);
            margin-left: 2px;
          }
        }

        .reply-time {
          font-size: 13px;
          color: var(--text-tertiary, #8899a6);
        }
      }

      .reply-author-username {
        font-size: 14px;
        color: var(--text-secondary, #536471);
        text-decoration: none;

        &:hover {
          text-decoration: underline;
        }
      }
    }

    .reply-content {
      font-size: 15px;
      line-height: 1.5;
      color: var(--text-primary, #0f1419);
      margin-bottom: 0.5rem;
      word-wrap: break-word;
      white-space: pre-wrap;
    }

    .reply-media-container {
      margin: 8px 0;
      display: grid;
      gap: 2px;
      border-radius: 12px;
      overflow: hidden;

      &.single-media {
        grid-template-columns: 1fr;
        max-height: 300px;
      }

      &.two-media {
        grid-template-columns: 1fr 1fr;
        max-height: 200px;
      }

      &.three-media {
        grid-template-columns: 1fr 1fr;
        grid-template-rows: 1fr 1fr;
        max-height: 300px;

        .reply-media-item:first-child {
          grid-row: span 2;
        }
      }

      &.four-media {
        grid-template-columns: 1fr 1fr;
        grid-template-rows: 1fr 1fr;
        max-height: 300px;
      }

      .reply-media-item {
        position: relative;
        overflow: hidden;

        .reply-media {
          width: 100%;
          height: 100%;
          object-fit: cover;
        }

        video.reply-media {
          object-fit: contain;
          background: #000;
        }
      }
    }
    .reply-actions {
      display: flex;
      gap: 12px;
      margin-top: 0.5rem;

      .interact-btn {
        display: flex;
        align-items: center;
        gap: 6px;
        background: none;
        border: none;
        padding: 6px;
        border-radius: 50%;
        cursor: pointer;
        transition: all 0.2s ease;
        color: var(--text-secondary, #536471);
        position: relative;
        min-width: 32px;
        justify-content: center;
        font-size: 13px;

        &:hover {
          background-color: var(--bg-hover, #f7f9fa);
        }

        &.pending {
          opacity: 0.6;
          cursor: not-allowed;
        }

        &.active {
          color: var(--color-primary, #1d9bf0);
        }

        &.reply {
          &:hover {
            background-color: rgba(29, 155, 240, 0.1);
            color: #1d9bf0;
          }

          &.has-interaction {
            color: #1d9bf0;
          }
        }

        &.repost {
          &:hover {
            background-color: rgba(0, 186, 124, 0.1);
            color: #00ba7c;
          }

          &.active {
            color: #00ba7c;
          }
        }

        &.like {
          &:hover {
            background-color: rgba(249, 24, 128, 0.1);
            color: #f91880;
          }

          &.active {
            color: #f91880;
          }
        }

        &.bookmark {
          &:hover {
            background-color: rgba(29, 155, 240, 0.1);
            color: #1d9bf0;
          }

          &.active {
            color: #1d9bf0;
          }
        }

        &.send {
          &:hover {
            background-color: rgba(29, 155, 240, 0.1);
            color: #1d9bf0;
          }
        }

        .interaction-icon {
          display: flex;
          align-items: center;
          justify-content: center;
        }

        .count {
          font-size: 12px;
          font-weight: 400;
          min-width: 10px;
          text-align: left;
        }

        .interaction-ripple {
          position: absolute;
          inset: 0;
          border-radius: 50%;
          pointer-events: none;

          &.animate {
            animation: ripple 0.6s ease-out;
          }
        }
      }

      .reply-action-btn {
        display: flex;
        align-items: center;
        gap: 4px;
        color: var(--text-secondary, #536471);
        background: none;
        border: none;
        padding: 4px;
        border-radius: 4px;
        cursor: pointer;
        font-size: 14px;
        text-decoration: none;

        &:hover {
          color: var(--color-primary, #1d9bf0);
          background-color: rgba(29, 155, 240, 0.1);
        }

        &.active {
          color: var(--color-primary, #1d9bf0);
        }

        .reply-action-count {
          font-size: 13px;
        }
      }
    }
  }

  @media (max-width: 768px) {
    .overlay-main-content {
      flex-direction: column;
      gap: 0;
    }

    .thread-context-panel {
      width: 100%;
      height: 40%;
      border-radius: 16px 16px 0 0;
      overflow-y: auto;
    }

    .media-section {
      height: 60%;
    }

    .overlay-nav-btn.next {
      right: 1.5rem;
    }

    .thread-context-content {
      max-height: 50vh;
    }

    .reply-form .form-footer {
      position: sticky;
      bottom: 0;
      background: var(--bg-primary, #ffffff);
    }
  }

  @media (max-width: 480px) {
    .thread-context-panel {
      height: 50%;
    }

    .media-section {
      height: 50%;
    }
    .reply-author-name-row {
      flex-direction: column;
      align-items: flex-start;
      gap: 2px;
    }

    .reply-media-container {
      &.two-media,
      &.three-media,
      &.four-media {
        max-height: 200px;
      }
    }
  }
  /* Modal wrapper for higher z-index */
  .modal-overlay-wrapper {
    position: relative;
    z-index: 1;
  }

  /* Modal z-index overrides for MediaOverlayView */
  :global(.modal-overlay-wrapper .modal-backdrop) {
    z-index: 1110 !important;
  }

  :global(.modal-overlay-wrapper .modal-content) {
    z-index: 1111 !important;
  }
  :global(.modal-overlay-wrapper .modal) {
    z-index: 1111 !important;
  }
</style>
