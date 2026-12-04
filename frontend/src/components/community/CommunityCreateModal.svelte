<script lang="ts">
  import { onMount, onDestroy, createEventDispatcher } from "svelte";
  import { fade } from "svelte/transition";
  import CreateCommunityForm from "./CreateCommunityForm.svelte";

  export let isOpen = false;

  const dispatch = createEventDispatcher();

  let modalElement: HTMLElement;

  function close() {
    dispatch("close");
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

  function handleCommunityCreated(event: CustomEvent) {
    dispatch("created", event.detail);
    close();
  }

  function handleCancel() {
    close();
  }

  onMount(() => {
    document.addEventListener("keydown", handleKeydown);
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
      on:mousedown|stopPropagation
    >
      <div class="modal-header">
        <h2 class="modal-title">Create New Community</h2>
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
        <CreateCommunityForm
          on:created={handleCommunityCreated}
          on:cancel={handleCancel}
        />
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
    max-width: 600px;
    background-color: var(--background-primary);
    border-radius: 16px;
    box-shadow:
      0 20px 25px -5px rgba(0, 0, 0, 0.1),
      0 10px 10px -5px rgba(0, 0, 0, 0.04);
    display: flex;
    flex-direction: column;
    max-height: calc(100vh - 40px);
    overflow: hidden;
    border: 1px solid var(--border-color);
  }

  .modal-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 20px 24px;
    border-bottom: 1px solid var(--border-color);
    background-color: var(--background-primary);
  }

  .modal-title {
    font-size: 20px;
    font-weight: 700;
    margin: 0;
    color: var(--text-primary);
  }

  .close-button {
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    border-radius: 50%;
    width: 36px;
    height: 36px;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.2s ease;

    &:hover {
      background-color: var(--background-hover);
      color: var(--text-primary);
    }

    svg {
      width: 20px;
      height: 20px;
    }
  }

  .modal-content {
    padding: 0;
    overflow-y: auto;
    background-color: var(--background-primary);
  }
  @media (max-width: 768px) {
    .modal-backdrop {
      padding: 10px;
    }

    .modal-container {
      max-height: calc(100vh - 20px);
      border-radius: 12px;
      margin: 0;
      width: calc(100vw - 20px);
    }

    .modal-header {
      padding: 16px 20px;
    }

    .modal-title {
      font-size: 18px;
    }

    .close-button {
      width: 32px;
      height: 32px;
    }

    .close-button svg {
      width: 18px;
      height: 18px;
    }
  }

  @media (max-width: 480px) {
    .modal-backdrop {
      padding: 5px;
    }

    .modal-container {
      max-height: calc(100vh - 10px);
      border-radius: 8px;
      width: calc(100vw - 10px);
    }

    .modal-header {
      padding: 12px 16px;
    }

    .modal-title {
      font-size: 16px;
    }

    .close-button {
      width: 30px;
      height: 30px;
    }

    .close-button svg {
      width: 16px;
      height: 16px;
    }
  }
</style>
