<script lang="ts">
  import { onMount } from "svelte";
  import type { Thread, User } from "../../lib/interface/interfaces";
  import { thread as threadAPI } from "../../lib/api/thread";
  import ThreadSkeleton from "../thread/ThreadSkeleton.svelte";
    import ThreadComponent from "../thread/ThreadComponent.svelte";
    import { sortAndFormatDateThread } from "../../utils/helper";

  export let user: User;

  let likedThreads: Thread[] | undefined = undefined;
  let isLoading = true;
  let error = "";

  onMount(async () => {
    await fetchLikedThreads();
  });

  async function fetchLikedThreads() {
    try {
      isLoading = true;
      const response = await threadAPI.getLiketThreads(user.user_id);
      if (response.success) {
        if (response.data){
          likedThreads = sortAndFormatDateThread(response.data);
        }
      } else {
        error = "Failed to load liked posts. Please try again.";
      }
    } catch (err) {
      console.error("Error fetching liked posts:", err);
      error = "An error occurred while loading liked posts.";
    } finally {
      isLoading = false;
    }
  }
</script>

<div class="likes-container">
  {#if isLoading}
    <div class="skeleton-container">
      {#each Array(3) as _, i (i)}
        <ThreadSkeleton />
      {/each}
    </div>
  {:else if error}
    <div class="error-message">
      <p>{error}</p>
      <button type="button" on:click={fetchLikedThreads}>Try Again</button>
    </div>
  {:else if likedThreads}
    <div class="threads-list">
      {#each likedThreads as thread (thread.thread_id)}
        <ThreadComponent
          {thread}
          {user}
        />
      {/each}
    </div>
  {:else}
    <div class="empty-state">
      <p>No liked posts yet</p>
      <p class="empty-message">When you like a post, it will show up here.</p>
    </div>
  {/if}
</div>

<style>
  .likes-container {
    width: 100%;
  }

  .skeleton-container {
    width: 100%;
  }

  .error-message {
    text-align: center;
    padding: 20px;
    color: var(--error-color);
  }

  .error-message button {
    background-color: var(--accent-color);
    color: white;
    padding: 8px 16px;
    border: none;
    border-radius: 20px;
    cursor: pointer;
    margin-top: 10px;
  }

  .threads-list {
    display: flex;
    flex-direction: column;
  }

  .empty-state {
    text-align: center;
    padding: 40px 20px;
    color: var(--text-secondary);
  }

  .empty-message {
    font-size: 14px;
    margin-top: 10px;
    color: var(--text-tertiary);
  }
</style>