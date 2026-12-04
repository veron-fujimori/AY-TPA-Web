<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import { authStore } from "@/stores/authStore";
  import LoadingSpinner from "@/components/common/LoadingSpinner.svelte";
  import type { UserProfile, PaginationOption } from "../../types/explore";

  export let users: UserProfile[] = [];
  export let loading: boolean = false;
  export let searchQuery: string = "";
  export let loadingMore: boolean = false;
  export let limit: PaginationOption = 25;

  const dispatch = createEventDispatcher<{
    navigateToProfile: { username: string };
    followUser: { userId: string; isFollowing: boolean };
    changePeopleLimit: { limit: PaginationOption };
  }>();

  function navigateToProfile(username: string) {
    dispatch("navigateToProfile", { username });
  }

  function handleKeydown(event: KeyboardEvent, username: string) {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      navigateToProfile(username);
    }
  }

  function handleFollowUser(userId: string, isFollowing: boolean) {
    dispatch("followUser", { userId, isFollowing });
  }

  function changePeopleLimit(event: Event) {
    const target = event.target as HTMLSelectElement;
    const value = Number(target.value) as PaginationOption;
    dispatch("changePeopleLimit", { limit: value });
  }
</script>

<div class="people-results">
  <!-- Pagination Controls -->
  <div class="pagination-controls">
    <label for="people-limit">Show:</label>
    <select id="people-limit" bind:value={limit} on:change={changePeopleLimit}>
      <option value={25}>25</option>
      <option value={30}>30</option>
      <option value={35}>35</option>
    </select>
    <span>per page</span>
  </div>

  {#if loading && users.length === 0}
    <div class="loading-container">
      <LoadingSpinner />
    </div>
  {:else if users.length > 0}
    <div class="users-list">
      {#each users as user (user.id)}
        <div class="user-item">
          <div
            class="user-profile"
            on:click={() => navigateToProfile(user.username)}
            on:keydown={(e) => handleKeydown(e, user.username)}
            role="button"
            tabindex="0"
          >
            <img
              src={user.profilePicture || "/default-avatar.png"}
              alt={user.name}
              class="user-avatar"
            />
            <div class="user-details">
              <div class="user-name">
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
              <div class="user-username">@{user.username}</div>
              {#if user.bio}
                <div class="user-bio">{user.bio}</div>
              {/if}
              <div class="user-stats">{user.followerCount} followers</div>
            </div>
          </div>
          {#if user.id !== $authStore.user?.id}
            <button
              type="button"
              class="follow-btn"
              class:following={user.isFollowing}
              on:click={() => handleFollowUser(user.id, user.isFollowing)}
            >
              {user.isFollowing ? "Unfollow" : "Follow"}
            </button>
          {/if}
        </div>
      {/each}
    </div>

    {#if loadingMore}
      <div class="loading-more">
        <LoadingSpinner />
      </div>
    {/if}
  {:else}
    <div class="empty-content">
      <p>No people found for "{searchQuery}"</p>
    </div>
  {/if}
</div>

<style>
  .people-results {
    background: var(--background-secondary);
    border-radius: 12px;
    padding: 16px;
  }

  .pagination-controls {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 16px;
    padding-bottom: 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .pagination-controls select {
    padding: 6px 12px;
    border: 1px solid var(--border-color);
    border-radius: 4px;
    background: var(--background-primary);
    color: var(--text-primary);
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

  .users-list {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .user-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 16px;
    background: var(--background-primary);
    border: 1px solid var(--border-color);
    border-radius: 8px;
  }

  .user-profile {
    display: flex;
    align-items: center;
    flex: 1;
    cursor: pointer;
  }

  .user-avatar {
    width: 50px;
    height: 50px;
    border-radius: 50%;
    object-fit: cover;
    margin-right: 16px;
  }

  .user-details {
    flex: 1;
  }

  .user-name {
    display: flex;
    align-items: center;
    font-weight: 600;
    font-size: 16px;
    color: var(--text-primary);
    margin-bottom: 4px;
  }

  .verified-icon {
    margin-left: 4px;
    color: var(--accent-color);
  }

  .user-username {
    color: var(--text-secondary);
    font-size: 14px;
    margin-bottom: 6px;
  }

  .user-bio {
    margin-bottom: 6px;
    font-size: 14px;
    color: var(--text-primary);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .user-stats {
    font-size: 14px;
    color: var(--text-secondary);
  }

  .follow-btn {
    padding: 8px 16px;
    border-radius: 20px;
    font-weight: 600;
    font-size: 14px;
    cursor: pointer;
    border: 1px solid var(--accent-color);
    background: var(--accent-color);
    color: white;
    transition: all 0.2s;
  }

  .follow-btn.following {
    background: transparent;
    color: var(--accent-color);
  }

  .follow-btn:hover {
    opacity: 0.9;
  }

  .loading-more {
    display: flex;
    justify-content: center;
    padding: 20px 0;
  }
</style>
