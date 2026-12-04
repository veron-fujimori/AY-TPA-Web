<script lang="ts">
  import { onMount, onDestroy, createEventDispatcher } from "svelte";
  import { fade } from "svelte/transition";

  export let isOpen = false;
  export let title = "";
  export let maxWidth = "500px";
  export let onclose: (() => void) | undefined = undefined;

  const dispatch = createEventDispatcher();

  let modalElement: HTMLElement;

  function close() {
    dispatch("close");
    onclose?.();
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === "Escape" && isOpen) {
      close();
    }
  }

  function handleClickOutside(event: MouseEvent) {
    if (
      modalElement &&
      !modalElement.contains(event.target as Node) &&
      isOpen
    ) {
      close();
    }
  }
  onMount(() => {
    document.addEventListener("keydown", handleKeydown);

    if (isOpen) {
      document.body.style.overflow = "hidden";
    }
  });

  onDestroy(() => {
    document.removeEventListener("keydown", handleKeydown);
    document.body.style.overflow = "";
  });

  $: if (isOpen) {
    document.body.style.overflow = "hidden";
  } else {
    document.body.style.overflow = "";
  }
</script>

{#if isOpen}
  <div
    class="modal-backdrop"
    on:mousedown={handleClickOutside}
    transition:fade={{ duration: 150 }}
  >
    <div
      class="modal-container"
      bind:this={modalElement}
      style="max-width: {maxWidth};"
      on:mousedown|stopPropagation
    >
      <div class="modal-header">
        {#if title}
          <h2 class="modal-title">{title}</h2>
        {/if}
        <button
          type="button"
          class="close-button"
          on:click={close}
          aria-label="Close modal"
        >
          <svg viewBox="0 0 24 24" width="24" height="24">
            <path
              fill="currentColor"
              d="M18.3 5.71a.996.996 0 0 0-1.41 0L12 10.59 7.11 5.7A.996.996 0 1 0 5.7 7.11L10.59 12 5.7 16.89a.996.996 0 1 0 1.41 1.41L12 13.41l4.89 4.89a.996.996 0 1 0 1.41-1.41L13.41 12l4.89-4.89c.38-.38.38-1.02 0-1.4z"
            />
          </svg>
        </button>
      </div>

      <div class="modal-content">
        <slot></slot>
      </div>
    </div>
  </div>
{/if}

<style lang="scss">
  .modal-backdrop {
    position: fixed;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background-color: rgba(0, 0, 0, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
    padding: 20px;
    box-sizing: border-box;
  }
  .modal-container {
    width: 100%;
    background-color: var(--x-bg-secondary, white);
    border-radius: 16px;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
    display: flex;
    flex-direction: column;
    max-height: calc(100vh - 40px);
    overflow: hidden;
    border: 1px solid var(--x-border-color, #eee);
  }
  .modal-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px 20px;
    border-bottom: 1px solid var(--x-border-color, #eee);
    background-color: var(--x-bg-secondary, white);
  }
  .modal-title {
    font-size: 20px;
    font-weight: 700;
    margin: 0;
    color: var(--x-text-primary, #14171a);
  }
  .close-button {
    background: none;
    border: none;
    color: var(--x-text-secondary, #657786);
    cursor: pointer;
    border-radius: 50%;
    width: 36px;
    height: 36px;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: background-color 0.2s;

    &:hover {
      background-color: var(--x-hover-bg, rgba(0, 0, 0, 0.05));
      color: var(--x-text-primary, #14171a);
    }

    svg {
      width: 20px;
      height: 20px;
    }
  }
  .modal-content {
    padding: 20px;
    overflow-y: auto;
    background-color: var(--x-bg-secondary, white);
  }

  @media (max-width: 600px) {
    .modal-container {
      max-height: calc(100vh - 20px);
      border-radius: 12px;
    }

    .modal-header {
      padding: 12px 16px;
    }

    .modal-content {
      padding: 16px;
    }
  }
</style>
