<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import type { User } from "../lib/interface/interfaces";
  import { userAPI } from "../lib/api/user";
  import { dialog } from "../lib/actions/dialog";
  import Avatar from "./Avatar.svelte";
  import Icon from "./Icon.svelte";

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
<div class="overlay">
  <div class="dialog" aria-label={isExistingConversation ? "Add people" : "New conversation"} use:dialog={closeModal}>
    <div class="dialog-head">
      <h2>{isExistingConversation ? "Add people" : "New conversation"}</h2>
      <button type="button" class="icon-btn" on:click={closeModal} aria-label="Close add people"><Icon name="close" /></button>
    </div>

    <div class="dialog-body">
      {#if !isExistingConversation}
        <fieldset>
          <legend class="sr-only">Kind of conversation</legend>
          <label><input type="radio" name="conversationType" bind:group={isGroup} value={false} /> One person</label>
          <label><input type="radio" name="conversationType" bind:group={isGroup} value={true} /> Group</label>
        </fieldset>
      {/if}

      <label class="search">
        <Icon name="search" size={18} />
        <span class="sr-only">Search people</span>
        <input type="text" class="input" placeholder="Search people" bind:value={searchInput} />
      </label>

      {#if errorMessage}
        <p class="field-error" role="alert">{errorMessage}</p>
      {/if}

      {#if isLoading}
        <p class="hint" role="status">Loading people...</p>
      {:else if filteredUsers.length === 0}
        <p class="hint">{searchInput ? "Nobody has this name." : "Everyone is in this conversation already."}</p>
      {:else}
        <ul class="results">
          {#each filteredUsers as user, i (i)}
            {@const chosen = selectedUsers.some(selected => selected.user_id === user.user_id)}
            <li>
              <button type="button" class="person choice" aria-pressed={chosen} on:click={() => chosen ? removeSelectedUser(user.user_id) : selectUser(user)}>
                <Avatar src={user.profile_picture_url} name={user.name || "U"} />
                <span class="person-text">
                  <span class="person-name">{user.name || "Unknown"}</span>
                  <span class="person-sub">@{user.username || "user"}</span>
                </span>
                <span class="box" class:chosen>{#if chosen}<Icon name="check" size={18} />{/if}</span>
              </button>
            </li>
          {/each}
        </ul>
      {/if}
    </div>

    <div class="dialog-foot">
      <button type="button" class="btn" on:click={closeModal}>Cancel</button>
      <button type="button" class="btn primary" on:click={confirmSelection}>
        {isExistingConversation ? "Add" : "Start with"} {selectedUsers.length || ""} {selectedUsers.length === 1 ? "person" : "people"}
      </button>
    </div>
  </div>
</div>
{/if}

<style>
  fieldset {
    display: flex;
    flex-wrap: wrap;
    gap: var(--s2) var(--s5);
    border: 0;
  }

  fieldset label {
    display: flex;
    align-items: center;
    gap: var(--s2);
    min-height: 44px;
    font-weight: 600;
  }

  .results {
    max-height: 340px;
    margin: 0 calc(-1 * var(--s2));
    overflow-y: auto;
  }

  .choice {
    width: 100%;
    padding: var(--s2);
    border-radius: var(--r2);
  }

  .choice:hover {
    background: var(--hover-bg);
  }

  .choice:active {
    background: var(--border-color);
  }

  .choice:focus-visible {
    outline-offset: -3px;
  }

  .box {
    display: grid;
    flex: none;
    place-items: center;
    width: 24px;
    height: 24px;
    border: 2px solid var(--border-strong);
    border-radius: var(--r1);
  }

  .box.chosen {
    border-color: var(--accent-color);
    background: var(--accent-color);
    color: var(--on-accent);
  }
</style>
