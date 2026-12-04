<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import Modal from "../shared/Modal.svelte";
  import type { Chat } from "../../services/chatApi";

  export let isOpen = false;
  export let selectedChat: Chat | null = null;
  export let currentUserId: string;

  const dispatch = createEventDispatcher();

  function handleClose() {
    dispatch("close");
  }

  function handleRemoveParticipant(userId: string) {
    dispatch("removeParticipant", { userId });
  }

  function handleAddParticipant() {
    dispatch("addParticipant");
  }
</script>

<Modal
  {isOpen}
  title="All Participants ({selectedChat?.participants.length || 0})"
  on:close={handleClose}
>
  <div class="modal-form">
    <div class="participants-grid">
      {#if selectedChat}
        {#each selectedChat.participants as participant (participant.user_id)}
          <div class="participant-card">
            <div class="participant-avatar">
              <img
                src={participant.profile_picture || "/default-avatar.png"}
                alt={participant.username || "User"}
                class="participant-img"
              />
              <span class="participant-initial"
                >{participant.username?.charAt(0).toUpperCase() || "U"}</span
              >
            </div>
            <div class="participant-info">
              <p class="participant-name">{participant.username || "User"}</p>
              <div class="participant-status">
                {#if currentUserId === participant.user_id}
                  <span class="you-badge">You</span>
                {:else if selectedChat.created_by === participant.user_id}
                  <span class="admin-badge">Admin</span>
                {:else}
                  <span class="member-badge">Member</span>
                {/if}
              </div>
            </div>
            {#if currentUserId !== participant.user_id}
              <div class="participant-actions">
                <button
                  type="button"
                  class="remove-participant-btn"
                  on:click={() => handleRemoveParticipant(participant.user_id)}
                  title="Remove {participant.username ||"User"}"
                  aria-label="Remove participant"
                >
                  <i class="fas fa-times"></i>
                </button>
              </div>
            {/if}
          </div>
        {/each}
      {/if}
    </div>

    <div class="modal-actions">
      <button
        type="button"
        class="add-participant-btn"
        on:click={handleAddParticipant}
      >
        <i class="fas fa-user-plus"></i>
        Add Participant
      </button>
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

  .participants-grid {
    display: grid;
    grid-template-columns: 1fr;
    gap: 12px;
    max-height: 400px;
    overflow-y: auto;
    padding: 4px;
  }

  .participant-card {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px;
    background: var(--x-bg-secondary);
    border: 1px solid var(--x-border-color);
    border-radius: 8px;
    transition: background-color 0.2s ease;
  }

  .participant-card:hover {
    background: var(--x-hover-bg);
  }

  .participant-avatar {
    position: relative;
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    background-color: var(--x-bg-tertiary);
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .participant-img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .participant-initial {
    position: absolute;
    color: var(--x-text-primary);
    font-size: 0.875rem;
    font-weight: 600;
  }

  .participant-info {
    flex: 1;
    min-width: 0;
  }

  .participant-name {
    color: var(--x-text-primary);
    font-weight: 600;
    margin: 0 0 4px 0;
    font-size: 0.875rem;
  }

  .participant-status {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .you-badge {
    background: var(--x-accent-blue);
    color: white;
    padding: 2px 8px;
    border-radius: 12px;
    font-size: 0.75rem;
    font-weight: 600;
  }

  .admin-badge {
    background: #f59e0b;
    color: white;
    padding: 2px 8px;
    border-radius: 12px;
    font-size: 0.75rem;
    font-weight: 600;
  }

  .member-badge {
    background: var(--x-bg-tertiary);
    color: var(--x-text-secondary);
    padding: 2px 8px;
    border-radius: 12px;
    font-size: 0.75rem;
    font-weight: 500;
  }

  .participant-actions {
    display: flex;
    gap: 8px;
    align-items: center;
  }

  .remove-participant-btn {
    background: rgba(220, 38, 38, 0.1);
    border: none;
    border-radius: 50%;
    width: 32px;
    height: 32px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #dc2626;
    cursor: pointer;
    font-size: 0.875rem;
    transition: all 0.2s ease;
  }

  .remove-participant-btn:hover {
    background: rgba(220, 38, 38, 0.2);
    transform: scale(1.1);
  }

  .modal-actions {
    display: flex;
    gap: 12px;
    justify-content: space-between;
    align-items: center;
    padding-top: 20px;
    border-top: 1px solid var(--x-border-color);
  }

  .add-participant-btn {
    background: var(--x-accent-blue);
    border: none;
    border-radius: 8px;
    padding: 12px 20px;
    color: white;
    cursor: pointer;
    font-weight: 600;
    transition: background-color 0.2s ease;
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .add-participant-btn:hover {
    background: var(--x-accent-blue-hover);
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
    --x-accent-blue-hover: #0052cc;
    --x-hover-bg: rgba(0, 0, 0, 0.04);
  }
</style>
