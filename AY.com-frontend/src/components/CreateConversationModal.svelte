<script lang="ts">
  import type { User } from "../lib/interface/interfaces";
  import { userAPI } from "../lib/api/user";
  import { messageAPI } from "../lib/api/message";
  import { dialog } from "../lib/actions/dialog";
  import Avatar from "./Avatar.svelte";
  import Icon from "./Icon.svelte";
  import VerifiedBadge from "./VerifiedBadge.svelte";

  export let isOpen: boolean = false;
  export let currentUser: User;
  export let onConversationCreated: (conversationId: string) => void = () => {};
  export let onClose: () => void = () => {};

  let searchTerm = "";
  let selectedUsers: User[] = [];
  let isGroup = false;
  let isLoading = false;
  let isCreating = false;
  let errorMessage = "";
  let searchResults: User[] = [];

  $: if (isOpen === false) {
    searchTerm = "";
    selectedUsers = [];
    isGroup = false;
    errorMessage = "";
    searchResults = [];
  }

  function closeModal() {
    onClose();
  }

  async function searchUsers() {
    if (!searchTerm || searchTerm.length < 2) {
      searchResults = [];
      return;
    }

    isLoading = true;
    searchResults = [];
    errorMessage = "";

    try {
      const response = await userAPI.getAllUsers();

      if (response.success) {
        let users = [];

        if (Array.isArray(response.data)) {
          users = response.data;
        } else if (response.data && Array.isArray(response.data.users)) {
          users = response.data.users;
        } else {
          users = response.data || [];
        }

        searchResults = users.filter((user : User) =>
          user &&
          user.user_id !== currentUser?.user_id &&
          !selectedUsers.some(selected => selected.user_id === user.user_id) &&
          (
            (user.username && user.username.toLowerCase().includes(searchTerm.toLowerCase())) ||
            (user.name && user.name.toLowerCase().includes(searchTerm.toLowerCase()))
          )
        );
      }
    } catch (error) {
      errorMessage = "Failed to search users" + error;
    } finally {
      isLoading = false;
    }
  }

  function selectUser(user: User) {
    selectedUsers = [...selectedUsers, user];
    searchTerm = "";
    searchResults = [];
  }

  function removeUser(userId: string) {
    selectedUsers = selectedUsers.filter(user => user.user_id !== userId);
  }

  async function createConversation() {
    if (selectedUsers.length === 0) {
      errorMessage = "Please select at least one user";
      return;
    }
    const participantIds = selectedUsers
      .map(user => user?.user_id)
      .filter(Boolean)
      .map(String);

    if (participantIds.length === 0) {
      errorMessage = "No valid participant IDs found";
      return;
    }

    isCreating = true;
    errorMessage = "";

    try {
      const response = await messageAPI.createConversation(
        participantIds,
        isGroup || selectedUsers.length > 1
      );

      if (response.success && response.data) {
        if (response.data.conversation_id) {
          onConversationCreated(response.data.conversation_id);
          closeModal();
          window.location.reload();
        } else {
          errorMessage = "Created conversation but ID is missing";
        }
      } else {
        errorMessage = response.message || "Failed to create conversation";
      }
    } catch (error) {
      errorMessage = error instanceof Error ? error.message : "Failed to create conversation";
    } finally {
      isCreating = false;
    }
  }

  let searchTimeout: ReturnType<typeof setTimeout>;
  function handleSearchInput() {
    clearTimeout(searchTimeout);
    if (searchTerm.length >= 2) {
      searchTimeout = setTimeout(searchUsers, 300);
    } else {
      searchResults = [];
    }
  }

  $: {
    if (searchTerm) {
      handleSearchInput();
    }
  }
</script>

{#if isOpen}
<div class="overlay">
  <div class="dialog" aria-label="New message" use:dialog={closeModal}>
    <div class="dialog-head">
      <h2>New message</h2>
      <button type="button" class="icon-btn" on:click={closeModal} aria-label="Close new message"><Icon name="close" /></button>
    </div>

    <div class="dialog-body">
      <label class="search">
        <Icon name="search" size={18} />
        <span class="sr-only">Search people</span>
        <input type="text" class="input" placeholder="Search people" bind:value={searchTerm} autocomplete="off" />
      </label>

      {#if selectedUsers.length > 0}
        <div class="chosen">
          {#each selectedUsers as user, i (i)}
            <button type="button" class="btn small" aria-label="Remove {user.name || user.username}" on:click={() => removeUser(user.user_id)}>
              {user.name || user.username}<Icon name="close" size={14} />
            </button>
          {/each}
        </div>
      {/if}

      {#if errorMessage}
        <p class="field-error" role="alert">{errorMessage}</p>
      {/if}

      {#if isLoading}
        <p class="hint" role="status">Searching...</p>
      {:else if searchTerm && searchResults.length > 0}
        <ul class="results">
          {#each searchResults as user, i (i)}
            <li>
              <button type="button" class="person search-result-item" on:click={() => selectUser(user)}>
                <Avatar src={user.profile_picture_url} name={user.name || user.username} />
                <span class="person-text">
                  <span class="person-name">{user.name || user.username}{#if user.is_verified}<VerifiedBadge size="small" />{/if}</span>
                  <span class="person-sub">@{user.username}</span>
                </span>
                <Icon name="plus" size={18} />
              </button>
            </li>
          {/each}
        </ul>
      {:else if searchTerm.length >= 2}
        <p class="hint">Nobody has this name.</p>
      {:else if selectedUsers.length === 0}
        <p class="hint">Type at least two letters of a name or username.</p>
      {/if}

      {#if selectedUsers.length > 1}
        <label class="check">
          <input type="checkbox" bind:checked={isGroup}>
          <span>Create a group conversation<span class="hint">Everyone in a group sees all messages.</span></span>
        </label>
      {/if}
    </div>

    <div class="dialog-foot">
      <button type="button" class="next-button btn primary" disabled={selectedUsers.length === 0 || isCreating} on:click={createConversation}>
        {isCreating ? "Starting..." : "Start conversation"}
      </button>
    </div>
  </div>
</div>
{/if}

<style>
  .chosen {
    display: flex;
    flex-wrap: wrap;
    gap: var(--s2);
  }

  .results {
    max-height: 300px;
    margin: 0 calc(-1 * var(--s2));
    overflow-y: auto;
  }

  .search-result-item {
    width: 100%;
    padding: var(--s2);
    border-radius: var(--r2);
  }

  .search-result-item:hover {
    background: var(--hover-bg);
  }

  .search-result-item:active {
    background: var(--border-color);
  }

  .search-result-item:focus-visible {
    outline-offset: -3px;
  }

  .check {
    display: flex;
    gap: var(--s3);
  }

  .check .hint {
    display: block;
  }
</style>
