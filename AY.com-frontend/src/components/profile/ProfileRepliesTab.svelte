<script lang="ts">
  import { onMount } from "svelte";
  import type { Thread, User } from "../../lib/interface/interfaces";
  import { thread as threadAPI } from "../../lib/api/thread";
  import ThreadSkeleton from "../thread/ThreadSkeleton.svelte";
    import ThreadComponent from "../thread/ThreadComponent.svelte";
    import NormalThreadContainer from "../thread/NormalThreadContainer.svelte";
    import { sortAndFormatDateThread } from "../../utils/helper";

  export let user: User;

  let threads: Thread[] = [];
  let isLoading = true;
  let error = "";
  let pinnedReply: Thread | null = null;


  onMount(async () => {
    await fetchUserReplies();
  });

  async function fetchUserReplies() {
    try {
      isLoading = true;
      const response = await threadAPI.getAllThreadsReplies(user.user_id);
      if (response.success) {
        const allReplies = response.data.threads;
        if(!allReplies) {
          return;
        }
        pinnedReply = allReplies.find((r : Thread) => r.is_pinned) || null;

        threads = sortAndFormatDateThread(allReplies);
        threads = threads.filter((t : Thread) => !t.is_pinned);
      } else {
        error = "Failed to load replies. Please try again.";
      }
    } catch (err) {
      error = "An error occurred while loading replies." + err;
    } finally {
      isLoading = false;
    }
  }

  async function handlePinToggle(event) {
    try {
      const { threadId } = event.detail;

      const response = await threadAPI.pinThread(threadId, pinnedReply?.thread_id);

      if (response.success) {
        await fetchUserReplies();
      } else {
        error = response.message || "Failed to update pin status";
      }
    } catch (err) {
      console.error("Error toggling pin status:", err);
      error = "An error occurred while updating pin status";
    }
  }
</script>

<div class="replies-container">
  {#if isLoading}
    <div class="skeleton-container">
      {#each Array(3) as thread, i (i)}
      <div aria-label={thread}></div>
        <ThreadSkeleton />
      {/each}
    </div>
  {:else if error}
    <div class="error-message">
      <p>{error}</p>
    </div>
  {:else}
    {#if pinnedReply}
      <div class="pinned-reply">
        <div class="pinned-label">
          <svg viewBox="0 0 24 24" aria-hidden="true" width="18" height="18">
            <g fill="currentColor">
              <path d="M7 4.5C7 3.12 8.12 2 9.5 2h5C15.88 2 17 3.12 17 4.5v5.26L20.12 16H13v5l-1 2-1-2v-5H3.88L7 9.76V4.5z"></path>
            </g>
          </svg>
          <span>Pinned Reply</span>
        </div>
        <ThreadComponent
          thread={pinnedReply}
          {user}
          isUserCanEdit={true}
        />
      </div>
    {/if}

    {#if threads}
      <NormalThreadContainer {threads} {user} isUserCanEdit={true} mode="replies" on:pinToggle={handlePinToggle} />
    {:else if !pinnedReply}
      <div class="empty-state">
        <p>No replies yet</p>
        <p class="empty-message">When you reply to someone's post, it will show up here.</p>
      </div>
    {/if}
  {/if}
</div>

<style>
  .replies-container {
    width: 100%;
  }

  .skeleton-container {
    width: 100%;
  }

  .loading-container {
    display: flex;
    justify-content: center;
    padding: 40px 0;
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

  .pinned-reply {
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

  .replies-list {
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