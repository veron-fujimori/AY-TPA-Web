<script lang="ts">
  import { createEventDispatcher, onDestroy } from "svelte";

  export let message: string;
  export let type: "success" | "error" | "warning" | "info" = "info";
  export let duration: number = 4000;
  export let show: boolean = false;
  const dispatch = createEventDispatcher();
  let timeoutId: number;

  $: if (show && duration > 0) {
    if (timeoutId) clearTimeout(timeoutId);
    timeoutId = window.setTimeout(() => {
      dispatch("close");
    }, duration);
  }
  onDestroy(() => {
    if (timeoutId) clearTimeout(timeoutId);
  });

  function handleClose() {
    show = false;
    dispatch("close");
    if (timeoutId) clearTimeout(timeoutId);
  }
</script>

{#if show}
  <div class="toast toast-{type}" role="alert" aria-live="polite">
    <div class="toast-content">
      <div class="toast-icon">
        {#if type === "success"}
          <svg
            width="16"
            height="16"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
          >
            <path d="M9 12l2 2 4-4" />
            <circle cx="12" cy="12" r="10" />
          </svg>
        {:else if type === "error"}
          <svg
            width="16"
            height="16"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
          >
            <circle cx="12" cy="12" r="10" />
            <line x1="15" y1="9" x2="9" y2="15" />
            <line x1="9" y1="9" x2="15" y2="15" />
          </svg>
        {:else if type === "warning"}
          <svg
            width="16"
            height="16"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
          >
            <path
              d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"
            />
            <line x1="12" y1="9" x2="12" y2="13" />
            <line x1="12" y1="17" x2="12.01" y2="17" />
          </svg>
        {:else}
          <svg
            width="16"
            height="16"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
          >
            <circle cx="12" cy="12" r="10" />
            <line x1="12" y1="16" x2="12" y2="12" />
            <line x1="12" y1="8" x2="12.01" y2="8" />
          </svg>
        {/if}
      </div>
      <div class="toast-message">
        {message}
      </div>
      <button
        type="button"
        class="toast-close"
        on:click={handleClose}
        aria-label="Close notification"
      >
        <svg
          width="14"
          height="14"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
        >
          <line x1="18" y1="6" x2="6" y2="18" />
          <line x1="6" y1="6" x2="18" y2="18" />
        </svg>
      </button>
    </div>
  </div>
{/if}

<style>
  .toast {
    position: fixed;
    top: 80px;
    right: 20px;
    z-index: 1000;
    min-width: 300px;
    max-width: 500px;
    border-radius: 12px;
    box-shadow: 0 8px 32px rgba(0, 0, 0, 0.12);
    animation: slideIn 0.3s ease-out;
    border: 1px solid;
  }

  .toast-success {
    background: var(--success-bg, #f0f9f3);
    border-color: var(--success-color, #10b981);
    color: var(--success-text, #065f46);
  }

  .toast-error {
    background: var(--error-bg, #fef2f2);
    border-color: var(--error-color, #ef4444);
    color: var(--error-text, #991b1b);
  }

  .toast-warning {
    background: var(--warning-bg, #fffbeb);
    border-color: var(--warning-color, #f59e0b);
    color: var(--warning-text, #92400e);
  }

  .toast-info {
    background: var(--info-bg, #eff6ff);
    border-color: var(--info-color, #3b82f6);
    color: var(--info-text, #1e40af);
  }

  .toast-content {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    padding: 16px;
  }

  .toast-icon {
    flex-shrink: 0;
    margin-top: 2px;
  }

  .toast-message {
    flex: 1;
    font-size: 14px;
    line-height: 1.5;
    font-weight: 500;
  }

  .toast-close {
    background: none;
    border: none;
    color: currentColor;
    cursor: pointer;
    padding: 4px;
    border-radius: 6px;
    opacity: 0.7;
    transition: opacity 0.2s ease;
    flex-shrink: 0;
  }

  .toast-close:hover {
    opacity: 1;
  }

  @keyframes slideIn {
    from {
      transform: translateX(100%);
      opacity: 0;
    }
    to {
      transform: translateX(0);
      opacity: 1;
    }
  }

  @media (max-width: 768px) {
    .toast {
      top: 60px;
      right: 16px;
      left: 16px;
      min-width: auto;
      max-width: none;
    }
  }
</style>
