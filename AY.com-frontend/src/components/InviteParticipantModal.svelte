<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import type { User } from "../lib/interface/interfaces";
  import { userAPI } from "../lib/api/user";

  export let visible = false;
  export let currentParticipantIds: string[] = [];
  export let isExistingConversation = false;
  export let conversationId: string | null = null;

  const dispatch = createEventDispatcher();

  let searchInput = "";
  let allUsers: User[] = [];
  let filteredUsers: User[] = [];
  let selectedUsers: User[] = [];
  let isLoading = false;
  let isGroup = false;
  let errorMessage = "";
  export let currentUser: User;

  async function fetchUsers() {
    isLoading = true;
    try {
      const response = await userAPI.getAllUsers();
      if (response.success) {
        const users = Array.isArray(response.data) ? response.data : response.data?.users || [];
        allUsers = users.filter((user : User) =>
         user.user_id !== currentUser?.user_id
        );

        filterUsers();
      }
    } catch (error) {
      errorMessage = "Failed to load users. Please try again." + error;
    } finally {
      isLoading = false;
    }
  }

  function filterUsers() {
    if (!searchInput?.trim()) {
      filteredUsers = allUsers.filter(user =>
        !currentParticipantIds.includes(user.user_id)
      );
      return;
    }

    const searchTerm = searchInput.toLowerCase().trim();
    filteredUsers = allUsers.filter(user =>
      user && user.user_id &&
      !currentParticipantIds.includes(user.user_id) &&
      (
        (user.username?.toLowerCase().includes(searchTerm)) ||
        (user.name?.toLowerCase().includes(searchTerm)) ||
        (user.email?.toLowerCase().includes(searchTerm))
      )
    );
  }

  function selectUser(user: User) {
    if (!selectedUsers.some(selected => selected.user_id === user.user_id)) {
      selectedUsers = [...selectedUsers, user];
    }
  }

  function removeSelectedUser(userId: string) {
    selectedUsers = selectedUsers.filter(user => user.user_id !== userId);
  }

  function closeModal() {
    resetModal();
    dispatch("close");
  }

  function resetModal() {
    searchInput = "";
    selectedUsers = [];
    isGroup = false;
    errorMessage = "";
  }

  function confirmSelection() {
    if (selectedUsers.length === 0) {
      errorMessage = "Please select at least one user";
      return;
    }

    if (!isGroup && selectedUsers.length > 1 && !isExistingConversation) {
      errorMessage = "Direct conversations can only have one participant";
      return;
    }

    const selectedUserIds = selectedUsers.map(user => user.user_id);

    if (isExistingConversation && conversationId) {
      dispatch("addParticipants", {
        conversationId,
        userIds: selectedUserIds
      });
    } else {
      dispatch("createConversation", {
        userIds: selectedUserIds,
        isGroup: selectedUsers.length > 1 || isGroup,
      });
    }

    resetModal();
  }

  $: if (visible) {
    fetchUsers();
  }

  $: if (searchInput !== undefined) {
    filterUsers();
  }
</script>

