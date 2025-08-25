<script lang="ts">
  import type { Conversation, User, UserMessage } from "../lib/interface/interfaces";
  import { formatTimestamp } from "../utils/helper";

  export let conversation: Conversation;
  export let currentUser: User;
  export let isActive: boolean = false;
  export let onClick: () => void;

  function getOtherParticipants(conversation : Conversation): UserMessage[] {
    if (!conversation || !conversation.participants) {
      return [];
    }
    return conversation.participants
      .filter(p => p?.user_id !== currentUser?.user_id);
  }

  function getConversationTitle(conversation : Conversation): string {
    if (!conversation) return "Conversation";

    const otherParticipants = getOtherParticipants(conversation);

    if (conversation.is_group) {
      if (otherParticipants.length === 0) return "Group Conversation";
      return otherParticipants.map(u => u?.name || "User").join(", ");
    } else {
      if (otherParticipants.length === 0) return "Conversation";
      return otherParticipants.map(u => u?.name || "User").join(", ");
    }
  }

  $: otherParticipants = conversation ? getOtherParticipants(conversation) : [];
  $: lastMessage = conversation?.last_message;
</script>

<div
  role="button" tabindex="0" on:keydown={onClick}
  class="conversation-item"
  class:active={isActive}
  on:click={onClick}
>
  <div class="avatar-container">
    {#if conversation?.is_group}
      <div class="avatar-group">
        <div class="avatar-text">G</div>
      </div>
    {:else}
      {#if otherParticipants.length > 0 && otherParticipants[0]?.profile_picture_url}
        <img src={otherParticipants[0].profile_picture_url} alt="User Avatar" class="avatar" />
      {:else}
        <div class="avatar-text">{otherParticipants[0]?.name?.slice(0, 1).toUpperCase() || "U"}</div>
      {/if}
    {/if}
  </div>
  <div class="conversation-content">
    <div class="conversation-header">
      <span class="name">{getConversationTitle(conversation)}</span>
      {#if otherParticipants.length > 0 && otherParticipants[0]?.is_verified}
        <svg viewBox="0 0 24 24" aria-label="Verified account" class="verified-badge">
          <g><path d="M22.25 12c0-1.43-.88-2.67-2.19-3.34.46-1.39.2-2.9-.81-3.91s-2.52-1.27-3.91-.81c-.66-1.31-1.91-2.19-3.34-2.19s-2.67.88-3.33 2.19c-1.4-.46-2.91-.2-3.92.81s-1.26 2.52-.8 3.91c-1.31.67-2.2 1.91-2.2 3.34s.89 2.67 2.2 3.34c-.46 1.39-.21 2.9.8 3.91s2.52 1.26 3.91.81c.67 1.31 1.91 2.19 3.34 2.19s2.68-.88 3.34-2.19c1.39.45 2.9.2 3.91-.81s1.27-2.52.81-3.91c1.31-.67 2.19-1.91 2.19-3.34zm-11.71 4.2L6.8 12.46l1.41-1.42 2.26 2.26 4.8-5.23 1.47 1.36-6.2 6.77z" fill="#1DA1F2"></path></g>
        </svg>
      {/if}
      <span class="username">@{otherParticipants[0]?.username || "user"}</span>
      <span class="timestamp">{lastMessage?.created_at ? formatTimestamp(lastMessage.created_at) : ""}</span>
    </div>
    <div class="message-preview">
      {#if lastMessage?.is_unsent}
        <em>This message was unsent</em>
      {:else}
        {lastMessage?.content || "No messages yet"}
      {/if}
    </div>
  </div>
</div>

<style>
  .conversation-item {
    display: flex;
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .conversation-item:hover, .conversation-item.active {
    background-color: var(--bg-secondary);
  }

  .avatar-container {
    margin-right: 12px;
    flex-shrink: 0;
  }

  .avatar, .avatar-text, .avatar-group {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: var(--accent-color);
    color: white;
    font-weight: bold;
    font-size: 18px;
    overflow: hidden;
  }

  .avatar-text, .avatar-group {
    background-color: var(--accent-color);
  }

  .conversation-content {
    flex: 1;
    min-width: 0;
  }

  .conversation-header {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    margin-bottom: 4px;
  }

  .name {
    font-weight: 700;
    margin-right: 4px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .verified-badge {
    width: 16px;
    height: 16px;
    margin: 0 4px;
    flex-shrink: 0;
  }

  .username, .timestamp {
    color: var(--text-secondary);
    font-size: 14px;
    margin-right: 4px;
    white-space: nowrap;
  }

  .timestamp {
    margin-left: auto;
  }

  .message-preview {
    color: var(--text-secondary);
    font-size: 14px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .message-preview em {
    color: var(--text-tertiary);
    font-style: italic;
  }
</style>