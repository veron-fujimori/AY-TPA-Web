<script lang="ts">
  import { timeAgo } from "../../lib/timeUtils";
  import type { Message } from "../../services/chatApi";

  export let message: Message;
  export let currentUserId: string;
  export let onUnsend: (messageId: string) => void;

  $: isSentByCurrentUser = message.sender_id === currentUserId;
  $: senderName =
    message.sender?.name ||
    message.sender_name ||
    (isSentByCurrentUser
      ? "You"
      : `User ${message.sender_id?.substring(0, 6) || ""}`);
  $: senderProfilePic =
    message.sender?.profile_picture ||
    message.sender_profile_picture ||
    "/assets/default-avatar.png";
  $: senderInitial = (
    message.sender?.name ||
    message.sender_name ||
    message.sender_id ||
    "U"
  )
    .charAt(0)
    .toUpperCase();

  function formatFullTimestamp(timestamp: string | Date): string {
    const date =
      typeof timestamp === "string" ? new Date(timestamp) : timestamp;
    return date.toLocaleString("en-US", {
      weekday: "short",
      day: "numeric",
      month: "short",
      year: "numeric",
      hour: "numeric",
      minute: "numeric",
      hour12: true,
    });
  }
</script>

<div
  class="message-item"
  class:sent={isSentByCurrentUser}
  class:received={!isSentByCurrentUser}
  class:unsent={message.is_unsent}
