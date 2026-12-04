<script lang="ts">
  import LeftSidebar from "@/components/home/left-side/LeftSidebar.svelte";
  import RightSidebar from "@/components/home/right-side/RightSidebar.svelte";
  // Props
  interface Props {
    showLeftSidebar?: boolean;
    showRightSidebar?: boolean;
    children?: any;
  }

  let {
    showLeftSidebar = true,
    showRightSidebar = true,
    children,
  }: Props = $props();

  // Responsive state management
  let innerWidth = $state(0);
  let isRightSidebarOpen = $state(false);

  // Derived responsive states
  const isMobile = $derived(innerWidth < 768);
  const isTablet = $derived(innerWidth >= 768 && innerWidth < 1024);
  const isDesktop = $derived(innerWidth >= 1024);

  // Mobile hamburger menu functions
  function toggleRightSidebar(event: MouseEvent) {
    event.preventDefault();
    event.stopPropagation();
    isRightSidebarOpen = !isRightSidebarOpen;
  }

  function closeRightSidebar(event?: MouseEvent) {
    if (event) {
      event.preventDefault();
      event.stopPropagation();
    }
    isRightSidebarOpen = false;
  }

  // Close sidebar when clicking outside on tablet
  function handleOutsideClick(event: MouseEvent) {
    if (!isRightSidebarOpen) return;

    const target = event.target as HTMLElement;
    if (
      !target.closest(".right-sidebar-wrapper") &&
      !target.closest(".hamburger-menu-btn")
    ) {
      closeRightSidebar();
    }
  }
</script>

<svelte:window bind:innerWidth on:click={handleOutsideClick} />

<div
  class="authenticated-layout-container"
  class:no-left-sidebar={!showLeftSidebar}
  class:no-right-sidebar={!showRightSidebar}
  class:no-sidebars={!showLeftSidebar && !showRightSidebar}
