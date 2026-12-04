<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import type { ExploreTab } from "../../types/explore";

  export let activeTab: ExploreTab;
  export let searchQuery: string = "";

  const dispatch = createEventDispatcher<{
    change: { tab: ExploreTab };
  }>();

  function handleTabChange(tab: ExploreTab) {
    if (activeTab === tab) return;
    dispatch("change", { tab });
  }
</script>

<div class="tabs-section">
  <nav class="tabs-nav">
    {#if !searchQuery.trim()}
      <button
        type="button"
        class="tab-btn"
        class:active={activeTab === "trending"}
        on:click={() => handleTabChange("trending")}
      >
        Trending
      </button>
    {:else}
      <button
        type="button"
        class="tab-btn"
        class:active={activeTab === "top"}
        on:click={() => handleTabChange("top")}
      >
        Top
      </button>
      <button
        type="button"
        class="tab-btn"
        class:active={activeTab === "latest"}
        on:click={() => handleTabChange("latest")}
      >
        Latest
      </button>
      <button
        type="button"
        class="tab-btn"
        class:active={activeTab === "people"}
        on:click={() => handleTabChange("people")}
      >
        People
      </button>
      <button
        type="button"
        class="tab-btn"
        class:active={activeTab === "media"}
        on:click={() => handleTabChange("media")}
      >
        Media
      </button>
      <button
        type="button"
        class="tab-btn"
        class:active={activeTab === "communities"}
        on:click={() => handleTabChange("communities")}
      >
        Communities
      </button>
    {/if}
  </nav>
</div>

<style>
  .tabs-section {
    margin-bottom: 24px;
    border-bottom: 1px solid var(--border-color);
  }

  .tabs-nav {
    display: flex;
    overflow-x: auto;
    scrollbar-width: none; /* Firefox */
    -ms-overflow-style: none; /* IE and Edge */
  }

  .tabs-nav::-webkit-scrollbar {
    display: none; /* Chrome, Safari, Opera */
  }

  .tab-btn {
    padding: 12px 16px;
    background: none;
    border: none;
    border-bottom: 2px solid transparent;
    color: var(--text-secondary);
    font-weight: 600;
    font-size: 15px;
    cursor: pointer;
    white-space: nowrap;
    transition: all 0.2s;
  }

  .tab-btn:hover {
    color: var(--text-primary);
  }

  .tab-btn.active {
    color: var(--accent-color);
    border-bottom-color: var(--accent-color);
  }
</style>
