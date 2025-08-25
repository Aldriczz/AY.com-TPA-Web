<script lang="ts">
  import { onMount } from "svelte";
  import type { User } from "../../lib/interface/interfaces";
  import { userAPI } from "../../lib/api/user";
  import PeopleProfileComponent from "./PeopleProfileComponent.svelte";

  export let user: User;
  export let searchQuery: string = "";
  export let pageSize: number = 25;
  export let currentPage: number = 1;
  export let totalPages: number = 1;
  export let loadedUsers: User[] = [];
  export let loading: boolean = false;
  export let sortOrder: string = "followers";

  let error: string | null = null;

  onMount(async () => {
    if (!loadedUsers.length && searchQuery) {
      await searchUsers();
    }
  });

  async function searchUsers() {
    try {
      loading = true;
      error = null;
      const response = await userAPI.searchUsers(
        searchQuery,
        String(currentPage),
        String(pageSize),
        sortOrder
      );

      if (response.success) {
        loadedUsers = response.data.users;
        totalPages = Math.ceil(response.data.total_count / pageSize) || 1;
      } else {
        loadedUsers = [];
        error = response.message || "Failed to load users";
        totalPages = 1;
      }
    } catch (err) {
      console.error("Error searching users:", err);
      loadedUsers = [];
      error = "An error occurred while searching for users";
      totalPages = 1;
    } finally {
      loading = false;
    }
  }

  export async function handleFollow(userId: string) {
    const isCurrentlyFollowing = loadedUsers.find(u => u.user_id === userId)?.is_follow;

    try {
      const response = await userAPI.followUser(user.user_id, userId);

      if (response.success) {
        loadedUsers = loadedUsers.map(u =>
          u.user_id === userId ? { ...u, is_follow: !u.is_follow } : u
        );
      }
    } catch (error) {
      console.error("Error following/unfollowing user:", error);
    }
  }

  export function changePage(newPage: number) {
    if (newPage >= 1 && newPage <= totalPages && newPage !== currentPage) {
      currentPage = newPage;
      searchUsers();
    }
  }
</script>

{#if loading}
  <div class="loading-container">
    {#each Array(pageSize > 9 ? 9 : pageSize) as _, i}
      <div class="user-skeleton">
        <div class="user-avatar-skeleton"></div>
        <div class="user-info-skeleton">
          <div class="name-skeleton"></div>
          <div class="username-skeleton"></div>
          <div class="bio-skeleton"></div>
          <div class="button-skeleton"></div>
        </div>
      </div>
    {/each}
  </div>
{:else if error}
  <div class="error-message">
    <p>{error}</p>
    <button type="button" class="retry-button" on:click={searchUsers}>Try Again</button>
  </div>
{:else if loadedUsers.length === 0}
  <div class="no-results">
    <p>No users found matching "{searchQuery}"</p>
  </div>
{:else}
  <div class="users-grid">
    {#each loadedUsers as userItem (userItem.user_id)}
      <PeopleProfileComponent
        {user}
        profileUser={userItem}
        onFollowClick={handleFollow}
        showBio={true}
      />
    {/each}
  </div>

  {#if totalPages > 1}
    <div class="pagination">
      <button
        type="button"
        class="page-button"
        disabled={currentPage === 1}
        on:click={() => changePage(currentPage - 1)}
      >
        &laquo; Prev
      </button>

      <div class="page-info">Page {currentPage} of {totalPages}</div>

      <button
        type="button"
        class="page-button"
        disabled={currentPage === totalPages}
        on:click={() => changePage(currentPage + 1)}
      >
        Next &raquo;
      </button>
    </div>
  {/if}
{/if}

<style>
  .users-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
    gap: 20px;
    padding: 16px 0;
  }

  .loading-container {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
    gap: 20px;
    padding: 16px 0;
  }

  .user-skeleton {
    background-color: var(--bg-primary);
    border-radius: 12px;
    padding: 16px;
    border: 1px solid var(--border-color);
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    height: 250px;
  }

  .user-avatar-skeleton {
    width: 64px;
    height: 64px;
    border-radius: 50%;
    margin-bottom: 12px;
    background-color: var(--bg-secondary);
    animation: pulse 1.5s infinite;
  }

  .user-info-skeleton {
    display: flex;
    flex-direction: column;
    width: 100%;
    align-items: center;
  }

  .name-skeleton {
    height: 20px;
    width: 70%;
    background-color: var(--bg-secondary);
    margin-bottom: 8px;
    border-radius: 4px;
    animation: pulse 1.5s infinite;
  }

  .username-skeleton {
    height: 16px;
    width: 50%;
    background-color: var(--bg-secondary);
    margin-bottom: 12px;
    border-radius: 4px;
    animation: pulse 1.5s infinite 0.2s;
  }

  .bio-skeleton {
    height: 40px;
    width: 90%;
    background-color: var(--bg-secondary);
    margin-bottom: 16px;
    border-radius: 4px;
    animation: pulse 1.5s infinite 0.4s;
  }

  .button-skeleton {
    height: 36px;
    width: 80%;
    background-color: var(--bg-secondary);
    border-radius: 9999px;
    margin-top: auto;
    animation: pulse 1.5s infinite 0.6s;
  }

  @keyframes pulse {
    0%, 100% {
      opacity: 0.5;
    }
    50% {
      opacity: 0.8;
    }
  }

  .error-message {
    text-align: center;
    padding: 32px 0;
    color: var(--error-color);
  }

  .retry-button {
    background-color: var(--accent-color);
    color: white;
    border: none;
    border-radius: 20px;
    padding: 8px 16px;
    cursor: pointer;
    margin-top: 12px;
  }

  .no-results {
    text-align: center;
    color: var(--text-secondary);
    padding: 32px 0;
  }

  .pagination {
    display: flex;
    justify-content: center;
    align-items: center;
    margin-top: 24px;
    padding-bottom: 16px;
  }

  .page-button {
    background-color: var(--accent-color);
    color: white;
    border: none;
    border-radius: 20px;
    padding: 8px 16px;
    cursor: pointer;
    font-weight: 500;
  }

  .page-button:disabled {
    background-color: var(--bg-secondary);
    color: var(--text-secondary);
    cursor: not-allowed;
  }

  .page-info {
    margin: 0 16px;
    color: var(--text-secondary);
  }

  @media (max-width: 768px) {
    .users-grid, .loading-container {
      grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
    }
  }

  @media (max-width: 480px) {
    .users-grid, .loading-container {
      grid-template-columns: 1fr;
    }
  }
</style>
