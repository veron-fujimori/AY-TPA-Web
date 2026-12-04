<script lang="ts">
  import { navigate } from "svelte-routing";
  import type { Community } from "../../types/community";
  export let community: Community;

  function handleCommunityClick() {
    navigate(`/community/${community.id}`);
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

<button
  type="button"
  class="pending-community-card"
  on:click={handleCommunityClick}
  aria-label={community.name}
>
  {#if community.banner}
    <div class="banner">
      <img src={community.banner} alt="Community banner" class="banner-img" />
      <div class="banner-overlay"></div>
    </div>
  {:else}
    <div class="banner-placeholder"></div>
  {/if}

  <div class="content">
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
    </div>

    <p class="description">{community.description}</p>

    {#if community.categories && community.categories.length > 0}
      <div class="categories">
        {#each community.categories.slice(0, 3) as category (category)}
          <span class="category-tag">{category}</span>
        {/each}
        {#if community.categories.length > 3}
          <span class="category-more"
            >+{community.categories.length - 3} more</span
          >
        {/if}
      </div>
    {/if}
    <div class="footer">
      <span class="created-date"
        >Created {formatDate(community.created_at)}</span
      >
    </div>
  </div>
</button>

<style>
  .pending-community-card {
    background: var(--background-primary);
    border: 1px solid var(--border-color);
    border-radius: 16px;
    overflow: hidden;
    transition: all 0.2s;
    cursor: pointer;
    position: relative;
    width: 100%;
    text-align: left;
    padding: 0;
    display: block;
  }

  .pending-community-card:hover {
    border-color: var(--border-color-hover, #e5e7eb);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  }

  .banner {
    height: 96px;
    position: relative;
    overflow: hidden;
    display: flex;
    align-items: stretch;
  }
  .banner-img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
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
      var(--primary-color),
      var(--primary-color-light, #3b82f6)
    );
    position: relative;
  }

  .content {
    padding: 16px;
    position: relative;
  }

  .header {
    margin-bottom: 12px;
  }

  .avatar-section {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-top: -32px;
    z-index: 10;
    position: relative;
  }

  .avatar {
    width: 56px;
    height: 56px;
    border-radius: 12px;
    object-fit: cover;
    border: 3px solid var(--background-primary);
    flex-shrink: 0;
  }

  .avatar-placeholder {
    width: 56px;
    height: 56px;
    border-radius: 12px;
    background: var(--primary-color);
    color: white;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 700;
    font-size: 20px;
    border: 3px solid var(--background-primary);
    flex-shrink: 0;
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
    line-height: 1.2;
  }

  .member-count {
    margin: 0;
    font-size: 14px;
    color: var(--text-secondary);
    font-weight: 500;
  }

  .description {
    margin: 0 0 12px 0;
    font-size: 14px;
    line-height: 1.4;
    color: var(--text-secondary);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .categories {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-bottom: 12px;
  }

  .category-tag {
    padding: 4px 8px;
    background: var(--background-secondary);
    color: var(--text-secondary);
    border-radius: 8px;
    font-size: 12px;
    font-weight: 500;
  }

  .category-more {
    padding: 4px 8px;
    background: var(--background-tertiary);
    color: var(--text-secondary);
    border-radius: 8px;
    font-size: 12px;
    font-style: italic;
  }

  .footer {
    display: flex;
    justify-content: flex-start;
    align-items: center;
    margin-top: 16px;
    padding-top: 12px;
    border-top: 1px solid var(--border-color);
  }

  .created-date {
    font-size: 12px;
    color: var(--text-secondary);
  }

  @media (max-width: 768px) {
    .pending-community-card {
      margin: 0 8px;
    }

    .content {
      padding: 12px;
    }

    .footer {
      flex-direction: column;
      align-items: flex-start;
      gap: 8px;
    }
  }
</style>
