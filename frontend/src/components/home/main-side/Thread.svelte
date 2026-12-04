<script lang="ts">
  import { createEventDispatcher, onMount } from "svelte";
  import { formatDistanceToNowStrict } from "date-fns";
  import idLocale from "date-fns/locale/id";
  import { link, navigate } from "svelte-routing";
  import { authStore } from "@/stores/authStore";
  import { notificationStore } from "@/stores/notificationStore";

  import {
    isReplyModalOpen,
    replyModalTargetThread,
    isSendThreadModalOpen,
    sendThreadModalTarget,
  } from "@/stores/uiStore";
  import type { ThreadData } from "@/lib/types/thread";
  import { bookmarkThread, unbookmarkThread } from "@/services/bookmarkApi";
  import {
    likeThreadApi,
    unlikeThreadApi,
    repostThreadApi,
    unrepostThreadApi,
    deleteThreadApi,
    pinThreadApi,
    unpinThreadApi,
    fetchThreadDetail,
  } from "@/services/threadApi";
  import { formatContentWithRichText } from "@/lib/formatUtils";
  const props = $props<{
    thread: ThreadData;
    isDetailView?: boolean;
    showPinOption?: boolean;
    isReposted?: boolean;
    repostedBy?: { id: string; username: string; name: string } | null;
    navigateToParent?: boolean;
    disableNavigation?: boolean;
  }>();
  const dispatch = createEventDispatcher();
  let isDeleting = $state(false);
  let showDeleteConfirm = $state(false);
  let showMediaOverlay = $state(false);
  let currentMediaIndex = $state(0);

  let poll = $state(props.thread.poll);

  let hasReplied = $state(props.thread.hasReplied || false);
  let replyCount = $state(props.thread.replyCount || 0);

  $effect(() => {
    if (props.thread) {
      if (poll !== props.thread.poll) poll = props.thread.poll;
      if (hasReplied !== props.thread.hasReplied)
        hasReplied = props.thread.hasReplied || false;
      if (replyCount !== props.thread.replyCount)
        replyCount = props.thread.replyCount || 0;
    }
  });

  let parentThreadAuthor = $state<{
    username: string;
    name?: string;
    id?: string;
  } | null>(null);
  let isLoadingParent = $state(false);

  let isOwnThread = $derived($authStore.user?.id === props.thread?.author?.id);

  let hasMultipleMedia = $derived(
    props.thread?.mediaUrls && props.thread.mediaUrls.length > 1
  );
  let gridClass = $derived(
    props.thread.mediaUrls
      ? props.thread.mediaUrls.length === 1
        ? "single-media"
        : props.thread.mediaUrls.length === 2
          ? "two-media"
          : props.thread.mediaUrls.length === 3
            ? "three-media"
            : "four-media"
      : ""
  );

  async function toggleLike(event: MouseEvent) {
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
      const wasLiked = props.thread.isLiked;
      const newLikeCount = wasLiked
        ? Math.max(0, props.thread.likeCount - 1)
        : props.thread.likeCount + 1;
      if (wasLiked) {
        await unlikeThreadApi(props.thread.id);
      } else {
        await likeThreadApi(props.thread.id);
      }
      buttonElement.classList.remove("pending");

      dispatch("likeUpdated", {
        threadId: props.thread.id,
        isLiked: !wasLiked,
        likeCount: newLikeCount,
      });
    } catch {
      const buttonElement = event.currentTarget as HTMLElement;
      buttonElement.classList.remove("pending");
      notificationStore.error("Failed to update like");
    }
  }
  async function toggleRepost(event: MouseEvent) {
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
      const wasReposted = props.thread.isReposted;
      const newRepostCount = wasReposted
        ? Math.max(0, props.thread.repostCount - 1)
        : props.thread.repostCount + 1;
      if (wasReposted) {
        await unrepostThreadApi(props.thread.id);
      } else {
        await repostThreadApi(props.thread.id);
      }
      buttonElement.classList.remove("pending");
      dispatch("repostUpdated", {
        threadId: props.thread.id,
        isReposted: !wasReposted,
        repostCount: newRepostCount,
      });
    } catch {
      const buttonElement = event.currentTarget as HTMLElement;
      buttonElement.classList.remove("pending");
      notificationStore.error("Failed to update repost");
    }
  }
  async function toggleBookmark(event: MouseEvent) {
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
      const wasBookmarked = props.thread.isBookmarked;
      let resp;
      let newBookmarkCount = wasBookmarked
        ? Math.max(0, props.thread.bookmarkCount - 1)
        : props.thread.bookmarkCount + 1;
      if (wasBookmarked) {
        resp = await unbookmarkThread(props.thread.id);
        notificationStore.success("Removed from bookmarks");
      } else {
        resp = await bookmarkThread(props.thread.id);
        notificationStore.success("Added to bookmarks");
      }
      if (resp && resp.data) {
        newBookmarkCount = resp.data.bookmarkCount;
      }
      buttonElement.classList.remove("pending");
      dispatch("bookmarkUpdated", {
        threadId: props.thread.id,
        isBookmarked: !wasBookmarked,
        bookmarkCount: newBookmarkCount,
      });
    } catch {
      const buttonElement = event.currentTarget as HTMLElement;
      buttonElement.classList.remove("pending");
      notificationStore.error("Failed to update bookmark");
    }
  }

  async function handleDelete() {
    if (!isOwnThread) return;
    isDeleting = true;
    try {
      await deleteThreadApi(props.thread.id);

      dispatch("delete", { threadId: props.thread.id });
      window.dispatchEvent(
        new CustomEvent("threadDeleted", {
          detail: { threadId: props.thread.id },
        })
      );
    } catch {
      alert("Failed to delete thread");
    } finally {
      isDeleting = false;
      showDeleteConfirm = false;
    }
  }
  let isPinnedByAuthor = $state(props.thread.isPinnedByAuthor ?? false);
  async function handlePin(event: MouseEvent) {
    if (!props.showPinOption || !isOwnThread) return;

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

      const wasPinned = isPinnedByAuthor;

      if (wasPinned) {
        await unpinThreadApi(props.thread.id);
        isPinnedByAuthor = false;
        notificationStore.success("Thread unpinned from profile");
      } else {
        await pinThreadApi(props.thread.id);
        isPinnedByAuthor = true;
        notificationStore.success("Thread pinned to profile");
      }

      buttonElement.classList.remove("pending");

      dispatch("pinToggle", {
        threadId: props.thread.id,
        isPinned: isPinnedByAuthor,
      });
    } catch {
      const buttonElement = event.currentTarget as HTMLElement;
      buttonElement.classList.remove("pending");

      notificationStore.error("Failed to update pin status");
    }
  }
  function openReplyModal(event: MouseEvent) {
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

    replyModalTargetThread.set(props.thread);
    isReplyModalOpen.set(true);
  }
  function openSendModal(event: MouseEvent) {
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

    sendThreadModalTarget.set(props.thread);
    isSendThreadModalOpen.set(true);
  }
  function openMediaOverlay(index: number) {
    currentMediaIndex = index;

    if (props.isDetailView) {
      if (props.thread.mediaUrls) {
        dispatch("mediaOpen", {
          mediaUrls: props.thread.mediaUrls,
          startIndex: index,
          thread: props.thread,
        });
      }
    } else {
      showMediaOverlay = true;

      if (props.thread.mediaUrls) {
        dispatch("mediaOpen", {
          mediaUrls: props.thread.mediaUrls,
          startIndex: index,
          thread: props.thread,
        });
      }
    }
  }

  function nextMedia() {
    if (!props.thread.mediaUrls) return;
    currentMediaIndex = (currentMediaIndex + 1) % props.thread.mediaUrls.length;
  }
  function previousMedia() {
    if (!props.thread.mediaUrls) return;
    currentMediaIndex =
      currentMediaIndex === 0
        ? props.thread.mediaUrls.length - 1
        : currentMediaIndex - 1;
  }
  export function handleThreadKeydown(event: KeyboardEvent) {
    if (event.key === "Enter") {
      const mouseEvent = new MouseEvent("click", {
        view: window,
        bubbles: true,
        cancelable: true,
      });
      Object.defineProperty(mouseEvent, "currentTarget", {
        value: event.currentTarget,
        enumerable: true,
      });
      Object.defineProperty(mouseEvent, "target", {
        value: event.target,
        enumerable: true,
      });
      handleThreadClick(mouseEvent);
    }
  }

  function handleThreadClick(event: MouseEvent) {
    if (!props.thread) {
      return;
    }

    if (props.isDetailView) return;

    if (props.disableNavigation) return;

    const target = event.target as HTMLElement;
    if (target.closest("button") || target.closest("a")) return;
    try {
      let threadToNavigateTo: string;

      if (props.navigateToParent && props.thread.parentThreadId) {
        threadToNavigateTo = props.thread.parentThreadId;
      } else {
        threadToNavigateTo = props.thread.id;
      }
      if (threadToNavigateTo) {
        navigate(`/thread/${threadToNavigateTo}`);
      }
    } catch {
      alert("Error navigating to thread");
    }
  }
  async function handleVote(optionIndex: number) {
    if (!poll || poll.status === "CLOSED" || poll.userVotedOptionIndex !== -1) {
      return;
    }

    try {
      const pollButtons = document.querySelectorAll(".poll-option-btn");
      pollButtons.forEach((btn) => btn.classList.add("voting"));

      const response = await import("@/services/threadApi").then((api) =>
        api.interactWithTarget(props.thread.id, "VOTE", "THREAD", optionIndex)
      );

      if (response && response.pollResults) {
        poll = {
          ...poll,
          userVotedOptionIndex: optionIndex,
          totalVotes: response.pollResults.totalVotes || 0,
          status: response.pollResults.status || poll.status,
          expiresAt: response.pollResults.expiresAt || poll.expiresAt,
        };

        poll = poll;

        notificationStore.success("Vote submitted successfully!");

        dispatch("pollVoted", {
          threadId: props.thread.id,
          optionIndex,
          pollResults: response.pollResults,
        });
      }
    } catch {
      notificationStore.error("Failed to submit vote. Please try again.");
    } finally {
      const pollButtons = document.querySelectorAll(".poll-option-btn");
      pollButtons.forEach((btn) => btn.classList.remove("voting"));
    }
  }

  onMount(() => {
    const handleHashtagClick = (event: CustomEvent) => {
      event.stopPropagation();
      const tag = event.detail;
      navigate(`/explore?q=${encodeURIComponent("#" + tag)}`);
    };

    window.addEventListener(
      "hashtagClick",
      handleHashtagClick as EventListener
    );
    const handleThreadCreatedFromModal = () => {};
    window.addEventListener(
      "threadCreatedFromModal",
      handleThreadCreatedFromModal as EventListener
    );
    const handleReplyPosted = (event: CustomEvent) => {
      if (event.detail && event.detail.parentThreadId === props.thread.id) {
        hasReplied = true;

        if (event.detail.replyCount !== undefined) {
          replyCount = event.detail.replyCount;
        } else {
          replyCount = replyCount + 1;
        }

        dispatch("replied", { threadId: props.thread.id });
      }
    };

    window.addEventListener("replyPosted", handleReplyPosted as EventListener);

    if (props.thread && props.thread.parentThreadId && !parentThreadAuthor) {
      const windowObj = window as typeof window & {
        parentThreadAuthors?: Map<
          string,
          { username: string; name: string; id: string }
        >;
      };
      if (typeof windowObj.parentThreadAuthors === "undefined") {
        windowObj.parentThreadAuthors = new Map();
      }
      if (windowObj.parentThreadAuthors?.has(props.thread.parentThreadId)) {
        const cachedAuthor = windowObj.parentThreadAuthors.get(
          props.thread.parentThreadId
        );
        if (cachedAuthor) {
          parentThreadAuthor = cachedAuthor;
        }
      } else {
        isLoadingParent = true;
        fetchThreadDetail(props.thread.parentThreadId)
          .then((response) => {
            if (response && response.author) {
              const author = {
                username: response.author.username,
                name: response.author.name,
                id: response.author.id,
              };
              parentThreadAuthor = author;

              windowObj.parentThreadAuthors?.set(
                props.thread.parentThreadId!,
                author
              );
            } else {
              const author = {
                username: "unknown",
                name: "Unknown User",
                id: "",
              };
              parentThreadAuthor = author;
              windowObj.parentThreadAuthors?.set(
                props.thread.parentThreadId!,
                author
              );
            }
          })
          .catch(() => {
            const author = {
              username: "unknown",
              name: "Unknown User",
              id: "",
            };
            parentThreadAuthor = author;
            windowObj.parentThreadAuthors?.set(
              props.thread.parentThreadId!,
              author
            );
          })
          .finally(() => {
            isLoadingParent = false;
          });
      }
    }

    return () => {
      window.removeEventListener(
        "hashtagClick",
        handleHashtagClick as EventListener
      );
      window.removeEventListener(
        "threadCreatedFromModal",
        handleThreadCreatedFromModal as EventListener
      );
      window.removeEventListener(
        "replyPosted",
        handleReplyPosted as EventListener
      );
    };
  });