{#if visible}
<div class="modal-overlay" on:click={closeModal} role="button" tabindex="0" on:keydown={closeModal}>
  <div class="modal-container">
    <div class="modal-header">
      <h2>{isExistingConversation ? "Add Participants" : "New Conversation"}</h2>
      <button type="button" class="modal-close-button" on:click={closeModal}>×</button>
    </div>

    <div class="modal-body">
      {#if !isExistingConversation}
        <div class="conversation-type-selector">
          <label class="radio-label">
            <input
              type="radio"
              name="conversationType"
              bind:group={isGroup}
              value={false}
            />
            Direct Message
          </label>
          <label class="radio-label">
            <input
              type="radio"
              name="conversationType"
              bind:group={isGroup}
              value={true}
            />
            Group Chat
          </label>
        </div>
      {/if}

      <div class="participants-info">
        <div class="current-user-chip">
          <div class="user-avatar">
            {#if currentUser?.profile_picture_url}
              <img src={currentUser.profile_picture_url} alt={currentUser.name} />
            {:else}
              <div class="avatar-text">{currentUser?.name?.slice(0, 1).toUpperCase() || "Y"}</div>
            {/if}
          </div>
          <div class="user-details">
            <div class="user-name">{currentUser?.name || "You"}</div>
            <div class="user-username">@{currentUser?.username || "you"}</div>
          </div>
          <div class="owner-badge">You</div>
        </div>
      </div>

      <div class="search-section">
        <div class="search-input-container">
          <svg viewBox="0 0 24 24" aria-hidden="true" class="search-icon">
            <g><path d="M10.25 3.75c-3.59 0-6.5 2.91-6.5 6.5s2.91 6.5 6.5 6.5c1.795 0 3.419-.726 4.596-1.904 1.178-1.177 1.904-2.801 1.904-4.596 0-3.59-2.91-6.5-6.5-6.5zm-8.5 6.5c0-4.694 3.806-8.5 8.5-8.5s8.5 3.806 8.5 8.5c0 1.986-.682 3.815-1.824 5.262l4.781 4.781-1.414 1.414-4.781-4.781c-1.447 1.142-3.276 1.824-5.262 1.824-4.694 0-8.5-3.806-8.5-8.5z" fill="currentColor"></path></g>
          </svg>
          <input
            type="text"
            placeholder="Search users..."
            bind:value={searchInput}
          />
        </div>
      </div>

      {#if selectedUsers.length > 0}
        <div class="selected-users">
          <h3>Selected ({selectedUsers.length})</h3>
          <div class="selected-users-list">
            {#each selectedUsers as user (user.user_id)}
              <div class="selected-user-chip">
                <div class="user-avatar">
                  {#if user.profile_picture_url}
                    <img src={user.profile_picture_url} alt={user.name} />
                  {:else}
                    <div class="avatar-text">{user.name?.slice(0, 1).toUpperCase() || "U"}</div>
                  {/if}
                </div>
                <div class="user-details">
                  <div class="user-name">{user.name || "Unknown"}</div>
                  <div class="user-username">@{user.username || "user"}</div>
                </div>
                <button type="button" class="remove-button" on:click={() => removeSelectedUser(user.user_id)}>×</button>
              </div>
            {/each}
          </div>
        </div>
      {/if}

      {#if errorMessage}
        <div class="error-message">{errorMessage}</div>
      {/if}

      <div class="search-results">
        <h3>Available Users</h3>
        {#if isLoading}
          <div class="loading">Loading users...</div>
        {:else if filteredUsers.length === 0}
          <div class="no-results">No users found</div>
        {:else}
          <div class="users-list">
            {#each filteredUsers as user, i (i)}
              <div class="user-item" on:click={(e) => {e.stopPropagation(); selectUser(user);}} role="button" tabindex="0" on:keydown={() => selectUser(user)}>
                <div class="user-avatar">
                  {#if user.profile_picture_url}
                    <img src={user.profile_picture_url} alt={user.name} />
                  {:else}
                    <div class="avatar-text">{user.name?.slice(0, 1).toUpperCase() || "U"}</div>
                  {/if}
                </div>
                <div class="user-details">
                  <div class="user-name">{user.name || "Unknown"}</div>
                  <div class="user-username">@{user.username || "user"}</div>
                </div>
                {#if selectedUsers.some(selected => selected.user_id === user.user_id)}
                  <div class="selected-indicator">✓</div>
                {/if}
              </div>
            {/each}
          </div>
        {/if}
      </div>
    </div>

    <div class="modal-footer">
      <button type="button" class="cancel-button" on:click={closeModal}>Cancel</button>
      <button type="button" class="confirm-button" on:click={confirmSelection}>
        {isExistingConversation ? "Add Selected" : "Create Conversation"}
      </button>
    </div>
  </div>
</div>
{/if}

<style>
  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.6);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
  }

  .modal-container {
    background-color: var(--bg-primary, #ffffff);
    border-radius: 16px;
    width: 90%;
    max-width: 600px;
    max-height: 90vh;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  }

  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 16px;
    border-bottom: 1px solid var(--border-color, #eff3f4);
  }

  .modal-header h2 {
    font-size: 20px;
    margin: 0;
    color: var(--text-primary, #0f1419);
  }

  .modal-close-button {
    background: none;
    border: none;
    font-size: 24px;
    cursor: pointer;
    color: var(--text-primary, #0f1419);
  }

  .modal-body {
    flex: 1;
    overflow-y: auto;
    padding: 16px;
  }

  .modal-footer {
    padding: 16px;
    border-top: 1px solid var(--border-color, #eff3f4);
    display: flex;
    justify-content: flex-end;
    gap: 12px;
  }

  .conversation-type-selector {
    display: flex;
    gap: 16px;
    margin-bottom: 16px;
  }

  .radio-label {
    display: flex;
    align-items: center;
    gap: 8px;
    cursor: pointer;
    color: var(--text-primary, #0f1419);
  }

  .participants-info {
    margin-bottom: 16px;
    border-radius: 8px;
    padding: 12px;
    background-color: var(--bg-secondary, #f7f9f9);
  }

  .current-user-chip {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .owner-badge {
    padding: 2px 8px;
    background-color: var(--accent-color, #1da1f2);
    color: white;
    border-radius: 12px;
    font-size: 12px;
    font-weight: 600;
  }

  .search-section {
    margin-bottom: 16px;
  }

  .search-input-container {
    display: flex;
    align-items: center;
    padding: 8px 12px;
    border-radius: 24px;
    background-color: var(--bg-secondary, #f7f9f9);
  }

  .search-icon {
    width: 20px;
    height: 20px;
    margin-right: 8px;
    fill: var(--text-secondary, #536471);
  }

  .search-input-container input {
    flex: 1;
    border: none;
    outline: none;
    background: transparent;
    color: var(--text-primary, #0f1419);
    font-size: 16px;
  }

  .selected-users {
    margin-bottom: 16px;
  }

  .selected-users h3 {
    font-size: 16px;
    margin: 0 0 8px;
    color: var(--text-primary, #0f1419);
  }

  .selected-users-list {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .selected-user-chip {
    display: flex;
    align-items: center;
    padding: 6px 10px;
    border-radius: 16px;
    background-color: var(--accent-color, #1da1f2);
    color: white;
    gap: 8px;
  }

  .user-avatar {
    width: 28px;
    height: 28px;
    border-radius: 50%;
    overflow: hidden;
    flex-shrink: 0;
  }

  .user-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .avatar-text {
    width: 100%;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    background-color: var(--accent-color, #1da1f2);
    color: white;
    font-weight: bold;
  }

  .user-details {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  .user-name {
    font-weight: 600;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .user-username {
    font-size: 12px;
    opacity: 0.9;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .remove-button {
    background: none;
    border: none;
    color: white;
    font-size: 18px;
    cursor: pointer;
    padding: 0;
    margin-left: auto;
    display: flex;
    align-items: center;
    justify-content: center;
    width: 20px;
    height: 20px;
    border-radius: 50%;
  }

  .remove-button:hover {
    background-color: rgba(255, 255, 255, 0.2);
  }

  .error-message {
    color: #f44336;
    margin-bottom: 16px;
    padding: 8px;
    border-radius: 4px;
    background-color: rgba(244, 67, 54, 0.1);
  }

  .search-results h3 {
    font-size: 16px;
    margin: 0 0 8px;
    color: var(--text-primary, #0f1419);
  }

  .loading, .no-results {
    padding: 16px;
    text-align: center;
    color: var(--text-secondary, #536471);
  }

  .users-list {
    display: flex;
    flex-direction: column;
    gap: 4px;
    max-height: 300px;
    overflow-y: auto;
  }

  .user-item {
    display: flex;
    align-items: center;
    padding: 10px;
    border-radius: 8px;
    gap: 12px;
    cursor: pointer;
    transition: background-color 0.2s;
    position: relative;
  }

  .user-item:hover {
    background-color: var(--bg-secondary, #f7f9f9);
  }

  .user-item .user-name {
    color: var(--text-primary, #0f1419);
  }

  .user-item .user-username {
    color: var(--text-secondary, #536471);
  }

  .selected-indicator {
    margin-left: auto;
    width: 24px;
    height: 24px;
    border-radius: 50%;
    background-color: var(--accent-color, #1da1f2);
    color: white;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 14px;
  }

  .cancel-button {
    padding: 8px 16px;
    border-radius: 20px;
    border: 1px solid var(--border-color, #eff3f4);
    background-color: transparent;
    color: var(--text-primary, #0f1419);
    cursor: pointer;
    font-weight: 600;
    transition: background-color 0.2s;
  }

  .cancel-button:hover {
    background-color: var(--bg-secondary, #f7f9f9);
  }

  .confirm-button {
    padding: 8px 16px;
    border-radius: 20px;
    border: none;
    background-color: var(--accent-color, #1da1f2);
    color: white;
    cursor: pointer;
    font-weight: 600;
    transition: background-color 0.2s;
  }

  .confirm-button:hover {
    background-color: var(--accent-hover, #1a8cd8);
  }
</style>