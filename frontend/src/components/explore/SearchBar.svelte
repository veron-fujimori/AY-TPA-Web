<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import type { UserProfile } from "../../types/explore";

  export let searchQuery = "";
  export let recentSearches: string[] = [];
  export let searchSuggestions: UserProfile[] = [];
  export let showSuggestions = false;
  export let isSearchFocused = false;
  export let suggestionsLoading = false;

  const RECENT_SEARCHES_KEY = "explore_recent_searches";
  const dispatch = createEventDispatcher<{
    search: { query: string };
    selectSuggestion: { user: UserProfile };
    searchInput: { query: string };
    focus: Record<string, never>;
    blur: Record<string, never>;
    dropdownMouseEnter: Record<string, never>;
    dropdownMouseLeave: Record<string, never>;
  }>();

  function handleSearchInput(event: Event) {
    const target = event.target as HTMLInputElement;
    dispatch("searchInput", { query: target.value });
  }
  function handleSearchFocus() {
    dispatch("focus", {});
    dispatch("searchInput", { query: searchQuery });
  }
  function handleSearchBlur() {
    setTimeout(() => {
      dispatch("blur", {});
    }, 150);
  }

  function selectRecentSearch(query: string) {
    dispatch("search", { query });
  }

  function selectSuggestion(user: UserProfile) {
    dispatch("selectSuggestion", { user });
  }
  function clearRecentSearches() {
    recentSearches = [];
    localStorage.removeItem(RECENT_SEARCHES_KEY);
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === "Enter") {
      event.preventDefault();
      dispatch("search", { query: searchQuery });
    }
  }
</script>

