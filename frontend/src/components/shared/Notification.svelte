<script lang="ts">
  import { fly } from "svelte/transition";
  import { notificationStore } from "@/stores/notificationStore";

  function getIcon(type: string) {
    switch (type) {
      case "success":
        return "✔️";
      case "error":
        return "❌";
      case "warning":
        return "⚠️";
      case "info":
        return "ℹ️";
      default:
        return "";
    }
  }
</script>

{#if $notificationStore.length > 0}
  <div class="notification-container">
    {#each $notificationStore as notification (notification.id)}
      <div
        in:fly={{ y: 20, duration: 300 }}
        out:fly={{ y: -20, duration: 200 }}
        class="notification-item notification-{notification.type}"
        role="alert"
        aria-live="assertive"
      >
        <span class="notification-icon">{getIcon(notification.type)}</span>
        <span class="notification-message">{notification.message}</span>
        <button
          type="button"
          class="notification-close"
          on:click={() => notificationStore.remove(notification.id)}
          aria-label="Close notification"
        >
          ×
        </button>
      </div>
    {/each}
  </div>
{/if}

<style lang="scss">
  .notification-container {
    position: fixed;
    bottom: 1.5rem;
    right: 1.5rem;
    z-index: 9999;
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    align-items: flex-end;
  }

  .notification-item {
    display: flex;
    align-items: center;
    padding: 0.8rem 1.2rem;
    border-radius: var(--border-radius-medium, 8px);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
    color: white;
    min-width: 250px;
    max-width: 400px;
    font-size: 0.95rem;

    &.notification-success {
      background-color: var(--success-color, #28a745);
    }
    &.notification-error {
      background-color: var(--error-color, #dc3545);
    }
    &.notification-info {
      background-color: var(--info-color, #17a2b8);
    }
    &.notification-warning {
      background-color: var(--warning-color, #ffc107);
      color: #333;
    }
  }

  .notification-icon {
    margin-right: 0.8rem;
    font-size: 1.1em;
    flex-shrink: 0;
  }
  .notification-message {
    flex-grow: 1;
    word-break: break-word;
  }

  .notification-close {
    background: none;
    border: none;
    color: inherit;
    opacity: 0.7;
    margin-left: 1rem;
    font-size: 1.4rem;
    line-height: 1;
    cursor: pointer;
    padding: 0.2rem;
    flex-shrink: 0;

    &:hover {
      opacity: 1;
    }
  }
</style>
