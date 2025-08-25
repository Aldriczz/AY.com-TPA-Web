<script lang="ts">
  import type { User } from "../lib/interface/interfaces";
  import { userAPI } from "../lib/api/user";
  import { messageAPI } from "../lib/api/message";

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
<div class="modal-backdrop" role="button" tabindex="0" on:keydown={closeModal} on:click={closeModal}>
  <div class="modal-content" on:click|stopPropagation on:keydown|stopPropagation>
    <div class="modal-header">
      <h2>New message</h2>
      <button type="button" class="close-button" on:click={closeModal} aria-label="Close Button">
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <g>
            <path d="M10.59 12L4.54 5.96l1.42-1.42L12 10.59l6.04-6.05 1.42 1.42L13.41 12l6.05 6.04-1.42 1.42L12 13.41l-6.04 6.05-1.42-1.42L10.59 12z"></path>
          </g>
        </svg>
      </button>
    </div>

    <div class="search-section">
      <div class="search-container">
        <div class="search-icon">
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <g>
              <path d="M10.25 3.75c-3.59 0-6.5 2.91-6.5 6.5s2.91 6.5 6.5 6.5c1.795 0 3.419-.726 4.596-1.904 1.178-1.177 1.904-2.801 1.904-4.596 0-3.59-2.91-6.5-6.5-6.5zm-8.5 6.5c0-4.694 3.806-8.5 8.5-8.5s8.5 3.806 8.5 8.5c0 1.986-.682 3.815-1.824 5.262l4.781 4.781-1.414 1.414-4.781-4.781c-1.447 1.142-3.276 1.824-5.262 1.824-4.694 0-8.5-3.806-8.5-8.5z"></path>
            </g>
          </svg>
        </div>
        <input
          type="text"
          placeholder="Search people"
          bind:value={searchTerm}
          autocomplete="off"
        />
      </div>

      {#if selectedUsers.length > 0}
        <div class="selected-users">
          <div class="selected-users-heading">Selected ({selectedUsers.length}):</div>
          {#each selectedUsers as user, i (i)}
            <div class="selected-user">
              <div class="user-avatar">
                {#if user.profile_picture_url}
                  <img src={user.profile_picture_url} alt={user.name || user.username} />
                {:else}
                  <div class="avatar-text">{(user.name || user.username || "U").slice(0, 1).toUpperCase()}</div>
                {/if}
              </div>
              <span class="user-name">{user.name || user.username}</span>
              <button type="button" class="remove-user" on:click={() => removeUser(user.user_id)} aria-label="Remove Button">
                <svg viewBox="0 0 24 24" aria-hidden="true">
                  <g><path d="M10.59 12L4.54 5.96l1.42-1.42L12 10.59l6.04-6.05 1.42 1.42L13.41 12l6.05 6.04-1.42 1.42L12 13.41l-6.04 6.05-1.42-1.42L10.59 12z"></path></g>
                </svg>
              </button>
            </div>
          {/each}
        </div>
      {/if}

      {#if errorMessage}
        <div class="error-message">{errorMessage}</div>
      {/if}

      {#if searchTerm && searchResults.length > 0}
        <div class="search-results">
          {#each searchResults as user, i (i)}
            <div class="search-result-item" on:click={() => selectUser(user)} role="button" tabindex="0" on:keydown={() => selectUser(user)}>
              <div class="user-avatar">
                {#if user.profile_picture_url}
                  <img src={user.profile_picture_url} alt={user.name || user.username} />
                {:else}
                  <div class="avatar-text">{(user.name || user.username || "U").slice(0, 1).toUpperCase()}</div>
                {/if}
              </div>
              <div class="user-info">
                <span class="user-name">
                  {user.name || user.username}
                  {#if user.is_verified}
                    <svg viewBox="0 0 24 24" aria-label="Verified account" class="verified-badge">
                      <g><path d="M22.25 12c0-1.43-.88-2.67-2.19-3.34.46-1.39.2-2.9-.81-3.91s-2.52-1.27-3.91-.81c-.66-1.31-1.91-2.19-3.34-2.19s-2.67.88-3.33 2.19c-1.4-.46-2.91-.2-3.92.81s-1.26 2.52-.8 3.91c-1.31.67-2.2 1.91-2.2 3.34s.89 2.67 2.2 3.34c-.46 1.39-.21 2.9.8 3.91s2.52 1.26 3.91.81c.67 1.31 1.91 2.19 3.34 2.19s2.68-.88 3.34-2.19c1.39.45 2.9.2 3.91-.81s1.27-2.52.81-3.91c1.31-.67 2.19-1.91 2.19-3.34zm-11.71 4.2L6.8 12.46l1.41-1.42 2.26 2.26 4.8-5.23 1.47 1.36-6.2 6.77z" fill="#1DA1F2"></path></g>
                    </svg>
                  {/if}
                </span>
                <span class="username">@{user.username}</span>
              </div>
            </div>
          {/each}
        </div>
      {:else if searchTerm && !isLoading}
        <div class="no-results">No users found</div>
      {/if}

      {#if isLoading}
        <div class="loading">Searching users...</div>
      {/if}
    </div>

    {#if selectedUsers.length > 1}
      <div class="group-option">
        <label class="checkbox-container">
          <input type="checkbox" bind:checked={isGroup}>
          <span class="checkbox-text">Create a group conversation</span>
        </label>
        <div class="group-info">
          Creating a group lets everyone see all messages
        </div>
      </div>
    {/if}

    <div class="modal-footer">
      <button
        type="button"
        class="next-button"
        disabled={selectedUsers.length === 0 || isCreating}
        on:click={createConversation}
      >
        {#if isCreating}
          Creating...
        {:else}
          Start conversation
        {/if}
      </button>
    </div>
  </div>
</div>
{/if}

<style>
  .modal-backdrop {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
  }

  .modal-content {
    background-color: var(--bg-primary);
    border-radius: 16px;
    width: 100%;
    max-width: 600px;
    max-height: 90vh;
    overflow-y: auto;
    box-shadow: 0 5px 20px rgba(0, 0, 0, 0.2);
  }

  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .modal-header h2 {
    font-size: 20px;
    font-weight: bold;
    margin: 0;
  }

  .close-button {
    background: transparent;
    border: none;
    cursor: pointer;
    padding: 8px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .close-button:hover {
    background-color: var(--hover-color);
  }

  .close-button svg {
    width: 20px;
    height: 20px;
    fill: var(--text-primary);
  }

  .search-section {
    padding: 16px;
  }

  .search-container {
    position: relative;
    margin-bottom: 16px;
    display: flex;
    align-items: center;
    border: 1px solid var(--border-color);
    border-radius: 24px;
    padding: 0 16px;
    background-color: var(--bg-primary);
  }

  .search-icon {
    display: flex;
    align-items: center;
    justify-content: center;
    margin-right: 8px;
  }

  .search-icon svg {
    width: 20px;
    height: 20px;
    fill: var(--text-secondary);
  }

  .search-container input {
    flex: 1;
    border: none;
    background: transparent;
    padding: 12px 0;
    font-size: 16px;
    color: var(--text-primary);
    outline: none;
  }

  .search-container input::placeholder {
    color: var(--text-secondary);
  }

  .search-results {
    margin-top: 8px;
    background-color: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 12px;
    max-height: 300px;
    overflow-y: auto;
  }

  .search-result-item {
    padding: 12px 16px;
    display: flex;
    align-items: center;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .search-result-item:hover {
    background-color: var(--hover-color);
  }

  .user-avatar {
    width: 40px;
    height: 40px;
    margin-right: 12px;
    border-radius: 50%;
    overflow: hidden;
    background-color: var(--accent-color);
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .user-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .avatar-text {
    color: white;
    font-weight: bold;
    font-size: 18px;
  }

  .user-info {
    display: flex;
    flex-direction: column;
  }

  .user-name {
    font-weight: bold;
    display: flex;
    align-items: center;
  }

  .verified-badge {
    width: 16px;
    height: 16px;
    margin-left: 4px;
  }

  .username {
    color: var(--text-secondary);
    font-size: 14px;
  }

  .no-results, .loading {
    padding: 16px;
    text-align: center;
    color: var(--text-secondary);
  }

  .selected-users {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 16px;
    padding: 10px;
    background-color: var(--bg-secondary);
    border-radius: 12px;
  }

  .selected-users-heading {
    width: 100%;
    font-weight: 500;
    margin-bottom: 8px;
    color: var(--text-secondary);
  }

  .selected-user {
    display: flex;
    align-items: center;
    background-color: var(--accent-color);
    border-radius: 16px;
    padding: 4px 8px 4px 4px;
    color: white;
  }

  .selected-user .user-avatar {
    width: 24px;
    height: 24px;
    margin-right: 6px;
  }

  .remove-user {
    background: transparent;
    border: none;
    cursor: pointer;
    padding: 4px;
    margin-left: 4px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .remove-user svg {
    width: 16px;
    height: 16px;
    fill: white;
  }

  .remove-user:hover {
    background-color: rgba(0, 0, 0, 0.1);
  }

  .group-option {
    padding: 16px;
    border-top: 1px solid var(--border-color);
  }

  .checkbox-container {
    display: flex;
    align-items: center;
    cursor: pointer;
  }

  .checkbox-text {
    margin-left: 8px;
  }

  .group-info {
    margin-top: 8px;
    font-size: 14px;
    color: var(--text-secondary);
    margin-left: 24px;
  }

  .modal-footer {
    padding: 16px;
    border-top: 1px solid var(--border-color);
    display: flex;
    justify-content: flex-end;
  }

  .next-button {
    background-color: var(--accent-color);
    color: white;
    border: none;
    border-radius: 999px;
    padding: 10px 20px;
    font-weight: 600;
    font-size: 15px;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .next-button:hover:not(:disabled) {
    background-color: var(--accent-hover, #1a8cd8);
  }

  .next-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .error-message {
    color: #e74c3c;
    padding: 10px;
    margin-bottom: 10px;
    background-color: rgba(231, 76, 60, 0.1);
    border-radius: 8px;
    border-left: 3px solid #e74c3c;
  }
</style>