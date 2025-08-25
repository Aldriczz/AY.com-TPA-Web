<script lang="ts">
  import { onMount, createEventDispatcher, onDestroy } from "svelte";
  import type { Conversation, User } from "../lib/interface/interfaces";
  import { messageAPI } from "../lib/api/message";
  import ConversationItem from "./ConversationItem.svelte";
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
      if (response.success && response.data) {
        if (!isWebSocketConnected) {
          conversations = response.data;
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
  <div class="search-container">
    <svg viewBox="0 0 24 24" aria-hidden="true" class="search-icon">
      <g><path d="M10.25 3.75c-3.59 0-6.5 2.91-6.5 6.5s2.91 6.5 6.5 6.5c1.795 0 3.419-.726 4.596-1.904 1.178-1.177 1.904-2.801 1.904-4.596 0-3.59-2.91-6.5-6.5-6.5zm-8.5 6.5c0-4.694 3.806-8.5 8.5-8.5s8.5 3.806 8.5 8.5c0 1.986-.682 3.815-1.824 5.262l4.781 4.781-1.414 1.414-4.781-4.781c-1.447 1.142-3.276 1.824-5.262 1.824-4.694 0-8.5-3.806-8.5-8.5z" fill="currentColor"></path></g>
    </svg>
    <input
      type="text"
      placeholder="Search Direct Messages"
      bind:value={searchInput}
      aria-label="Search conversations"
    />
  </div>

  <div class="conversations-list">
    {#if isLoading}
      <div class="loading-state">
        <div class="loading-spinner"></div>
        <p>Loading conversations...</p>
      </div>
    {:else if error}
      <div class="error-state">
        <p>{error}</p>
        <button type="button" class="retry-button" on:click={retryFetch}>Retry</button>
      </div>
    {:else if filteredConversations.length === 0}
      <div class="empty-state">
        <p>{searchInput ? "No conversations match your search" : "No conversations yet"}</p>
        {#if !searchInput}
          <button type="button" class="start-conversation-button" on:click={() => dispatch("newConversation")}>
            Start a conversation
          </button>
        {/if}
      </div>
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
    flex-direction: column;
    height: 100%;
    background-color: var(--bg-primary);
    border-right: 1px solid var(--border-color);
  }

  .search-container {
    position: relative;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .search-icon {
    position: absolute;
    left: 28px;
    top: 50%;
    transform: translateY(-50%);
    width: 18px;
    height: 18px;
    fill: var(--text-secondary);
  }

  .search-container input {
    background-color: var(--bg-secondary);
    border: none;
    border-radius: 9999px;
    width: 100%;
    padding: 12px 12px 12px 44px;
    font-size: 15px;
    color: var(--text-primary);
    outline: none;
  }

  .search-container input::placeholder {
    color: var(--text-secondary);
  }

  .conversations-list {
    flex: 1;
    overflow-y: auto;
  }

  .loading-state, .error-state, .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 200px;
    padding: 20px;
    text-align: center;
    color: var(--text-secondary);
  }

  .loading-spinner {
    width: 30px;
    height: 30px;
    border: 3px solid var(--bg-secondary);
    border-top-color: var(--accent-color);
    border-radius: 50%;
    animation: spinner 0.8s linear infinite;
    margin-bottom: 16px;
  }

  @keyframes spinner {
    to {transform: rotate(360deg);}
  }

  .retry-button, .start-conversation-button {
    margin-top: 16px;
    padding: 8px 16px;
    background-color: var(--accent-color);
    color: white;
    border: none;
    border-radius: 9999px;
    cursor: pointer;
    font-weight: 600;
    font-size: 14px;
    transition: background-color 0.2s;
  }

  .retry-button:hover, .start-conversation-button:hover {
    background-color: var(--accent-hover);
  }

  @keyframes pulse {
    0% {
      opacity: 1;
    }
    50% {
      opacity: 0.4;
    }
    100% {
      opacity: 1;
    }
  }
</style>