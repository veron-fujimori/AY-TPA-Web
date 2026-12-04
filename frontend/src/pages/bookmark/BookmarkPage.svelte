<script lang="ts">
  import { onMount } from "svelte";
  import { fetchBookmarkedThreads } from "@/services/bookmarkApi";
  import Thread from "@/components/home/main-side/Thread.svelte";
  import LoadingSkeleton from "@/components/shared/LoadingSkeleton.svelte";
  import { notificationStore } from "@/stores/notificationStore";
  import { debounce } from "@/lib/utils/helpers";
  import AuthenticatedLayout from "@/components/shared/AuthenticatedLayout.svelte";
  import CreateThreadModal from "@/components/home/left-side/CreateThreadModal.svelte";
  import CreateReplyModal from "@/components/home/main-side/CreateReplyModal.svelte";
  import SendThreadModal from "@/components/home/main-side/SendThreadModal.svelte";
  import {
    isCreateThreadModalOpen,
    isReplyModalOpen,
    replyModalTargetThread,
    isSendThreadModalOpen,
    sendThreadModalTarget,
  } from "@/stores/uiStore";
  import { authStore } from "@/stores/authStore";
  // Responsive state management
  let innerWidth = 0;

  let threads = [];
  let filteredThreads = [];
  let isLoading = true;
  let error = null;
  let hasMore = false;
  let currentPage = 1;
  const pageSize = 10;
  let searchQuery = "";
  let allThreads = [];
  function handleBookmarkUpdate(event) {
    const { threadId, isBookmarked } = event.detail;

    // If thread is unbookmarked, remove it from the bookmark page
    if (!isBookmarked) {
      threads = threads.filter((t) => t.id !== threadId);
      allThreads = allThreads.filter((t) => t.id !== threadId);
      filteredThreads = filteredThreads.filter((t) => t.id !== threadId);

      notificationStore.info("Thread removed from bookmarks");
    } else {
      // If somehow a thread gets bookmarked while on bookmark page, update its state
      // This shouldn't normally happen since we're on the bookmark page, but good to handle
      threads = threads.map((thread) =>
        thread.id === threadId ? { ...thread, isBookmarked } : thread
      );

      allThreads = allThreads.map((thread) =>
        thread.id === threadId ? { ...thread, isBookmarked } : thread
      );

      filteredThreads = filteredThreads.map((thread) =>
        thread.id === threadId ? { ...thread, isBookmarked } : thread
      );
    }
  }
  function handleLikeUpdate(event) {
    const { threadId, isLiked, likeCount } = event.detail;

    // Update threads array with proper reactivity
    threads = threads.map((thread) =>
      thread.id === threadId ? { ...thread, isLiked, likeCount } : thread
    );

    // Update allThreads array with proper reactivity
    allThreads = allThreads.map((thread) =>
      thread.id === threadId ? { ...thread, isLiked, likeCount } : thread
    );

    // Update filteredThreads array with proper reactivity
    filteredThreads = filteredThreads.map((thread) =>
      thread.id === threadId ? { ...thread, isLiked, likeCount } : thread
    );
  }

  function handleRepostUpdate(event) {
    const { threadId, isReposted, repostCount } = event.detail;

    // Update threads array with proper reactivity
    threads = threads.map((thread) =>
      thread.id === threadId ? { ...thread, isReposted, repostCount } : thread
    );

    // Update allThreads array with proper reactivity
    allThreads = allThreads.map((thread) =>
      thread.id === threadId ? { ...thread, isReposted, repostCount } : thread
    );

    // Update filteredThreads array with proper reactivity
    filteredThreads = filteredThreads.map((thread) =>
      thread.id === threadId ? { ...thread, isReposted, repostCount } : thread
    );
  }
  function handleReplyReplied(event) {
    const { threadId } = event.detail;

    threads = threads.map((thread) =>
      thread.id === threadId ? { ...thread, hasReplied: true } : thread
    );

    allThreads = allThreads.map((thread) =>
      thread.id === threadId ? { ...thread, hasReplied: true } : thread
    );

    filteredThreads = filteredThreads.map((thread) =>
      thread.id === threadId ? { ...thread, hasReplied: true } : thread
    );

  }

  function handleCreateModalClose() {
    isCreateThreadModalOpen.set(false);
  }

  function handleThreadCreatedFromModal(event: CustomEvent) {
    isCreateThreadModalOpen.set(false);
  }

  function handleReplyModalClose() {
    isReplyModalOpen.set(false);
    replyModalTargetThread.set(null);
  }

  function handleReplyCreatedFromModal(
    event: CustomEvent<{ parentThreadId: string }>
  ) {
    const { parentThreadId } = event.detail;
    window.dispatchEvent(
      new CustomEvent("replyPosted", { detail: { parentThreadId } })
    );
  }

  function handleSendModalClose() {
    isSendThreadModalOpen.set(false);
    sendThreadModalTarget.set(null);
  }

  function handleThreadSentFromModal(
    event: CustomEvent<{ threadId: string; recipientId: string }>
  ) {
    console.log(
      `BookmarkPage: Thread ${event.detail.threadId} sent via MODAL to ${event.detail.recipientId}`
    );
  }

  $: userAvatar = $authStore.user?.profilePicture || "/default-avatar.png";

  const debouncedSearch = debounce((query) => {
    performSearch(query);
  }, 300);

  $: {
    if (searchQuery !== undefined) {
      debouncedSearch(searchQuery);
    }
  }

  function performSearch(query) {
    if (!query || query.trim() === "") {
      filteredThreads = [...allThreads];
      return;
    }

    const lowerQuery = query.toLowerCase();
    filteredThreads = allThreads.filter((thread) => {
      if (thread.content && thread.content.toLowerCase().includes(lowerQuery)) {
        return true;
      }

      if (
        thread.user &&
        thread.user.username &&
        thread.user.username.toLowerCase().includes(lowerQuery)
      ) {
        return true;
      }

      if (
        thread.user &&
        thread.user.name &&
        thread.user.name.toLowerCase().includes(lowerQuery)
      ) {
        return true;
      }

      if (thread.categories && thread.categories.length > 0) {
        return thread.categories.some((cat) =>
          cat.name.toLowerCase().includes(lowerQuery)
        );
      }

      return false;
    });
  }

  async function loadBookmarks(page = 1) {
    if (page === 1) {
      isLoading = true;
      error = null;
    }

    try {
      const response = await fetchBookmarkedThreads(page, pageSize);
      if (response.status === "success") {
        const newThreads = response.data.threads;

        if (page === 1) {
          threads = newThreads;
          allThreads = newThreads;
        } else {
          threads = [...threads, ...newThreads];
          allThreads = [...allThreads, ...newThreads];
        }

        performSearch(searchQuery);

        hasMore = response.data.hasMore;
        currentPage = page;
      } else {
        error = "Failed to load bookmarked threads";
      }
    } catch (err) {
      error = err.message || "Error loading bookmarks";
      notificationStore.error(error);
    } finally {
      isLoading = false;
    }
  }
  function handleThreadDelete(event) {
    const threadId = event.detail.threadId;

    // Remove deleted thread from all arrays with proper reactivity
    threads = threads.filter((thread) => thread.id !== threadId);
    allThreads = allThreads.filter((thread) => thread.id !== threadId);
    filteredThreads = filteredThreads.filter(
      (thread) => thread.id !== threadId
    );
  }

  function handleMediaOpen(event) {}

  function clearSearch() {
    searchQuery = "";
    filteredThreads = [...allThreads];
  }

  function loadMore() {
    if (!isLoading && hasMore && !searchQuery) {
      loadBookmarks(currentPage + 1);
    }
  }

  onMount(() => {
    loadBookmarks();
  });
