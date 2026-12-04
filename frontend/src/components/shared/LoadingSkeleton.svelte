<script lang="ts">
  export let variant: "thread" | "reply" | "simple" = "thread";
  export let showMedia: boolean = true;
</script>

<div class="loading-skeleton {variant}">
  <div class="skeleton-header">
    <div class="avatar-placeholder"></div>
    <div class="user-info">
      <div class="name-placeholder"></div>
      <div class="username-placeholder"></div>
    </div>
    <div class="time-placeholder"></div>
  </div>

  <div class="content-placeholder">
    <div class="text-line"></div>
    <div class="text-line"></div>
    <div class="text-line short"></div>
  </div>

  {#if showMedia && variant === "thread"}
    <div class="media-placeholder"></div>
  {/if}

  <div class="actions-placeholder">
    <div class="action-dot"></div>
    <div class="action-dot"></div>
    <div class="action-dot"></div>
    <div class="action-dot"></div>
  </div>
</div>

<style lang="scss">
  .loading-skeleton {
    padding: 1rem;
    position: relative;
    overflow: hidden;
    border-radius: 4px;
  }

  .skeleton-header {
    display: flex;
    align-items: center;
    margin-bottom: 0.75rem;
  }

  .avatar-placeholder {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    background-color: var(--skeleton-bg, #e6e6e6);
    flex-shrink: 0;
  }

  .user-info {
    margin-left: 0.75rem;
    flex-grow: 1;
  }

  .name-placeholder {
    height: 18px;
    width: 120px;
    margin-bottom: 4px;
    background-color: var(--skeleton-bg, #e6e6e6);
    border-radius: 4px;
  }

  .username-placeholder {
    height: 14px;
    width: 80px;
    background-color: var(--skeleton-bg, #e6e6e6);
    border-radius: 4px;
  }

  .time-placeholder {
    height: 14px;
    width: 50px;
    background-color: var(--skeleton-bg, #e6e6e6);
    border-radius: 4px;
    margin-left: auto;
  }

  .content-placeholder {
    margin: 0.75rem 0;
  }

  .text-line {
    height: 16px;
    margin-bottom: 8px;
    background-color: var(--skeleton-bg, #e6e6e6);
    border-radius: 4px;
    width: 100%;

    &.short {
      width: 70%;
    }

    &:last-child {
      margin-bottom: 0;
    }
  }

  .media-placeholder {
    height: 200px;
    margin: 0.75rem 0;
    background-color: var(--skeleton-bg, #e6e6e6);
    border-radius: 12px;
  }

  .actions-placeholder {
    display: flex;
    margin-top: 0.75rem;
  }

  .action-dot {
    width: 32px;
    height: 18px;
    border-radius: 4px;
    background-color: var(--skeleton-bg, #e6e6e6);
    margin-right: 2rem;

    &:last-child {
      margin-right: 0;
    }
  }

  /* Shimmer animation */
  .loading-skeleton::after {
    content: "";
    position: absolute;
    top: 0;
    right: 0;
    bottom: 0;
    left: 0;
    transform: translateX(-100%);
    background-image: linear-gradient(
      90deg,
      rgba(255, 255, 255, 0) 0,
      rgba(255, 255, 255, 0.2) 20%,
      rgba(255, 255, 255, 0.5) 60%,
      rgba(255, 255, 255, 0)
    );
    animation: shimmer 2s infinite;
  }

  @keyframes shimmer {
    100% {
      transform: translateX(100%);
    }
  }

  /* Variant styles */
  .reply {
    padding: 0.75rem;

    .avatar-placeholder {
      width: 40px;
      height: 40px;
    }

    .media-placeholder {
      height: 150px;
    }
  }

  .simple {
    padding: 0.5rem;

    .avatar-placeholder {
      width: 36px;
      height: 36px;
    }

    .content-placeholder {
      margin: 0.5rem 0;
    }

    .text-line {
      height: 14px;
      margin-bottom: 6px;
    }
  }

  /* Dark mode support */
  :global(.dark-theme) .loading-skeleton {
    --skeleton-bg: #2a2a2a;

    &::after {
      background-image: linear-gradient(
        90deg,
        rgba(255, 255, 255, 0) 0,
        rgba(255, 255, 255, 0.05) 20%,
        rgba(255, 255, 255, 0.1) 60%,
        rgba(255, 255, 255, 0)
      );
    }
  }
</style>
