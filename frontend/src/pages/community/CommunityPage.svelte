<script lang="ts">
  import AuthenticatedLayout from "@/components/shared/AuthenticatedLayout.svelte";
  import CommunityList from "@/components/community/CommunityList.svelte";
  import CommunityCreateModal from "@/components/community/CommunityCreateModal.svelte";
  let activeTab: "joined" | "pending" | "available" = $state("available");
  let showCreateModal = $state(false);
  let communityListRef: any;
  const tabs: Array<{
    id: "joined" | "pending" | "available";
    label: string;
    count: number;
  }> = [
    { id: "joined", label: "Bergabung", count: 0 },
    { id: "pending", label: "Permintaan Tertunda", count: 0 },
    { id: "available", label: "Jelajahi", count: 0 },
  ];

  function openCreateModal() {
    showCreateModal = true;
  }

  function closeCreateModal() {
    showCreateModal = false;
  }

  function handleCommunityCreated(event: CustomEvent) {
    showCreateModal = false;
    // Refresh the community list if needed
    if (communityListRef) {
      communityListRef.refresh();
    }
  }
  function switchTab(tabId: "joined" | "pending" | "available") {
    activeTab = tabId;
  }
</script>

<svelte:head>
  <title>Komunitas - AY</title>
</svelte:head>

<AuthenticatedLayout>
  {#snippet children()}
    <div class="community-page">
      <!-- Header -->
      <div class="page-header">
        <div class="header-content">
          <div class="header-info">
            <h1 class="page-title">Komunitas</h1>
            <p class="page-description">
              Temukan dan bergabung dengan komunitas yang menarik minat Anda
            </p>
          </div>
          <button
            type="button"
            class="create-community-button"
            onclick={openCreateModal}
            aria-label="Buat komunitas baru"
          >
            <svg
              width="20"
              height="20"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
            >
              <line x1="12" y1="5" x2="12" y2="19"></line>
              <line x1="5" y1="12" x2="19" y2="12"></line>
            </svg>
            Buat Komunitas
          </button>
        </div>
      </div>

      <!-- Tabs -->
      <div class="tabs-container">
        <div class="tabs">
          {#each tabs as tab}
            <button
              type="button"
              class="tab"
              class:active={activeTab === tab.id}
              onclick={() => switchTab(tab.id)}
            >
              <span class="tab-label">{tab.label}</span>
              {#if tab.count > 0}
                <span class="tab-count">{tab.count}</span>
              {/if}
            </button>
          {/each}
        </div>
      </div>
      <!-- Content -->
      <div class="page-content">
        <CommunityList bind:this={communityListRef} {activeTab} />
      </div>
    </div>
  {/snippet}
</AuthenticatedLayout>

<!-- Create Community Modal -->
<CommunityCreateModal
  isOpen={showCreateModal}
  on:close={closeCreateModal}
  on:created={handleCommunityCreated}
/>

<style lang="scss">
  @import "../../styles/breakpoints.scss";

  .community-page {
    min-height: 100vh;
  }

  /* Header */
  .page-header {
    position: sticky;
    top: 0;
    z-index: 10;
    background: var(--background-primary);
    backdrop-filter: blur(12px);
    border-bottom: 1px solid var(--border-color);
    padding: 16px 20px;
  }

  .header-content {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
  }

  .header-info {
    flex: 1;
  }
  .page-title {
    font-size: 20px;
    font-weight: 700;
    color: var(--text-primary);
    margin: 0 0 4px 0;
    line-height: 1.2;
  }

  .page-description {
    font-size: 14px;
    color: var(--text-secondary);
    margin: 0;
  }

  .create-community-button {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 16px;
    background: var(--accent-color);
    color: #ffffff;
    border: none;
    border-radius: 9999px;
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s ease;
    white-space: nowrap;
  }

  .create-community-button:hover {
    background: var(--accent-color-hover);
  }
  /* Tabs */
  .tabs-container {
    border-bottom: 1px solid var(--border-color);
    background: var(--background-primary);
    position: sticky;
    top: 80px;
    z-index: 5;
  }

  .tabs {
    display: flex;
    padding: 0 20px;
  }
  .tab {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 16px 12px;
    background: none;
    border: none;
    cursor: pointer;
    font-size: 15px;
    font-weight: 500;
    color: var(--text-secondary);
    border-bottom: 2px solid transparent;
    transition: all 0.2s ease;
    position: relative;
  }

  .tab:hover {
    background: var(--background-hover);
    color: var(--text-primary);
  }

  .tab.active {
    color: var(--text-primary);
    border-bottom-color: var(--accent-color);
  }

  .tab-label {
    font-weight: inherit;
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
  }
  .tab.active .tab-count {
    background: var(--accent-color);
    color: #ffffff;
  }

  /* Content */
  .page-content {
    padding: 0;
  }

  @include mobile {
    .page-header {
      padding: 12px 16px;
    }

    .header-content {
      flex-direction: column;
      align-items: stretch;
      gap: 12px;
    }

    .create-community-button {
      justify-content: center;
      padding: 12px 24px;
      width: 320px;
      height: 100vh;
      z-index: 999;
      background: var(--background-primary, #fff);
      border-left: 1px solid var(--border-color, #eee);
      box-shadow: -4px 0 12px rgba(0, 0, 0, 0.1);
      transform: translateX(100%);
      transition: transform 0.3s ease;
      pointer-events: none;

      &.open {
        transform: translateX(0);
        pointer-events: auto;
      }
    }

    .main-content-area {
      border-right: none;
    }
  }
  /* Mobile: Hide both sidebars, hide hamburger menu */
  @media (max-width: 767px) {
    .authenticated-layout-container {
      grid-template-columns: minmax(0, 1fr);
      max-width: 100%;
      gap: 0;
    }

    .left-sidebar-wrapper,
    .right-sidebar-wrapper {
      display: none;
    }

    .hamburger-menu-btn {
      display: none;
    }

    .main-content-area {
      border-left: none;
    }

    .tab {
      flex: 1;
      justify-content: center;
      padding: 12px 8px;
      font-size: 14px;
    }
  }
</style>
