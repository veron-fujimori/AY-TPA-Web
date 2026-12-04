<script lang="ts">
  import { createEventDispatcher, onMount, onDestroy } from "svelte";
  import {
    isSendThreadModalOpen,
    sendThreadModalTarget,
  } from "@/stores/uiStore";
  import type { ThreadData } from "@/lib/types/thread";
  import { fade } from "svelte/transition";
  import { searchUsers } from "@/services/profileApi";

  interface UserData {
    id: string;
    name: string;
    username: string;
    profilePicture?: string;
  }

  interface ApiResponse {
    status: string;
    error?: string;
    data?: {
      data?: {
        users?: UserData[];
      };
      users?: UserData[];
    };
  }

  export let isOpen: boolean = false;
  export let targetThread: ThreadData | null = null;
  let recipients: {
    id: string;
    name: string;
    username: string;
    avatar: string;
  }[] = [];
  let allRecipients: {
    id: string;
    name: string;
    username: string;
    avatar: string;
  }[] = [];
  let selectedRecipientId: string | null = null;
  let isLoadingUsers = false;
  let isLoadingSend = false;
  let errorMessage = "";
  let searchTerm = "";
  let searchTimeout: number | null = null;

  const dispatch = createEventDispatcher<{
    close: void;
    sent: { threadId: string; recipientId: string };
  }>();

  $: modalOpen = isOpen !== undefined ? isOpen : $isSendThreadModalOpen;
  $: currentTargetThread =
    targetThread !== null ? targetThread : $sendThreadModalTarget;

  function updateSearchResults() {
    if (searchTimeout) clearTimeout(searchTimeout);
    searchTimeout = window.setTimeout(() => {
      if (searchTerm.trim()) {
        searchRecipients(searchTerm);
      } else {
        setRecipientsFromAll();
      }
    }, 300);
  }

  $: if (searchTerm !== undefined) {
    updateSearchResults();
  }

  function setRecipientsFromAll() {
    recipients = [...allRecipients];
  }
  $: canSend = !!selectedRecipientId && !isLoadingSend;
  function closeModal() {
    isSendThreadModalOpen.set(false);
    sendThreadModalTarget.set(null);
    resetLocalState();
    dispatch("close");
  }

  function handleBackdropKeydown(event: KeyboardEvent) {
    if (event.key === "Escape") {
      closeModal();
    }
  }
  function resetLocalState() {
    selectedRecipientId = null;
    isLoadingSend = false;
    errorMessage = "";
    searchTerm = "";
    if (searchTimeout) clearTimeout(searchTimeout);
  }
  async function searchRecipients(query: string) {
    if (isLoadingUsers) return;
    isLoadingUsers = true;
    errorMessage = "";
    try {
      const response = (await searchUsers(query, 1, 50)) as ApiResponse;

      if (response.status === "error") {
        throw new Error(response.error || "Failed to search users");
      }

      const users = response.data?.data?.users || response.data?.users || [];
      const newRecipients = users.map((user: UserData) => ({
        id: user.id,
        name: user.name || user.username,
        username: user.username,
        avatar:
          user.profilePicture ||
          `https://robohash.org/${user.username}?set=set1&size=40x40`,
      }));
      recipients = [...newRecipients];
    } catch (error: unknown) {
      const errorMsg = error instanceof Error ? error.message : "Unknown error";
      errorMessage = `Failed to search recipients: ${errorMsg}`;
      recipients = [];
    } finally {
      isLoadingUsers = false;
    }
  }
  async function fetchRecipients() {
    if (isLoadingUsers) return;
    isLoadingUsers = true;
    errorMessage = "";
    try {
      const response = (await searchUsers("", 1, 50)) as ApiResponse;

      if (response.status === "error") {
        throw new Error(response.error || "Failed to fetch users");
      }

      const users = response.data?.data?.users || response.data?.users || [];
      const newAllRecipients = users.map((user: UserData) => ({
        id: user.id,
        name: user.name || user.username,
        username: user.username,
        avatar:
          user.profilePicture ||
          `https://robohash.org/${user.username}?set=set1&size=40x40`,
      }));
      allRecipients = [...newAllRecipients];
      recipients = [...allRecipients];
    } catch (error: unknown) {
      const errorMsg = error instanceof Error ? error.message : "Unknown error";
      errorMessage = `Failed to load recipients: ${errorMsg}`;
      recipients = [];
    } finally {
      isLoadingUsers = false;
    }
  }
  async function sendThread() {
    if (!canSend || !currentTargetThread || !selectedRecipientId) return;
    errorMessage = "";
    isLoadingSend = true;
    try {
      await new Promise((res) => setTimeout(res, 1000));
      dispatch("sent", {
        threadId: currentTargetThread.id,
        recipientId: selectedRecipientId,
      });
      closeModal();
    } catch (error: unknown) {
      const errorMsg = error instanceof Error ? error.message : "Unknown error";
      errorMessage = `Failed to send thread: ${errorMsg}`;
    } finally {
      isLoadingSend = false;
    }
  }
  onMount(() => {
    fetchRecipients();
  });

  onDestroy(() => {
    if (searchTimeout) clearTimeout(searchTimeout);
  });
  $: if (modalOpen) {
    resetLocalState();
  }
</script>

