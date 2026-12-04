<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import Modal from "../shared/Modal.svelte";
  import type { Chat } from "../../services/chatApi";

  export let isOpen = false;
  export let selectedChat: Chat | null = null;
  export let userSearchQuery = "";
  export let userSearchResults: Array<{
    id: string;
    name: string;
    username: string;
    email?: string;
    profilePicture?: string;
  }> = [];
  export let currentUserId: string;

  const dispatch = createEventDispatcher();

  function handleClose() {
    dispatch("close");
  }

  function handleUserSearch() {
    dispatch("userSearch", { query: userSearchQuery });
  }

  function isParticipant(
    user: { id: string; name: string; username: string },
    chat: Chat | null
  ): boolean {
    if (!chat) return false;
    const userId = user.id;
    return chat.participants.some((p) => p.user_id === userId);
  }

  function addUserToChat(
    user: { id: string; name: string; username: string },
    chat: Chat
  ) {
    dispatch("addUser", { user, chat });
  }
</script>

<Modal {isOpen} title="Add Participant" on:close={handleClose}>
  <div class="modal-form">
    <div class="form-group">
      <label for="user-search">Search Users</label>
      <input
        type="text"
        id="user-search"
        placeholder="Search by name, email or username"
        bind:value={userSearchQuery}
        on:input={handleUserSearch}
      />
    </div>

    <div class="user-search-results">
      {#if userSearchResults.length === 0 && userSearchQuery.trim() !== ""}
        <div class="no-results">No users found</div>
      {:else if userSearchResults.length === 0}
        <div class="search-prompt">
          <i class="fas fa-search"></i>
          <p>Search for users to add to this chat</p>
        </div>
      {:else}
        {#each userSearchResults as user (user.id)}
          {#if user.id !== currentUserId}
            <button
              type="button"
              class="user-item"
              class:participant={isParticipant(user, selectedChat)}
              on:click={() =>
                selectedChat &&
                !isParticipant(user, selectedChat) &&
                addUserToChat(user, selectedChat)}
            >
              <div class="user-item-avatar">
                <img
                  src={user.profilePicture ||
                    user.profilePicture ||
                    "/default-avatar.png"}
                  alt="Profile"
                />
              </div>
              <div class="user-item-info">
                <p class="user-name">
                  {user.name}
                </p>
                <p class="user-email">{user.email || ""}</p>
                <p class="user-username">
                  @{user.username}
                </p>
              </div>
              {#if isParticipant(user, selectedChat)}
                <div class="already-member">Already a member</div>
              {/if}
            </button>
          {/if}
        {/each}
      {/if}
    </div>

    <div class="modal-actions">
      <button type="button" class="cancel-button" on:click={handleClose}
        >Close</button
      >
    </div>
  </div>
</Modal>

<style>
  .modal-form {
    display: flex;
    flex-direction: column;
    gap: 20px;
  }

  .form-group {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .form-group label {
    color: var(--x-text-primary);
    font-weight: 600;
    font-size: 0.875rem;
  }

  input[type="text"] {
    background: var(--x-bg-secondary);
    border: 1px solid var(--x-border-color);
    border-radius: 8px;
    padding: 12px;
    color: var(--x-text-primary);
    font-size: 0.875rem;
    transition: border-color 0.2s ease;
  }

  input[type="text"]:focus {
    outline: none;
    border-color: var(--x-accent-blue);
  }

  .user-search-results {
    max-height: 300px;
    overflow-y: auto;
    border: 1px solid var(--x-border-color);
    border-radius: 8px;
    background: var(--x-bg-secondary);
  }

  .no-results {
    padding: 20px;
    text-align: center;
    color: var(--x-text-secondary);
    font-style: italic;
  }

  .search-prompt {
    padding: 40px 20px;
    text-align: center;
    color: var(--x-text-secondary);
  }

  .search-prompt i {
    font-size: 2rem;
    margin-bottom: 12px;
    opacity: 0.5;
  }

  .search-prompt p {
    margin: 0;
    font-style: italic;
  }

  .user-item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px;
    cursor: pointer;
    transition: background-color 0.2s ease;
    border-bottom: 1px solid var(--x-border-color);
  }

  .user-item:last-child {
    border-bottom: none;
  }

  .user-item:hover:not(.participant) {
    background: var(--x-hover-bg);
  }

  .user-item.participant {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .user-item.participant:hover {
    background: transparent;
  }

  .user-item-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    flex-shrink: 0;
  }

  .user-item-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .user-item-info {
    flex: 1;
    min-width: 0;
  }

  .user-name {
    color: var(--x-text-primary);
    font-weight: 600;
    margin: 0 0 2px 0;
    font-size: 0.875rem;
  }

  .user-email {
    color: var(--x-text-secondary);
    margin: 0 0 2px 0;
    font-size: 0.75rem;
  }

  .user-username {
    color: var(--x-text-secondary);
    margin: 0;
    font-size: 0.75rem;
  }

  .already-member {
    color: var(--x-text-secondary);
    font-size: 0.75rem;
    font-style: italic;
    padding: 4px 8px;
    background: var(--x-bg-tertiary);
    border-radius: 4px;
  }

  .modal-actions {
    display: flex;
    gap: 12px;
    justify-content: flex-end;
    padding-top: 20px;
    border-top: 1px solid var(--x-border-color);
  }

  .cancel-button {
    background: transparent;
    border: 1px solid var(--x-border-color);
    border-radius: 8px;
    padding: 12px 24px;
    color: var(--x-text-secondary);
    cursor: pointer;
    font-weight: 600;
    transition: all 0.2s ease;
  }

  .cancel-button:hover {
    background: var(--x-hover-bg);
    color: var(--x-text-primary);
  }
  /* Light theme adjustments */
  :global(body.light) .modal-form {
    --x-bg-primary: #ffffff;
    --x-bg-secondary: #f8fafb;
    --x-bg-tertiary: #f0f2f5;
    --x-border-color: #e4e9f0;
    --x-text-primary: #1a1d1f;
    --x-text-secondary: #4e5d78;
    --x-accent-blue: #0066ff;
    --x-hover-bg: rgba(0, 0, 0, 0.04);
  }
</style>
