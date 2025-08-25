<script lang="ts">
  import { onMount } from "svelte";
  import { thread } from "../../lib/api/thread";
  import type { Thread, User } from "../../lib/interface/interfaces";
  import ThreadComponent from "../thread/ThreadComponent.svelte";
  import ThreadSkeleton from "../thread/ThreadSkeleton.svelte";
  import { sortAndFormatDateThread } from "../../utils/helper";
  import ThreadComposer from "../thread/ThreadComposer.svelte";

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
        console.log("Parent thread fetched successfully:", parentThread);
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

<main class="thread-reply-container">
  <div class="thread-header">
    <button type="button" class="back-button" onclick={()=>{history.back();}}>←</button>
    <h2>Thread</h2>
  </div>

  {#if isLoading}
    <ThreadSkeleton />
  {:else}
    {#if parentThread}
      <div class="parent-thread">
        <ThreadComponent thread={parentThread} {user} />
      </div>

      <ThreadComposer {user} parentThreadId={id} />

      <div class="replies-section">
        {#if replies}
          {#each replies as reply (reply.thread_id)}
            <div class="reply-item">
              <div class="reply-line"></div>
              <ThreadComponent thread={reply} {user} />
            </div>
          {/each}
        {:else}
          <div class="no-replies">
            <p>No replies yet. Be the first to reply!</p>
          </div>
        {/if}
      </div>
    {:else}
      <div class="not-found">
        <p>Thread not found</p>
      </div>
    {/if}
  {/if}
</main>

<style>
  .thread-reply-container {
    width: 100%;
    max-width: 800px;
    margin: 0;
    padding: 0;
    border-left: 1px solid var(--border-color);
    border-right: 1px solid var(--border-color);
  }

  .thread-header {
    display: flex;
    align-items: center;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
    position: sticky;
    top: 0;
    background-color: var(--bg-primary);
    z-index: 10;
  }

  .back-button {
    background: none;
    border: none;
    font-size: 20px;
    color: var(--text-primary);
    cursor: pointer;
    padding: 8px;
    border-radius: 50%;
    margin-right: 16px;
  }

  .back-button:hover {
    background-color: var(--bg-hover);
  }

  h2 {
    font-size: 20px;
    font-weight: 700;
    margin: 0;
  }

  .parent-thread {
    border-bottom: 1px solid var(--border-color);
  }

  .reply-composer {
    display: flex;
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .reply-line {
    width: 2px;
    background-color: var(--border-color);
    margin: 0 20px;
  }

  .composer-content {
    flex: 1;
  }

  textarea {
    width: 100%;
    border: none;
    background: transparent;
    color: var(--text-primary);
    resize: none;
    outline: none;
    padding: 8px 0;
    font-family: inherit;
    font-size: 16px;
  }

  .reply-button {
    background-color: var(--accent-color);
    color: white;
    border: none;
    border-radius: 24px;
    padding: 8px 16px;
    font-weight: bold;
    cursor: pointer;
    margin-top: 8px;
    float: right;
  }

  .replies-section {
    display: flex;
    flex-direction: column;
  }

  .reply-item {
    display: flex;
    border-bottom: 1px solid var(--border-color);
  }

  .no-replies, .not-found {
    padding: 24px 16px;
    text-align: center;
    color: var(--text-secondary);
  }
</style>