{#if modalOpen && currentTargetThread}
  <div
    class="modal-backdrop send-modal-backdrop"
    on:click|self={closeModal}
    on:keydown={handleBackdropKeydown}
    transition:fade={{ duration: 150 }}
    role="dialog"
    aria-modal="true"
    aria-labelledby="send-modal-title"
    tabindex="-1"
  >
    <div class="modal-content send-modal-content">
      <div class="modal-header">
        <button
          type="button"
          class="close-button"
          on:click={closeModal}
          aria-label="Close send modal">×</button
        >
        <h2 id="send-modal-title" class="modal-title-text">
          Send Thread via DM
        </h2>
        <button
          type="button"
          class="send-button primary-btn"
          on:click={sendThread}
          disabled={!canSend}
        >
          {#if isLoadingSend}
            Sending...
          {:else}
            Send
          {/if}
        </button>
      </div>

      <div class="modal-body send-modal-body">
        <div class="search-recipient">
          <input
            type="search"
            placeholder="Search people..."
            bind:value={searchTerm}
            aria-label="Search recipients"
          />
        </div>
        <div class="recipient-list-container">
          {#if isLoadingUsers}
            <p class="loading-text">Loading recipients...</p>
          {:else if recipients.length > 0}
            <ul class="recipient-list">
              {#each recipients as user (user.id)}
                <li>
                  <button
                    type="button"
                    class="recipient-item"
                    on:click={() => (selectedRecipientId = user.id)}
                    class:selected={selectedRecipientId === user.id}
                    aria-pressed={selectedRecipientId === user.id}
                  >
                    <img
                      src={user.avatar || "/default-avatar.png"}
                      alt=""
                      class="recipient-avatar"
                      referrerpolicy="no-referrer"
                    />
                    <div class="recipient-names">
                      <span class="recipient-name">{user.name}</span>
                      <span class="recipient-username">@{user.username}</span>
                    </div>
                    {#if selectedRecipientId === user.id}
                      <span class="selected-indicator" aria-label="Selected"
                        >✔</span
                      >
                    {/if}
                  </button>
                </li>
              {/each}
            </ul>
          {:else if searchTerm}
            <p class="no-results-text">
              No people found matching "{searchTerm}".
            </p>
          {:else if recipients.length === 0 && !errorMessage}
            <p class="no-results-text">You have no one to send to yet.</p>
          {/if}
        </div>

        {#if errorMessage}
          <div class="error-message-box send-error">{errorMessage}</div>
        {/if}
      </div>
    </div>
  </div>
{/if}

<style lang="scss">
  .modal-backdrop {
    position: fixed;
    inset: 0;
    background-color: rgba(91, 112, 131, 0.4);
    display: flex;
    justify-content: center;
    align-items: center;
    z-index: 1050;
  }
  .modal-content {
    background-color: var(--bg-primary);
    color: var(--text-primary);
    border-radius: var(--border-radius-large);
    width: 90%;
    max-width: 500px;
    box-shadow: var(--shadow-elevation-high);
    display: flex;
    flex-direction: column;
    max-height: 70vh;
    overflow: hidden;
  }
  .modal-header {
    display: flex;
    align-items: center;
    padding: 0.8rem 1rem;
    border-bottom: 1px solid var(--border-primary);
    flex-shrink: 0;
    gap: 1rem;
  }
  .close-button {
    background: none;
    border: none;
    font-size: 1.5rem;
    line-height: 1;
    color: var(--text-primary);
    cursor: pointer;
    padding: 0.2rem;
    margin-right: auto;
    flex-shrink: 0;
  }
  .modal-title-text {
    font-weight: bold;
    font-size: 1.1rem;
    text-align: center;
    flex-grow: 1;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .send-button {
    font-size: 0.9rem;
    padding: 0.4rem 1rem;
    margin-left: auto;
    flex-shrink: 0;
    &:disabled {
      opacity: 0.6;
      cursor: not-allowed;
    }
  }
  .modal-body {
    padding: 0;
    display: flex;
    flex-direction: column;
    flex-grow: 1;
    overflow: hidden;
  }

  .search-recipient {
    padding: 0.8rem 1rem;
    border-bottom: 1px solid var(--border-primary);
    flex-shrink: 0;
    input[type="search"] {
      width: 100%;
      padding: 0.5rem 0.8rem;
      border-radius: 99px;
      border: 1px solid var(--border-secondary);
      background-color: var(--bg-secondary);
      color: var(--text-primary);
      font-size: 0.9rem;
      &:focus {
        outline: none;
        border-color: var(--text-accent);
        background-color: var(--bg-primary);
      }
    }
  }

  .recipient-list-container {
    flex-grow: 1;
    overflow-y: auto;
    padding: 0.5rem 0;
  }

  .recipient-list {
    list-style: none;
    padding: 0;
    margin: 0;
  }

  .recipient-item {
    display: flex;
    align-items: center;
    gap: 0.8rem;
    padding: 0.6rem 1rem;
    width: 100%;
    text-align: left;
    background: none;
    border: none;
    cursor: pointer;
    color: inherit;
    border-radius: 0;

    &:hover {
      background-color: var(--bg-secondary-hover);
    }
    &.selected {
      background-color: var(--bg-selected, rgba(29, 155, 240, 0.1));
    }
  }

  .recipient-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    object-fit: cover;
    flex-shrink: 0;
  }

  .recipient-names {
    display: flex;
    flex-direction: column;
    flex-grow: 1;
    min-width: 0;
  }

  .recipient-name {
    font-weight: 600;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .recipient-username {
    font-size: 0.9em;
    color: var(--text-secondary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .selected-indicator {
    margin-left: auto;
    color: var(--text-accent);
    font-size: 1.2em;
    font-weight: bold;
  }

  .loading-text,
  .no-results-text {
    text-align: center;
    padding: 2rem 1rem;
    color: var(--text-secondary);
    font-style: italic;
  }

  .error-message-box.send-error {
    margin: 0.5rem 1rem;
    padding: 0.5rem 1rem;
    font-size: 0.85rem;
    flex-shrink: 0;
  }
</style>
