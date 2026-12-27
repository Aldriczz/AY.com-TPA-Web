<script lang="ts">
  import { onMount, createEventDispatcher, onDestroy } from "svelte";
  import type { Conversation, User } from "../lib/interface/interfaces";
  import { messageAPI } from "../lib/api/message";
  import ConversationItem from "./ConversationItem.svelte";
  import Icon from "./Icon.svelte";
  import StateMessage from "./StateMessage.svelte";
  import { conversationsStore, connected } from "../lib/api/websocket";

  export let user: User;
  export let selectedConversation: Conversation | null = null;
  export let onSelectConversation: (conversation: Conversation) => void;

  const dispatch = createEventDispatcher();

  let isLoading = true;
  let conversations: Conversation[] = [];
  let filteredConversations: Conversation[] = [];
  let searchInput = "";
  let error: string | null = null;
  let isWebSocketConnected = false;

  const unsubscribeConnected = connected.subscribe(value => {
    isWebSocketConnected = value;
  });

  const unsubscribeConversations = conversationsStore.subscribe(value => {
    if (value.length > 0) {
      conversations = value;
      filterConversations();
    }
  });

  onMount(() => {
    fetchConversations();
  });

  onDestroy(() => {
    unsubscribeConnected();
    unsubscribeConversations();
  });

  async function fetchConversations() {
    isLoading = true;
    error = null;
    try {
      const response = await messageAPI.getConversations();
      if (response.success) {
        if (!isWebSocketConnected) {
          conversations = response.data || [];
          filterConversations();
        }
      } else {
        conversations = [];
        filteredConversations = [];
        error = response.message || "Failed to fetch conversations";
      }
    } catch (err) {
      conversations = [];
      filteredConversations = [];
      error = "An error occurred while fetching conversations" + err;
    } finally {
      isLoading = false;
    }
  }

  function filterConversations() {
    if (!searchInput?.trim()) {
      filteredConversations = [...conversations];
      return;
    }

    const searchTerm = searchInput.toLowerCase();
    filteredConversations = conversations.filter(conversation => {
      if (!conversation?.participants) return false;

      return conversation.participants.some(participant => {
        if (!participant) return false;
        const name = participant.name?.toLowerCase() || "";
        const username = participant.username?.toLowerCase() || "";
        return name.includes(searchTerm) || username.includes(searchTerm);
      }) ||
      (conversation.last_message?.content?.toLowerCase()?.includes(searchTerm) || false);
    });
  }

  $: if (searchInput !== undefined) {
    filterConversations();
  }

  function retryFetch() {
    fetchConversations();
  }
</script>

<div class="conversation-container">
  <label class="search">
    <Icon name="search" size={18} />
    <span class="sr-only">Search conversations</span>
    <input type="text" class="input" placeholder="Search conversations" bind:value={searchInput} />
  </label>

  <div class="conversations-list">
    {#if isLoading}
      <p class="sr-only" role="status">Loading conversations...</p>
      {#each [0, 1, 2, 3] as i (i)}
        <div class="waiting" aria-hidden="true">
          <div class="skeleton-box picture"></div>
          <div class="skeleton-box line"></div>
        </div>
      {/each}
    {:else if error}
      <StateMessage error title="Conversations could not be loaded" text={error} action="Try again" on:action={retryFetch} />
    {:else if filteredConversations.length === 0}
      {#if searchInput}
        <StateMessage title="No match" text="No conversation has this name or word." />
      {:else}
        <StateMessage title="No conversations yet" text="Write to one person or to a group." action="Start a conversation" on:action={() => dispatch("newConversation")} />
      {/if}
    {:else}
      {#each filteredConversations as conversation, index (conversation?.conversation_id || index)}
        {#if conversation}
          <ConversationItem
            {conversation}
            currentUser={user}
            isActive={selectedConversation?.conversation_id === conversation?.conversation_id}
            onClick={() => onSelectConversation(conversation)}
          />
        {/if}
      {/each}
    {/if}
  </div>
</div>

<style>
  .conversation-container {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: var(--s3);
    min-height: 0;
  }

  .search {
    flex: none;
  }

  .conversations-list {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: 2px;
    margin: 0 calc(-1 * var(--s2));
    padding: 0 var(--s2) var(--s4);
    overflow-y: auto;
  }

  .waiting {
    display: flex;
    align-items: center;
    gap: var(--s3);
    padding: 10px 0;
  }

  .picture {
    width: 44px;
    height: 44px;
    border-radius: var(--r2);
  }

  .line {
    width: 60%;
    height: 14px;
  }
</style>
