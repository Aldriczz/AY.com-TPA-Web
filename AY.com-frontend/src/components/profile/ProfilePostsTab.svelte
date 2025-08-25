<script lang="ts">
  import { onMount } from "svelte";
  import type { Thread, User } from "../../lib/interface/interfaces";
  import { thread as threadAPI } from "../../lib/api/thread";
  import ThreadSkeleton from "../thread/ThreadSkeleton.svelte";
  import { navigate } from "svelte-routing";
  import ThreadComponent from "../thread/ThreadComponent.svelte";
  import NormalThreadContainer from "../thread/NormalThreadContainer.svelte";
  import { sortAndFormatDateThread } from "../../utils/helper";

  export let user: User;
  export let isMineProfile: boolean = false;

  let threads: Thread[] = [];
  let isLoading = true;
  let error = "";
  let pinnedThread: Thread | null = null;

  onMount(async () => {
    await fetchUserPosts();
  });

  async function fetchUserPosts() {
    try {
      isLoading = true;
      const response = await threadAPI.getThreadsByUserId(user.user_id);

      if (response.success) {
        const allThreads = response.data.threads;
        pinnedThread = allThreads.find((t : Thread) => t.is_pinned) || null;

        threads = sortAndFormatDateThread(allThreads);
        threads = threads.filter((t : Thread) => !t.is_pinned);
      } else {
        error = "Failed to load posts. Please try again.";
      }
    } catch (err) {
      console.error("Error fetching posts:", err);
      error = "An error occurred while loading posts.";
    } finally {
      isLoading = false;
    }
  }

  async function handlePinToggle(event) {
    try {
      const { threadId } = event.detail;
      console.log("Pin toggle event received for thread ID:", threadId);

      const response = await threadAPI.pinThread(threadId, pinnedThread?.thread_id);

      if (response.success) {
        await fetchUserPosts();
      } else {
        error = response.message || "Failed to update pin status";
      }
    } catch (err) {
      console.error("Error toggling pin status:", err);
      error = "An error occurred while updating pin status";
    }
  }
</script>

<div class="posts-container">
  {#if isLoading}
    <div class="skeleton-container">
      {#each Array(3) as _, i (i)}
        <ThreadSkeleton />
      {/each}
    </div>
  {:else if error}
    <div class="error-message">
      <p>{error}</p>
    </div>
  {:else}
    {#if pinnedThread}
      <div class="pinned-post">
        <div class="pinned-label">
          <svg viewBox="0 0 24 24" aria-hidden="true" width="18" height="18">
            <g fill="currentColor">
              <path d="M7 4.5C7 3.12 8.12 2 9.5 2h5C15.88 2 17 3.12 17 4.5v5.26L20.12 16H13v5l-1 2-1-2v-5H3.88L7 9.76V4.5z"></path>
            </g>
          </svg>
          <span>Pinned Post</span>
        </div>
        <ThreadComponent
          thread={pinnedThread}
          {user}
          isUserCanEdit={isMineProfile}
        />
      </div>
    {/if}

    {#if threads.length > 0}
     <NormalThreadContainer
      {threads}
      {user}
      isUserCanEdit={isMineProfile}
      {pinnedThread}
      on:pinToggle={handlePinToggle}
    />
    {:else if !pinnedThread}
      <div class="empty-state">
        <p>No posts yet</p>
        <button
        type="button"
          class="create-post-button"
          on:click={() => navigate("/")}
        >
          Create your first post
        </button>
      </div>
    {/if}
  {/if}
</div>

<style>
  .posts-container {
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

  .pinned-post {
    border-bottom: 1px solid var(--border-color);
    padding-bottom: 10px;
    margin-bottom: 10px;
  }

  .pinned-label {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 8px 16px;
    color: var(--text-secondary);
    font-size: 14px;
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

  .create-post-button {
    background-color: var(--accent-color);
    color: white;
    padding: 10px 20px;
    border: none;
    border-radius: 20px;
    font-weight: bold;
    margin-top: 15px;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .create-post-button:hover {
    background-color: var(--accent-hover-color);
  }
</style>