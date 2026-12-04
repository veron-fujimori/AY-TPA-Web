<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import Modal from "../shared/Modal.svelte";
  interface User {
    id?: string;
    ID?: string;
    username?: string;
    Username?: string;
    name?: string;
    Name?: string;
    email?: string;
    Email?: string;
    profile_picture?: string;
    profilePicture?: string;
  }
  export let isOpen = false;
  export let isGroup = false;
  export let newChatName = "";
  export let userSearchQuery = "";
  export let userSearchResults: User[] = [];
  export let selectedUsers: User[] = [];
  export let currentUserId: string;
  export let isSearching = false;

  const dispatch = createEventDispatcher();

  function handleClose() {
    dispatch("close");
  }

  function handleCreateChat() {
    dispatch("createChat");
  }

  function handleUserSearch() {
    dispatch("userSearch", { query: userSearchQuery });
  }
  function isUserSelected(user: User): boolean {
    const userId = user.id || user.ID;
    return selectedUsers.some((u) => (u.id || u.ID) === userId);
  }

  function toggleUserSelect(user: User) {
    dispatch("toggleUser", { user });
  }
</script>

<Modal {isOpen} title="New Conversation" on:close={handleClose}>
  <div class="modal-form">
    <div class="form-group">
      <label for="chat-type">Conversation Type</label>
      <div class="radio-group">
        <label>
          <input
            type="radio"
            bind:group={isGroup}
            value={false}
            name="chat-type"
          />
          Direct Message
          <span class="selection-hint">(select exactly 1 user)</span>
        </label>
        <label>
          <input
            type="radio"
            bind:group={isGroup}
            value={true}
            name="chat-type"
          />
          Group Chat <span class="selection-hint">(select 2+ users)</span>
        </label>
      </div>
    </div>

    {#if isGroup}
      <div class="form-group">
        <label for="chat-name">Group Name</label>
        <input
          type="text"
          id="chat-name"
          placeholder="Enter group name"
          bind:value={newChatName}
        />
      </div>
    {/if}

    <div class="form-group">
      <label for="user-search">Search Users</label>
      <input
        type="text"
        id="user-search"
        placeholder="Search by name or email"
        bind:value={userSearchQuery}
        on:input={handleUserSearch}
      />
    </div>

    <div class="user-search-results">
      {#if selectedUsers.length > 0}
        <div class="selected-users-counter">
          Selected: <span class="counter-number">{selectedUsers.length}</span>
          {isGroup ? "users" : "user"}
          {#if !isGroup && selectedUsers.length > 0}
            <span class="counter-info">(Individual chat limited to 1 user)</span
            >
          {/if}
        </div>
      {/if}
      {#if isSearching}
        <div class="loading-state">
          <div class="loading-spinner">
            <svg
              width="24"
              height="24"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
            >
              <path d="M21 12A9 9 0 1 1 12 3"></path>
            </svg>
          </div>
          <p>Searching users...</p>
        </div>
      {:else if userSearchResults.length === 0 && userSearchQuery.trim() !== ""}
        <div class="no-results">
          <div class="no-results-icon">
            <svg
              width="48"
              height="48"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.5"
            >
              <circle cx="11" cy="11" r="8"></circle>
              <path d="m21 21-4.35-4.35"></path>
            </svg>
          </div>
          <div class="no-results-text">
            <h3>No users found</h3>
            <p>Try searching with a different name or email</p>
          </div>
        </div>
      {:else if userSearchQuery.trim() === ""}
        <div class="search-placeholder">
          <div class="search-placeholder-icon">
            <svg
              width="32"
              height="32"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.5"
            >
              <circle cx="11" cy="11" r="8"></circle>
              <path d="m21 21-4.35-4.35"></path>
            </svg>
          </div>
          <p>Start typing to search for users</p>
        </div>
      {:else}
        {#each userSearchResults as user (user.id || user.ID)}
          {#if (user.id || user.ID) !== currentUserId}
            <button
              type="button"
              class="user-item"
              class:selected={isUserSelected(user)}
              class:disabled={!isGroup &&
                selectedUsers.length >= 1 &&
                !isUserSelected(user)}
              on:click={() => toggleUserSelect(user)}
            >
              <div class="user-item-avatar">
                <img
                  src={user.profilePicture ||
                    user.profile_picture ||
                    "/default-avatar.png"}
                  alt={`${user.name || user.Name || "User"} profile`}
                />
              </div>
              <div class="user-item-info">
                <div class="user-name">
                  {user.name || user.Name || "Unknown User"}
                </div>
                <div class="user-username">
                  @{user.username || user.Username || ""}
                </div>
                {#if user.email || user.Email}
                  <div class="user-email">{user.email || user.Email}</div>
                {/if}
              </div>
              <div class="user-item-actions">
                {#if isUserSelected(user)}
                  <div class="selected-indicator">
                    <svg
                      width="20"
                      height="20"
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2"
                    >
                      <polyline points="20,6 9,17 4,12"></polyline>
                    </svg>
                  </div>
                {:else if !isGroup && selectedUsers.length >= 1}
                  <div class="disabled-indicator">
                    <svg
                      width="16"
                      height="16"
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2"
                    >
                      <line x1="18" y1="6" x2="6" y2="18"></line>
                      <line x1="6" y1="6" x2="18" y2="18"></line>
                    </svg>
                  </div>
                {:else}
                  <div class="add-indicator">
                    <svg
                      width="16"
                      height="16"
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="2"
                    >
                      <line x1="12" y1="5" x2="12" y2="19"></line>
                      <line x1="5" y1="12" x2="19" y2="12"></line>
                    </svg>
                  </div>
                {/if}
              </div>
            </button>
          {/if}
        {/each}
      {/if}
    </div>

    <div class="modal-actions">
      <button type="button" class="cancel-button" on:click={handleClose}
        >Cancel</button
      >
      <button type="button" class="confirm-button" on:click={handleCreateChat}
        >Create</button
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

  .radio-group {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .radio-group label {
    display: flex;
    align-items: center;
    gap: 8px;
    font-weight: 500;
    cursor: pointer;
  }

  .radio-group input[type="radio"] {
    margin: 0;
  }

  .selection-hint {
    color: var(--x-text-secondary);
    font-size: 0.75rem;
    font-weight: 400;
  }
  input[type="text"] {
    background: var(--x-bg-secondary);
    border: 2px solid var(--x-border-color);
    border-radius: 12px;
    padding: 14px 16px;
    color: var(--x-text-primary);
    font-size: 0.875rem;
    transition: all 0.2s ease;
    width: 100%;
    box-sizing: border-box;
  }

  input[type="text"]:focus {
    outline: none;
    border-color: var(--x-accent-blue);
    box-shadow: 0 0 0 3px rgba(29, 155, 240, 0.1);
    transform: translateY(-1px);
  }

  input[type="text"]::placeholder {
    color: var(--x-text-secondary);
    opacity: 0.7;
  }
  .user-search-results {
    max-height: 320px;
    overflow-y: auto;
    border: 1px solid var(--x-border-color);
    border-radius: 12px;
    background: var(--x-bg-secondary);
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  }

  .user-search-results::-webkit-scrollbar {
    width: 6px;
  }

  .user-search-results::-webkit-scrollbar-track {
    background: var(--x-bg-tertiary);
  }

  .user-search-results::-webkit-scrollbar-thumb {
    background: var(--x-border-color);
    border-radius: 3px;
  }

  .user-search-results::-webkit-scrollbar-thumb:hover {
    background: var(--x-text-secondary);
  }
  .selected-users-counter {
    padding: 16px;
    background: var(--x-bg-tertiary);
    border-bottom: 1px solid var(--x-border-color);
    color: var(--x-text-secondary);
    font-size: 0.875rem;
    display: flex;
    align-items: center;
    gap: 8px;
    border-radius: 12px 12px 0 0;
  }

  .counter-number {
    color: var(--x-accent-blue);
    font-weight: 700;
    background: rgba(29, 155, 240, 0.1);
    padding: 2px 8px;
    border-radius: 12px;
    font-size: 0.8rem;
  }

  .counter-info {
    font-size: 0.75rem;
    opacity: 0.7;
    font-style: italic;
  }
  .no-results {
    padding: 40px 20px;
    text-align: center;
    color: var(--x-text-secondary);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 16px;
  }

  .no-results-icon {
    opacity: 0.6;
    color: var(--x-text-secondary);
  }

  .no-results-text h3 {
    margin: 0 0 8px 0;
    font-size: 1rem;
    font-weight: 600;
    color: var(--x-text-primary);
  }

  .no-results-text p {
    margin: 0;
    font-size: 0.875rem;
    opacity: 0.8;
  }

  .search-placeholder {
    padding: 60px 20px;
    text-align: center;
    color: var(--x-text-secondary);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 12px;
  }

  .search-placeholder-icon {
    opacity: 0.4;
  }
  .search-placeholder p {
    margin: 0;
    font-size: 0.875rem;
    opacity: 0.8;
  }

  .loading-state {
    padding: 40px 20px;
    text-align: center;
    color: var(--x-text-secondary);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 12px;
  }

  .loading-spinner {
    color: var(--x-accent-blue);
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

  .loading-state p {
    margin: 0;
    font-size: 0.875rem;
    opacity: 0.8;
  }
  .user-item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 16px 12px;
    cursor: pointer;
    transition: all 0.2s ease;
    border-bottom: 1px solid var(--x-border-color);
    background: transparent;
    border: none;
    width: 100%;
    text-align: left;
  }

  .user-item:last-child {
    border-bottom: none;
  }

  .user-item:hover:not(.disabled) {
    background: var(--x-hover-bg);
    transform: translateY(-1px);
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  }

  .user-item.selected {
    background: rgba(29, 155, 240, 0.08);
    border-left: 3px solid var(--x-accent-blue);
    padding-left: 9px;
  }

  .user-item.disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }

  .user-item.disabled:hover {
    background: transparent;
    transform: none;
    box-shadow: none;
  }

  .user-item-avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    overflow: hidden;
    flex-shrink: 0;
    border: 2px solid var(--x-border-color);
    transition: border-color 0.2s ease;
  }

  .user-item:hover:not(.disabled) .user-item-avatar {
    border-color: var(--x-accent-blue);
  }

  .user-item.selected .user-item-avatar {
    border-color: var(--x-accent-blue);
  }

  .user-item-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .user-item-info {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .user-name {
    color: var(--x-text-primary);
    font-weight: 600;
    margin: 0;
    font-size: 0.9rem;
    line-height: 1.2;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .user-username {
    color: var(--x-text-secondary);
    margin: 0;
    font-size: 0.8rem;
    line-height: 1.2;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .user-email {
    color: var(--x-text-secondary);
    margin: 0;
    font-size: 0.75rem;
    line-height: 1.2;
    opacity: 0.8;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .user-item-actions {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    border-radius: 50%;
    transition: all 0.2s ease;
  }

  .selected-indicator {
    color: var(--x-accent-blue);
    background: rgba(29, 155, 240, 0.1);
    border-radius: 50%;
    width: 100%;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .add-indicator {
    color: var(--x-text-secondary);
    opacity: 0.6;
    transition: all 0.2s ease;
  }

  .user-item:hover:not(.disabled) .add-indicator {
    color: var(--x-accent-blue);
    opacity: 1;
    background: rgba(29, 155, 240, 0.1);
    border-radius: 50%;
  }

  .disabled-indicator {
    color: var(--x-text-secondary);
    opacity: 0.4;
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

  .confirm-button {
    background: var(--x-accent-blue);
    border: none;
    border-radius: 8px;
    padding: 12px 24px;
    color: white;
    cursor: pointer;
    font-weight: 600;
    transition: background-color 0.2s ease;
  }

  .confirm-button:hover {
    background: var(--x-accent-blue-hover);
  }

  .confirm-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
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
    --x-accent-blue-hover: #0052cc;
    --x-hover-bg: rgba(0, 0, 0, 0.04);
  }
</style>
