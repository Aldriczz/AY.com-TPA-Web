<script lang="ts">
  import { onMount } from "svelte";
  import { thread } from "../../lib/api/thread";
  import type { Thread, User } from "../../lib/interface/interfaces";
  import ThreadComponent from "../thread/ThreadComponent.svelte";
  import ThreadSkeleton from "../thread/ThreadSkeleton.svelte";
  import { sortAndFormatDateThread } from "../../utils/helper";
  import ThreadComposer from "../thread/ThreadComposer.svelte";
  import Icon from "../Icon.svelte";
  import StateMessage from "../StateMessage.svelte";

  export let user: User;
  export let id: string;

  let parentThread: Thread | null = null;
  let replies: Thread[] = [];
  let isLoading = true;
  let currentId = id;

  async function fetchThreadAndReplies(threadId : string) {
    isLoading = true;
    try {
      const threadRes = await thread.getThreadById(threadId);
      if (threadRes.success) {
        parentThread = threadRes.data as Thread;
        const repliesRes = await thread.getThreadsReplies(threadId);
        if (repliesRes.success) {
          replies = repliesRes.data.threads as Thread[];
          if (replies){
            replies = sortAndFormatDateThread(replies);
          }
        }
      } else {
        console.error("Error fetching thread:", threadRes.message);
      }
    } catch (error) {
      console.error("Failed to fetch thread and replies:", error);
    } finally {
      isLoading = false;
    }
  }

  $: if (id !== currentId) {
    currentId = id;
    fetchThreadAndReplies(id);
  }

  onMount(() => {
    fetchThreadAndReplies(id);
  });
</script>

<main>
  <div class="page-head">
    <div class="page-title">
      <button type="button" class="icon-btn" aria-label="Back" onclick={()=>{history.back();}}><Icon name="back" /></button>
      <h1>Post</h1>
    </div>
  </div>

  {#if isLoading}
    <p class="sr-only" role="status">Loading the post...</p>
    <ThreadSkeleton />
  {:else if parentThread}
    <ThreadComponent thread={parentThread} {user} />

    <div class="conversation">
      <ThreadComposer {user} parentThreadId={id} />
      {#if replies?.length}
        <div class="stack">
          {#each replies as reply (reply.thread_id)}
            <ThreadComponent thread={reply} {user} />
          {/each}
        </div>
      {:else}
        <StateMessage title="No replies yet" text="Write the first one above." />
      {/if}
    </div>
  {:else}
    <StateMessage error title="This post could not be loaded" text="It may have been deleted, or the server did not answer." action="Try again" on:action={() => fetchThreadAndReplies(id)} />
  {/if}
</main>

<style>
  .page-title {
    padding-bottom: var(--s2);
  }

  /* The line ties the answers to the post above them */
  .conversation {
    margin-left: var(--s5);
    padding: var(--s4) 0 0 var(--s5);
    border-left: 2px solid var(--border-color);
  }

  @media (max-width: 700px) {
    .conversation {
      margin-left: 6px;
      padding-left: var(--s3);
    }
  }
</style>
