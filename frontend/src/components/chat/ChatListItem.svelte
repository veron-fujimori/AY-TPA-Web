<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import {
    getChatDisplayName,
    getChatAvatarLetter,
    getChatProfilePicture,
  } from "../../lib/utils/chatUtils";
  import type { Chat } from "../../services/chatApi";

  export let chat: Chat;
  export let isActive: boolean;
  export let currentUserId: string = "";

  const dispatch = createEventDispatcher();

  function handleClick() {
    dispatch("click");
  }
  $: displayName = getChatDisplayName(chat, currentUserId);
  $: avatarLetter = getChatAvatarLetter(chat, currentUserId);
  $: profilePicture = getChatProfilePicture(chat, currentUserId);
</script>

<div
  class="chat-item"
  class:active={isActive}
  on:click={handleClick}
  role="button"
  tabindex="0"
  on:keydown={(e) => e.key === "Enter" && handleClick()}
>
  <div class="chat-avatar">
    {#if chat.is_group}
      <div class="group-avatar">
        <i class="fas fa-users"></i>
      </div>
    {:else}
      <div class="user-avatar">
        {#if profilePicture}
          <img src={profilePicture} alt={displayName} class="profile-image" />
        {:else}
          <div class="avatar-placeholder">
            {avatarLetter}
          </div>
        {/if}
      </div>
    {/if}
  </div>
  <div class="chat-info">
    <h3 class="chat-name">{displayName}</h3>
  </div>
  {#if isActive}
    <div class="active-indicator"></div>
  {/if}
</div>

<style>
  .chat-item {
    display: flex;
    align-items: center;
    padding: 14px 16px;
    border-bottom: 1px solid var(--x-border-color, #2f3336);
    cursor: pointer;
    transition: all 0.2s ease;
    position: relative;
  }

  .chat-item:hover {
    background-color: rgba(239, 243, 244, 0.1);
  }

  .chat-item.active {
    background-color: rgba(29, 161, 242, 0.15);
    border-left: 3px solid var(--primary-color, #1da1f2);
  }
  .chat-avatar {
    min-width: 48px;
    height: 48px;
    margin-right: 12px;
  }
  .user-avatar,
  .group-avatar,
  .avatar-placeholder {
    width: 100%;
    height: 100%;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: var(--primary-color, #1da1f2);
    color: white;
    font-weight: 600;
    font-size: 18px;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.15);
  }

  .group-avatar {
    background-color: var(--secondary-color, #17bf63);
    font-size: 16px;
  }

  .group-avatar i {
    font-size: 20px;
  }

  .profile-image {
    width: 100%;
    height: 100%;
    border-radius: 50%;
    object-fit: cover;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.15);
  }
  .chat-info {
    flex: 1;
    overflow: hidden;
    display: flex;
    align-items: center;
  }

  .chat-info h3 {
    margin: 0;
    font-size: 16px;
    font-weight: 600;
    color: var(--text-primary, #f7f9f9);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .chat-name {
    padding: 2px 0;
    letter-spacing: 0.2px;
  }

  .active-indicator {
    position: absolute;
    right: 0;
    top: 0;
    bottom: 0;
    width: 3px;
    background-color: var(--primary-color, #1da1f2);
    border-radius: 3px 0 0 3px;
  }
</style>
