<script lang="ts">
  import type { Conversation, User, UserMessage } from "../lib/interface/interfaces";
  import { formatTimestamp } from "../utils/helper";
  import Avatar from "./Avatar.svelte";
  import Icon from "./Icon.svelte";
  import VerifiedBadge from "./VerifiedBadge.svelte";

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

<button type="button" class="conversation-item" class:active={isActive} aria-current={isActive ? "true" : undefined} on:click={onClick}>
  {#if conversation?.is_group}
    <span class="group"><Icon name="community" /></span>
  {:else}
    <Avatar src={otherParticipants[0]?.profile_picture_url} name={otherParticipants[0]?.name || "U"} />
  {/if}

  <span class="body">
    <span class="line">
      <span class="name">{getConversationTitle(conversation)}</span>
      {#if !conversation?.is_group && otherParticipants[0]?.is_verified}<VerifiedBadge size="small" />{/if}
      <span class="time">{lastMessage?.created_at ? formatTimestamp(lastMessage.created_at) : ""}</span>
    </span>
    <span class="preview">
      {#if lastMessage?.is_unsent}
        <em>This message was unsent</em>
      {:else}
        {lastMessage?.content || "No messages yet"}
      {/if}
    </span>
  </span>
</button>

<style>
  .conversation-item {
    display: flex;
    align-items: center;
    gap: var(--s3);
    flex: none;
    width: 100%;
    padding: 10px;
    border: 1px solid transparent;
    border-radius: var(--r2);
  }

  .conversation-item:hover {
    background: var(--bg-primary);
  }

  .conversation-item:active {
    background: var(--border-color);
  }

  .conversation-item.active {
    border-color: var(--accent-color);
    background: var(--bg-primary);
  }

  .group {
    display: grid;
    flex: none;
    place-items: center;
    width: 44px;
    height: 44px;
    border-radius: var(--r2);
    background: var(--border-color);
  }

  .body {
    flex: 1;
    min-width: 0;
  }

  .line {
    display: flex;
    align-items: center;
    gap: 5px;
  }

  .name,
  .preview {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .name {
    font-weight: 700;
  }

  .time {
    flex: none;
    margin-left: auto;
    padding-left: var(--s2);
    color: var(--text-secondary);
    font-size: var(--t-xs);
  }

  .preview {
    display: block;
    color: var(--text-secondary);
    font-size: var(--t-sm);
  }

  /* In the narrow list the name wins over the time. */
  @media (min-width: 761px) and (max-width: 1100px) {
    .name {
      flex: none;
      max-width: 72%;
    }

    .time {
      flex: 0 1 auto;
      min-width: 0;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }
</style>
