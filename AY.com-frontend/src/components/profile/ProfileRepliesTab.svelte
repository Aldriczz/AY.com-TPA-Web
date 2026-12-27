<script lang="ts">
  import { onMount } from "svelte";
  import type { Thread, User } from "../../lib/interface/interfaces";
  import { thread as threadAPI } from "../../lib/api/thread";
  import StateMessage from "../StateMessage.svelte";
  import ThreadSkeleton from "../thread/ThreadSkeleton.svelte";
  import ThreadComponent from "../thread/ThreadComponent.svelte";
  import NormalThreadContainer from "../thread/NormalThreadContainer.svelte";
  import { sortAndFormatDateThread } from "../../utils/helper";

  export let user: User;
  export let isMineProfile: boolean = false;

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
      error = "";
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

  async function handlePinToggle(event: CustomEvent<{ threadId: string }>) {
    try {
      const { threadId } = event.detail;

      // Without a last pin the server toggles, which is how a pinned reply is unpinned.
      const response = await threadAPI.pinThread(threadId, threadId === pinnedReply?.thread_id ? null : pinnedReply?.thread_id);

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

{#if isLoading}
  <p class="sr-only" role="status">Loading replies...</p>
  <div class="stack">
    {#each [0, 1, 2] as i (i)}
      <ThreadSkeleton compact />
    {/each}
  </div>
{:else if error}
  <StateMessage error title="Replies could not be loaded" text={error} action="Try again" on:action={fetchUserReplies} />
{:else}
  {#if pinnedReply}
    <div class="pinned">
      <p class="tag">Pinned</p>
      <ThreadComponent thread={pinnedReply} {user} isUserCanEdit={isMineProfile} on:pinToggle={handlePinToggle} />
    </div>
  {/if}

  {#if threads.length > 0 || !pinnedReply}
    <NormalThreadContainer {threads} {user} isUserCanEdit={isMineProfile} mode="replies" on:pinToggle={handlePinToggle} />
  {/if}
{/if}

<style>
  .pinned {
    display: grid;
    gap: var(--s2);
    margin-bottom: var(--s5);
  }
</style>
