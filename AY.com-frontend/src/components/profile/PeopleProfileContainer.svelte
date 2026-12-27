<script lang="ts">
  import { onMount } from "svelte";
  import type { User } from "../../lib/interface/interfaces";
  import { userAPI } from "../../lib/api/user";
  import StateMessage from "../StateMessage.svelte";
  import PeopleProfileComponent from "./PeopleProfileComponent.svelte";

  export let user: User;
  export let searchQuery: string = "";
  export let pageSize: number = 25;
  export let currentPage: number = 1;
  export let totalPages: number = 1;
  export let loadedUsers: User[] = [];
  export let loading: boolean = false;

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
        currentPage,
        pageSize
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
  <p class="sr-only" role="status">Loading people...</p>
  <ul class="sheet rows list" aria-hidden="true">
    {#each [0, 1, 2, 3, 4] as i (i)}
      <li>
        <div class="skeleton-box picture"></div>
        <div class="names">
          <div class="skeleton-box"></div>
          <div class="skeleton-box short"></div>
        </div>
      </li>
    {/each}
  </ul>
{:else if error}
  <StateMessage error title="People could not be loaded" text={error} action="Try again" on:action={searchUsers} />
{:else if loadedUsers.length === 0}
  <StateMessage title="Nobody found" text={`No person matches "${searchQuery}". Check the spelling or try the start of a name.`} />
{:else}
  <ul class="sheet rows list">
    {#each loadedUsers as userItem (userItem.user_id)}
      <PeopleProfileComponent {user} profileUser={userItem} onFollowClick={handleFollow} showBio={true} />
    {/each}
  </ul>

  {#if totalPages > 1}
    <div class="pager">
      <button type="button" class="btn small" disabled={currentPage === 1} on:click={() => changePage(currentPage - 1)}>Previous</button>
      <span>Page {currentPage} of {totalPages}</span>
      <button type="button" class="btn small" disabled={currentPage === totalPages} on:click={() => changePage(currentPage + 1)}>Next</button>
    </div>
  {/if}
{/if}

<style>
  .list {
    padding: var(--s1) 20px;
  }

  .picture {
    width: 48px;
    height: 48px;
  }

  .names {
    display: grid;
    flex: 1;
    gap: var(--s2);
  }

  .names .skeleton-box {
    width: 34%;
    height: 12px;
  }

  .names .short {
    width: 22%;
  }
</style>
