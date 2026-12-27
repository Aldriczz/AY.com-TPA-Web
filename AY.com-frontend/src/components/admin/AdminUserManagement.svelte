<script lang="ts">
  import { onMount } from "svelte";
  import type { User } from "../../lib/interface/interfaces";
  import { userAPI } from "../../lib/api/user";
  import Alert from "../Alert.svelte";
  import Avatar from "../Avatar.svelte";
  import Icon from "../Icon.svelte";
  import StateMessage from "../StateMessage.svelte";
  import VerifiedBadge from "../VerifiedBadge.svelte";

  export let user: User;

  let users: User[] = [];
  let filteredUsers: User[] = [];
  let isLoading = true;
  let error = "";
  let success = "";
  let searchTerm = "";

  onMount(async () => {
    await loadUsers();
  });

  async function loadUsers() {
    try {
      isLoading = true;
      error = "";

      const response = await userAPI.getAllUsers();
      if (response.success) {
        users = (response.data || []) as User[];
        filteredUsers = [...users];
      } else {
        error = "Failed to load users: " + response.message;
      }
    } catch (err) {
      error = "An error occurred while loading users" + err;
    } finally {
      isLoading = false;
    }
  }

  async function toggleBanUser(targetUser: User) {
    try {
      if (!confirm(`Are you sure you want to ${targetUser.is_banned ? "unban" : "ban"} ${targetUser.name}?`)) {
        return;
      }

      error = "";
      success = "";

      if(targetUser.is_banned){
        const response = await userAPI.unbanUser(user.user_id, targetUser.user_id);
        if(response.success){
          success = `User ${targetUser.name} has been unbanned successfully`;
          loadUsers();
        }else{
          error = response.message;
        }
      }else{
          const response = await userAPI.banUser(user.user_id, targetUser.user_id);
          if(response.success){
            success = `User ${targetUser.name} has been banned successfully`;
            loadUsers();
          }else{
            error = response.message;
          }
      }
    } catch (err) {
      error = `An error occurred while ${targetUser.is_banned ? "unbanning" : "banning"} the user` + err;
    }
  }

  function filterUsers() {
    if (!searchTerm.trim()) {
      filteredUsers = [...users];
      return;
    }

    const term = searchTerm.toLowerCase();
    filteredUsers = users.filter(u =>
      u.name.toLowerCase().includes(term) ||
      u.username.toLowerCase().includes(term) ||
      u.email.toLowerCase().includes(term)
    );
  }

  $: {
    if (searchTerm !== undefined) {
      filterUsers();
    }
  }
</script>

<div class="head">
  <h2>Users</h2>
  <label class="search">
    <Icon name="search" size={18} />
    <span class="sr-only">Search users</span>
    <input type="text" class="input" placeholder="Name, username or email" bind:value={searchTerm} />
  </label>
  <button type="button" class="btn" on:click={loadUsers} disabled={isLoading}>{isLoading ? "Loading..." : "Refresh"}</button>
</div>

{#if error && users.length}
  <Alert type="error" message={error} />
{/if}
{#if success}
  <Alert type="success" message={success} />
{/if}

{#if isLoading}
  <p class="end" role="status">Loading users...</p>
{:else if error && !users.length}
  <StateMessage error title="Users could not be loaded" text={error} action="Try again" on:action={loadUsers} />
{:else if filteredUsers.length === 0}
  <StateMessage title="Nobody found" text={searchTerm ? `No name, username or email contains "${searchTerm}".` : "There are no accounts yet."} />
{:else}
  <ul class="sheet rows">
    {#each filteredUsers as u (u.user_id)}
      <li>
        <span class="person">
          <Avatar src={u.profile_picture_url} name={u.name} />
          <span class="person-text">
            <span class="person-name">{u.name}{#if u.is_verified}<VerifiedBadge size="small" />{/if}</span>
            <span class="person-sub">@{u.username}</span>
          </span>
        </span>
        <span class="mail">{u.email}</span>
        <span class="state"><span class="status {u.is_banned ? "bad" : "good"}">{u.is_banned ? "Banned" : "Active"}</span></span>
        <span class="act">
          {#if u.user_id !== user.user_id}
            <button type="button" class="btn small" class:danger={!u.is_banned} aria-label="{u.is_banned ? "Unban" : "Ban"} {u.name}" on:click={() => toggleBanUser(u)}>{u.is_banned ? "Unban" : "Ban"}</button>
          {:else}
            <span class="hint">You</span>
          {/if}
        </span>
      </li>
    {/each}
  </ul>
{/if}

<style>
  .head {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--s2);
    margin-bottom: var(--s3);
  }

  h2 {
    flex: 1 1 120px;
    font-size: var(--t-lg);
  }

  .search {
    flex: 1 1 220px;
    max-width: 360px;
  }

  .head .btn {
    min-height: 44px;
  }

  .rows {
    padding: var(--s1) 20px;
  }

  .mail {
    flex: 1 1 210px;
    min-width: 0;
    color: var(--text-secondary);
    overflow-wrap: anywhere;
  }

  .state {
    width: 74px;
  }

  .act {
    display: flex;
    justify-content: flex-end;
    width: 82px;
  }

  @media (max-width: 700px) {
    .search {
      flex-basis: 170px;
      max-width: none;
    }

    h2 {
      flex-basis: 100%;
    }

    .mail {
      flex-basis: 100%;
    }

    .act {
      margin-left: auto;
    }
  }
</style>
