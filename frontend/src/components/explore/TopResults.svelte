<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import LoadingSpinner from "@/components/common/LoadingSpinner.svelte";
  import Thread from "@/components/home/main-side/Thread.svelte";
  import type { UserProfile } from "../../types/explore";
  import type { ThreadData } from "../../lib/types/thread";

  export let loading: boolean = false;
  export let users: UserProfile[] = [];
  export let threads: ThreadData[] = [];
  export let searchQuery: string = "";

  const dispatch = createEventDispatcher<{
    navigateToProfile: { username: string };
    navigateToThread: { threadId: string };
    viewAllPeople: void;
  }>();

  function navigateToProfile(username: string) {
    dispatch("navigateToProfile", { username });
  }

  function navigateToThread(threadId: string) {
    dispatch("navigateToThread", { threadId });
  }

  function viewAllPeople() {
    dispatch("viewAllPeople");
  }
</script>

<div class="top-results">
  {#if loading}
    <div class="loading-container">
      <LoadingSpinner />
    </div>
  {:else}
    {#if users.length > 0}
      <section class="top-people-section">
        <div class="section-header">
          <h3>Top People</h3>
          <button type="button" class="view-all-btn" on:click={viewAllPeople}
            >View All</button
          >
        </div>
        <div class="top-users-grid">
          {#each users.slice(0, 3) as user (user.username)}
            <button
              type="button"
              class="user-card"
              on:click={() => navigateToProfile(user.username)}
              aria-label={`View profile of ${user.name}`}
            >
              <img
                src={user.profilePicture || "/default-avatar.png"}
                alt={user.name}
                class="user-avatar"
              />
              <div class="user-info">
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
                <div class="user-stats">
                  {#if user.followerCount !== undefined && user.followerCount !== null}
                    {user.followerCount.toLocaleString()} followers
                  {:else}
                    0 followers
                  {/if}
                </div>
              </div>
            </button>
          {/each}
        </div>
      </section>
    {/if}

    {#if threads.length > 0}
      <section class="top-threads-section">
        <h3>Threads</h3>
        <div class="threads-list">
          {#each threads as thread (thread.id)}
            <div class="thread-item">
              <Thread
                {thread}
                on:navigateToThread={() => navigateToThread(thread.id)}
                on:likeUpdated
                on:repostUpdated
                on:bookmarkUpdated
                on:replied
              />
            </div>
          {/each}
        </div>
      </section>
    {/if}

    {#if users.length === 0 && threads.length === 0}
      <div class="empty-content">
        <p>No results found for "{searchQuery}"</p>
      </div>
    {/if}
  {/if}
</div>

<style>
  .top-results {
    background: var(--background-secondary);
    border-radius: 12px;
    padding: 16px;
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

  .section-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 16px;
  }

  h3 {
    margin: 0;
    font-size: 18px;
    color: var(--text-primary);
  }

  .view-all-btn {
    background: none;
    border: none;
    color: var(--accent-color);
    font-weight: 600;
    cursor: pointer;
  }

  /* Top People */
  .top-people-section {
    margin-bottom: 24px;
  }

  .top-users-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
    gap: 16px;
  }

  .user-card {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 24px 16px;
    background: var(--background-primary);
    border: 1px solid var(--border-color);
    border-radius: 12px;
    cursor: pointer;
    transition: all 0.2s;
    text-align: center;
  }

  .user-card:hover {
    background: var(--background-hover);
  }

  .user-avatar {
    width: 80px;
    height: 80px;
    border-radius: 50%;
    object-fit: cover;
    margin-bottom: 12px;
  }

  .user-info {
    width: 100%;
  }

  .user-name {
    display: flex;
    justify-content: center;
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
    margin-bottom: 8px;
  }

  .user-stats {
    font-size: 14px;
    color: var(--text-secondary);
  }

  /* Top Threads */
  .top-threads-section {
    margin-bottom: 16px;
  }

  .threads-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
</style>