</script>

{#if props.thread.isAdvertisement}
  <!-- Advertisement Thread Design -->
  <div
    class="advertisement-container"
    role="complementary"
    aria-label="Advertisement"
  >
    <div class="ad-header">
      <span class="ad-label">Ad</span>
      <span class="ad-promoter">Promoted by {props.thread.author.name}</span>
    </div>
    <div class="ad-content">
      <div class="ad-link">
        {#if props.thread.mediaUrls && props.thread.mediaUrls.length > 0}
          <img
            src={props.thread.mediaUrls[0]}
            alt="Advertisement"
            class="ad-image"
          />
        {/if}
        <div class="ad-text">
          <h4 class="ad-title">
            {props.thread.content.split("\n")[0] || "Advertisement"}
          </h4>
          {#if props.thread.content.split("\n").length > 1}
            <p class="ad-description">
              {props.thread.content.split("\n").slice(1).join(" ")}
            </p>
          {/if}
          <span class="ad-cta">Learn More</span>
        </div>
      </div>
    </div>
    <div class="ad-footer">
      <button type="button" class="ad-options-btn" title="Ad options">⋮</button>
    </div>
  </div>
{:else}
  <!-- Regular Thread Design -->
  <div
    class="thread"
    class:detail-view={props.isDetailView}
    class:has-replied={props.thread.hasReplied}
    onclick={handleThreadClick}
    onkeydown={handleThreadKeydown}
    role="button"
    tabindex="0"
    aria-label="View thread details"
  >
    {#if props.isReposted && props.repostedBy}
      <div class="repost-header">
        <span class="repost-icon">🔄</span>
        <span class="repost-text">{props.repostedBy.name} reposted</span>
      </div>
    {/if}

    {#if props.thread.originalThread}
      <div class="repost-to">
        <span>
          <!-- New repost SVG icon -->
          <svg
            xmlns="http://www.w3.org/2000/svg"
            width="14"
            height="14"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
            class="repost-icon"
          >
            <path d="M17 1l4 4-4 4" />
            <path d="M21 5H10a7 7 0 0 0 0 14h1" />
          </svg>
          reposted from
          <a
            href="/profile/{props.thread.originalThread.author.username}"
            use:link
            class="repost-username"
            >@{props.thread.originalThread.author.username}</a
          >
        </span>
      </div>
    {/if}

    <div class="thread-main">
      <div class="thread-avatar">
        <a href="/profile/{props.thread.author.username}" use:link>
          <img
            src={props.thread.author.profilePicture || "/default-avatar.png"}
            alt={props.thread.author.name}
            class="avatar"
          />
        </a>
      </div>

      <div class="thread-content">
        <div class="thread-header">
          <div class="author-info">
            <a
              href="/profile/{props.thread.author.username}"
              use:link
              class="author-name"
            >
              {props.thread.author.name}
              {#if props.thread.author.isVerified}
                <span class="verified-badge">✔️</span>
              {/if}
            </a>
            <a
              href="/profile/{props.thread.author.username}"
              use:link
              class="author-username"
            >
              @{props.thread.author.username}
            </a> <span class="dot">·</span>
            <time class="timestamp">
              {formatDistanceToNowStrict(
                new Date(props.thread.publishedAt || props.thread.createdAt),
                { locale: idLocale }
              )}
            </time>
          </div>

          <div class="thread-actions">
            {#if isOwnThread}
              <button
                class="action-btn"
                onclick={() => (showDeleteConfirm = true)}
                title="Delete thread"
                type="button">⋮</button
              >
            {/if}
            {#if props.showPinOption && isOwnThread}
              <button
                class="action-btn pin-btn"
                class:active={isPinnedByAuthor}
                onclick={handlePin}
                title={isPinnedByAuthor
                  ? "Unpin from profile"
                  : "Pin to profile"}
                aria-label={isPinnedByAuthor
                  ? "Unpin from profile"
                  : "Pin to profile"}
                type="button"
              >
                <svg
                  viewBox="0 0 24 24"
                  width="20"
                  height="20"
                  fill={isPinnedByAuthor
                    ? "var(--bookmark-color, #FFAD1F)"
                    : "none"}
                  stroke={isPinnedByAuthor
                    ? "var(--bookmark-color, #FFAD1F)"
                    : "var(--text-secondary)"}
                  stroke-width="2"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                >
                  <line x1="12" y1="17" x2="12" y2="22"></line>
                  <path d="m5 17 14 0"></path>
                  <path
                    d="M12 9.5c1.5 0 3-1 3-2.5s-1.5-2.5-3-2.5-3 1-3 2.5 1.5 2.5 3 2.5z"
                  ></path>
                  <path d="M12 2v7.5"></path>
                </svg>
                <div class="interaction-ripple"></div>
              </button>
            {/if}
          </div>
        </div>

        {#if props.thread && props.thread.categories && props.thread.categories.length > 0}
          <div class="categories">
            {#each props.thread.categories as category (category.id)}
              <span class="category">{category.name}</span>
            {/each}
          </div>
        {/if}

        {#if props.thread && props.thread.parentThreadId}
          <div class="replying-to">
            <span>
              <svg
                xmlns="http://www.w3.org/2000/svg"
                width="14"
                height="14"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
                class="reply-icon"
              >
                <polyline points="9 14 4 9 9 4"></polyline>
                <path d="M20 20v-7a4 4 0 0 0-4-4H4"></path>
              </svg>
              reply to
              {#if isLoadingParent}
                <span class="replying-username">@loading...</span>
              {:else if parentThreadAuthor && parentThreadAuthor.username && parentThreadAuthor.username !== "unknown"}
                <a
                  href="/profile/{parentThreadAuthor.username}"
                  use:link
                  class="replying-username">@{parentThreadAuthor.username}</a
                >
              {:else if props.thread.author && props.thread.author.username}
                <a
                  href="/profile/{props.thread.author.username}"
                  use:link
                  class="replying-username">@{props.thread.author.username}</a
                >
              {:else}
                <span class="replying-username">@unknown</span>
              {/if}
            </span>
          </div>
        {/if}
        <div class="content-text">
          <!-- eslint-disable-next-line svelte/no-at-html-tags -->
          {@html formatContentWithRichText(props.thread.content)}
        </div>

        {#if poll}
          <div class="poll-container">
            <div class="poll-question">{poll.question}</div>

            <div class="poll-options">
              {#each poll.options as option, index (index)}
                <button
                  class="poll-option-btn"
                  class:voted={poll.userVotedOptionIndex === index}
                  class:disabled={poll.status === "CLOSED" ||
                    poll.userVotedOptionIndex !== -1}
                  onclick={() => handleVote(index)}
                  type="button"
                >
                  <div class="poll-option-content">
                    <span class="poll-option-text">{option}</span>

                    {#if poll.userVotedOptionIndex !== -1 || poll.status === "CLOSED"}
                      <span class="poll-option-percent">
                        {Math.round(
                          ((poll.results?.[index] || 0) /
                            Math.max(poll.totalVotes, 1)) *
                            100
                        )}%
                      </span>
                    {/if}
                  </div>
                  {#if poll.userVotedOptionIndex !== -1 || poll.status === "CLOSED"}
                    <div class="poll-option-progress-container">
                      <div
                        class="poll-option-progress"
                        class:full-width={((poll.results?.[index] || 0) /
                          Math.max(poll.totalVotes, 1)) *
                          100 >=
                          100}
                        class:half-width={((poll.results?.[index] || 0) /
                          Math.max(poll.totalVotes, 1)) *
                          100 >=
                          50 &&
                          ((poll.results?.[index] || 0) /
                            Math.max(poll.totalVotes, 1)) *
                            100 <
                            100}
                        class:quarter-width={((poll.results?.[index] || 0) /
                          Math.max(poll.totalVotes, 1)) *
                          100 >=
                          25 &&
                          ((poll.results?.[index] || 0) /
                            Math.max(poll.totalVotes, 1)) *
                            100 <
                            50}
                        class:small-width={((poll.results?.[index] || 0) /
                          Math.max(poll.totalVotes, 1)) *
                          100 >
                          0 &&
                          ((poll.results?.[index] || 0) /
                            Math.max(poll.totalVotes, 1)) *
                            100 <
                            25}
                      ></div>
                    </div>
                  {/if}

                  {#if poll.userVotedOptionIndex === index}
                    <span class="voted-indicator">✓</span>
                  {/if}
                </button>
              {/each}
            </div>
            <div class="poll-footer">
              <span class="poll-total-votes">{poll.totalVotes} votes</span>
              <span class="poll-status">
                {#if poll.status === "ACTIVE"}
                  {#if poll.expiresAt}
                    Poll ends {formatDistanceToNowStrict(
                      new Date(poll.expiresAt),
                      { addSuffix: true, locale: idLocale }
                    )}
                  {:else}
                    Active poll
                  {/if}
                {:else}
                  Poll ended
                {/if}
              </span>
            </div>
          </div>
        {/if}

        {#if props.thread.mediaUrls && props.thread.mediaUrls.length > 0}
          <div class="media-grid {gridClass}">
            {#each props.thread.mediaUrls.slice(0, 4) as mediaUrl, index (mediaUrl)}
              <div
                class="media-item"
                onclick={() => openMediaOverlay(index)}
                onkeydown={(e) => e.key === "Enter" && openMediaOverlay(index)}
                role="button"
                tabindex="0"
                aria-label="View media {index + 1}"
              >
                {#if mediaUrl.endsWith(".mp4")}
                  <video src={mediaUrl} controls={false} muted>
                    <track kind="captions" src="" label="English" />
                  </video>
                {:else}
                  <img src={mediaUrl} alt="Thread media" loading="lazy" />
                {/if}
                {#if index === 3 && props.thread.mediaUrls.length > 4}
                  <div class="more-media-overlay">
                    <span>+{props.thread.mediaUrls.length - 4}</span>
                  </div>
                {/if}
              </div>
            {/each}
          </div>
        {/if}

        <div class="interaction-buttons">
          <button
            class="interact-btn reply"
            onclick={openReplyModal}
            class:has-interaction={hasReplied}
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
                  d="M21 11.5a8.38 8.38 0 01-.9 3.8 8.5 8.5 0 01-7.6 4.7 8.38 8.38 0 01-3.8-.9L3 21l1.9-5.7a8.38 8.38 0 01-.9-3.8 8.5 8.5 0 014.7-7.6 8.38 8.38 0 013.8-.9h.5a8.48 8.48 0 018 8v.5z"
                  stroke="currentColor"
                  stroke-width="2"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  fill="none"
                />
              </svg>
            </span>
            <span class="count">{replyCount || ""}</span>
            <div class="interaction-ripple"></div>
          </button>
          <button
            class="interact-btn repost"
            onclick={toggleRepost}
            class:active={props.thread.isReposted}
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
            <span class="count">{props.thread.repostCount || ""}</span>
            <div class="interaction-ripple"></div>
          </button>
          <button
            class="interact-btn like"
            onclick={toggleLike}
            class:active={props.thread.isLiked}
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
                  d="M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z"
                  stroke="currentColor"
                  stroke-width="2"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                />
              </svg>
            </span>
            <span class="count">{props.thread.likeCount || ""}</span>
            <div class="interaction-ripple"></div>
          </button>
          <button
            type="button"
            class="interact-btn bookmark"
            class:active={props.thread.isBookmarked}
            onclick={toggleBookmark}
            aria-label={props.thread.isBookmarked
              ? "Remove from bookmarks"
              : "Add to bookmarks"}
          >
            <span class="interaction-icon">
              {#if props.thread.isBookmarked}
                <!-- Filled bookmark icon -->
                <svg
                  xmlns="http://www.w3.org/2000/svg"
                  viewBox="0 0 24 24"
                  fill="currentColor"
                  width="20"
                  height="20"
                >
                  <path d="M5 5a2 2 0 012-2h10a2 2 0 012 2v16l-7-3.5L5 21V5z" />
                </svg>
              {:else}
                <!-- Outline bookmark icon -->
                <svg
                  xmlns="http://www.w3.org/2000/svg"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  width="20"
                  height="20"
                  stroke-width="2"
                >
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    d="M5 5a2 2 0 012-2h10a2 2 0 012 2v16l-7-3.5L5 21V5z"
                  />
                </svg>
              {/if}
            </span>
            <span class="count">{props.thread.bookmarkCount || ""}</span>
            <div class="interaction-ripple"></div>
          </button>
          <button
            class="interact-btn send"
            onclick={openSendModal}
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
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path d="M22 2L11 13" />
                <polygon points="22 2 15 22 11 13 2 9 22 2" />
              </svg>
            </span>
          </button>
        </div>
      </div>
    </div>
  </div>
{/if}

{#if showDeleteConfirm}
  <div
    class="modal-backdrop"
    onclick={(e) => e.target === e.currentTarget && (showDeleteConfirm = false)}
    onkeydown={(e) => e.key === "Escape" && (showDeleteConfirm = false)}
    role="dialog"
    aria-modal="true"
    aria-labelledby="delete-modal-title"
    tabindex="-1"
  >
    <div class="delete-confirm-modal">
      <div class="modal-header">
        <div class="modal-icon">
          <svg
            xmlns="http://www.w3.org/2000/svg"
            width="24"
            height="24"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <polyline points="3,6 5,6 21,6"></polyline>
            <path
              d="m19,6v14a2,2 0 0,1 -2,2H7a2,2 0 0,1 -2,-2V6m3,0V4a2,2 0 0,1 2,-2h4a2,2 0 0,1 2,2v2"
            ></path>
            <line x1="10" y1="11" x2="10" y2="17"></line>
            <line x1="14" y1="11" x2="14" y2="17"></line>
          </svg>
        </div>
        <h3>Hapus Thread?</h3>
        <button
          class="modal-close"
          onclick={() => (showDeleteConfirm = false)}
          type="button"
          aria-label="Tutup modal"
        >
          <svg
            xmlns="http://www.w3.org/2000/svg"
            width="20"
            height="20"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <line x1="18" y1="6" x2="6" y2="18"></line>
            <line x1="6" y1="6" x2="18" y2="18"></line>
          </svg>
        </button>
      </div>

      <div class="modal-body">
        <p>
          Tindakan ini tidak dapat dibatalkan. Thread akan dihapus secara
          permanen.
        </p>
        <div class="warning-notice">
          <svg
            xmlns="http://www.w3.org/2000/svg"
            width="16"
            height="16"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <triangle points="7.86,2 16.14,2 22,12 16.14,22 7.86,22 2,12"
            ></triangle>
            <line x1="12" y1="8" x2="12" y2="12"></line>
            <line x1="12" y1="16" x2="12.01" y2="16"></line>
          </svg>
          <span>Semua balasan dan interaksi akan hilang</span>
        </div>
      </div>

      <div class="modal-actions">
        <button
          class="cancel-btn"
          onclick={() => (showDeleteConfirm = false)}
          type="button"
        >
          Batal
        </button>
        <button
          class="delete-btn"
          onclick={handleDelete}
          disabled={isDeleting}
          type="button"
        >
          {#if isDeleting}
            <div class="loading-spinner"></div>
            Menghapus...
          {:else}
            <svg
              xmlns="http://www.w3.org/2000/svg"
              width="16"
              height="16"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <polyline points="3,6 5,6 21,6"></polyline>
              <path
                d="m19,6v14a2,2 0 0,1 -2,2H7a2,2 0 0,1 -2,-2V6m3,0V4a2,2 0 0,1 2,-2h4a2,2 0 0,1 2,2v2"
              ></path>
            </svg>
            Hapus Thread
          {/if}
        </button>
      </div>
    </div>
  </div>
{/if}

{#if showMediaOverlay && props.thread.mediaUrls}
  <div
    class="media-overlay"
    onclick={(e) => e.target === e.currentTarget && (showMediaOverlay = false)}
    onkeydown={(e) => e.key === "Escape" && (showMediaOverlay = false)}
    role="dialog"
    aria-modal="true"
    aria-label="Media viewer"
    tabindex="-1"
  >
    <div class="media-overlay-content">
      <div class="media-counter">
        {currentMediaIndex + 1} / {props.thread.mediaUrls.length}
      </div>

      {#if hasMultipleMedia}
        <button
          class="nav-btn prev"
          onclick={(e) => {
            e.stopPropagation();
            previousMedia();
          }}
          disabled={currentMediaIndex === 0}
          type="button"
        >
          ←
        </button>
        <button
          class="nav-btn next"
          onclick={(e) => {
            e.stopPropagation();
            nextMedia();
          }}
          disabled={currentMediaIndex === props.thread.mediaUrls.length - 1}
          type="button"
        >
          →
        </button>
      {/if}

      {#if props.thread.mediaUrls[currentMediaIndex].endsWith(".mp4")}
        <video
          src={props.thread.mediaUrls[currentMediaIndex]}
          controls
          autoplay
        >
          <track kind="captions" src="" label="English" />
        </video>
      {:else}
        <img src={props.thread.mediaUrls[currentMediaIndex]} alt="Media view" />
      {/if}
    </div>
  </div>
{/if}

<style lang="scss">
  .advertisement-container {
    padding: 0.8rem 1rem;
    border: 1px solid var(--border-secondary);
    background-color: var(--bg-secondary);
    margin: 0.5rem 0;
    position: relative;
    font-size: 0.9rem;
    color: var(--text-primary);

    &:hover {
      background-color: var(--bg-secondary-hover);
    }
  }

  .ad-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 0.5rem;
  }

  .ad-label {
    font-size: 0.75rem;
    color: var(--text-secondary);
    font-weight: bold;
    text-transform: uppercase;
    border: 1px solid var(--text-secondary);
    padding: 1px 4px;
    border-radius: 3px;
    line-height: 1;
  }

  .ad-promoter {
    font-size: 0.8rem;
    color: var(--text-secondary);
  }

  .ad-content {
    display: block;
  }

  .ad-link {
    text-decoration: none;
    color: inherit;
    display: block;
  }

  .ad-image {
    max-width: 100%;
    height: auto;
    border-radius: var(--border-radius-medium);
    margin-bottom: 0.5rem;
    aspect-ratio: 16 / 5;
    object-fit: cover;
    display: block;
  }

  .ad-text {
    h4.ad-title {
      font-weight: 600;
      margin: 0 0 0.2rem 0;
      font-size: 1em;
    }

    p.ad-description {
      font-size: 0.95em;
      color: var(--text-primary);
      margin: 0 0 0.4rem 0;
      line-height: 1.4;
    }

    .ad-cta {
      font-size: 0.85em;
      color: var(--text-accent);
      font-weight: 600;
    }
  }

  .ad-footer {
    margin-top: 0.5rem;
    text-align: right;
  }

  .ad-options-btn {
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    padding: 0.2rem;
    font-weight: bold;
    border-radius: 50%;

    &:hover {
      background-color: var(--button-secondary-hover-bg);
      color: var(--text-primary);
    }
  }

  .thread {
    padding: 1rem;
    border-bottom: 1px solid var(--border-color);
    cursor: pointer;
    transition: background-color 0.2s;

    &:hover {
      background-color: var(--hover-bg);
    }

    &.detail-view {
      cursor: default;
      &:hover {
        background-color: transparent;
      }
    }
  }

  .repost-header {
    font-size: 0.9rem;
    color: var(--text-secondary);
    margin-bottom: 0.5rem;
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .repost-to {
    font-size: 0.85rem;
    color: var(--text-secondary);
    margin-bottom: 0.5rem;
    margin-top: -0.25rem;
    display: flex;
    align-items: center;

    .repost-icon {
      margin-right: 5px;
    }
    span {
      display: flex;
      align-items: center;
    }
    .repost-username {
      color: var(--color-primary, #1d9bf0);
      font-weight: 500;
      text-decoration: none;
      margin-left: 4px;
      &:hover {
        text-decoration: underline;
      }
    }
  }

  .thread-main {
    display: flex;
    gap: 1rem;
  }

  .thread-avatar {
    flex-shrink: 0;
    .avatar {
      width: 48px;
      height: 48px;
      border-radius: 50%;
      object-fit: cover;
    }
  }

  .thread-content {
    flex-grow: 1;
    min-width: 0;
  }

  .thread-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    margin-bottom: 0.5rem;
  }

  .author-info {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    flex-wrap: wrap;

    .author-name {
      font-weight: bold;
      color: var(--text-primary);
      text-decoration: none;
      &:hover {
        text-decoration: underline;
      }
    }

    .author-username {
      color: var(--text-secondary);
    }

    .dot {
      color: var(--text-secondary);
    }
    .timestamp {
      color: var(--text-secondary);
      font-size: 0.9rem;
    }
  }

  .categories {
    display: flex;
    gap: 0.5rem;
    margin-bottom: 0.5rem;
    flex-wrap: wrap;

    .category {
      font-size: 0.8rem;
      padding: 0.2rem 0.5rem;
      background: var(--category-bg);
      color: var(--category-text);
      border-radius: 1rem;
    }
  }

  .content-text {
    margin-bottom: 0.5rem;
    white-space: pre-wrap;
    word-break: break-word;

    :global(.mention) {
      color: var(--text-accent);
      text-decoration: none;
      font-weight: 600;
      transition: text-decoration 0.2s ease;

      &:hover {
        text-decoration: underline;
      }

      &:active {
        color: var(--text-accent-hover);
      }
    }

    :global(.hashtag) {
      color: var(--hashtag-color, #1d9bf0);
      font-weight: 600;
      text-decoration: none;
      transition: all 0.2s ease;

      &:hover {
        text-decoration: underline;
        color: var(--hashtag-color-hover, #1a8cd8);
        background-color: rgba(29, 155, 240, 0.1);
        border-radius: 4px;
      }
    }
  }

  .poll-container {
    margin-bottom: 0.5rem;
    padding: 0.5rem;
    border: 1px solid var(--border-color);
    border-radius: 0.5rem;
    background: var(--bg-secondary);

    .poll-question {
      font-weight: bold;
      margin-bottom: 0.5rem;
    }

    .poll-options {
      display: flex;
      flex-direction: column;
      gap: 0.5rem;
      .poll-option-btn {
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: 0.5rem;
        border: 1px solid var(--border-color);
        border-radius: 0.5rem;
        background: var(--bg-primary);
        cursor: pointer;
        transition: background-color 0.2s;
        position: relative;

        &:hover {
          background-color: var(--hover-bg);
        }

        &.voted {
          background-color: var(--voted-bg);
        }
        &.disabled {
          cursor: not-allowed;
          opacity: 0.6;
        }

        .poll-option-content {
          display: flex;
          align-items: center;
          gap: 0.5rem;

          .poll-option-text {
            font-weight: bold;
          }

          .poll-option-percent {
            font-size: 0.9rem;
            color: var(--text-secondary);
          }
        }

        .poll-option-progress {
          height: 4px;
          background: var(--progress-color);
          border-radius: 2px;
        }

        .voted-indicator {
          font-size: 1.2rem;
          color: var(--accent-color);
        }
      }
    }

    .poll-footer {
      display: flex;
      justify-content: space-between;
      margin-top: 0.5rem;
      font-size: 0.9rem;
      color: var(--text-secondary);

      .poll-total-votes {
        font-weight: bold;
      }

      .poll-status {
        font-style: italic;
      }
    }
  }

  .media-grid {
    border-radius: 1rem;
    overflow: hidden;
    display: grid;
    gap: 2px;
    margin-bottom: 0.5rem;

    &.single-media {
      grid-template-columns: 1fr;
    }

    &.two-media {
      grid-template-columns: repeat(2, 1fr);
    }

    &.three-media {
      grid-template-columns: repeat(2, 1fr);
      .media-item:first-child {
        grid-column: span 2;
      }
    }

    &.four-media {
      grid-template-columns: repeat(2, 1fr);
      grid-template-rows: repeat(2, 1fr);
    }

    .media-item {
      position: relative;
      padding-top: 56.25%;
      cursor: pointer;
      overflow: hidden;

      img,
      video {
        position: absolute;
        top: 0;
        left: 0;
        width: 100%;
        height: 100%;
        object-fit: cover;
      }

      .more-media-overlay {
        position: absolute;
        inset: 0;
        background: rgba(0, 0, 0, 0.5);
        display: flex;
        align-items: center;
        justify-content: center;
        color: white;
        font-size: 1.5rem;
        font-weight: bold;
      }
    }
  }

  .interaction-buttons {
    display: flex;
    justify-content: space-between;
    max-width: 425px;
    margin-top: 0.5rem;
    .interact-btn {
      display: flex;
      align-items: center;
      gap: 0.5rem;
      padding: 0.5rem;
      border: none;
      background: none;
      color: var(--text-secondary);
      cursor: pointer;
      border-radius: 50%;
      transition: all 0.2s;
      position: relative;
      overflow: hidden;

      &:hover {
        background-color: var(--button-hover);
      }
      &.active {
        color: var(--accent-color);
      }

      .count {
        font-size: 0.9rem;
      }

      .interaction-icon {
        display: flex;
        align-items: center;
        justify-content: center;
      }

      svg {
        transition: all 0.2s ease;
      }
      &.like {
        svg {
          fill: none;
          stroke: currentColor;
        }
        &.active {
          color: #f91880;
        }
        &:hover {
          background-color: rgba(249, 24, 128, 0.1);
          color: #f91880;
        }
        .interaction-icon {
          transition: transform 0.2s ease;
        }
        &.active .interaction-icon {
          transform: scale(1.15);
        }
        &.active svg {
          fill: #f91880 !important;
          stroke: #f91880;
        }
      }
      &.repost {
        &.active {
          color: var(--repost-color);
        }
        &:hover {
          background-color: rgba(0, 186, 124, 0.1);
          color: var(--repost-color);
        }
        .interaction-icon {
          transition: transform 0.3s ease;
        }
        &.active .interaction-icon {
          transform: rotate(90deg);
        }
        &.active svg {
          stroke: var(--repost-color);
        }
      }
      &.bookmark {
        &.active {
          color: var(--bookmark-color);
        }
        &:hover {
          background-color: rgba(255, 173, 31, 0.1);
          color: var(--bookmark-color);
        }
        .interaction-icon {
          transition: transform 0.2s ease;
        }
        &.active .interaction-icon {
          transform: scale(1.15);
        }
        &.active svg {
          fill: var(--bookmark-color);
          stroke: var(--bookmark-color);
        }
      }
      &.reply {
        &.has-interaction {
          color: var(--accent-color);
        }
        &:hover {
          background-color: rgba(29, 155, 240, 0.1);
          color: var(--accent-color);
        }
        &.has-interaction svg {
          stroke: var(--accent-color);
        }
      }
      &.send {
        &:hover {
          background-color: rgba(29, 155, 240, 0.1);
          color: var(--accent-color);
        }
      }
      .interaction-ripple {
        position: absolute;
        width: 35px;
        height: 35px;
        background: radial-gradient(
          circle,
          rgba(255, 255, 255, 0.7) 0%,
          rgba(255, 255, 255, 0) 70%
        );
        border-radius: 50%;
        transform: scale(0);
        pointer-events: none;
        opacity: 0;
        /* Removed transition here as we'll use animation instead */
      }
    }
  }
  .thread-actions {
    .action-btn {
      padding: 0.5rem;
      border: none;
      background: none;
      cursor: pointer;
      border-radius: 50%;
      color: var(--text-secondary);
      position: relative;
      overflow: hidden;
      transition: all 0.2s;

      &:hover {
        background-color: var(--button-hover);
      }

      &.active {
        color: var(--accent-color);
      }

      &.pin-btn {
        &.active {
          color: var(--bookmark-color);
        }

        &:hover {
          background-color: rgba(255, 173, 31, 0.1);
          color: var(--bookmark-color);
        }

        svg {
          transition: all 0.2s ease;
        }

        &.active svg {
          fill: var(--bookmark-color);
          stroke: var(--bookmark-color);
        }
      }

      &.pending {
        opacity: 0.7;
        pointer-events: none;
      }

      .interaction-ripple {
        position: absolute;
        width: 35px;
        height: 35px;
        background: radial-gradient(
          circle,
          rgba(255, 255, 255, 0.7) 0%,
          rgba(255, 255, 255, 0) 70%
        );
        border-radius: 50%;
        transform: scale(0);
        pointer-events: none;
        opacity: 0;
      }
    }
  }

  .media-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.9);
    display: flex;
    justify-content: center;
    align-items: center;
    z-index: 1000;

    .media-overlay-content {
      position: relative;
      max-width: 90vw;
      max-height: 90vh;

      img,
      video {
        max-width: 100%;
        max-height: 90vh;
        object-fit: contain;
      }

      .media-counter {
        position: absolute;
        top: 1rem;
        left: 50%;
        transform: translateX(-50%);
        color: white;
        background: rgba(0, 0, 0, 0.5);
        padding: 0.3rem 0.8rem;
        border-radius: 1rem;
        font-size: 0.9rem;
      }
    }
  }

  .nav-btn {
    position: absolute;
    top: 50%;
    transform: translateY(-50%);
    background: rgba(255, 255, 255, 0.2);
    border: none;
    color: white;
    padding: 1rem;
    cursor: pointer;
    font-size: 1.5rem;
    border-radius: 50%;
    transition: background-color 0.2s;

    &.prev {
      left: 1rem;
    }
    &.next {
      right: 1rem;
    }

    &:hover {
      background: rgba(255, 255, 255, 0.3);
    }

    &:disabled {
      opacity: 0.5;
      cursor: not-allowed;
    }
  }
  .modal-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.6);
    backdrop-filter: blur(4px);
    display: flex;
    justify-content: center;
    align-items: center;
    z-index: 1000;
    animation: fadeIn 0.2s ease-out;
  }

  @keyframes fadeIn {
    from {
      opacity: 0;
    }
    to {
      opacity: 1;
    }
  }

  @keyframes slideUp {
    from {
      opacity: 0;
      transform: translateY(20px) scale(0.95);
    }
    to {
      opacity: 1;
      transform: translateY(0) scale(1);
    }
  }
  .delete-confirm-modal {
    background: var(--bg-primary, #ffffff);
    border-radius: 20px;
    max-width: 90vw;
    width: 480px;
    box-shadow:
      0 20px 40px rgba(0, 0, 0, 0.15),
      0 8px 16px rgba(0, 0, 0, 0.1);
    border: 1px solid var(--border-color, #e1e8ed);
    animation: slideUp 0.3s ease-out;
    overflow: hidden;

    @media (max-width: 768px) {
      width: 95vw;
      max-width: 400px;
      border-radius: 16px;
    }

    .modal-header {
      display: flex;
      align-items: center;
      padding: 24px 24px 16px;
      border-bottom: 1px solid var(--border-color, #e1e8ed);
      position: relative;

      @media (max-width: 768px) {
        padding: 20px 20px 16px;
      }

      .modal-icon {
        width: 40px;
        height: 40px;
        border-radius: 50%;
        background: rgba(244, 67, 54, 0.1);
        display: flex;
        align-items: center;
        justify-content: center;
        margin-right: 16px;
        flex-shrink: 0;

        @media (max-width: 768px) {
          width: 36px;
          height: 36px;
          margin-right: 12px;
        }

        svg {
          color: var(--error-color, #f44336);
          width: 20px;
          height: 20px;

          @media (max-width: 768px) {
            width: 18px;
            height: 18px;
          }
        }
      }

      h3 {
        margin: 0;
        color: var(--text-primary, #14171a);
        font-size: 20px;
        font-weight: 700;
        flex: 1;

        @media (max-width: 768px) {
          font-size: 18px;
        }
      }

      .modal-close {
        position: absolute;
        top: 16px;
        right: 16px;
        background: transparent;
        border: none;
        cursor: pointer;
        padding: 8px;
        border-radius: 50%;
        color: var(--text-secondary, #657786);
        transition: all 0.2s ease;
        display: flex;
        align-items: center;
        justify-content: center;

        @media (max-width: 768px) {
          padding: 6px;
          top: 14px;
          right: 14px;
        }

        &:hover {
          background: var(--bg-secondary, #f7f9fa);
          color: var(--text-primary, #14171a);
        }

        &:active {
          transform: scale(0.95);
        }
      }
    }

    .modal-body {
      padding: 20px 24px;

      @media (max-width: 768px) {
        padding: 16px 20px;
      }

      p {
        margin: 0 0 16px;
        color: var(--text-secondary, #657786);
        font-size: 15px;
        line-height: 1.5;

        @media (max-width: 768px) {
          font-size: 14px;
          margin-bottom: 14px;
        }
      }

      .warning-notice {
        display: flex;
        align-items: center;
        gap: 8px;
        padding: 12px 16px;
        background: rgba(255, 193, 7, 0.1);
        border: 1px solid rgba(255, 193, 7, 0.2);
        border-radius: 12px;
        font-size: 13px;
        color: var(--text-secondary, #657786);

        @media (max-width: 768px) {
          padding: 10px 14px;
          font-size: 12px;
          border-radius: 10px;
        }

        svg {
          color: #ff9800;
          flex-shrink: 0;
        }
      }
    }

    .modal-actions {
      display: flex;
      justify-content: flex-end;
      gap: 12px;
      padding: 16px 24px 24px;
      background: var(--bg-secondary, #f7f9fa);

      @media (max-width: 768px) {
        padding: 14px 20px 20px;
        gap: 10px;
        flex-direction: column-reverse;
      }

      button {
        padding: 12px 24px;
        border-radius: 24px;
        border: none;
        font-weight: 600;
        cursor: pointer;
        font-size: 14px;
        transition: all 0.2s ease;
        display: flex;
        align-items: center;
        gap: 8px;
        min-height: 44px;
        justify-content: center;

        @media (max-width: 768px) {
          padding: 14px 20px;
          min-height: 48px;
          border-radius: 12px;
        }

        &:disabled {
          cursor: not-allowed;
        }

        &:active:not(:disabled) {
          transform: scale(0.98);
        }

        &.cancel-btn {
          background: var(--bg-primary, #ffffff);
          color: var(--text-primary, #14171a);
          border: 2px solid var(--border-color, #e1e8ed);

          &:hover:not(:disabled) {
            background: var(--bg-secondary, #f7f9fa);
            border-color: var(--text-secondary, #657786);
          }
        }

        &.delete-btn {
          background: var(--error-color, #f44336);
          color: white;
          position: relative;

          &:hover:not(:disabled) {
            background: #d32f2f;
            transform: translateY(-1px);
            box-shadow: 0 4px 12px rgba(244, 67, 54, 0.3);
          }

          &:disabled {
            opacity: 0.7;
            background: var(--error-color, #f44336);
          }

          .loading-spinner {
            width: 16px;
            height: 16px;
            border: 2px solid rgba(255, 255, 255, 0.3);
            border-radius: 50%;
            border-top-color: white;
            animation: spin 0.8s linear infinite;
          }
        }
      }
    }
  }

  .replying-to {
    font-size: 0.85rem;
    color: var(--text-secondary);
    margin-bottom: 0.5rem;
    margin-top: -0.25rem;
    display: flex;
    align-items: center;

    .reply-icon {
      margin-right: 5px;
    }

    span {
      display: flex;
      align-items: center;
    }

    .replying-username {
      color: var(--color-primary, #1d9bf0);
      font-weight: 500;
      text-decoration: none;
      margin-left: 4px;

      &:hover {
        text-decoration: underline;
      }
    }
  }
  .thread.has-replied {
    background-color: rgba(29, 155, 240, 0.07);
  }

  /* Keyframe animations */
  @keyframes spin {
    0% {
      transform: translateY(-50%) rotate(0deg);
    }
    100% {
      transform: translateY(-50%) rotate(360deg);
    }
  }
</style>
