<script lang="ts">
  import { onMount, onDestroy, createEventDispatcher } from "svelte";
  import { fade } from "svelte/transition";
  import type {
    CommunityMember,
    MemberModalTab,
    PaginationOption,
  } from "@/types/community";
  import Pagination from "../common/Pagination.svelte";
  export let isOpen = false;
  export let members: CommunityMember[] = [];
  export let moderators: CommunityMember[] = [];
  export let isLoading = false;
  export let activeTab: MemberModalTab = "members";
  export let searchQuery = "";
  export let currentLimit: PaginationOption = 25;
  export let currentPage = 1;
  export let totalPages = 1;
  export let currentUserId: string | undefined = undefined;
  export let communityCreatorId: string | undefined = undefined;
  export let totalMembersCount = 0;
  export let totalModeratorsCount = 0;
  const dispatch = createEventDispatcher();
  const paginationOptions: PaginationOption[] = [25, 30, 35];

  let modalElement: HTMLElement;
  let searchInput: HTMLInputElement;
  function getPromoteAriaLabel(member: CommunityMember): string {
    return `Promote ${member.user?.name || "User"} to moderator`;
  }

  function getDemoteAriaLabel(member: CommunityMember): string {
    return `Demote ${member.user?.name || "User"} from moderator`;
  }

  function getRemoveAriaLabel(member: CommunityMember): string {
    return `Remove ${member.user?.name || "User"} from community`;
  }

  function close() {
    dispatch("close");
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === "Escape" && isOpen) {
      close();
    }
  }

  function handleClickOutside(event: MouseEvent) {
    if (
      modalElement &&
      !modalElement.contains(event.target as Node) &&
      isOpen
    ) {
      close();
    }
  }
  function switchTab(tab: MemberModalTab) {
    activeTab = tab;

    if (searchQuery) {
      searchQuery = "";
      isLocalSearch = false;
      filteredMembers = members;
      filteredModerators = moderators;
    }
    dispatch("tabChange", tab);
  }
  function handleSearch() {
    filterMembersLocally();
  }

  let filteredMembers: CommunityMember[] = [];
  let filteredModerators: CommunityMember[] = [];
  let isLocalSearch = false;

  function filterMembersLocally() {
    if (!searchQuery.trim()) {
      filteredMembers = members;
      filteredModerators = moderators;
      isLocalSearch = false;
      return;
    }

    isLocalSearch = true;
    const query = searchQuery.toLowerCase().trim();

    filteredMembers = members.filter(
      (member) =>
        member.user?.name?.toLowerCase().includes(query) ||
        member.user?.username?.toLowerCase().includes(query)
    );

    filteredModerators = moderators.filter(
      (moderator) =>
        moderator.user?.name?.toLowerCase().includes(query) ||
        moderator.user?.username?.toLowerCase().includes(query)
    );
  }

  let searchTimeout: number;
  function handleSearchInput() {
    clearTimeout(searchTimeout);
    searchTimeout = setTimeout(() => {
      filterMembersLocally();
    }, 300) as unknown as number;
  }

  function handleLimitChange(event: Event) {
    const target = event.target as HTMLSelectElement;
    const newLimit = parseInt(target.value) as PaginationOption;
    dispatch("limitChange", newLimit);
  }

  function handlePageChange(event: CustomEvent<number>) {
    dispatch("pagechange", event.detail);
  }

  function handleKeyPress(event: KeyboardEvent) {
    if (event.key === "Enter") {
      handleSearch();
    }
  }

  onMount(() => {
    document.addEventListener("keydown", handleKeydown);
  });

  onDestroy(() => {
    document.removeEventListener("keydown", handleKeydown);
    document.body.style.overflow = "";
  });

  $: if (isOpen) {
    document.body.style.overflow = "hidden";
  } else {
    document.body.style.overflow = "";
  }

  $: {
    if (!isLocalSearch) {
      filteredMembers = members;
      filteredModerators = moderators;
    }
  }

  $: currentMembers =
    activeTab === "members"
      ? isLocalSearch
        ? filteredMembers
        : members
      : isLocalSearch
        ? filteredModerators
        : moderators;
