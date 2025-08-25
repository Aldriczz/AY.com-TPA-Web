<script lang="ts">
  import { onMount } from "svelte";
  import type { User } from "../../lib/interface/interfaces";
  import { userAPI } from "../../lib/api/user";
  import Alert from "../Alert.svelte";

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
        users = response.data as User[];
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

<div class="admin-user-management">
  <h2>User Management</h2>

  {#if error}
    <Alert type="error" message={error} />
  {/if}

  {#if success}
    <Alert type="success" message={success} />
  {/if}

  <div class="search-container">
    <input
      type="text"
      placeholder="Search users by name, username or email..."
      bind:value={searchTerm}
    />
    <button type="button" class="refresh-button" on:click={loadUsers} disabled={isLoading}>
      {isLoading ? "Loading..." : "Refresh"}
    </button>
  </div>

  {#if isLoading}
    <div class="loading">
      <div class="loading-spinner"></div>
      <p>Loading users...</p>
    </div>
  {:else if filteredUsers.length === 0}
    <p class="empty-state">No users found</p>
  {:else}
    <div class="users-table">
      <table>
        <thead>
          <tr>
            <th>Profile</th>
            <th>Name</th>
            <th>Username</th>
            <th>Email</th>
            <th>Status</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          {#each filteredUsers as u (u.user_id)}
            <tr class:banned={u.is_banned}>
              <td>
                <div class="user-avatar">
                  {#if u.profile_picture_url}
                    <img src={u.profile_picture_url} alt={u.name} />
                  {:else}
                    <div class="avatar-placeholder">{u.name[0]}</div>
                  {/if}
                </div>
              </td>
              <td>{u.name} {u.is_verified ? "✓" : ""}</td>
              <td>@{u.username}</td>
              <td>{u.email}</td>
              <td>
                <span class="status {u.is_banned ? "banned" : "active"}">
                  {u.is_banned ? "Banned" : "Active"}
                </span>
              </td>
              <td>
                {#if u.user_id !== user.user_id}
                  <button
                    type="button"
                    class="action-button {u.is_banned ? "unban" : "ban"}"
                    on:click={() => toggleBanUser(u)}
                  >
                    {u.is_banned ? "Unban" : "Ban"}
                  </button>
                {/if}
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}
</div>

<style>
  .admin-user-management {
    width: 100%;
  }

  h2 {
    margin-bottom: 20px;
    color: var(--text-primary);
  }

  .search-container {
    display: flex;
    margin-bottom: 20px;
    gap: 10px;
  }

  input {
    flex: 1;
    padding: 10px;
    border: 1px solid var(--border-color);
    border-radius: 4px;
    font-size: 14px;
  }

  .refresh-button {
    background-color: var(--accent-color);
    color: white;
    border: none;
    border-radius: 30px;
    padding: 10px 18px;
    cursor: pointer;
    font-weight: 600;
    transition: all 0.3s ease;
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .refresh-button:hover:not(:disabled) {
    background-color: #0e8dd6;
    transform: translateY(-2px);
    box-shadow: 0 4px 8px rgba(0, 0, 0, 0.15);
  }

  .refresh-button:active:not(:disabled) {
    transform: translateY(0);
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.1);
  }

  .refresh-button:disabled {
    background-color: #cccccc;
    cursor: not-allowed;
    opacity: 0.7;
  }

  .loading {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 40px 0;
  }

  .loading-spinner {
    width: 40px;
    height: 40px;
    border: 4px solid rgba(0, 0, 0, 0.1);
    border-left-color: var(--accent-color);
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 10px;
  }

  @keyframes spin {
    to { transform: rotate(360deg); }
  }

  .empty-state {
    text-align: center;
    padding: 40px;
    color: var(--text-secondary);
    font-style: italic;
  }

  .users-table {
    width: 100%;
    overflow-x: auto;
  }

  table {
    width: 100%;
    border-collapse: collapse;
  }

  th, td {
    padding: 12px 15px;
    text-align: left;
    border-bottom: 1px solid var(--border-color);
  }

  th {
    background-color: var(--bg-secondary);
    font-weight: 600;
  }

  tr.banned {
    background-color: rgba(255, 0, 0, 0.05);
  }

  tr:hover {
    background-color: var(--bg-hover);
  }

  .user-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .user-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .avatar-placeholder {
    background-color: var(--accent-color);
    color: white;
    width: 100%;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: bold;
  }

  .status {
    padding: 4px 8px;
    border-radius: 4px;
    font-size: 12px;
    font-weight: 500;
  }

  .status.active {
    background-color: #e8f5e9;
    color: #2e7d32;
  }

  .status.banned {
    background-color: #ffebee;
    color: #d32f2f;
  }

  .action-button {
    padding: 8px 16px;
    border: none;
    border-radius: 30px;
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.3s ease;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  }

  .action-button.ban {
    background-color: #ffebee;
    color: #d32f2f;
    border: 1px solid #ffcdd2;
  }

  .action-button.ban:hover {
    background-color: #ffcdd2;
    transform: translateY(-1px);
    box-shadow: 0 2px 5px rgba(0, 0, 0, 0.15);
  }

  .action-button.unban {
    background-color: #e8f5e9;
    color: #2e7d32;
    border: 1px solid #c8e6c9;
  }

  .action-button.unban:hover {
    background-color: #c8e6c9;
    transform: translateY(-1px);
    box-shadow: 0 2px 5px rgba(0, 0, 0, 0.15);
  }

  @media (max-width: 768px) {
    th, td {
      padding: 8px;
    }

    table {
      font-size: 12px;
    }
  }
</style>