>
  {#if message.sender_id !== currentUserId}
    <div class="message-avatar">
      {#if senderProfilePic}
        <img src={senderProfilePic} alt={senderName} class="avatar-img" />
      {:else}
        <div class="avatar-placeholder">
          {senderInitial}
        </div>
      {/if}
    </div>
  {/if}

  <div class="message-content">
    {#if message.sender_id !== currentUserId}
      <div class="sender-name">
        {senderName}
      </div>
    {/if}

    {#if message.is_unsent}
      <p class="unsent-message">This message was unsent</p>
    {:else if message.type === "IMAGE" || message.type === "image"}
      <div class="message-image">
        <img src={message.media_url} alt="" />
      </div>
      {#if message.content}
        <p>{message.content}</p>
      {/if}
    {:else if message.type === "GIF" || message.type === "gif"}
      <div class="message-image">
        <img src={message.media_url} alt="GIF message" class="gif-message" />
      </div>
      {#if message.content}
        <p>{message.content}</p>
      {/if}
    {:else if message.type === "VIDEO" || message.type === "video"}
      <div class="message-video">
        <video controls>
          <source src={message.media_url} type="video/mp4" />
          <track kind="captions" src="" label="No captions available" default />
          Your browser does not support video playback.
        </video>
      </div>
      {#if message.content}
        <p>{message.content}</p>
      {/if}
    {:else if message.type === "FILE" || message.type === "file"}
      <div class="message-file">
        <a href={message.media_url} target="_blank" rel="noopener noreferrer">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
            <path
              d="M6,2A2,2 0 0,0 4,4V20A2,2 0 0,0 6,22H18A2,2 0 0,0 20,20V8L14,2H6Z"
            />
          </svg>
          Download File
        </a>
      </div>
      {#if message.content}
        <p>{message.content}</p>
      {/if}
    {:else}
      <p>{message.content}</p>
    {/if}
    <div class="message-footer">
      {#if message.type && message.type !== "TEXT" && message.type !== "text"}
        <span class="message-type">
          {#if message.type.toUpperCase() === "IMAGE"}
            <svg width="12" height="12" viewBox="0 0 24 24" fill="currentColor">
              <path
                d="M21 19V5c0-1.1-.9-2-2-2H5c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2zM8.5 13.5l2.5 3.01L14.5 12l4.5 6H5l3.5-4.5z"
              />
            </svg>
          {:else if message.type.toUpperCase() === "VIDEO"}
            <svg width="12" height="12" viewBox="0 0 24 24" fill="currentColor">
              <path
                d="M17 10.5V7c0-.55-.45-1-1-1H4c-.55 0-1 .45-1 1v10c0 .55.45 1 1 1h12c.55 0 1-.45 1-1v-3.5l4 4v-11l-4 4z"
              />
            </svg>
          {:else if message.type.toUpperCase() === "GIF"}
            <svg width="12" height="12" viewBox="0 0 24 24" fill="currentColor">
              <rect
                x="2"
                y="4"
                width="20"
                height="16"
                rx="2"
                ry="2"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
              />
              <text x="6" y="15" font-size="8" font-weight="bold">GIF</text>
            </svg>
          {:else if message.type.toUpperCase() === "FILE"}
            <svg width="12" height="12" viewBox="0 0 24 24" fill="currentColor">
              <path
                d="M6,2A2,2 0 0,0 4,4V20A2,2 0 0,0 6,22H18A2,2 0 0,0 20,20V8L14,2H6Z"
              />
            </svg>
          {/if}
        </span>
      {/if}
      <span
        class="message-time"
        title={formatFullTimestamp(message.created_at)}
      >
        {timeAgo(message.created_at)}
      </span>
    </div>

    {#if message.sender_id === currentUserId && !message.is_unsent}
      <button
        type="button"
        class="unsend-button"
        aria-label="Unsend message"
        on:click={() => onUnsend(message.id)}
      >
        <svg width="10" height="10" viewBox="0 0 24 24" fill="currentColor">
          <path
            d="M19 6.41L17.59 5 12 10.59 6.41 5 5 6.41 10.59 12 5 17.59 6.41 19 12 13.41 17.59 19 19 17.59 13.41 12z"
          />
        </svg>
      </button>
    {/if}
  </div>
</div>

<style>
  .message-item {
    display: flex;
    max-width: 70%;
    gap: 8px;
  }

  .message-item.sent {
    align-self: flex-end;
    flex-direction: row-reverse;
  }

  .message-item.received {
    align-self: flex-start;
  }
  .message-avatar {
    width: 36px;
    height: 36px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    overflow: hidden;
    flex-shrink: 0;
    background-color: var(--bg-tertiary, #e1e8ed);
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  }

  .avatar-img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    border-radius: 50%;
  }

  .avatar-placeholder {
    width: 100%;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: var(--primary-color, #1da1f2);
    color: white;
    font-weight: bold;
    font-size: 14px;
  }

  .message-item.sent .message-avatar {
    margin-left: 8px;
  }

  .message-item.received .message-avatar {
    margin-right: 8px;
  }
  .message-content {
    background-color: var(--bg-secondary, #f7f9fa);
    color: var(--text-primary, #1a1d1f);
    border-radius: 18px;
    padding: 12px 16px;
    position: relative;
    max-width: 100%;
    word-wrap: break-word;
    border: 1px solid var(--border-primary, #e4e9f0);
  }
  .sender-name {
    font-weight: 600;
    font-size: 13px;
    margin-bottom: 4px;
    color: var(--primary-color, #1da1f2);
    letter-spacing: 0.2px;
  }

  .message-item.sent .message-content {
    background-color: var(--button-primary-bg, #0066ff);
    color: white;
    border: 1px solid var(--button-primary-bg, #0066ff);
  }

  .message-content p {
    margin: 0;
    word-break: break-word;
  }
  .unsent-message {
    font-style: italic;
    color: var(--text-tertiary, #77808f);
    opacity: 0.7;
  }

  .message-footer {
    display: flex;
    justify-content: flex-end;
    align-items: center;
    margin-top: 5px;
    gap: 5px;
  }
  .message-time {
    font-size: 11px;
    color: var(--text-tertiary, #77808f);
    display: inline-flex;
    align-items: center;
  }

  .message-type {
    font-size: 11px;
    margin-right: 5px;
    color: var(--text-tertiary, #77808f);
  }
  .message-item.sent .message-time,
  .message-item.sent .message-type {
    color: rgba(255, 255, 255, 0.9);
  }

  .message-item.sent .sender-name {
    color: rgba(255, 255, 255, 0.95);
  }

  .unsend-button {
    position: absolute;
    top: -8px;
    right: -8px;
    background: var(--text-secondary, #657786);
    color: white;
    border: none;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    font-size: 10px;
    opacity: 0;
    transition: opacity 0.2s;
  }

  .message-content:hover .unsend-button {
    opacity: 1;
  }

  .message-image img {
    max-width: 250px;
    max-height: 250px;
    border-radius: 12px;
    margin-bottom: 5px;
  }

  .message-video video {
    max-width: 250px;
    max-height: 250px;
    border-radius: 12px;
    margin-bottom: 5px;
  }

  .gif-message {
    border: 2px solid rgba(29, 161, 242, 0.3);
  }
</style>