>
  <!-- Left sidebar (only show if enabled) -->
  {#if showLeftSidebar}
    <aside class="left-sidebar-wrapper">
      <LeftSidebar />
    </aside>
  {/if}

  <main class="main-content-area">
    <!-- Hamburger menu button for tablet (only show if right sidebar is enabled) -->
    {#if isTablet && showRightSidebar}
      <button
        class="hamburger-menu-btn"
        class:close-mode={isRightSidebarOpen}
        on:click={toggleRightSidebar}
        aria-label={isRightSidebarOpen
          ? "Close sidebar menu"
          : "Open sidebar menu"}
        type="button"
      >
        {#if isRightSidebarOpen}
          <!-- Close icon -->
          <svg
            xmlns="http://www.w3.org/2000/svg"
            viewBox="0 0 24 24"
            width="24"
            height="24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <line x1="18" y1="6" x2="6" y2="18"></line>
            <line x1="6" y1="6" x2="18" y2="18"></line>
          </svg>
        {:else}
          <!-- Hamburger icon -->
          <svg
            xmlns="http://www.w3.org/2000/svg"
            viewBox="0 0 24 24"
            width="24"
            height="24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <line x1="3" y1="6" x2="21" y2="6"></line>
            <line x1="3" y1="12" x2="21" y2="12"></line>
            <line x1="3" y1="18" x2="21" y2="18"></line>
          </svg>
        {/if}
      </button>
    {/if}

    <!-- Main content slot -->
    {@render children?.()}
  </main>

  <!-- Right sidebar (only show if enabled) -->
  {#if showRightSidebar}
    <aside class="right-sidebar-wrapper" class:open={isRightSidebarOpen}>
      <RightSidebar />
    </aside>

    <!-- Overlay for tablet hamburger menu -->
    {#if isTablet}
      <div
        class="sidebar-overlay"
        class:active={isRightSidebarOpen}
        on:click={closeRightSidebar}
      ></div>
    {/if}
  {/if}
</div>

<style lang="scss">
  @import "../../styles/breakpoints.scss";

  /* Base layout styles - Consistent across all pages */
  .authenticated-layout-container {
    display: grid;
    grid-template-columns: 275px minmax(0, 1fr) 350px;
    max-width: 1300px;
    margin: 0 auto;
    height: 100vh;
    overflow: hidden;
    gap: 10px;
    position: relative;

    @include tablet {
      grid-template-columns: 80px minmax(0, 1fr);
      max-width: 100%;
    }

    @include mobile {
      grid-template-columns: minmax(0, 1fr);
      max-width: 100%;
      gap: 0;
    } /* When right sidebar is hidden, adjust grid */
    &.no-right-sidebar {
      grid-template-columns: 275px minmax(0, 1fr);
      max-width: none; /* Remove width constraint for chat page */

      @include tablet {
        grid-template-columns: 80px minmax(0, 1fr);
      }

      @include mobile {
        grid-template-columns: minmax(0, 1fr);
      }
    }

    /* When left sidebar is hidden, adjust grid */
    &.no-left-sidebar {
      grid-template-columns: minmax(0, 1fr) 350px;
      max-width: none; /* Remove width constraint */

      @include tablet {
        grid-template-columns: minmax(0, 1fr);
      }

      @include mobile {
        grid-template-columns: minmax(0, 1fr);
      }
    }

    /* When both sidebars are hidden, use full width */
    &.no-sidebars {
      grid-template-columns: minmax(0, 1fr);
      max-width: none; /* Remove width constraint for premium page */
      gap: 0;

      @include tablet {
        grid-template-columns: minmax(0, 1fr);
      }

      @include mobile {
        grid-template-columns: minmax(0, 1fr);
      }
    }
  }

  .left-sidebar-wrapper,
  .main-content-area,
  .right-sidebar-wrapper {
    height: 100vh;
    overflow-y: auto;
    scrollbar-width: none;
    -ms-overflow-style: none;

    &::-webkit-scrollbar {
      display: none;
    }
  }

  .left-sidebar-wrapper {
    @include mobile {
      display: none;
    }
  }
  .main-content-area {
    border-left: 1px solid var(--border-color, #eee);
    border-right: 1px solid var(--border-color, #eee);
    position: relative;

    @include mobile {
      border-left: none;
      border-right: none;
    }

    /* When no left sidebar, remove left border */
    .no-left-sidebar & {
      border-left: none;
    }

    /* When no right sidebar, remove right border */
    .no-right-sidebar & {
      border-right: none;
    }

    /* When no sidebars at all, remove all borders */
    .no-sidebars & {
      border-left: none;
      border-right: none;
    }
  }

  .right-sidebar-wrapper {
    @include tablet {
      position: fixed;
      top: 0;
      right: 0;
      width: 350px;
      height: 100vh;
      background: var(--color-background-primary, #ffffff);
      z-index: 1000;
      transform: translateX(100%);
      transition: transform 0.3s ease-in-out;
      box-shadow: -2px 0 10px rgba(0, 0, 0, 0.1);
      border-left: 1px solid var(--border-color, #eee);

      &.open {
        transform: translateX(0);
      }
    }

    @include mobile {
      display: none;
    }
  }

  /* Hamburger menu styles */
  .hamburger-menu-btn {
    position: fixed;
    top: 16px;
    right: 16px;
    z-index: 1001;
    background: var(--color-background-primary, #ffffff);
    border: 1px solid var(--border-color, #eee);
    border-radius: 50%;
    width: 48px;
    height: 48px;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--color-text-primary, #14171a);
    transition: all 0.2s ease;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);

    &:hover {
      background: var(--color-background-secondary, #f5f5f5);
      transform: scale(1.05);
    }

    &.close-mode {
      background: var(--color-danger, #f91880);
      color: white;
      border-color: var(--color-danger, #f91880);

      &:hover {
        background: var(--color-danger-dark, #e1026d);
      }
    }

    svg {
      width: 20px;
      height: 20px;
    }

    @include desktop {
      display: none;
    }

    @include mobile {
      display: none;
    }
  }

  /* Overlay for tablet hamburger menu */
  .sidebar-overlay {
    position: fixed;
    top: 0;
    left: 0;
    width: 100vw;
    height: 100vh;
    background: rgba(0, 0, 0, 0.5);
    z-index: 999;
    opacity: 0;
    pointer-events: none;
    transition: opacity 0.3s ease-in-out;

    &.active {
      opacity: 1;
      pointer-events: all;
    }

    @include desktop {
      display: none;
    }

    @include mobile {
      display: none;
    }
  }
</style>
