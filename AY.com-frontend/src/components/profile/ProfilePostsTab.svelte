<script lang="ts">
  import { onMount } from "svelte";
  import type { Thread, User } from "../../lib/interface/interfaces";
  import { thread as threadAPI } from "../../lib/api/thread";
  import ThreadSkeleton from "../thread/ThreadSkeleton.svelte";
  import StateMessage from "../StateMessage.svelte";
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
      error = "";
      const response = await threadAPI.getThreadsByUserId(user.user_id);

      if (response.success) {
        const allThreads = response.data.threads || [];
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

  async function handlePinToggle(event: CustomEvent<{ threadId: string }>) {
    try {
      const { threadId } = event.detail;

      // Without a last pin the server toggles, which is how a pinned post is unpinned.
      const response = await threadAPI.pinThread(threadId, threadId === pinnedThread?.thread_id ? null : pinnedThread?.thread_id);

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

{#if isLoading}
  <p class="sr-only" role="status">Loading posts...</p>
  <div class="stack">
    {#each [0, 1, 2] as i (i)}
      <ThreadSkeleton compact={i > 0} />
    {/each}
  </div>
{:else if error}
  <StateMessage error title="Posts could not be loaded" text={error} action="Try again" on:action={fetchUserPosts} />
{:else}
  {#if pinnedThread}
    <div class="pinned">
      <p class="tag">Pinned</p>
      <ThreadComponent thread={pinnedThread} {user} isUserCanEdit={isMineProfile} on:pinToggle={handlePinToggle} />
    </div>
  {/if}

  {#if threads.length > 0}
    <NormalThreadContainer {threads} {user} isUserCanEdit={isMineProfile} {pinnedThread} on:pinToggle={handlePinToggle} />
  {:else if !pinnedThread}
    {#if isMineProfile}
      <StateMessage title="No posts yet" text="Your posts appear here, the newest first." action="Write a post" on:action={() => navigate("/")} />
    {:else}
      <StateMessage title="No posts yet" text="Posts from this person appear here." />
    {/if}
  {/if}
{/if}

<style>
  .pinned {
    display: grid;
    gap: var(--s2);
    margin-bottom: var(--s5);
  }
</style>
