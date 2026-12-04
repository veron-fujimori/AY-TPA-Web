<script lang="ts">
  import AuthenticatedLayout from "@/components/shared/AuthenticatedLayout.svelte";
  import MainContentArea from "@/components/home/main-side/MainContentArea.svelte";
  import CreateThreadModal from "@/components/home/left-side/CreateThreadModal.svelte";
  import CreateReplyModal from "@/components/home/main-side/CreateReplyModal.svelte";
  import SendThreadModal from "@/components/home/main-side/SendThreadModal.svelte";
  import {
    isCreateThreadModalOpen,
    isReplyModalOpen,
    replyModalTargetThread,
    isSendThreadModalOpen,
    sendThreadModalTarget,
  } from "@/stores/uiStore";
  import { authStore } from "@/stores/authStore";

  let innerWidth = 0;
  function handleCreateModalClose() {
    isCreateThreadModalOpen.set(false);
  }

  let mainContentRef: any;

  function handleThreadCreatedFromModal(event: CustomEvent) {
    isCreateThreadModalOpen.set(false);

    if (mainContentRef?.threadListRef) {
      mainContentRef.threadListRef.prependNewThread(event.detail);
    }
  }

  function handleReplyModalClose() {
    isReplyModalOpen.set(false);
    replyModalTargetThread.set(null);
  }
  function handleReplyCreatedFromModal(
    event: CustomEvent<{ parentThreadId: string; replyCount?: number }>
  ) {
    const { parentThreadId, replyCount } = event.detail;
    window.dispatchEvent(
      new CustomEvent("replyPosted", { detail: { parentThreadId, replyCount } })
    );
  }

  function handleSendModalClose() {
    isSendThreadModalOpen.set(false);
    sendThreadModalTarget.set(null);
  }

  function handleThreadSentFromModal(
    event: CustomEvent<{ threadId: string; recipientId: string }>
  ) {
    console.log(
      `HomePage: Thread ${event.detail.threadId} sent via MODAL to ${event.detail.recipientId}`
    );
  }
  $: userAvatar = $authStore.user?.profilePicture || "/default-avatar.png";
</script>

<svelte:window bind:innerWidth />

<CreateThreadModal
  isOpen={$isCreateThreadModalOpen}
  userAvatarUrl={userAvatar}
  on:close={handleCreateModalClose}
  on:threadCreated={handleThreadCreatedFromModal}
/>

<CreateReplyModal
  isOpen={$isReplyModalOpen}
  targetThreadForReply={$replyModalTargetThread}
  on:close={handleReplyModalClose}
  on:replyCreated={handleReplyCreatedFromModal}
/>

<SendThreadModal
  isOpen={$isSendThreadModalOpen}
  on:close={handleSendModalClose}
  on:sent={handleThreadSentFromModal}
/>

<!-- Use shared layout -->
<AuthenticatedLayout>
  {#snippet children()}
    <MainContentArea bind:this={mainContentRef} />
  {/snippet}
</AuthenticatedLayout>

<style lang="scss">
  @import "../../styles/breakpoints.scss";

  .authenticated-layout-container {
    display: grid;
    grid-template-columns: 275px minmax(0, 1fr) 350px;
    max-width: 1300px;
    margin: 0 auto;
    height: 100vh;
    overflow: hidden;
    gap: 10px;
    position: relative;
  }

  .left-sidebar-wrapper,
  .main-content-area,
  .right-sidebar-wrapper {
    height: 100vh;
    overflow-y: auto;
    scrollbar-width: none;
    -ms-overflow-style: none;
  }

  .left-sidebar-wrapper::-webkit-scrollbar,
  .main-content-area::-webkit-scrollbar,
  .right-sidebar-wrapper::-webkit-scrollbar {
    display: none;
  }
  .main-content-area {
    border-left: 1px solid var(--border-color, #eee);
    border-right: 1px solid var(--border-color, #eee);
    position: relative;
  }
  .hamburger-menu-btn {
    position: fixed;
    top: 20px;
    right: 20px;
    z-index: 1010;
    background: var(--background-primary, #fff);
    border: 1px solid var(--border-color, #eee);
    border-radius: 8px;
    padding: 8px;
    cursor: pointer;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
    transition: all 0.2s ease;
    color: var(--text-primary, #000);
    pointer-events: auto;

    &:hover {
      background: var(--background-secondary, #f7f9fa);
      box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
    }

    &:active {
      transform: scale(0.95);
    }

    &.close-mode {
      background: var(--danger-color, #dc3545);
      color: white;
      border-color: var(--danger-color, #dc3545);

      &:hover {
        background: var(--danger-color-dark, #c82333);
        border-color: var(--danger-color-dark, #c82333);
      }
    }

    svg {
      display: block;
      pointer-events: none;
      transition: transform 0.2s ease;
    }
  }
  .sidebar-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(0, 0, 0, 0.5);
    z-index: 998;
    cursor: pointer;

    &.visible {
      opacity: 1;
      visibility: visible;
      pointer-events: auto;
    }
  }
  .right-sidebar-content {
    position: relative;
    height: 100%;
    overflow-y: auto;
    z-index: 1001;
    background: var(--background-primary, #fff);
  } /* Tablet: Collapse left sidebar, hamburger menu for right sidebar */
  @include tablet {
    .authenticated-layout-container {
      grid-template-columns: 70px minmax(0, 1fr);
      max-width: 100%;
      gap: 5px;
    }
    .right-sidebar-wrapper {
      position: fixed;
      top: 0;
      right: 0;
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
  /* Mobile only: Hide both sidebars, hide hamburger menu */
  @include mobile {
    .authenticated-layout-container {
      grid-template-columns: minmax(0, 1fr);
      padding: 0;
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
      border-right: none;
    }
  }
  /* Desktop only: Show all three columns, hide hamburger menu */
  @include desktop {
    .authenticated-layout-container {
      grid-template-columns: 275px minmax(0, 1fr) 350px;
      gap: 10px;
    }

    .hamburger-menu-btn {
      display: none;
    }

    .right-sidebar-wrapper {
      position: relative;
      transform: none;
      width: auto;
      height: auto;
      box-shadow: none;
      border: none;
    }
  }
</style>