</script>

<svelte:window bind:innerWidth />

<!-- Modals -->
<CreateThreadModal
  isOpen={$isCreateThreadModalOpen}
  userAvatarUrl={userAvatar}
  on:close={handleCreateModalClose}
  on:threadCreated={handleThreadCreatedFromModal}
/>

<CreateReplyModal
  isOpen={$isReplyModalOpen}
  threadToReplyTo={$replyModalTargetThread}
  on:close={handleReplyModalClose}
  on:replyCreated={handleReplyCreatedFromModal}
/>

<SendThreadModal
  isOpen={$isSendThreadModalOpen}
  on:close={handleSendModalClose}
  on:sent={handleThreadSentFromModal}
/>

<AuthenticatedLayout>
  {#snippet children()}
    <div class="bookmark-content">
      <div class="bookmark-header">
        <h2>Your Bookmark</h2>
        <div class="search-container">
          <div class="search-input-wrapper" class:has-value={searchQuery}>
            <div class="search-icon">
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
                <circle cx="11" cy="11" r="8"></circle>
                <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
              </svg>
            </div>
            <input
              type="text"
              class="search-input"
              placeholder="Search bookmarks by content, user, or category..."
              bind:value={searchQuery}
              aria-label="Cari melalui bookmark Anda"
            />
            {#if searchQuery}
              <button
                class="clear-search"
                on:click={clearSearch}
                aria-label="Clear Search"
                type="button"
              >
                <svg
                  xmlns="http://www.w3.org/2000/svg"
                  width="18"
                  height="18"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                >
                  <circle cx="12" cy="12" r="10"></circle>
                  <line x1="15" y1="9" x2="9" y2="15"></line>
                  <line x1="9" y1="9" x2="15" y2="15"></line>
                </svg>
              </button>
            {/if}
          </div>
          {#if searchQuery}
            <div class="search-filters">
              <span class="filter-label">Pencarian aktif:</span>
              <span class="search-term">"{searchQuery}"</span>
            </div>
          {/if}
        </div>
      </div>
      <!-- Enhanced Search Results Counter -->
      {#if searchQuery}
        <div class="search-results-info">
          <div class="results-header">
            <div class="results-count">
              {#if filteredThreads.length === 0}
                <span class="count-text">Tidak ada hasil</span>
                <span class="search-query">untuk "{searchQuery}"</span>
              {:else if filteredThreads.length === 1}
                <span class="count-text">1 hasil ditemukan</span>
                <span class="search-query">untuk "{searchQuery}"</span>
              {:else}
                <span class="count-text"
                  >{filteredThreads.length} hasil ditemukan</span
                >
                <span class="search-query">untuk "{searchQuery}"</span>
              {/if}
            </div>
            <button
              class="clear-search-inline"
              on:click={clearSearch}
              type="button"
            >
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
                <line x1="18" y1="6" x2="6" y2="18"></line>
                <line x1="6" y1="6" x2="18" y2="18"></line>
              </svg>
              Hapus pencarian
            </button>
          </div>
        </div>
      {/if}

      <div class="bookmark-list">
        {#if isLoading && allThreads.length === 0}
          <LoadingSkeleton count={5} />
        {:else if error && allThreads.length === 0}
          <div class="error-message">
            <p>{error}</p>
            <button on:click={() => loadBookmarks()} type="button"
              >Try Again</button
            >
          </div>{:else if allThreads.length === 0}
          <div class="empty-message">
            <h3>No bookmarks yet</h3>
            <p>Threads you bookmarked will appear here.</p>
          </div>{:else if searchQuery && filteredThreads.length === 0}
          <div class="empty-search-results">
            <div class="empty-search-icon">
              <svg
                xmlns="http://www.w3.org/2000/svg"
                width="48"
                height="48"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.5"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <circle cx="11" cy="11" r="8"></circle>
                <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
              </svg>
            </div>
            <h3>Tidak ada bookmark yang cocok</h3>
            <p>
              Coba kata kunci berbeda atau
              <button class="text-button" on:click={clearSearch} type="button">
                hapus pencarian
              </button>
            </p>
            <div class="search-suggestions">
              <span class="suggestion-label">Tips pencarian:</span>
              <ul>
                <li>Coba kata kunci yang lebih umum</li>
                <li>Periksa ejaan kata kunci</li>
                <li>Cari berdasarkan nama pengguna atau kategori</li>
              </ul>
            </div>
          </div>
        {:else}
          {#each filteredThreads as thread (thread.id)}
            <Thread
              {thread}
              on:delete={handleThreadDelete}
              on:replied={handleReplyReplied}
              on:mediaOpen={handleMediaOpen}
              on:bookmarkUpdated={handleBookmarkUpdate}
              on:likeUpdated={handleLikeUpdate}
              on:repostUpdated={handleRepostUpdate}
            />
          {/each}
        {/if}
        {#if hasMore && !isLoading && !searchQuery}
          <button class="load-more-button" on:click={loadMore} type="button">
            Muat Lebih Banyak
          </button>
        {/if}

        {#if isLoading && allThreads.length > 0}
          <LoadingSkeleton count={3} />
        {/if}
      </div>
    </div>
  {/snippet}
</AuthenticatedLayout>

<style lang="scss">
  @import "../../styles/breakpoints.scss";

  /* Bookmark specific styles */
  .bookmark-content {
    padding: 16px;
    max-width: 600px;
    margin: 0 auto;

    @include mobile {
      padding: 12px;
      padding-top: 60px; // Space for potential mobile navigation
    }
  }

  .bookmark-header {
    padding: 12px 0;
    margin-bottom: 16px;
    border-bottom: 1px solid var(--border-color, #eee);

    @include mobile {
      padding: 8px 0;
      margin-bottom: 12px;
    }

    h2 {
      font-size: 20px;
      font-weight: 700;
      margin-bottom: 16px;

      @include mobile {
        font-size: 18px;
        margin-bottom: 12px;
      }
    }
  }
  .search-container {
    margin-bottom: 20px;
    width: 100%;

    @include mobile {
      margin-bottom: 16px;
    }
  }

  .search-input-wrapper {
    position: relative;
    display: flex;
    align-items: center;
    width: 100%;
    background-color: var(--color-background-primary, #ffffff);
    border-radius: 28px;
    padding: 12px 20px;
    border: 2px solid var(--border-color, #e1e8ed);
    transition: all 0.3s ease;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);

    @include mobile {
      padding: 14px 18px;
      border-radius: 24px;
    }

    &:focus-within {
      border-color: var(--color-primary, #1da1f2);
      box-shadow:
        0 0 0 3px rgba(29, 161, 242, 0.1),
        0 4px 12px rgba(0, 0, 0, 0.1);
      background-color: var(--color-background-primary, #ffffff);
    }

    &.has-value {
      border-color: var(--color-primary, #1da1f2);
      background-color: rgba(29, 161, 242, 0.02);
    }

    &:hover:not(:focus-within) {
      border-color: var(--color-text-secondary, #657786);
      box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
    }
  }

  .search-icon {
    color: var(--color-text-secondary, #657786);
    margin-right: 12px;
    display: flex;
    align-items: center;
    transition: color 0.2s ease;

    @include mobile {
      margin-right: 16px;
    }

    .search-input-wrapper:focus-within & {
      color: var(--color-primary, #1da1f2);
    }

    .search-input-wrapper.has-value & {
      color: var(--color-primary, #1da1f2);
    }
  }

  .search-input {
    flex: 1;
    background: transparent;
    border: none;
    outline: none;
    font-size: 15px;
    color: var(--color-text-primary, #14171a);
    padding: 2px 0;
    font-weight: 400;

    @include mobile {
      font-size: 16px; // Prevent zoom on mobile
      padding: 4px 0;
    }

    &::placeholder {
      color: var(--color-text-tertiary, #aab8c2);
      transition: color 0.2s ease;
    }

    &:focus::placeholder {
      color: var(--color-text-quaternary, #ccd6dd);
    }
  }

  .clear-search {
    background: var(--color-background-secondary, #f7f9fa);
    border: 1px solid var(--border-color, #e1e8ed);
    cursor: pointer;
    color: var(--color-text-secondary, #657786);
    padding: 6px;
    margin-left: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 50%;
    min-width: 32px;
    min-height: 32px;
    transition: all 0.2s ease;

    @include mobile {
      min-width: 36px;
      min-height: 36px;
      margin-left: 12px;
    }

    &:hover {
      color: var(--color-text-primary, #14171a);
      background-color: var(--color-background-tertiary, #e1e8ed);
      border-color: var(--color-text-secondary, #657786);
      transform: scale(1.05);
    }

    &:active {
      transform: scale(0.95);
    }
  }

  .search-filters {
    margin-top: 12px;
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 16px;
    background: linear-gradient(
      135deg,
      rgba(29, 161, 242, 0.1) 0%,
      rgba(29, 161, 242, 0.05) 100%
    );
    border-radius: 20px;
    border: 1px solid rgba(29, 161, 242, 0.2);

    @include mobile {
      margin-top: 10px;
      padding: 10px 16px;
    }

    .filter-label {
      font-size: 13px;
      color: var(--color-text-secondary, #657786);
      font-weight: 500;

      @include mobile {
        font-size: 12px;
      }
    }

    .search-term {
      font-size: 13px;
      color: var(--color-primary, #1da1f2);
      font-weight: 600;
      background: rgba(29, 161, 242, 0.1);
      padding: 2px 8px;
      border-radius: 12px;

      @include mobile {
        font-size: 12px;
        padding: 3px 10px;
      }
    }
  }
  .search-results-info {
    margin-bottom: 20px;
    padding: 16px 20px;
    border-radius: 16px;
    background: linear-gradient(
      135deg,
      var(--color-background-secondary, #f7f9fa) 0%,
      rgba(29, 161, 242, 0.05) 100%
    );
    border: 1px solid rgba(29, 161, 242, 0.1);
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);

    @include mobile {
      margin-bottom: 16px;
      padding: 14px 16px;
      border-radius: 12px;
    }

    .results-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      gap: 16px;

      @include mobile {
        flex-direction: column;
        align-items: flex-start;
        gap: 12px;
      }
    }

    .results-count {
      display: flex;
      flex-direction: column;
      gap: 4px;

      @include mobile {
        gap: 2px;
      }

      .count-text {
        font-size: 15px;
        font-weight: 600;
        color: var(--color-text-primary, #14171a);

        @include mobile {
          font-size: 14px;
        }
      }

      .search-query {
        font-size: 13px;
        color: var(--color-text-secondary, #657786);
        font-style: italic;

        @include mobile {
          font-size: 12px;
        }
      }
    }

    .clear-search-inline {
      display: flex;
      align-items: center;
      gap: 6px;
      background: var(--color-background-primary, #ffffff);
      border: 1px solid var(--border-color, #e1e8ed);
      border-radius: 20px;
      padding: 6px 12px;
      font-size: 13px;
      color: var(--color-text-secondary, #657786);
      cursor: pointer;
      transition: all 0.2s ease;

      @include mobile {
        padding: 8px 14px;
        font-size: 12px;
        align-self: flex-end;
      }

      &:hover {
        background: var(--color-background-secondary, #f7f9fa);
        color: var(--color-text-primary, #14171a);
        border-color: var(--color-text-secondary, #657786);
      }

      svg {
        transition: transform 0.2s ease;
      }

      &:hover svg {
        transform: rotate(90deg);
      }
    }
  }
  .empty-message,
  .error-message,
  .empty-search-results {
    padding: 40px 24px;
    text-align: center;
    background: linear-gradient(
      135deg,
      var(--color-background-secondary, #f7f9fa) 0%,
      rgba(101, 119, 134, 0.05) 100%
    );
    border-radius: 20px;
    margin: 20px 0;
    border: 1px solid var(--border-color, #e1e8ed);
    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.04);

    @include mobile {
      padding: 32px 20px;
      margin: 16px 0;
      border-radius: 16px;
    }

    h3 {
      font-size: 20px;
      font-weight: 700;
      margin-bottom: 12px;
      color: var(--color-text-primary, #14171a);

      @include mobile {
        font-size: 18px;
        margin-bottom: 10px;
      }
    }

    p {
      color: var(--color-text-secondary, #657786);
      font-size: 15px;
      line-height: 1.5;
      margin-bottom: 0;

      @include mobile {
        font-size: 14px;
      }
    }

    .empty-search-icon {
      margin-bottom: 20px;
      opacity: 0.6;

      @include mobile {
        margin-bottom: 16px;
      }

      svg {
        color: var(--color-text-tertiary, #aab8c2);
      }
    }

    .search-suggestions {
      margin-top: 24px;
      padding: 20px;
      background: rgba(255, 255, 255, 0.6);
      border-radius: 12px;
      border: 1px solid rgba(29, 161, 242, 0.1);

      @include mobile {
        margin-top: 20px;
        padding: 16px;
        border-radius: 10px;
      }

      .suggestion-label {
        display: block;
        font-size: 14px;
        font-weight: 600;
        color: var(--color-text-secondary, #657786);
        margin-bottom: 12px;

        @include mobile {
          font-size: 13px;
          margin-bottom: 10px;
        }
      }

      ul {
        list-style: none;
        padding: 0;
        margin: 0;

        li {
          font-size: 13px;
          color: var(--color-text-secondary, #657786);
          padding: 4px 0;
          position: relative;
          padding-left: 16px;

          @include mobile {
            font-size: 12px;
            padding-left: 14px;
          }

          &:before {
            content: "•";
            color: var(--color-primary, #1da1f2);
            position: absolute;
            left: 0;
            font-weight: bold;
          }
        }
      }
    }
  }
  .text-button {
    background: none;
    border: none;
    color: var(--color-primary, #1da1f2);
    cursor: pointer;
    font-weight: 600;
    padding: 2px 6px;
    text-decoration: none;
    border-radius: 6px;
    transition: all 0.2s ease;
    display: inline-flex;
    align-items: center;

    @include mobile {
      font-size: 14px;
      padding: 4px 8px;
      min-height: 32px;
    }

    &:hover {
      color: var(--color-primary-dark, #1a91da);
      background: rgba(29, 161, 242, 0.1);
      transform: translateY(-1px);
    }

    &:active {
      transform: translateY(0);
    }
  }

  .error-message button {
    margin-top: 16px;
    padding: 8px 16px;
    background-color: var(--color-primary, #1da1f2);
    color: white;
    border: none;
    border-radius: 20px;
    font-weight: 600;
    cursor: pointer;
    transition: background-color 0.2s;
    min-height: 40px;

    @include mobile {
      padding: 12px 20px;
      margin-top: 20px;
      min-height: 44px;
      font-size: 14px;
    }

    &:hover {
      background-color: var(--color-primary-dark, #1a91da);
    }
  }

  .load-more-button {
    display: block;
    width: 100%;
    padding: 12px;
    background-color: var(--color-background-secondary, #f5f5f5);
    border: 1px solid var(--border-color, #eee);
    border-radius: 8px;
    color: var(--color-text-primary, #14171a);
    font-weight: 600;
    cursor: pointer;
    margin: 16px 0;
    transition: background-color 0.2s;
    min-height: 44px;

    @include mobile {
      padding: 16px 12px;
      margin: 12px 0;
      min-height: 48px;
      font-size: 14px;
    }

    &:hover {
      background-color: var(--color-background-tertiary, #e1e8ed);
    }
  }

  .bookmark-list {
    display: flex;
    flex-direction: column;
    gap: 12px;

    @include mobile {
      gap: 8px;
    }
  }
</style>
