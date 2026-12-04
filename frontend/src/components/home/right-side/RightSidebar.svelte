<script lang="ts">
  import { onMount } from "svelte";
  import { navigate, link } from "svelte-routing";
  import { fetchTrendingHashtags } from "@/services/threadApi";
  import {
    fetchTopUsers,
    followUser,
    unfollowUser,
  } from "@/services/profileApi";
  import { notificationStore } from "@/stores/notificationStore";

  let recentSearches: string[] = [];
  let showRecentSearches = false;
  let searchInput = "";
  const limit = 3;

  let trendingHashtags: Array<{
    tag: string;
    count: number;
  }> = [];

  let topUsers: Array<{
    id: string;
    name: string;
    username: string;
    profilePicture: string;
    followerCount: number;
    isVerified: boolean;
    isFollowing: boolean;
  }> = [];
  onMount(async () => {
    // Fetch trending hashtags
    try {
      const hashtagsResponse = await fetchTrendingHashtags(5);
      if (hashtagsResponse.status === "success") {
        const hashtagsData = hashtagsResponse.data.hashtags || [];

        trendingHashtags = hashtagsData.map((hashtag: any) => ({
          tag: hashtag.tag.startsWith("#") ? hashtag.tag : `#${hashtag.tag}`,
          count: hashtag.threadCount || 0, // Ensure count is never undefined
        }));
      }
    } catch (error) {
      console.error(
        "❌ [RightSidebar] Error fetching trending hashtags:",
        error
      );

      // Fallback data with guaranteed count values
      trendingHashtags = [
        { tag: "#Technology", count: 15243 },
        { tag: "#Programming", count: 12532 },
        { tag: "#WebDev", count: 9876 },
        { tag: "#Innovation", count: 8654 },
        { tag: "#AI", count: 7532 },
      ];
    }

    // Fetch top users
    try {
      const usersResponse = await fetchTopUsers(limit);

      if (usersResponse.status === "success") {
        // Ensure all user objects have required fields with default values
        topUsers = (usersResponse.data || []).map((user: any) => ({
          id: user.id || "",
          name: user.name || "",
          username: user.username || "",
          profilePicture: user.profilePicture || "",
          followerCount: user.followerCount || 0, // Ensure followerCount is never undefined
          isVerified: user.isVerified || false,
          isFollowing: user.isFollowing || false,
        }));
      } else {
        topUsers = [];
      }
    } catch (error) {
      console.error("❌ [RightSidebar] Error fetching top users:", error);
      topUsers = [];
    }

    // Load recent searches from localStorage
    const saved = localStorage.getItem("recentSearches");
    if (saved) {
      recentSearches = JSON.parse(saved);
    }
  });

  function handleSearch(e: KeyboardEvent) {
    if (e.key === "Enter" && searchInput.trim()) {
      const newSearches = [
        searchInput,
        ...recentSearches.filter((s) => s !== searchInput),
      ].slice(0, 3);
      recentSearches = newSearches;
      localStorage.setItem("recentSearches", JSON.stringify(newSearches));

      navigate(`/explore?q=${encodeURIComponent(searchInput)}`);
      searchInput = "";
      showRecentSearches = false;
    }
  }
  function clearRecentSearches(event: MouseEvent) {
    event.preventDefault();
    event.stopPropagation();

    recentSearches = [];
    localStorage.removeItem("recentSearches");
    showRecentSearches = false;
  }
  function handleSearchHistoryClick(search: string, event: MouseEvent) {
    event.preventDefault();
    event.stopPropagation();

    searchInput = search;
    showRecentSearches = false;
  }

  function handleSearchClick(event: MouseEvent) {
    event.preventDefault();
    event.stopPropagation();

    if (searchInput.trim()) {
      const newSearches = [
        searchInput,
        ...recentSearches.filter((s) => s !== searchInput),
      ].slice(0, 3);
      recentSearches = newSearches;
      localStorage.setItem("recentSearches", JSON.stringify(newSearches));

      navigate(`/explore?q=${encodeURIComponent(searchInput)}`);
      searchInput = "";
      showRecentSearches = false;
    }
  }
  function handleHashtagClick(tag: string) {
    const cleanTag = tag.startsWith("#") ? tag.substring(1) : tag;
    navigate(`/explore?hashtag=${encodeURIComponent(cleanTag)}`);
  }

  async function handleFollowToggle(user: any, index: number) {
    try {
      let response;

      if (user.isFollowing) {
        response = await unfollowUser(user.username);
        if (response.status === "success") {
          topUsers = topUsers.map((u, i) =>
            i === index
              ? {
                  ...u,
                  isFollowing: false,
                  followerCount: Math.max(0, u.followerCount - 1),
                }
              : u
          );
          notificationStore.success(`You unfollowed @${user.username}`);
        } else {
          throw new Error(response.error);
        }
      } else {
        response = await followUser(user.username);
        if (response.status === "success") {
          topUsers = topUsers.map((u, i) =>
            i === index
              ? {
                  ...u,
                  isFollowing: true,
                  followerCount: u.followerCount + 1,
                }
              : u
          );
          notificationStore.success(`You are now following @${user.username}`);
        } else {
          throw new Error(response.error);
        }
      }
    } catch (error) {
      notificationStore.error(
        `Failed to ${user.isFollowing ? "unfollow" : "follow"} user: ${error.message}`
      );
    }
  }

  function goToPremium() {
    navigate("/premium");
  }
  function formatCount(count: number | undefined | null): string {
    // Handle undefined, null, or NaN values
    if (count === undefined || count === null || isNaN(count)) {
      return "0";
    }

    if (count >= 1000000) {
      return (count / 1000000).toFixed(1) + "M";
    } else if (count >= 1000) {
      return (count / 1000).toFixed(1) + "K";
    }
    return count.toString();
  }
