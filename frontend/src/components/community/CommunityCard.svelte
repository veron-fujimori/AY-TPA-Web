<script lang="ts">
  import { navigate } from "svelte-routing";
  import type { Community } from "../../types/community";
  export let community: Community;
  export let showJoinButton = false;
  export let onjoin: (() => void) | undefined = undefined;

  let joinState: "join" | "pending" | "joined";
  let bannerElement: HTMLDivElement;

  $: {
    if (community.is_joined) {
      joinState = "joined";
    } else if (community.join_status === "pending") {
      joinState = "pending";
    } else {
      joinState = "join";
    }
  }

  $: if (bannerElement && community.banner) {
    bannerElement.style.backgroundImage = `url(${community.banner})`;
  }

  let isLoading = false;
  function handleCommunityClick() {
    navigate(`/community/${community.id}`);
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      handleCommunityClick();
    }
  }

  async function handleJoin(event: Event) {
    event.stopPropagation();

    if (joinState === "joined" || joinState === "pending" || isLoading) return;
    try {
      isLoading = true;

      if (onjoin) {
        onjoin();
      }

      joinState = "pending";
      community.join_status = "pending";
    } catch (error) {
      alert(
        `Failed to join community: ${error instanceof Error ? error.message : "Unknown error"}`
      );
    } finally {
      isLoading = false;
    }
  }

  function getJoinButtonText(): string {
    switch (joinState) {
      case "join":
        return "Join";
      case "pending":
        return "Pending";
      case "joined":
        return "Joined";
      default:
        return "Join";
    }
  }

  function getJoinButtonClass(): string {
    const baseClass = "join-btn";
    switch (joinState) {
      case "pending":
        return `${baseClass} pending`;
      case "joined":
        return `${baseClass} joined`;
      default:
        return baseClass;
    }
  }

  function isButtonDisabled(): boolean {
    return joinState === "joined" || joinState === "pending" || isLoading;
  }
  function formatMemberCount(count: number): string {
    if (count >= 1000000) {
      return `${(count / 1000000).toFixed(1)}M`;
    } else if (count >= 1000) {
      return `${(count / 1000).toFixed(1)}K`;
    }
    return count.toString();
  }

  function formatDate(dateString: string): string {
    const date = new Date(dateString);
    return date.toLocaleDateString("en-US", {
      month: "short",
      day: "numeric",
      year: "numeric",
    });
  }
</script>

<div
  class="community-card"
  on:click={handleCommunityClick}
  on:keydown={handleKeydown}
  role="button"
  tabindex="0"
