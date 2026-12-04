<script lang="ts">
  import { createEventDispatcher } from "svelte";

  export let activeTab: "for-you" | "following" = "for-you";

  const dispatch = createEventDispatcher();

  function selectTab(tabName: "for-you" | "following") {
    if (activeTab !== tabName) {
      dispatch("tabChange", tabName);
    }
  }
</script>

<div class="home-tabs-container">
  <div class="tabs">
    <button
      type="button"
      class="tab-button"
      class:active={activeTab === "for-you"}
      on:click={() => selectTab("for-you")}
      aria-pressed={activeTab === "for-you"}
      aria-controls="for-you-feed"
    >
      For you
      {#if activeTab === "for-you"}
        <div class="active-tab-indicator"></div>
      {/if}
    </button>
    <button
      type="button"
      class="tab-button"
      class:active={activeTab === "following"}
      on:click={() => selectTab("following")}
      aria-pressed={activeTab === "following"}
      aria-controls="following-feed"
    >
      Following
      {#if activeTab === "following"}
        <div class="active-tab-indicator"></div>
      {/if}
    </button>
  </div>
</div>

<style lang="scss">
  .home-tabs-container {
    width: 100%;
    background-color: var(--bg-primary);
  }

  .tabs {
    display: flex;
  }

  .tab-button {
    flex: 1 1 0%;
    padding: 1rem;
    background: none;
    border: none;
    font-size: 0.95rem;
    font-weight: 600;
    color: var(--text-secondary);
    cursor: pointer;
    position: relative;
    transition: background-color 0.2s ease;
    text-align: center;

    &:hover {
      background-color: var(--bg-secondary-hover);
    }

    &.active {
      color: var(--text-primary);
      font-weight: 700;
    }
  }

  .active-tab-indicator {
    position: absolute;
    bottom: 0;
    left: 50%;
    transform: translateX(-50%);
    height: 4px;
    width: 60px;
    background-color: var(--text-accent);
    border-radius: 99px;
  }
</style>
