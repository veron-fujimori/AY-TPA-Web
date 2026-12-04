<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import LoadingSpinner from "@/components/common/LoadingSpinner.svelte";
  import type {
    CommunitySearchResult,
    PaginationOption,
  } from "../../types/explore";

  export let communities: CommunitySearchResult[] = [];
  export let loading: boolean = false;
  export let searchQuery: string = "";
  export let loadingMore: boolean = false;
  export let limit: PaginationOption = 25;

  const dispatch = createEventDispatcher<{
    navigateToCommunity: { communityId: string };
    joinCommunity: { communityId: string };
    changeCommunityLimit: { limit: PaginationOption };
  }>();

  function navigateToCommunity(communityId: string) {
    dispatch("navigateToCommunity", { communityId });
  }

  function handleJoinCommunity(communityId: string) {
    dispatch("joinCommunity", { communityId });
  }

  function changeCommunityLimit(event: Event) {
    const target = event.target as HTMLSelectElement;
    const value = Number(target.value) as PaginationOption;
    dispatch("changeCommunityLimit", { limit: value });
  }
</script>

<div class="communities-results">
  <div class="pagination-controls">
    <label for="communities-limit">Show:</label>
    <select
      id="communities-limit"
      bind:value={limit}
      on:change={changeCommunityLimit}
    >
      <option value={25}>25</option>
      <option value={30}>30</option>
      <option value={35}>35</option>
    </select>
    <span>per page</span>
  </div>

  {#if loading && communities.length === 0}
    <div class="loading-container">
      <LoadingSpinner />
    </div>
  {:else if communities.length > 0}
    <div class="communities-list">
      {#each communities as community (community.id)}
        <div class="community-item">
          <button
            type="button"
            class="community-profile"
            on:click={() => navigateToCommunity(community.id)}
          >
            <img
              src={community.logo || "/default-community.png"}
              alt={community.name}
              class="community-logo"
            />
            <div class="community-details">
              <div class="community-name">{community.name}</div>
              <div class="community-description">{community.description}</div>
              <div class="community-stats">{community.memberCount} members</div>
            </div>
          </button>
          {#if community.joinStatus === "not_joined"}
            <button
              type="button"
              class="join-btn"
              on:click={() => handleJoinCommunity(community.id)}
            >
              Request to Join
            </button>
          {:else if community.joinStatus === "pending"}
            <div class="pending-status">Pending</div>
          {:else if community.joinStatus === "joined"}
            <div class="joined-status">Joined</div>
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
      <p>No communities found for "{searchQuery}"</p>
    </div>
  {/if}
</div>

<style>
  .communities-results {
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

  .communities-list {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .community-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 16px;
    background: var(--background-primary);
    border: 1px solid var(--border-color);
    border-radius: 8px;
  }

  .community-profile {
    display: flex;
    align-items: center;
    flex: 1;
    cursor: pointer;
  }

  .community-logo {
    width: 60px;
    height: 60px;
    border-radius: 12px;
    object-fit: cover;
    margin-right: 16px;
  }

  .community-details {
    flex: 1;
  }

  .community-name {
    font-weight: 600;
    font-size: 18px;
    color: var(--text-primary);
    margin-bottom: 4px;
  }

  .community-description {
    margin-bottom: 6px;
    font-size: 14px;
    color: var(--text-primary);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .community-stats {
    font-size: 14px;
    color: var(--text-secondary);
  }

  .join-btn {
    padding: 8px 16px;
    border-radius: 20px;
    font-weight: 600;
    font-size: 14px;
    cursor: pointer;
    border: 1px solid var(--accent-color);
    background: var(--accent-color);
    color: white;
    transition: all 0.2s;
    white-space: nowrap;
  }

  .join-btn:hover {
    opacity: 0.9;
  }

  .pending-status,
  .joined-status {
    padding: 8px 16px;
    border-radius: 20px;
    font-weight: 600;
    font-size: 14px;
    white-space: nowrap;
  }

  .pending-status {
    background: var(--background-secondary);
    color: var(--text-secondary);
  }

  .joined-status {
    background: var(--success-color, #28a745);
    color: white;
  }

  .loading-more {
    display: flex;
    justify-content: center;
    padding: 20px 0;
  }
</style>