>
  {#if community.banner}
    <div class="banner" bind:this={bannerElement}>
      <div class="banner-overlay"></div>
    </div>
  {:else}
    <div class="banner-placeholder"></div>
  {/if}

  <!-- Community Content -->
  <div class="content">
    <!-- Community Avatar and Basic Info -->
    <div class="header">
      <div class="avatar-section">
        {#if community.icon}
          <img src={community.icon} alt={community.name} class="avatar" />
        {:else}
          <div class="avatar-placeholder">
            {community.name.charAt(0).toUpperCase()}
          </div>
        {/if}
        <div class="info">
          <h3 class="name">{community.name}</h3>
          <p class="member-count">
            {formatMemberCount(community.member_count)} members
          </p>
        </div>
      </div>
      <!-- Removed the old join button from here -->
    </div>

    <!-- Description -->
    <p class="description">{community.description}</p>

    <!-- Categories -->
    {#if community.categories && community.categories.length > 0}
      <div class="categories">
        {#each community.categories.slice(0, 3) as category, index (category + index)}
          <span class="category-tag">{category}</span>
        {/each}
        {#if community.categories.length > 3}
          <span class="category-more"
            >+{community.categories.length - 3} more</span
          >
        {/if}
      </div>
    {/if}<!-- Footer -->
    <div class="footer">
      <span class="created-date"
        >Created {formatDate(community.created_at)}</span
      >

      <!-- Show join button only in discover/available tab -->
      {#if showJoinButton}
        <button
          type="button"
          class={getJoinButtonClass()}
          on:click={handleJoin}
          disabled={isButtonDisabled()}
        >
          {#if isLoading}
            <span class="loading-spinner"></span>
          {/if}
          {getJoinButtonText()}
        </button>
      {/if}
    </div>
  </div>
</div>

<style>
  .community-card {
    background: var(--background-primary);
    border: 1px solid var(--border-color);
    border-radius: 16px;
    overflow: hidden;
    transition: all 0.2s;
    cursor: pointer;
  }

  .community-card:hover {
    border-color: var(--accent-color);
    box-shadow: var(--shadow-md);
  }
  .banner {
    height: 96px;
    background-size: cover;
    background-position: center;
    position: relative;
  }

  .banner-overlay {
    position: absolute;
    inset: 0;
    background: linear-gradient(
      to bottom,
      rgba(0, 0, 0, 0.1),
      rgba(0, 0, 0, 0.3)
    );
  }

  .banner-placeholder {
    height: 96px;
    background: linear-gradient(
      135deg,
      var(--accent-color),
      var(--accent-color-hover)
    );
  }

  .content {
    padding: 16px;
    position: relative;
  }

  .header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    margin-bottom: 12px;
  }

  .avatar-section {
    display: flex;
    align-items: center;
    gap: 12px;
    flex: 1;
  }
  .avatar {
    width: 48px;
    height: 48px;
    border-radius: 12px;
    object-fit: cover;
    border: 3px solid var(--background-primary);
    margin-top: -24px;
  }

  .avatar-placeholder {
    width: 48px;
    height: 48px;
    border-radius: 12px;
    background: var(--accent-color);
    color: white;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 700;
    font-size: 18px;
    border: 3px solid var(--background-primary);
    margin-top: -24px;
  }

  .info {
    flex: 1;
    min-width: 0;
  }
  .name {
    margin: 0 0 4px 0;
    font-size: 16px;
    font-weight: 700;
    color: var(--text-primary);
  }

  .member-count {
    margin: 0;
    font-size: 14px;
    color: var(--text-secondary);
  }
  .join-btn {
    padding: 6px 12px;
    background: var(--accent-color);
    color: white;
    border: none;
    border-radius: 16px;
    font-weight: 600;
    font-size: 12px;
    cursor: pointer;
    transition: all 0.2s;
    display: flex;
    align-items: center;
    gap: 4px;
    min-width: 60px;
    justify-content: center;
  }

  .join-btn:hover:not(:disabled) {
    background: var(--accent-color-hover);
    transform: translateY(-1px);
  }

  .join-btn.pending {
    background: #f59e0b;
    cursor: not-allowed;
  }

  .join-btn.joined {
    background: #10b981;
    cursor: not-allowed;
  }

  .join-btn:disabled {
    opacity: 0.8;
    cursor: not-allowed;
    transform: none;
  }

  .join-btn:disabled:hover {
    transform: none;
  }
  .loading-spinner {
    width: 12px;
    height: 12px;
    border: 2px solid transparent;
    border-top: 2px solid currentColor;
    border-radius: 50%;
    animation: spin 1s linear infinite;
  }
  .status-badge {
    display: none;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }

  .description {
    margin: 0 0 16px 0;
    font-size: 14px;
    line-height: 1.5;
    color: var(--text-primary);
    display: -webkit-box;
    -webkit-line-clamp: 3;
    line-clamp: 3;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .categories {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-bottom: 16px;
  }
  .category-tag {
    padding: 4px 8px;
    background: var(--background-secondary);
    color: var(--text-secondary);
    font-size: 12px;
    border-radius: 12px;
    font-weight: 500;
  }

  .category-more {
    padding: 4px 8px;
    color: var(--text-secondary);
    font-size: 12px;
    font-weight: 500;
  }

  .footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-size: 12px;
    color: var(--text-secondary);
  }

  .created-date {
    color: var(--text-secondary);
  }

  .status-badge {
    padding: 4px 8px;
    border-radius: 12px;
    font-weight: 500;
    font-size: 11px;
    text-transform: uppercase;
  }

  .status-badge.pending {
    background: var(--warning-color);
    color: white;
  }

  .status-badge.approved {
    background: var(--success-color);
    color: white;
  }

  @media (max-width: 768px) {
    .header {
      flex-direction: column;
      gap: 12px;
      align-items: stretch;
    }

    .join-btn {
      align-self: flex-end;
    }
    .description {
      -webkit-line-clamp: 2;
      line-clamp: 2;
    }
  }
</style>