</script>

<div class="right-sidebar">
  <div class="sidebar-section search-section">
    <div class="search-container">
      <span class="search-icon" on:click={handleSearchClick}>
        <svg
          xmlns="http://www.w3.org/2000/svg"
          viewBox="0 0 24 24"
          width="18"
          height="18"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <circle cx="11" cy="11" r="8"></circle>
          <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
        </svg>
      </span>
      <input
        type="search"
        placeholder="Search..."
        class="search-input"
        bind:value={searchInput}
        on:keydown={handleSearch}
        on:focus={() => (showRecentSearches = true)}
        on:blur={() => setTimeout(() => (showRecentSearches = false), 150)}
      />

      {#if showRecentSearches && recentSearches.length > 0}
        <div class="recent-searches">
          <div class="recent-content">
            <div class="recent-header">
              <h4>Recent Searches</h4>
              <button
                type="button"
                class="clear-button"
                on:click={clearRecentSearches}>Clear All</button
              >
            </div>
            <ul>
              {#each recentSearches as search}
                <li
                  on:click={(event) => handleSearchHistoryClick(search, event)}
                >
                  <span class="search-history-icon">
                    <svg
                      xmlns="http://www.w3.org/2000/svg"
                      viewBox="0 0 24 24"
                      width="16"
                      height="16"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2"
                      stroke-linecap="round"
                      stroke-linejoin="round"
                    >
                      <circle cx="12" cy="12" r="10"></circle>
                      <polyline points="12 6 12 12 16 14"></polyline>
                    </svg>
                  </span>
                  {search}
                </li>
              {/each}
            </ul>
          </div>
        </div>
      {/if}
    </div>
  </div>

  <div class="sidebar-section premium-section">
    <div class="premium-header">
      <div class="premium-badge">
        <svg
          xmlns="http://www.w3.org/2000/svg"
          viewBox="0 0 24 24"
          width="18"
          height="18"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <path d="M12 2L2 7l10 5 10-5-10-5z"></path>
          <path d="M2 17l10 5 10-5"></path>
          <path d="M2 12l10 5 10-5"></path>
        </svg>
      </div>
      <h3>Subscribe to Premium</h3>
    </div>
    <p>
      Get exclusive features and support this platform by subscribing to our
      premium service.
    </p>
    <button type="button" class="subscribe-button" on:click={goToPremium}>
      Subscribe Now
      <span class="button-icon">
        <svg
          xmlns="http://www.w3.org/2000/svg"
          viewBox="0 0 24 24"
          width="16"
          height="16"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <line x1="5" y1="12" x2="19" y2="12"></line>
          <polyline points="12 5 19 12 12 19"></polyline>
        </svg>
      </span>
    </button>
  </div>
  <div class="sidebar-section happening-section">
    <h3>What's Trending</h3>
    {#if trendingHashtags.length > 0}
      <ul class="trending-list">
        {#each trendingHashtags as { tag, count }, i}
          <li class="trending-item" on:click={() => handleHashtagClick(tag)}>
            <div class="trending-rank">{i + 1}</div>
            <div class="trending-content">
              <span class="topic">{tag}</span>
              <span class="count">{formatCount(count)} threads</span>
            </div>
          </li>
        {/each}
      </ul>
      <a href="/explore" use:link class="show-more">
        Show more
        <span class="arrow-icon">
          <svg
            xmlns="http://www.w3.org/2000/svg"
            viewBox="0 0 24 24"
            width="16"
            height="16"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <line x1="5" y1="12" x2="19" y2="12"></line>
            <polyline points="12 5 19 12 12 19"></polyline>
          </svg>
        </span>
      </a>
    {:else}
      <p class="empty-state">No trending hashtags yet</p>
    {/if}
  </div>
  <div class="sidebar-section follow-section">
    <h3>Who to Follow</h3>
    {#if topUsers.length > 0}
      <ul class="follow-list">
        {#each topUsers as user, index}
          <li class="follow-item">
            <div class="follow-avatar-container">
              <img
                src={user.profilePicture || "/default-avatar.png"}
                alt={user.name}
                class="follow-avatar"
              />
            </div>
            <div class="follow-details">
              <div class="follow-name-container">
                <span class="follow-name">{user.name}</span>
                {#if user.isVerified}
                  <span class="follow-verified">
                    <svg
                      xmlns="http://www.w3.org/2000/svg"
                      viewBox="0 0 24 24"
                      width="16"
                      height="16"
                      fill="#1DA1F2"
                    >
                      <path
                        d="M22.5 12.5c0-1.58-.875-2.95-2.148-3.6.154-.435.238-.905.238-1.4 0-2.21-1.71-3.998-3.818-3.998-.47 0-.92.084-1.336.25C14.818 2.415 13.51 1.5 12 1.5s-2.816.917-3.437 2.25c-.415-.165-.866-.25-1.336-.25-2.11 0-3.818 1.79-3.818 4 0 .494.083.964.237 1.4-1.272.65-2.147 2.018-2.147 3.6 0 1.495.782 2.798 1.942 3.486-.02.17-.032.34-.032.514 0 2.21 1.708 4 3.818 4 .47 0 .92-.086 1.335-.25.62 1.334 1.926 2.25 3.437 2.25 1.512 0 2.818-.916 3.437-2.25.415.163.865.248 1.336.248 2.11 0 3.818-1.79 3.818-4 0-.174-.012-.344-.033-.513 1.158-.687 1.943-1.99 1.943-3.484zm-6.616-3.334l-4.334 6.5c-.145.217-.382.334-.625.334-.143 0-.288-.04-.416-.126l-.115-.094-2.415-2.415c-.293-.293-.293-.768 0-1.06s.768-.294 1.06 0l1.77 1.767 3.825-5.74c.23-.345.696-.436 1.04-.207.346.23.44.696.21 1.04z"
                      />
                    </svg>
                  </span>
                {/if}
              </div>
              <a
                href="/profile/{user.username}"
                use:link
                class="follow-username"
              >
                @{user.username}
              </a>
              <span class="follow-stats"
                >{formatCount(user.followerCount)} followers</span
              >
            </div>
            <button
              type="button"
              class="follow-button {user.isFollowing ? 'following' : ''}"
              on:click={() => handleFollowToggle(user, index)}
            >
              {user.isFollowing ? "Following" : "Follow"}
            </button>
          </li>
        {/each}
      </ul>
      <a href="/connect" class="show-more">
        Show more
        <span class="arrow-icon">
          <svg
            xmlns="http://www.w3.org/2000/svg"
            viewBox="0 0 24 24"
            width="16"
            height="16"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <line x1="5" y1="12" x2="19" y2="12"></line>
            <polyline points="12 5 19 12 12 19"></polyline>
          </svg>
        </span>
      </a>
    {:else}
      <p class="empty-state">No user recommendations yet</p>
    {/if}
  </div>
</div>

<style lang="scss">
  .right-sidebar {
    padding: 15px;
    color: var(--text-primary);
    background-color: var(--background-primary);
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Oxygen,
      Ubuntu, Cantarell, "Open Sans", "Helvetica Neue", sans-serif;
    pointer-events: auto;
    user-select: auto;
  }

  .sidebar-section {
    background-color: var(--background-secondary, #f7f9fa);
    border-radius: 16px;
    padding: 16px;
    margin-bottom: 20px;
    border: 1px solid var(--border-color, rgba(0, 0, 0, 0.08));
    box-shadow: 0 2px 12px rgba(0, 0, 0, 0.04);
    transition: box-shadow 0.3s ease;

    &:hover {
      box-shadow: 0 4px 16px rgba(0, 0, 0, 0.08);
    }

    h3 {
      margin-top: 0;
      font-size: 1.2em;
      margin-bottom: 16px;
      font-weight: 700;
      color: var(--text-primary, #0f1419);
    }
  }

  .search-section {
    padding: 0;
    background: none;
    border: none;
    box-shadow: none;
    margin-bottom: 20px;

    &:hover {
      box-shadow: none;
    }
  }
  .search-container {
    position: relative;
    z-index: 10;
  }
  .search-icon {
    position: absolute;
    left: 15px;
    top: 50%;
    transform: translateY(-50%);
    color: var(--text-secondary, #536471);
    z-index: 11;
    cursor: pointer;
    transition: color 0.2s ease;
    pointer-events: auto;
  }

  .search-icon:hover {
    color: var(--primary-color, #1da1f2);
  }
  .search-input {
    width: 100%;
    padding: 14px 15px 14px 45px;
    border-radius: 999px;
    border: 1px solid var(--border-color, rgba(0, 0, 0, 0.08));
    background-color: var(--background-input, #eff3f4);
    font-size: 1em;
    transition: all 0.2s ease;
    color: var(--text-primary, #0f1419);
    position: relative;
    z-index: 5;

    &::placeholder {
      color: var(--text-secondary, #536471);
    }

    &:focus {
      outline: none;
      border-color: var(--accent-color, #1da1f2);
      background-color: var(--background-input, #eff3f4);
      box-shadow: 0 0 0 2px var(--accent-color-muted, rgba(29, 161, 242, 0.2));
    }
  }
  .recent-searches {
    position: absolute;
    top: calc(100% + 4px);
    left: 0;
    right: 0;
    background-color: var(--bg-tertiary);
    border: 1px solid var(--border-secondary);
    border-radius: 12px;
    box-shadow: var(--shadow-lg);
    max-height: 400px;
    overflow-y: auto;
    z-index: 15;

    .recent-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      padding: 12px 15px;
      border-bottom: 1px solid var(--border-secondary);
      position: sticky;
      top: 0;
      background-color: var(--bg-tertiary);
      z-index: 1;

      h4 {
        margin: 0;
        font-size: 0.95em;
        font-weight: 600;
        color: var(--text-primary);
      }

      .clear-button {
        background: none;
        border: none;
        color: var(--text-accent);
        font-size: 0.85em;
        cursor: pointer;
        padding: 4px 8px;
        border-radius: 4px;
        transition: all 0.2s ease;

        &:hover {
          background-color: var(--bg-hover);
        }
      }
    }

    ul {
      list-style: none;
      padding: 0;
      margin: 0;
      background-color: var(--bg-tertiary);
      li {
        padding: 12px 15px;
        cursor: pointer;
        transition: background-color 0.2s ease;
        display: flex;
        align-items: center;
        gap: 8px;
        color: var(--text-primary);
        border-bottom: 1px solid var(--border-secondary);
        user-select: none;
        -webkit-user-select: none;
        -moz-user-select: none;
        -ms-user-select: none;
        &:last-child {
          border-bottom: none;
        }

        &:hover {
          background-color: var(--bg-hover);
        }

        &:focus {
          outline: none;
          background-color: var(--bg-hover);
        }
      }
    }

    &::-webkit-scrollbar {
      width: 8px;
    }

    &::-webkit-scrollbar-track {
      background: transparent;
    }

    &::-webkit-scrollbar-thumb {
      background-color: var(--border-secondary);
      border-radius: 4px;

      &:hover {
        background-color: var(--text-secondary);
      }
    }

    &::before {
      content: "";
      position: fixed;
      inset: 0;
      background-color: rgba(0, 0, 0, 0.5);
      z-index: -1;
    }
  }

  .premium-section {
    background-color: var(--background-secondary, #f7f9fa);
    background-image: linear-gradient(
      to bottom right,
      rgba(29, 161, 242, 0.05),
      rgba(29, 161, 242, 0.02)
    );
    border: 1px solid rgba(29, 161, 242, 0.2);
    position: relative;
    overflow: hidden;

    .premium-header {
      display: flex;
      align-items: center;
      gap: 12px;
      margin-bottom: 12px;
    }

    .premium-badge {
      display: flex;
      align-items: center;
      justify-content: center;
      width: 32px;
      height: 32px;
      border-radius: 50%;
      background-color: var(--accent-color, #1da1f2);
      color: white;
    }

    h3 {
      margin: 0;
      font-size: 1.2em;
      font-weight: 700;
      color: var(--text-primary, #0f1419);
    }

    p {
      font-size: 0.95em;
      color: var(--text-secondary, #536471);
      line-height: 1.5;
      margin-bottom: 16px;
    }

    &::after {
      content: "";
      position: absolute;
      top: -50%;
      right: -50%;
      width: 200px;
      height: 200px;
      background: radial-gradient(
        circle,
        rgba(29, 161, 242, 0.1) 0%,
        rgba(29, 161, 242, 0) 70%
      );
      z-index: 0;
      pointer-events: none;
    }
  }

  .subscribe-button {
    background-color: var(--accent-color, #1da1f2);
    color: white;
    border: none;
    padding: 10px 20px;
    border-radius: 999px;
    font-weight: 600;
    font-size: 0.95em;
    cursor: pointer;
    transition:
      background-color 0.2s ease,
      transform 0.1s ease;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    width: 100%;
    position: relative;
    z-index: 1;

    .button-icon {
      display: inline-flex;
      transition: transform 0.2s ease;
    }

    &:hover {
      background-color: var(--accent-color-hover, #1a91da);

      .button-icon {
        transform: translateX(3px);
      }
    }

    &:active {
      transform: scale(0.98);
    }
  }

  .trending-list {
    list-style: none;
    padding: 0;
    margin: 0;
  }

  .trending-item {
    padding: 12px 0;
    border-bottom: 1px solid var(--border-color, rgba(0, 0, 0, 0.08));
    display: flex;
    align-items: flex-start;
    gap: 12px;
    cursor: pointer;
    transition: background-color 0.2s ease;
    border-radius: 8px;
    margin-bottom: 2px;
    padding: 12px;

    &:hover {
      background-color: var(--background-hover, rgba(0, 0, 0, 0.03));
    }

    &:last-child {
      border-bottom: none;
      margin-bottom: 0;
    }
  }

  .trending-rank {
    font-size: 0.9em;
    font-weight: 600;
    color: var(--text-secondary, #536471);
    min-width: 20px;
  }

  .trending-content {
    flex-grow: 1;
  }

  .topic {
    display: block;
    font-weight: 700;
    margin: 0 0 4px 0;
    color: var(--text-primary, #0f1419);
    font-size: 1em;
  }

  .count {
    display: block;
    font-size: 0.85em;
    color: var(--text-secondary, #536471);
  }

  .follow-list {
    list-style: none;
    padding: 0;
    margin: 0;
  }

  .follow-item {
    display: flex;
    align-items: center;
    padding: 12px;
    border-bottom: 1px solid var(--border-color, rgba(0, 0, 0, 0.08));
    transition: background-color 0.2s ease;
    border-radius: 8px;
    margin-bottom: 2px;
    cursor: pointer;

    &:hover {
      background-color: var(--background-hover, rgba(0, 0, 0, 0.03));
    }

    &:last-child {
      border-bottom: none;
      margin-bottom: 0;
    }
  }

  .follow-avatar-container {
    position: relative;
    margin-right: 12px;
  }

  .follow-avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    object-fit: cover;
    border: 2px solid white;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  }

  .follow-details {
    display: flex;
    flex-direction: column;
    flex-grow: 1;
    min-width: 0;
  }

  .follow-name-container {
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .follow-name {
    font-weight: 700;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    color: var(--text-primary, #0f1419);
  }

  .follow-verified {
    display: flex;
    align-items: center;
  }

  .follow-username {
    color: var(--text-secondary, #536471);
    font-size: 0.9em;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    margin-bottom: 2px;
  }

  .follow-stats {
    color: var(--text-secondary, #536471);
    font-size: 0.85em;
  }
  .follow-button {
    background-color: var(--text-primary, #0f1419);
    color: white;
    border: none;
    padding: 8px 16px;
    border-radius: 999px;
    font-weight: 600;
    cursor: pointer;
    font-size: 0.9em;
    margin-left: 12px;
    transition:
      background-color 0.2s ease,
      transform 0.1s ease;

    &:hover {
      background-color: var(--text-primary-hover, #272c30);
    }

    &:active {
      transform: scale(0.97);
    }

    &:disabled {
      opacity: 0.6;
      cursor: not-allowed;
    }

    &.following {
      background-color: transparent;
      color: var(--text-primary, #0f1419);
      border: 1px solid var(--border-color, rgba(0, 0, 0, 0.2));

      &:hover {
        background-color: rgba(244, 33, 46, 0.1);
        color: rgb(244, 33, 46);
        border-color: rgba(244, 33, 46, 0.2);
      }

      &:hover::after {
        content: "Unfollow";
      }
    }

    &.following:not(:hover)::after {
      content: "Following";
    }
  }

  .show-more {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-top: 16px;
    color: var(--accent-color, #1da1f2);
    text-decoration: none;
    font-size: 0.95em;
    font-weight: 500;
    padding: 8px 12px;
    border-radius: 999px;
    transition: background-color 0.2s ease;

    .arrow-icon {
      transition: transform 0.2s ease;
    }

    &:hover {
      background-color: var(--accent-color-muted, rgba(29, 161, 242, 0.1));

      .arrow-icon {
        transform: translateX(3px);
      }
    }
  }

  .empty-state {
    color: var(--text-secondary, #536471);
    font-size: 0.9em;
    text-align: center;
    margin: 16px 0;
    padding: 16px;
    background-color: var(--background-muted, rgba(0, 0, 0, 0.03));
    border-radius: 8px;
    font-style: italic;
  }
</style>