</script>

{#if isOpen}
  <div
    class="modal-backdrop"
    role="dialog"
    aria-modal="true"
    tabindex="-1"
    on:mousedown={handleClickOutside}
    transition:fade={{ duration: 150 }}
  >
    <div class="modal-container" bind:this={modalElement} role="document">
      <div class="modal-header">
        <h2 class="modal-title">
          Community {activeTab === "members" ? "Members" : "Moderators"}
        </h2>
        <button
          type="button"
          class="close-button"
          on:click={close}
          aria-label="Close modal"
        >
          <svg viewBox="0 0 24 24" width="24" height="24">
            <path
              fill="currentColor"
              d="M18.3 5.71a.996.996 0 0 0-1.41 0L12 10.59 7.11 5.7A.996.996 0 1 0 5.7 7.11L10.59 12 5.7 16.89a.996.996 0 1 0 1.41 1.41L12 13.41l4.89 4.89a.996.996 0 1 0 1.41-1.41L13.41 12l4.89-4.89c.38-.38.38-1.02 0-1.4z"
            />
          </svg>
        </button>
      </div>
      <div class="modal-tabs">
        <button
          type="button"
          class="tab-button"
          class:active={activeTab === "members"}
          on:click={() => switchTab("members")}
        >
          <span>Members</span>
          <span class="tab-count">{totalMembersCount}</span>
        </button>
        <button
          type="button"
          class="tab-button"
          class:active={activeTab === "moderators"}
          on:click={() => switchTab("moderators")}
        >
          <span>Moderators</span>
          <span class="tab-count">{totalModeratorsCount}</span>
        </button>
      </div>
      <div class="modal-controls">
        <div class="search-section">
          <div class="search-input-container">
            <svg class="search-icon" viewBox="0 0 24 24" width="20" height="20">
              <path
                fill="currentColor"
                d="M15.5 14h-.79l-.28-.27a6.5 6.5 0 0 0 1.48-5.34c-.47-2.78-2.79-5-5.59-5.34a6.505 6.505 0 0 0-7.27 7.27c.34 2.8 2.56 5.12 5.34 5.59a6.5 6.5 0 0 0 5.34-1.48l.27.28v.79l4.25 4.25c.41.41 1.08.41 1.49 0 .41-.41.41-1.08 0-1.49L15.5 14zm-6 0C7.01 14 5 11.99 5 9.5S7.01 5 9.5 5 14 7.01 14 9.5 11.99 14 9.5 14z"
              />
            </svg>
            <input
              bind:this={searchInput}
              bind:value={searchQuery}
              on:keypress={handleKeyPress}
              on:input={handleSearchInput}
              type="text"
              placeholder="Search {activeTab} by name or username..."
              class="search-input"
            />
            {#if searchQuery}
              <button
                type="button"
                class="clear-search"
                on:click={() => {
                  searchQuery = "";
                  isLocalSearch = false;
                  filteredMembers = members;
                  filteredModerators = moderators;
                }}
                aria-label="Clear search"
              >
                <svg viewBox="0 0 24 24" width="16" height="16">
                  <path
                    fill="currentColor"
                    d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"
                  />
                </svg>
              </button>
            {/if}
          </div>
          <button
            type="button"
            class="search-button"
            on:click={handleSearch}
            disabled={isLoading}
          >
            {isLocalSearch ? "Filtered" : "Search"}
          </button>
        </div>

        <div class="pagination-controls">
          <label class="pagination-label">
            Items per page:
            <select
              class="pagination-select"
              value={currentLimit}
              on:change={handleLimitChange}
            >
              {#each paginationOptions as option (option)}
                <option value={option}>{option}</option>
              {/each}
            </select>
          </label>
        </div>
      </div>
      <div class="modal-content">
        {#if isLocalSearch}
          <div class="search-indicator">
            Showing results for "{searchQuery}" ({currentMembers.length}
            {activeTab} found)
            <button
              type="button"
              class="reset-search"
              on:click={() => {
                searchQuery = "";
                isLocalSearch = false;
                filteredMembers = members;
                filteredModerators = moderators;
              }}>Reset</button
            >
          </div>
        {/if}
        {#if isLoading}
          <div class="loading-state">
            <div class="loading-spinner"></div>
            <p>Loading {activeTab}...</p>
          </div>
        {:else if currentMembers.length === 0}
          <div class="empty-state">
            <div class="empty-icon">
              <svg viewBox="0 0 24 24" width="48" height="48">
                <path
                  fill="currentColor"
                  d="M16 4c0-1.11.89-2 2-2s2 .89 2 2-.89 2-2 2-2-.89-2-2zM4 18v-4h3v4h2v-4h2v4h2v-4h3v4h2V8.5c0-1.1-.9-2-2-2h-8c-1.1 0-2 .9-2 2V18h2z"
                />
              </svg>
            </div>
            {#if isLocalSearch}
              <h3>No search results</h3>
              <p>No {activeTab} found matching "{searchQuery}"</p>
            {:else}
              <h3>No {activeTab} found</h3>
              <p>This community doesn't have any {activeTab} yet.</p>
            {/if}
          </div>
        {:else}
          <div class="members-list">
            {#each currentMembers as member (member.id)}
              <div class="member-item">
                <button
                  type="button"
                  class="member-avatar"
                  on:click={() =>
                    dispatch("navigateToProfile", member.user?.username)}
                  aria-label={`View ${member.user?.name || "User"} profile`}
                >
                  <img
                    src={member.user?.profilePicture || "/default-avatar.png"}
                    alt={member.user?.username || "User"}
                    loading="lazy"
                  />
                  {#if member.user?.isVerified}
                    <div class="verified-badge">
                      <svg viewBox="0 0 24 24" width="16" height="16">
                        <path
                          fill="currentColor"
                          d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z"
                        />
                      </svg>
                    </div>
                  {/if}
                </button>

                <div class="member-info">
                  <button
                    type="button"
                    class="member-names"
                    on:click={() =>
                      dispatch("navigateToProfile", member.user?.username)}
                    aria-label={`View ${member.user?.name || "User"} profile`}
                  >
                    <span class="display-name"
                      >{member.user?.name || "Unknown User"}</span
                    >
                    <span class="username"
                      >@{member.user?.username || "unknown"}</span
                    >
                  </button>

                  <div class="member-actions">
                    {#if member.role !== "member"}
                      <div class="member-role {member.role}">
                        {member.role === "creator" ? "Creator" : "Moderator"}
                      </div>
                    {/if}

                    {#if activeTab === "members" && member.role === "member" && currentUserId && member.user?.id !== currentUserId && currentUserId === communityCreatorId}<div
                        class="action-buttons"
                      >
                        <button
                          type="button"
                          class="action-btn promote-btn"
                          on:click={() =>
                            dispatch("memberAction", {
                              memberId: member.user?.id,
                              action: "promote",
                            })}
                          title="Promote to moderator"
                          aria-label={getPromoteAriaLabel(member)}
                        >
                          <svg viewBox="0 0 24 24" width="16" height="16">
                            <path
                              fill="currentColor"
                              d="M7,14H5V12H7V14M12,14H14V12H12V14M12,5L15.5,8.5L14,10L12,8L10,10L8.5,8.5L12,5M17,14H19V12H17V14Z"
                            />
                          </svg>
                        </button>
                        <button
                          type="button"
                          class="action-btn remove-btn"
                          on:click={() =>
                            dispatch("memberAction", {
                              memberId: member.user?.id,
                              action: "remove",
                            })}
                          title="Remove from community"
                          aria-label={getRemoveAriaLabel(member)}
                        >
                          <svg viewBox="0 0 24 24" width="16" height="16">
                            <path
                              fill="currentColor"
                              d="M19,6.41L17.59,5L12,10.59L6.41,5L5,6.41L10.59,12L5,17.59L6.41,19L12,13.41L17.59,19L19,17.59L13.41,12L19,6.41Z"
                            />
                          </svg>
                        </button>
                      </div>
                    {/if}
                    {#if activeTab === "moderators" && member.role === "moderator" && currentUserId === communityCreatorId}
                      <div class="action-buttons">
                        <button
                          type="button"
                          class="action-btn demote-btn"
                          on:click={() =>
                            dispatch("memberAction", {
                              memberId: member.user?.id,
                              action: "demote",
                            })}
                          title="Demote to regular member"
                          aria-label={getDemoteAriaLabel(member)}
                        >
                          <svg viewBox="0 0 24 24" width="16" height="16">
                            <path
                              fill="currentColor"
                              d="M7,14H5V12H7V14M12,5L8.5,8.5L10,10L12,8L14,10L15.5,8.5L12,5M12,14H14V12H12V14M17,14H19V12H17V14M3,16H21V18H3V16Z"
                            />
                          </svg>
                        </button>
                        <button
                          type="button"
                          class="action-btn remove-btn"
                          on:click={() =>
                            dispatch("memberAction", {
                              memberId: member.user?.id,
                              action: "remove",
                            })}
                          title="Remove from community"
                          aria-label={getRemoveAriaLabel(member)}
                        >
                          <svg viewBox="0 0 24 24" width="16" height="16">
                            <path
                              fill="currentColor"
                              d="M19,6.41L17.59,5L12,10.59L6.41,5L5,6.41L10.59,12L5,17.59L6.41,19L12,13.41L17.59,19L19,17.59L13.41,12L19,6.41Z"
                            />
                          </svg>
                        </button>
                      </div>
                    {/if}
                  </div>
                </div>
              </div>
            {/each}
          </div>
          {#if totalPages > 1 && !isLoading && currentMembers.length > 0 && currentMembers.length >= currentLimit && !isLocalSearch}
            <div class="pagination-section">
              <Pagination
                {currentPage}
                {totalPages}
                showFirstLast={true}
                showPrevNext={true}
                maxVisiblePages={5}
                on:pagechange={handlePageChange}
              />
            </div>
          {/if}
        {/if}
      </div>
    </div>
  </div>
{/if}

<style lang="scss">
  .modal-backdrop {
    position: fixed;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background-color: rgba(0, 0, 0, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
    padding: 20px;
    box-sizing: border-box;
  }

  .modal-container {
    width: 100%;
    max-width: 500px;
    background-color: var(--background-primary);
    border-radius: 16px;
    box-shadow:
      0 20px 25px -5px rgba(0, 0, 0, 0.1),
      0 10px 10px -5px rgba(0, 0, 0, 0.04);
    display: flex;
    flex-direction: column;
    max-height: calc(100vh - 40px);
    overflow: hidden;
    border: 1px solid var(--border-color);
  }

  .modal-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 20px 24px 16px;
    border-bottom: 1px solid var(--border-color);
    background-color: var(--background-primary);
  }

  .modal-title {
    font-size: 20px;
    font-weight: 700;
    margin: 0;
    color: var(--text-primary);
  }

  .close-button {
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    border-radius: 50%;
    width: 36px;
    height: 36px;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.2s ease;

    &:hover {
      background-color: var(--background-hover);
      color: var(--text-primary);
    }

    svg {
      width: 20px;
      height: 20px;
    }
  }

  .modal-tabs {
    display: flex;
    border-bottom: 1px solid var(--border-color);
    background-color: var(--background-primary);
  }

  .tab-button {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    padding: 16px 20px;
    background: none;
    border: none;
    cursor: pointer;
    font-size: 15px;
    font-weight: 500;
    color: var(--text-secondary);
    border-bottom: 2px solid transparent;
    transition: all 0.2s ease;

    &:hover {
      background: var(--background-hover);
      color: var(--text-primary);
    }

    &.active {
      color: var(--text-primary);
      border-bottom-color: var(--accent-color);
    }
  }

  .tab-count {
    background: var(--background-secondary);
    color: var(--text-secondary);
    padding: 2px 8px;
    border-radius: 12px;
    font-size: 12px;
    font-weight: 600;
    min-width: 20px;
    text-align: center;

    .tab-button.active & {
      background: var(--accent-color);
      color: #ffffff;
    }
  }
  .modal-content {
    overflow-y: auto;
    background-color: var(--background-primary);
    min-height: 200px;
  }

  .search-indicator {
    padding: 10px 20px;
    background-color: var(--background-secondary);
    border-bottom: 1px solid var(--border-color);
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-size: 14px;
    color: var(--text-secondary);
  }

  .reset-search {
    background-color: var(--accent-color);
    color: white;
    border: none;
    border-radius: 4px;
    padding: 4px 8px;
    font-size: 12px;
    cursor: pointer;
    transition: background-color 0.2s;

    &:hover {
      background-color: var(--accent-color-hover);
    }
  }

  .modal-controls {
    padding: 16px 20px;
    border-bottom: 1px solid var(--border-color);
    background-color: var(--background-primary);
  }

  .search-section {
    display: flex;
    gap: 12px;
    margin-bottom: 12px;
  }

  .search-input-container {
    position: relative;
    flex: 1;
  }

  .search-icon {
    position: absolute;
    left: 12px;
    top: 50%;
    transform: translateY(-50%);
    color: var(--text-secondary);
  }

  .search-input {
    width: 100%;
    padding: 8px 12px 8px 40px;
    border: 1px solid var(--border-color);
    border-radius: 8px;
    background: var(--background-secondary);
    color: var(--text-primary);
    font-size: 14px;

    &::placeholder {
      color: var(--text-secondary);
    }

    &:focus {
      outline: none;
      border-color: var(--accent-color);
      box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.1);
    }
  }

  .clear-search {
    position: absolute;
    right: 8px;
    top: 50%;
    transform: translateY(-50%);
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    border-radius: 4px;
    padding: 4px;

    &:hover {
      background: var(--background-hover);
      color: var(--text-primary);
    }
  }

  .search-button {
    padding: 8px 16px;
    background: var(--accent-color);
    color: white;
    border: none;
    border-radius: 8px;
    font-size: 14px;
    font-weight: 500;
    cursor: pointer;
    transition: background-color 0.2s ease;

    &:hover:not(:disabled) {
      background: var(--accent-color-hover);
    }

    &:disabled {
      opacity: 0.6;
      cursor: not-allowed;
    }
  }

  .pagination-controls {
    display: flex;
    justify-content: flex-end;
  }

  .pagination-label {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 14px;
    color: var(--text-secondary);
  }

  .pagination-select {
    padding: 4px 8px;
    border: 1px solid var(--border-color);
    border-radius: 6px;
    background: var(--background-secondary);
    color: var(--text-primary);
    font-size: 14px;
    cursor: pointer;

    &:focus {
      outline: none;
      border-color: var(--accent-color);
    }
  }
  .pagination-section {
    padding: 16px 20px;
    display: flex;
    justify-content: center;
    border-top: 1px solid var(--border-color);
  }

  .loading-state,
  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 40px 20px;
    text-align: center;
  }

  .loading-spinner {
    width: 32px;
    height: 32px;
    border: 3px solid var(--border-color);
    border-top: 3px solid var(--accent-color);
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 16px;
  }

  @keyframes spin {
    0% {
      transform: rotate(0deg);
    }
    100% {
      transform: rotate(360deg);
    }
  }

  .empty-icon {
    color: var(--text-secondary);
    margin-bottom: 16px;
    opacity: 0.6;
  }

  .empty-state h3 {
    margin: 0 0 8px 0;
    font-size: 18px;
    font-weight: 600;
    color: var(--text-primary);
  }

  .empty-state p {
    margin: 0;
    font-size: 14px;
    color: var(--text-secondary);
  }

  .members-list {
    padding: 16px 0;
  }

  .member-item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px 20px;
    transition: background-color 0.2s ease;

    &:hover {
      background: var(--background-hover);
    }
  }
  .member-avatar {
    position: relative;
    flex-shrink: 0;
    cursor: pointer;
    transition: transform 0.2s ease;

    &:hover {
      transform: scale(1.05);
    }

    img {
      width: 40px;
      height: 40px;
      border-radius: 50%;
      object-fit: cover;
      border: 2px solid var(--border-color);
    }
  }

  .verified-badge {
    position: absolute;
    bottom: -2px;
    right: -2px;
    background: var(--accent-color);
    border-radius: 50%;
    width: 18px;
    height: 18px;
    display: flex;
    align-items: center;
    justify-content: center;
    border: 2px solid var(--background-primary);

    svg {
      color: white;
    }
  }

  .member-info {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }
  .member-names {
    display: flex;
    flex-direction: column;
    gap: 2px;
    cursor: pointer;
    transition: opacity 0.2s ease;

    &:hover {
      opacity: 0.8;
    }
  }

  .display-name {
    font-size: 15px;
    font-weight: 600;
    color: var(--text-primary);
    line-height: 1.2;
  }

  .username {
    font-size: 13px;
    color: var(--text-secondary);
    line-height: 1.2;
  }
  .member-role {
    padding: 4px 8px;
    border-radius: 6px;
    font-size: 12px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.5px;

    &.creator {
      background: var(--warning-color);
      color: white;
    }

    &.moderator {
      background: var(--accent-color);
      color: white;
    }
  }

  .member-actions {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .action-buttons {
    display: flex;
    gap: 6px;
    align-items: center;
  }
  .action-btn {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    border: 1px solid var(--border-color);
    border-radius: 8px;
    background: #ffffff;
    color: #111827;
    cursor: pointer;
    transition: all 0.2s ease;
    font-size: 0;

    svg {
      transition: transform 0.2s ease;
      fill: currentColor;
      width: 18px;
      height: 18px;
    }

    &:hover {
      border-color: var(--accent-color);
      background: #f9fafb;
      color: #111827;
      transform: translateY(-1px);
      box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);

      svg {
        transform: scale(1.1);
      }
    }

    &:active {
      transform: translateY(0);
      box-shadow: 0 1px 4px rgba(0, 0, 0, 0.05);
    }
  }
  .promote-btn {
    &:hover {
      border-color: var(--success-color, #10b981);
      color: var(--success-color, #10b981);
      background: rgba(16, 185, 129, 0.1);
    }
  }

  .demote-btn {
    &:hover {
      border-color: var(--warning-color, #f59e0b);
      color: var(--warning-color, #f59e0b);
      background: rgba(245, 158, 11, 0.1);
    }
  }

  .remove-btn {
    &:hover {
      border-color: var(--error-color, #ef4444);
      color: var(--error-color, #ef4444);
      background: rgba(239, 68, 68, 0.1);
    }
  }

  @media (max-width: 600px) {
    .modal-container {
      max-height: calc(100vh - 20px);
      border-radius: 12px;
      margin: 0 10px;
    }

    .modal-header {
      padding: 16px 20px 12px;
    }

    .modal-title {
      font-size: 18px;
    }

    .tab-button {
      padding: 12px 16px;
      font-size: 14px;
    }

    .member-item {
      padding: 10px 16px;
    }

    .member-avatar img {
      width: 36px;
      height: 36px;
    }
  }
</style>