<div class="search-bar-container">
  <div class="search-input-wrapper">
    <svg
      class="search-icon"
      width="20"
      height="20"
      viewBox="0 0 24 24"
      fill="currentColor"
    >
      <path
        d="M15.5 14h-.79l-.28-.27C15.41 12.59 16 11.11 16 9.5 16 5.91 13.09 3 9.5 3S3 5.91 3 9.5 5.91 16 9.5 16c1.61 0 3.09-.59 4.23-1.57l.27.28v.79l5 4.99L20.49 19l-4.99-5zm-6 0C7.01 14 5 11.99 5 9.5S7.01 5 9.5 5 14 7.01 14 9.5 11.99 14 9.5 14z"
      />
    </svg>
    <input
      type="text"
      placeholder="Search for people..."
      class="search-input"
      bind:value={searchQuery}
      on:input={handleSearchInput}
      on:focus={handleSearchFocus}
      on:blur={handleSearchBlur}
      on:keydown={handleKeydown}
    />
    <button
      type="button"
      class="search-btn"
      aria-label="Search"
      on:click={() => dispatch("search", { query: searchQuery })}
    >
      <svg
        class="search-btn-icon"
        width="20"
        height="20"
        viewBox="0 0 24 24"
        fill="currentColor"
      >
        <path
          d="M15.5 14h-.79l-.28-.27C15.41 12.59 16 11.11 16 9.5 16 5.91 13.09 3 9.5 3S3 5.91 3 9.5 5.91 16 9.5 16c1.61 0 3.09-.59 4.23-1.57l.27.28v.79l5 4.99L20.49 19l-4.99-5zm-6 0C7.01 14 5 11.99 5 9.5S7.01 5 9.5 5 14 7.01 14 9.5 11.99 14 9.5 14z"
        />
      </svg>
    </button>
    {#if searchQuery}
      <button
        type="button"
        class="clear-search-btn"
        aria-label="Clear search"
        on:click={() => {
          searchQuery = "";
          dispatch("searchInput", { query: "" });
        }}
      >
        <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
          <path
            d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"
          />
        </svg>
      </button>
    {/if}
  </div>

  <!-- Recent Searches -->
  {#if isSearchFocused && !searchQuery && recentSearches.length > 0}
    <div class="search-dropdown">
      <div class="dropdown-header">
        <span>Recent searches</span>
        <button
          type="button"
          class="clear-all-btn"
          on:click={clearRecentSearches}>Clear All</button
        >
      </div>
      {#each recentSearches as recent (recent)}
        <button
          type="button"
          class="recent-search-item"
          on:mousedown|preventDefault={() => selectRecentSearch(recent)}
        >
          <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
            <path
              d="M13 3c-4.97 0-9 4.03-9 9H1l3.89 3.89.07.14L9 12H6c0-3.87 3.13-7 7-7s7 3.13 7 7-3.13 7-7 7c-1.93 0-3.68-.79-4.94-2.06l-1.42 1.42C8.27 19.99 10.51 21 13 21c4.97 0 9-4.03 9-9s-4.03-9-9-9zm-1 5v5l4.28 2.54.72-1.21-3.5-2.08V8H12z"
            />
          </svg>
          {recent}
        </button>
      {/each}
    </div>
  {/if}
  <!-- Search Suggestions -->
  {#if showSuggestions && searchSuggestions.length > 0}
    <div
      class="search-dropdown"
      role="listbox"
      tabindex="-1"
      on:mouseenter={() => dispatch("dropdownMouseEnter", {})}
      on:mouseleave={() => dispatch("dropdownMouseLeave", {})}
    >
      <div class="dropdown-header">
        <span>People</span>
      </div>
      {#each searchSuggestions as user (user.id)}
        <button
          type="button"
          class="suggestion-item"
          on:mousedown|preventDefault={() => selectSuggestion(user)}
        >
          <img
            src={user.profilePicture || "/default-avatar.png"}
            alt={user.name}
            class="suggestion-avatar"
          />
          <div class="suggestion-info">
            <div class="suggestion-name">
              {user.name}
              {#if user.isVerified}
                <svg
                  class="verified-icon"
                  width="14"
                  height="14"
                  viewBox="0 0 24 24"
                  fill="currentColor"
                >
                  <path
                    d="M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01L12 2z"
                  />
                </svg>
              {/if}
            </div>
            <div class="suggestion-username">@{user.username}</div>
          </div>
        </button>
      {/each}
    </div>
  {/if}

  {#if suggestionsLoading && searchQuery.trim()}
    <div class="search-dropdown">
      <div class="loading-suggestions">Loading suggestions...</div>
    </div>
  {/if}
</div>

<style>
  .search-bar-container {
    position: relative;
  }

  .search-input-wrapper {
    position: relative;
    display: flex;
    align-items: center;
  }

  .search-icon {
    position: absolute;
    left: 16px;
    color: var(--text-secondary);
    z-index: 2;
  }
  .search-input {
    width: 100%;
    padding: 16px 60px 16px 48px;
    border: 2px solid var(--border-color);
    border-radius: 24px;
    background: var(--background-secondary);
    color: var(--text-primary);
    font-size: 16px;
    transition: all 0.2s;
  }

  .search-input:focus {
    outline: none;
    border-color: var(--accent-color);
    background: var(--background-primary);
  }

  .search-btn {
    position: absolute;
    right: 48px;
    background: none;
    border: none;
    color: var(--accent-color);
    cursor: pointer;
    padding: 8px;
    border-radius: 50%;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .search-btn:hover {
    background: var(--accent-color);
    color: white;
  }

  .search-btn-icon {
    width: 20px;
    height: 20px;
  }
  .clear-search-btn {
    position: absolute;
    right: 16px;
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    padding: 4px;
    border-radius: 50%;
    transition: all 0.2s;
  }

  .clear-search-btn:hover {
    background: var(--background-hover);
    color: var(--text-primary);
  }

  .search-dropdown {
    position: absolute;
    top: 100%;
    left: 0;
    right: 0;
    background: var(--background-primary);
    border: 1px solid var(--border-color);
    border-radius: 8px;
    margin-top: 8px;
    z-index: 10;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
    max-height: 320px;
    overflow-y: auto;
  }

  .dropdown-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
    font-weight: 600;
  }

  .clear-all-btn {
    background: none;
    border: none;
    color: var(--accent-color);
    font-size: 14px;
    cursor: pointer;
  }

  .recent-search-item,
  .suggestion-item {
    display: flex;
    align-items: center;
    width: 100%;
    padding: 12px 16px;
    background: none;
    border: none;
    text-align: left;
    color: var(--text-primary);
    transition: background 0.2s;
    cursor: pointer;
  }

  .recent-search-item:hover,
  .suggestion-item:hover {
    background: var(--background-hover);
  }

  .recent-search-item svg {
    margin-right: 12px;
    color: var(--text-secondary);
  }

  .suggestion-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    margin-right: 12px;
    object-fit: cover;
  }

  .suggestion-info {
    display: flex;
    flex-direction: column;
  }

  .suggestion-name {
    display: flex;
    align-items: center;
    font-weight: 600;
  }

  .verified-icon {
    margin-left: 4px;
    color: var(--accent-color);
  }

  .suggestion-username {
    color: var(--text-secondary);
    font-size: 14px;
  }

  .loading-suggestions {
    padding: 16px;
    text-align: center;
    color: var(--text-secondary);
  }
</style>
