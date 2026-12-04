<script lang="ts">
  import { createEventDispatcher } from "svelte";

  export let connectionStatus:
    | "connecting"
    | "connected"
    | "disconnected"
    | "error" = "disconnected";

  const dispatch = createEventDispatcher();

  function handleReconnect() {
    dispatch("reconnect");
  }
</script>

<div class="ws-status-indicator {connectionStatus}">
  {#if connectionStatus === "connecting"}
    <i class="fas fa-circle-notch fa-spin"></i> Connecting...
  {:else if connectionStatus === "connected"}
    <i class="fas fa-circle connected-icon"></i> Connected (Real-time)
  {:else if connectionStatus === "disconnected"}
    <i class="fas fa-circle"></i> Disconnected
    <button type="button" class="reconnect-btn" on:click={handleReconnect}
      >Reconnect</button
    >
  {:else if connectionStatus === "error"}
    <i class="fas fa-exclamation-circle"></i> Connection Error
    <button type="button" class="reconnect-btn" on:click={handleReconnect}
      >Retry</button
    >
  {/if}
</div>

<style>
  .ws-status-indicator {
    position: fixed;
    top: 10px;
    right: 10px;
    z-index: 1000;
    padding: 8px 12px;
    border-radius: 6px;
    font-size: 0.875rem;
    font-weight: 500;
    display: flex;
    align-items: center;
    gap: 6px;
    transition: all 0.3s ease;
  }

  .ws-status-indicator.connecting {
    background-color: #fbbf24;
    color: #92400e;
  }
  .ws-status-indicator.connected {
    background-color: #10b981;
    color: #065f46;
  }

  .connected-icon {
    color: #10b981;
  }

  .ws-status-indicator.disconnected {
    background-color: #6b7280;
    color: #f9fafb;
  }

  .ws-status-indicator.error {
    background-color: #dc2626;
    color: #fef2f2;
  }

  .reconnect-btn {
    background: transparent;
    border: 1px solid currentColor;
    border-radius: 4px;
    padding: 4px 8px;
    color: inherit;
    cursor: pointer;
    font-size: 0.75rem;
    font-weight: 600;
    transition: all 0.2s ease;
  }

  .reconnect-btn:hover {
    background: rgba(255, 255, 255, 0.1);
  }

  .fa-circle-notch {
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    from {
      transform: rotate(0deg);
    }
    to {
      transform: rotate(360deg);
    }
  }
</style>
