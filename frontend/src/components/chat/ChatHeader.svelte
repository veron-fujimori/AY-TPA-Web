<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import { getChatDisplayName } from "../../lib/utils/chatUtils";
  import type { Chat } from "../../services/chatApi";

  export let selectedChat: Chat;
  export let currentUserId: string;

  const dispatch = createEventDispatcher();

  function handleAddParticipant() {
    dispatch("addParticipant");
  }

  function handleDeleteChat() {
    dispatch("deleteChat");
  }

  function handleRemoveParticipant(userId: string) {
    dispatch("removeParticipant", { userId });
  }

  function handleViewAllParticipants() {
    dispatch("viewAllParticipants");
  }

  $: chatDisplayName = getChatDisplayName(selectedChat, currentUserId);
</script>

<div class="chat-header">
  <div class="chat-header-info">
    <h2>{chatDisplayName}</h2>
    <p>{selectedChat.participants.length} participants</p>
    {#if selectedChat.is_group && selectedChat.participants.length > 0}
      <div class="participant-list">
        {#each selectedChat.participants.slice(0, 4) as participant (participant.user_id)}
          <div class="participant-item" title={participant.username || "User"}>
            <div class="participant-avatar">
              <img
                src={participant.profile_picture || "/default-avatar.png"}
                alt={participant.username || "User"}
                class="participant-img"
              />
            </div>
            {#if currentUserId !== participant.user_id}
              <button
                type="button"
                class="participant-remove"
                on:click={() => handleRemoveParticipant(participant.user_id)}
                title="Remove {participant.username || "User"}"
                aria-label="Remove participant"
              >
                ×
              </button>
            {/if}
          </div>
        {/each}
        {#if selectedChat.participants.length > 4}
          <div class="participant-more" title="View all participants">
            <button
              type="button"
              class="view-all-btn"
              on:click={handleViewAllParticipants}
            >
              +{selectedChat.participants.length - 4}
            </button>
          </div>
        {/if}
      </div>
    {/if}
  </div>
  <div class="chat-header-actions">
    {#if selectedChat.is_group}
      <button
        type="button"
        class="action-button"
        on:click={handleAddParticipant}
        aria-label="Add participants"
        title="Add participants"
      >
        +
      </button>
    {/if}
    <button
      type="button"
      class="action-button"
      on:click={handleDeleteChat}
      aria-label="Delete chat"
      title="Delete chat"
    >
      🗑️
    </button>
  </div>
</div>

<style>
  .chat-header {
    padding: 16px 20px;
    border-bottom: 1px solid var(--x-border-color);
    background-color: var(--x-bg-primary);
    display: flex;
    justify-content: space-between;
    align-items: center;
    position: sticky;
    top: 0;
    z-index: 10;
  }

  .chat-header-info h2 {
    color: var(--x-text-primary);
    font-size: 1.25rem;
    font-weight: 700;
    margin: 0 0 4px 0;
  }

  .chat-header-info p {
    color: var(--x-text-secondary);
    font-size: 0.875rem;
    margin: 0 0 8px 0;
  }

  .participant-list {
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
    margin-top: 8px;
  }

  .participant-item {
    position: relative;
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .participant-avatar {
    position: relative;
    width: 32px;
    height: 32px;
    border-radius: 50%;
    overflow: hidden;
    background-color: var(--x-bg-secondary);
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .participant-img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .participant-remove {
    background: rgba(220, 38, 38, 0.1);
    border: 1px solid rgba(220, 38, 38, 0.3);
    border-radius: 50%;
    width: 20px;
    height: 20px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #dc2626;
    cursor: pointer;
    font-size: 0.75rem;
    transition: all 0.2s ease;
    position: relative;
    backdrop-filter: blur(4px);
  }

  .participant-remove:hover {
    background: rgba(220, 38, 38, 0.2);
    border-color: rgba(220, 38, 38, 0.5);
    transform: scale(1.1);
    box-shadow: 0 2px 4px rgba(220, 38, 38, 0.2);
  }

  .participant-remove:active {
    transform: scale(0.95);
    background: rgba(220, 38, 38, 0.3);
  }

  .participant-more {
    display: flex;
    align-items: center;
  }
  .view-all-btn {
    background: var(--x-bg-secondary);
    border: 1px solid var(--x-border-color);
    border-radius: 50%;
    width: 32px;
    height: 32px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--x-text-secondary);
    cursor: pointer;
    font-size: 0.75rem;
    font-weight: 600;
    transition: all 0.2s ease;
    gap: 2px;
    flex-direction: column;
  }

  .view-all-btn:hover {
    background: var(--x-hover-bg);
    color: var(--x-text-primary);
    border-color: var(--x-accent-blue);
    transform: scale(1.05);
  }
  .chat-header-actions {
    display: flex;
    gap: 8px;
    align-items: center;
  }
  .action-button {
    background: transparent;
    border: 1px solid var(--x-border-color);
    border-radius: 8px;
    width: 40px;
    height: 40px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--x-text-secondary);
    cursor: pointer;
    transition: all 0.2s ease;
    position: relative;
    overflow: hidden;
    font-size: 1rem;
    font-weight: 600;
  }

  .action-button:hover {
    background: var(--x-hover-bg);
    color: var(--x-text-primary);
    border-color: var(--x-accent-blue);
    transform: translateY(-1px);
    box-shadow: 0 4px 8px rgba(0, 0, 0, 0.1);
  }

  .action-button:active {
    transform: scale(0.95);
  }

  .action-button:hover::before {
    content: "";
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: linear-gradient(
      45deg,
      transparent,
      rgba(29, 155, 240, 0.1),
      transparent
    );
    animation: shimmer 0.6s ease-in-out;
  }

  @keyframes shimmer {
    0% {
      transform: translateX(-100%);
    }
    100% {
      transform: translateX(100%);
    }
  }
  /* Light theme adjustments */
  :global(body.light) .chat-header {
    --x-bg-primary: #ffffff;
    --x-bg-secondary: #f8fafb;
    --x-border-color: #e4e9f0;
    --x-text-primary: #1a1d1f;
    --x-text-secondary: #4e5d78;
    --x-hover-bg: rgba(0, 0, 0, 0.04);
  }
</style>
